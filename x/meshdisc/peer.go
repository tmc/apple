//go:build darwin

package meshdisc

import (
	"fmt"
	"maps"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"github.com/tmc/apple/dispatch"
	applenetwork "github.com/tmc/apple/network"
	"github.com/tmc/apple/objc"
)

const (
	// DefaultServiceType is the default Bonjour service type for mesh discovery.
	DefaultServiceType = "_meshdisc._tcp"

	// DefaultDomain is the default Bonjour browse and advertise domain.
	DefaultDomain = "local."

	txtKeyID          = "id"
	txtKeyHost        = "host"
	txtKeyPort        = "port"
	txtKeyHardware    = "hw"
	txtKeyThunderbolt = "tb"
)

// PeerInfo describes an advertised or discovered mesh peer.
type PeerInfo struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Host        string            `json:"host,omitempty"`
	Port        uint16            `json:"port,omitempty"`
	Domain      string            `json:"domain,omitempty"`
	Interface   string            `json:"interface,omitempty"`
	TXT         map[string]string `json:"txt,omitempty"`
	Thunderbolt bool              `json:"thunderbolt,omitempty"`
	Hardware    string            `json:"hardware,omitempty"`
}

// Clone returns a deep copy of p, including a copy of its TXT map.
func (p PeerInfo) Clone() PeerInfo {
	out := p
	out.TXT = cloneTXT(p.TXT)
	return out
}

// EventKind classifies a peer discovery event emitted by [Browser].
type EventKind uint8

const (
	// EventAdded indicates a peer was discovered.
	EventAdded EventKind = iota + 1
	// EventUpdated indicates an existing peer's TXT record or interfaces changed.
	EventUpdated
	// EventRemoved indicates a previously discovered peer disappeared.
	EventRemoved
)

func (k EventKind) String() string {
	switch k {
	case EventAdded:
		return "added"
	case EventUpdated:
		return "updated"
	case EventRemoved:
		return "removed"
	default:
		return fmt.Sprintf("EventKind(%d)", k)
	}
}

// Event reports a peer change observed by [Browser].
type Event struct {
	Kind EventKind
	Peer PeerInfo
}

var (
	advQueueOnce  sync.Once
	advQueue      dispatch.Queue
	brwQueueOnce  sync.Once
	brwQueue      dispatch.Queue
	pathQueueOnce sync.Once
	pathQueue     dispatch.Queue
)

func advertiseQueue() dispatch.Queue {
	advQueueOnce.Do(func() {
		advQueue = dispatch.QueueCreate("com.github.tmc.apple.x.meshdisc.advertise")
	})
	return advQueue
}

func browseQueue() dispatch.Queue {
	brwQueueOnce.Do(func() {
		brwQueue = dispatch.QueueCreate("com.github.tmc.apple.x.meshdisc.browse")
	})
	return brwQueue
}

func pathMonitorQueue() dispatch.Queue {
	pathQueueOnce.Do(func() {
		pathQueue = dispatch.QueueCreate("com.github.tmc.apple.x.meshdisc.path")
	})
	return pathQueue
}

func cloneTXT(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	maps.Copy(dst, src)
	return dst
}

func normalizeServiceType(serviceType string) (string, error) {
	serviceType = strings.TrimSpace(serviceType)
	if serviceType == "" {
		return "", fmt.Errorf("meshdisc: empty service type")
	}
	if !strings.HasPrefix(serviceType, "_") || (!strings.Contains(serviceType, "._tcp") && !strings.Contains(serviceType, "._udp")) {
		return "", fmt.Errorf("meshdisc: invalid Bonjour service type %q (expected e.g. %q)", serviceType, DefaultServiceType)
	}
	return strings.TrimSuffix(serviceType, "."), nil
}

func normalizeDomain(domain string) string {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return DefaultDomain
	}
	if !strings.HasSuffix(domain, ".") {
		return domain + "."
	}
	return domain
}

// buildTXTMap merges structured PeerInfo fields with caller-supplied TXT entries.
// Caller-supplied entries take precedence only when the structured field is empty.
func buildTXTMap(info PeerInfo) map[string]string {
	m := make(map[string]string, len(info.TXT)+5)
	maps.Copy(m, info.TXT)
	if info.ID != "" {
		m[txtKeyID] = info.ID
	}
	if info.Host != "" {
		m[txtKeyHost] = info.Host
	}
	if info.Port != 0 {
		m[txtKeyPort] = strconv.FormatUint(uint64(info.Port), 10)
	}
	if info.Hardware != "" {
		m[txtKeyHardware] = info.Hardware
	}
	if info.Thunderbolt {
		m[txtKeyThunderbolt] = "1"
	} else if _, ok := m[txtKeyThunderbolt]; !ok {
		m[txtKeyThunderbolt] = "0"
	}
	return m
}

