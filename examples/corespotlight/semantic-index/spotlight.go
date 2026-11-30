//go:build darwin

package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/tmc/apple/corespotlight"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

const spotlightTimeout = 10 * time.Second

// SpotlightSession manages a scoped CoreSpotlight domain so indexed items are
// cleanly removed on exit without polluting the user's Spotlight index.
type SpotlightSession struct {
	idx       corespotlight.CSSearchableIndex
	domainID  string
	itemIDs   []string
	available bool
}

// OpenSpotlightSession opens the default CSSearchableIndex scoped to domainID.
func OpenSpotlightSession(domainID string) (*SpotlightSession, error) {
	cls := corespotlight.GetCSSearchableIndexClass()
	if !cls.IsIndexingAvailable() {
		return &SpotlightSession{domainID: domainID, available: false}, nil
	}
	idx := cls.DefaultSearchableIndex()
	if idx.ID == 0 {
		return nil, errors.New("corespotlight: default searchable index is nil")
	}
	return &SpotlightSession{
		idx:       idx,
		domainID:  domainID,
		available: true,
	}, nil
}

// Available reports whether CoreSpotlight indexing is available on this host.
func (s *SpotlightSession) Available() bool {
	return s.available
}

// DomainID returns the scoped domain identifier for this session.
func (s *SpotlightSession) DomainID() string {
	return s.domainID
}

// IndexDocuments converts docs into CSSearchableItem records and indexes them
// into the scoped CoreSpotlight domain.
func (s *SpotlightSession) IndexDocuments(docs []Document) (int, error) {
	if !s.available {
		return 0, nil
	}
	now := time.Now()
	items := foundation.NewNSMutableArray()
	ids := make([]string, 0, len(docs))

	for _, doc := range docs {
		attrs := corespotlight.NewCSSearchableItemAttributeSet()
		attrs.SetContentType("public.plain-text")
		attrs.SetTitle(doc.Title)
		attrs.SetDisplayName(doc.Title)
		attrs.SetContentDescription(doc.Summary)
		attrs.SetTextContent(doc.Body)
		attrs.SetPath(doc.Path)

		keywords := make([]string, 0, len(doc.Tags)+1)
		keywords = append(keywords, doc.Category)
		keywords = append(keywords, doc.Tags...)
		attrs.SetKeywords(keywords)

		modTime := now.Add(-time.Duration(doc.UpdatedAgoDays) * 24 * time.Hour)
		nsDate := foundation.NewDateWithTimeIntervalSince1970(float64(modTime.Unix()))
		attrs.SetContentModificationDate(nsDate)

		uid := fmt.Sprintf("%s.%s", s.domainID, doc.ID)
		item := corespotlight.NewCSSearchableItemWithUniqueIdentifierDomainIdentifierAttributeSet(
			uid, s.domainID, attrs,
		)
		items.AddObject(item)
		ids = append(ids, uid)
	}

	done := make(chan error, 1)
	block, release := corespotlight.NewErrorBlock(func(err error) {
		done <- err
	})
	defer release()

	// Build NSArray manually and send the selector directly because the
	// generated binding passes a Go slice straight to objc_msgSend.
	objc.Send[objc.ID](s.idx.ID, objc.Sel("indexSearchableItems:completionHandler:"), items.ID, block)
	if err := waitSpotlight(done, "indexSearchableItems"); err != nil {
		return 0, err
	}
	s.itemIDs = append(s.itemIDs, ids...)
	return len(ids), nil
}

// Cleanup removes all items in this session's scoped domain from Spotlight.
func (s *SpotlightSession) Cleanup() error {
	if !s.available || len(s.itemIDs) == 0 {
		return nil
	}
	items := foundation.NewNSMutableArray()
	for _, id := range s.itemIDs {
		objc.Send[objc.ID](items.ID, objc.Sel("addObject:"), objc.String(id))
	}

	done := make(chan error, 1)
	block, release := corespotlight.NewErrorBlock(func(err error) {
		done <- err
	})
	defer release()

	objc.Send[objc.ID](
		s.idx.ID,
		objc.Sel("deleteSearchableItemsWithIdentifiers:completionHandler:"),
		items.ID,
		block,
	)
	if err := waitSpotlight(done, "deleteSearchableItemsWithIdentifiers"); err != nil {
		return err
	}
	s.itemIDs = nil
	return nil
}

func waitSpotlight(done <-chan error, op string) error {
	select {
	case err := <-done:
		return err
	case <-time.After(spotlightTimeout):
		return fmt.Errorf("corespotlight: %s timed out after %v", op, spotlightTimeout)
	}
}
