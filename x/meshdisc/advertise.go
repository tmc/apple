//go:build darwin

package meshdisc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"

	applenetwork "github.com/tmc/apple/network"
	"github.com/tmc/apple/objc"
)

// Advertiser publishes a Bonjour service using Network.framework's nw_listener,
// nw_advertise_descriptor, and nw_txt_record.
type Advertiser struct {
	listener applenetwork.NWListener

	mu   sync.RWMutex
	port uint16
	info PeerInfo

	cancelOnce sync.Once
	cancelled  chan struct{}
}

// Advertise starts a Network.framework TCP listener and advertises info as a
// Bonjour service of type serviceType (for example, "_meshdisc._tcp").
//
// If info.Port is 0, the operating system assigns an ephemeral port, which is
// reported by [Advertiser.Port] and propagated into the advertised TXT record.
// Advertise waits until the listener enters the ready state or ctx expires.
// Call [Advertiser.Close] to stop advertising and release the listener.
func Advertise(ctx context.Context, serviceType string, info PeerInfo) (*Advertiser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	svcType, err := normalizeServiceType(serviceType)
	if err != nil {
		return nil, err
	}

	resolved := info.Clone()
	if resolved.Name == "" {
		if h, herr := os.Hostname(); herr == nil && h != "" {
			resolved.Name = h
		} else {
			resolved.Name = "mesh-node"
		}
	}
	if resolved.ID == "" {
		resolved.ID = resolved.Name
	}
	resolved.Domain = normalizeDomain(resolved.Domain)
	if resolved.Host == "" {
		resolved.Host = preferredLocalHost()
	}

	params := applenetwork.NWParametersCreatePlainTCP(nil)
	if params.ID == 0 {
		return nil, errors.New("meshdisc: nw_parameters_create_plain_tcp returned nil")
	}
	defer params.Release()
	applenetwork.NWParametersSetIncludePeerToPeer(params, true)

	var listener applenetwork.NWListener
	if resolved.Port > 0 {
		listener = applenetwork.NWListenerCreateWithPort(strconv.FormatUint(uint64(resolved.Port), 10), params)
	} else {
		listener = applenetwork.NWListenerCreate(params)
	}
	if listener.ID == 0 {
		return nil, errors.New("meshdisc: nw_listener_create returned nil")
	}

	adv := &Advertiser{
		listener:  listener,
		port:      resolved.Port,
		info:      resolved,
		cancelled: make(chan struct{}),
	}

	if err := adv.applyAdvertiseDescriptor(svcType, resolved); err != nil {
		listener.Release()
		return nil, err
	}

	readyCh := make(chan error, 1)
	var readyOnce sync.Once
	signalReady := func(err error) {
		readyOnce.Do(func() {
			readyCh <- err
		})
	}

	applenetwork.NWListenerSetQueue(listener, advertiseQueue())
	applenetwork.NWListenerSetNewConnectionHandler(listener, func(conn applenetwork.NWConnection) {
		// Discovery listener only advertises the service endpoint; reject
		// unexpected inbound connections cleanly so resources do not accumulate.
		if conn.ID != 0 {
			applenetwork.NWConnectionCancel(conn)
		}
	})
	applenetwork.NWListenerSetAdvertisedEndpointChangedHandler(listener, func(ep applenetwork.NWEndpoint, added bool) {
		if !added || ep.ID == 0 {
			return
		}
		if name := objc.GoString(applenetwork.NWEndpointGetBonjourServiceName(ep)); name != "" {
			adv.mu.Lock()
			adv.info.Name = name
			adv.mu.Unlock()
		}
		if dom := objc.GoString(applenetwork.NWEndpointGetBonjourServiceDomain(ep)); dom != "" {
			adv.mu.Lock()
			adv.info.Domain = normalizeDomain(dom)
			adv.mu.Unlock()
		}
	})
	applenetwork.NWListenerSetStateChangedHandler(listener, func(state applenetwork.NWListenerState, nwErr applenetwork.NWError) {
		switch state {
		case applenetwork.NWListenerStateReady:
			boundPort := applenetwork.NWListenerGetPort(listener)
			adv.mu.Lock()
			if boundPort != 0 {
				adv.port = boundPort
				adv.info.Port = boundPort
			}
			snapshot := adv.info.Clone()
			adv.mu.Unlock()

			// If the OS chose an ephemeral port, refresh the Bonjour TXT record
			// so browsers receive the bound port immediately.
			if info.Port == 0 && boundPort != 0 {
				_ = adv.applyAdvertiseDescriptor(svcType, snapshot)
			}
			signalReady(nil)
		case applenetwork.NWListenerStateFailed:
			signalReady(nwErrorToGo("listener", nwErr))
		case applenetwork.NWListenerStateCancelled:
			signalReady(errors.New("meshdisc: listener cancelled before ready"))
			select {
			case <-adv.cancelled:
			default:
				close(adv.cancelled)
			}
		}
	})

	applenetwork.NWListenerStart(listener)

	select {
	case err := <-readyCh:
		if err != nil {
			_ = adv.Close()
			return nil, err
		}
		return adv, nil
	case <-ctx.Done():
		_ = adv.Close()
		return nil, ctx.Err()
	}
}

func (a *Advertiser) applyAdvertiseDescriptor(serviceType string, info PeerInfo) error {
	domain := info.Domain
	if domain == DefaultDomain {
		// Passing empty domain lets Network.framework register on the default local domain.
		domain = ""
	}
	desc := applenetwork.NWAdvertiseDescriptorCreateBonjourService(info.Name, serviceType, domain)
	if desc.ID == 0 {
		return fmt.Errorf("meshdisc: nw_advertise_descriptor_create_bonjour_service returned nil")
	}
	defer desc.Release()

	txtMap := buildTXTMap(info)
	txtRec, err := encodeTXTRecord(txtMap)
	if err != nil {
		return err
	}
	defer txtRec.Release()

	applenetwork.NWAdvertiseDescriptorSetTXTRecordObject(desc, txtRec)
	applenetwork.NWListenerSetAdvertiseDescriptor(a.listener, desc)

	a.mu.Lock()
	a.info.TXT = cloneTXT(txtMap)
	a.mu.Unlock()
	return nil
}

// Port returns the TCP port bound by the underlying nw_listener.
func (a *Advertiser) Port() uint16 {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.port
}

// Info returns a snapshot of the advertised peer metadata, including the bound port.
func (a *Advertiser) Info() PeerInfo {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.info.Clone()
}

// Close stops advertising and releases the underlying Network.framework listener.
func (a *Advertiser) Close() error {
	a.cancelOnce.Do(func() {
		if a.listener.ID != 0 {
			applenetwork.NWListenerCancel(a.listener)
			<-a.cancelled
			a.listener.Release()
			a.listener = applenetwork.NWListener{}
		}
	})
	return nil
}