func encodeTXTRecord(kv map[string]string) (applenetwork.NWTXTRecord, error) {
	rec := applenetwork.NWTXTRecordCreateDictionary()
	if rec.ID == 0 {
		return applenetwork.NWTXTRecord{}, fmt.Errorf("meshdisc: nw_txt_record_create_dictionary returned nil")
	}
	keys := make([]string, 0, len(kv))
	for k := range kv {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if k == "" {
			continue
		}
		v := []byte(kv[k])
		if !applenetwork.NWTXTRecordSetKey(rec, k, v, uintptr(len(v))) {
			rec.Release()
			return applenetwork.NWTXTRecord{}, fmt.Errorf("meshdisc: failed to set TXT key %q", k)
		}
	}
	return rec, nil
}

func decodeTXTRecord(rec applenetwork.NWTXTRecord) map[string]string {
	if rec.ID == 0 {
		return nil
	}
	out := make(map[string]string)
	applenetwork.NWTXTRecordApply(rec, func(key string, status applenetwork.NWTXTRecordFindKey, value *uint8, valueLen uint32) bool {
		if key == "" {
			return true
		}
		switch status {
		case applenetwork.NWTXTRecordFindKeyNonEmptyValue:
			if value != nil && valueLen > 0 {
				out[key] = string(unsafe.Slice(value, valueLen))
			} else {
				out[key] = ""
			}
		case applenetwork.NWTXTRecordFindKeyEmptyValue, applenetwork.NWTXTRecordFindKeyNoValue:
			out[key] = ""
		}
		return true
	})
	if len(out) == 0 {
		return nil
	}
	return out
}

func peerKey(p PeerInfo) string {
	domain := normalizeDomain(p.Domain)
	if p.Name != "" {
		return p.Name + "|" + domain
	}
	if p.ID != "" {
		return p.ID + "|" + domain
	}
	return p.Host + ":" + strconv.FormatUint(uint64(p.Port), 10)
}

func peerFromBrowseResult(result applenetwork.NWBrowseResult) (PeerInfo, bool) {
	if result.ID == 0 {
		return PeerInfo{}, false
	}
	ep := applenetwork.NWBrowseResultCopyEndpoint(result)
	if ep.ID == 0 {
		return PeerInfo{}, false
	}
	defer ep.Release()

	name := objc.GoString(applenetwork.NWEndpointGetBonjourServiceName(ep))
	domain := objc.GoString(applenetwork.NWEndpointGetBonjourServiceDomain(ep))
	if name == "" {
		name = objc.GoString(applenetwork.NWEndpointGetHostname(ep))
	}
	if name == "" {
		return PeerInfo{}, false
	}

	var ifaceName string
	var ifaceTB bool
	applenetwork.NWBrowseResultEnumerateInterfaces(result, func(iface applenetwork.NWInterface) bool {
		if iface.ID == 0 {
			return true
		}
		n := objc.GoString(applenetwork.NWInterfaceGetName(iface))
		if n == "" {
			return true
		}
		if ifaceName == "" {
			ifaceName = n
		}
		if isThunderboltInterfaceName(n) {
			ifaceName = n
			ifaceTB = true
			return false
		}
		return true
	})

	txtRec := applenetwork.NWBrowseResultCopyTXTRecordObject(result)
	var txt map[string]string
	if txtRec.ID != 0 {
		txt = decodeTXTRecord(txtRec)
		txtRec.Release()
	}

	peer := PeerInfo{
		ID:          name,
		Name:        name,
		Domain:      normalizeDomain(domain),
		Interface:   ifaceName,
		TXT:         txt,
		Thunderbolt: ifaceTB,
	}

	if host := objc.GoString(applenetwork.NWEndpointGetHostname(ep)); host != "" {
		peer.Host = host
	}
	if port := applenetwork.NWEndpointGetPort(ep); port != 0 {
		peer.Port = port
	}

	if txt != nil {
		if id := txt[txtKeyID]; id != "" {
			peer.ID = id
		}
		if host := txt[txtKeyHost]; host != "" {
			peer.Host = host
		}
		if portStr := txt[txtKeyPort]; portStr != "" {
			if p, err := strconv.ParseUint(portStr, 10, 16); err == nil && p > 0 {
				peer.Port = uint16(p)
			}
		}
		if hw := txt[txtKeyHardware]; hw != "" {
			peer.Hardware = hw
		}
		if tb := txt[txtKeyThunderbolt]; tb == "1" || strings.EqualFold(tb, "true") {
			peer.Thunderbolt = true
		}
	}

	return peer, true
}

func nwErrorToGo(op string, nwErr applenetwork.NWError) error {
	if nwErr.IsZero() {
		return fmt.Errorf("meshdisc: %s failed", op)
	}
	return fmt.Errorf("meshdisc: %s: %s", op, nwErr.Error())
}
