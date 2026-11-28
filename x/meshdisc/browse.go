//go:build darwin

package meshdisc

import (
	"context"
	"errors"
	"sort"
	"sync"

	applenetwork "github.com/tmc/apple/network"
)

// Browser discovers Bonjour peers using Network.framework's nw_browser.
type Browser struct {
	browser applenetwork.NWBrowser

	mu     sync.RWMutex
	peers  map[string]PeerInfo
	closed bool

	events       chan Event
	closeOnce    sync.Once
	cancelled    chan struct{}
	stopCtxWatch func() bool
}

// Browse starts browsing for Bonjour services of type serviceType (for example,
// "_meshdisc._tcp") on the local network and peer-to-peer links.
//
// Discovered peers are delivered as [Event] values on [Browser.Events] and can
// be queried at any time via [Browser.Snapshot]. Cancelling ctx or calling
// [Browser.Close] stops browsing and closes the events channel.
func Browse(ctx context.Context, serviceType string) (*Browser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	svcType, err := normalizeServiceType(serviceType)
	if err != nil {
		return nil, err
	}

	desc := applenetwork.NWBrowseDescriptorCreateBonjourService(svcType, "")
	if desc.ID == 0 {
		return nil, errors.New("meshdisc: nw_browse_descriptor_create_bonjour_service returned nil")
	}
	defer desc.Release()
	applenetwork.NWBrowseDescriptorSetIncludeTXTRecord(desc, true)

	params := applenetwork.NWParametersCreate()
	if params.ID == 0 {
		return nil, errors.New("meshdisc: nw_parameters_create returned nil")
	}
	defer params.Release()
	applenetwork.NWParametersSetIncludePeerToPeer(params, true)

	nwBrowser := applenetwork.NWBrowserCreate(desc, params)
	if nwBrowser.ID == 0 {
		return nil, errors.New("meshdisc: nw_browser_create returned nil")
	}

	b := &Browser{
		browser:   nwBrowser,
		peers:     make(map[string]PeerInfo),
		events:    make(chan Event, 64),
		cancelled: make(chan struct{}),
	}

	readyCh := make(chan error, 1)
	var readyOnce sync.Once
	signalReady := func(err error) {
		readyOnce.Do(func() {
			readyCh <- err
		})
	}

	applenetwork.NWBrowserSetQueue(nwBrowser, browseQueue())
	applenetwork.NWBrowserSetStateChangedHandler(nwBrowser, func(state applenetwork.NWBrowserState, nwErr applenetwork.NWError) {
		switch state {
		case applenetwork.NWBrowserStateReady:
			signalReady(nil)
		case applenetwork.NWBrowserStateFailed:
			signalReady(nwErrorToGo("browser", nwErr))
		case applenetwork.NWBrowserStateCancelled:
			signalReady(errors.New("meshdisc: browser cancelled before ready"))
			b.mu.Lock()
			if !b.closed {
				b.closed = true
				close(b.events)
			}
			b.mu.Unlock()
			select {
			case <-b.cancelled:
			default:
				close(b.cancelled)
			}
		}
	})

	applenetwork.NWBrowserSetBrowseResultsChangedHandler(nwBrowser, func(oldResult, newResult applenetwork.NWBrowseResult, _ bool) {
		changes := applenetwork.NWBrowseResultGetChanges(oldResult, newResult)
		switch {
		case changes&applenetwork.NWBrowseResultChangeResultRemoved != 0 || (newResult.ID == 0 && oldResult.ID != 0):
			peer, ok := peerFromBrowseResult(oldResult)
			if !ok {
				return
			}
			key := peerKey(peer)
			b.mu.Lock()
			if existing, had := b.peers[key]; had {
				peer = existing
				delete(b.peers, key)
			}
			closed := b.closed
			b.mu.Unlock()
			if !closed {
				b.emit(Event{Kind: EventRemoved, Peer: peer.Clone()})
			}

		case changes&applenetwork.NWBrowseResultChangeResultAdded != 0 || (oldResult.ID == 0 && newResult.ID != 0):
			peer, ok := peerFromBrowseResult(newResult)
			if !ok {
				return
			}
			key := peerKey(peer)
			b.mu.Lock()
			_, existed := b.peers[key]
			b.peers[key] = peer.Clone()
			closed := b.closed
			b.mu.Unlock()
			if !closed {
				kind := EventAdded
				if existed {
					kind = EventUpdated
				}
				b.emit(Event{Kind: kind, Peer: peer.Clone()})
			}

		case newResult.ID != 0 && (changes&(applenetwork.NWBrowseResultChangeTXTRecordChanged|applenetwork.NWBrowseResultChangeInterfaceAdded|applenetwork.NWBrowseResultChangeInterfaceRemoved) != 0):
			peer, ok := peerFromBrowseResult(newResult)
			if !ok {
				return
			}
			key := peerKey(peer)
			b.mu.Lock()
			b.peers[key] = peer.Clone()
			closed := b.closed
			b.mu.Unlock()
			if !closed {
				b.emit(Event{Kind: EventUpdated, Peer: peer.Clone()})
			}
		}
	})

	applenetwork.NWBrowserStart(nwBrowser)

	select {
	case err := <-readyCh:
		if err != nil {
			_ = b.Close()
			return nil, err
		}
	case <-ctx.Done():
		_ = b.Close()
		return nil, ctx.Err()
	}

	b.stopCtxWatch = context.AfterFunc(ctx, func() {
		_ = b.Close()
	})
	return b, nil
}

func (b *Browser) emit(ev Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return
	}
	select {
	case b.events <- ev:
	default:
		// Drop oldest unread event if consumer is slow so GCD callback never blocks.
		select {
		case <-b.events:
		default:
		}
		select {
		case b.events <- ev:
		default:
		}
	}
}

// Events returns a channel of peer add, update, and remove events.
// The channel is closed when the browser is closed.
func (b *Browser) Events() <-chan Event {
	return b.events
}

// Snapshot returns a deterministic, cloned slice of currently discovered peers.
func (b *Browser) Snapshot() []PeerInfo {
	b.mu.RLock()
	defer b.mu.RUnlock()

	out := make([]PeerInfo, 0, len(b.peers))
	for _, p := range b.peers {
		out = append(out, p.Clone())
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID != out[j].ID {
			return out[i].ID < out[j].ID
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Close stops browsing, closes the events channel, and releases the underlying
// Network.framework browser.
func (b *Browser) Close() error {
	b.closeOnce.Do(func() {
		if b.stopCtxWatch != nil {
			b.stopCtxWatch()
		}
		if b.browser.ID != 0 {
			applenetwork.NWBrowserCancel(b.browser)
			<-b.cancelled
			b.browser.Release()
			b.browser = applenetwork.NWBrowser{}
		}
	})
	return nil
}
