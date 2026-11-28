//go:build darwin

// Package meshdisc provides zero-configuration Bonjour peer discovery,
// local link inspection, and rendezvous planning for macOS compute meshes.
//
// It uses Apple's Network.framework (nw_listener, nw_advertise_descriptor,
// nw_browser, nw_txt_record, nw_path_monitor) through purego bindings with
// CGO_ENABLED=0, combined with local interface and Thunderbolt link probing.
//
// Nodes advertise a Bonjour service type such as "_meshdisc._tcp" with
// hardware and transport metadata in the TXT record:
//
//	adv, err := meshdisc.Advertise(ctx, "_meshdisc._tcp", meshdisc.PeerInfo{
//		ID:       "node-a",
//		Name:     "mac-studio-a",
//		Hardware: "Apple M3 Ultra 256GB",
//		TXT:      map[string]string{"gpu": "m3-ultra", "ram_gb": "256"},
//	})
//	if err != nil {
//		return err
//	}
//	defer adv.Close()
//
// Peers browse for the same service type and assemble a deterministic
// coordinator and rank plan with [BuildRendezvousConfig]:
//
//	browser, err := meshdisc.Browse(ctx, "_meshdisc._tcp")
//	if err != nil {
//		return err
//	}
//	defer browser.Close()
//
//	cfg, err := meshdisc.BuildRendezvousConfig(browser.Snapshot())
package meshdisc
