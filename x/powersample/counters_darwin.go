package powersample

import (
	"fmt"
	"math"
	"sync"

	cf "github.com/tmc/apple/corefoundation"
)

// Counters reads cumulative Energy Model counters. Use [OpenCounters]
// and close the subscription when done. A Counters must not be copied.
// Read and Close may be called concurrently.
type Counters struct {
	mu       sync.Mutex
	sub      uintptr
	channels cf.CFMutableDictionaryRef
	names    map[string]bool
}

// OpenCounters subscribes to the named IOReport channels without running
// external commands or requesting privileges. Names are exact, for example
// "CPU Energy", "GPU Energy" and "ANE". Available names depend on the SoC
// and macOS version. The first Read checks that the channels are present.
func OpenCounters(names ...string) (*Counters, error) {
	if len(names) == 0 {
		return nil, fmt.Errorf("powersample: no counters requested")
	}
	c := &Counters{names: make(map[string]bool, len(names))}
	for _, name := range names {
		if name == "" || c.names[name] {
			return nil, fmt.Errorf("powersample: empty or duplicate counter %q", name)
		}
		c.names[name] = true
	}
	var err error
	c.sub, c.channels, err = subscribeEnergy()
	if err != nil {
		return nil, err
	}
	return c, nil
}

// Read returns cumulative energy in nanojoules by channel name. Read fails
// for missing or duplicate channels, negative values and unsupported units.
// Compare successive readings to detect counter resets or lack of progress.
// An unchanged counter can indicate an idle rail or stale telemetry.
func (c *Counters) Read() (map[string]int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sub == 0 {
		return nil, fmt.Errorf("powersample: counters closed")
	}
	s := iorCreateSamples(c.sub, c.channels, 0)
	if s == 0 {
		return nil, fmt.Errorf("powersample: IOReport sample failed")
	}
	defer release(s)
	key := cfstr("IOReportChannels")
	defer cfRelease(uintptr(key))
	arr := cf.CFArrayRef(cfDictGetValueFn(uintptr(s), uintptr(key)))
	if arr == 0 {
		return nil, fmt.Errorf("powersample: missing IOReport channels")
	}
	values := make(map[string]int64, len(c.names))
	for i := range cf.CFArrayGetCount(arr) {
		ch := cf.CFDictionaryRef(uintptr(cf.CFArrayGetValueAtIndex(arr, i)))
		name := gostr(iorChannelName(ch))
		if c.names[name] {
			if err := addCounter(values, name, gostr(iorChannelUnitLabel(ch)), iorSimpleIntegerValue(ch, 0)); err != nil {
				return nil, err
			}
		}
	}
	for name := range c.names {
		if _, ok := values[name]; !ok {
			return nil, fmt.Errorf("powersample: missing channel %q", name)
		}
	}
	return values, nil
}

func addCounter(values map[string]int64, name, unit string, value int64) error {
	if _, ok := values[name]; ok {
		return fmt.Errorf("powersample: duplicate channel %q", name)
	}
	scale := nanojoulesPerUnit(unit)
	if scale == 0 {
		return fmt.Errorf("powersample: channel %q has unknown unit %q", name, unit)
	}
	if value < 0 || value > math.MaxInt64/scale {
		return fmt.Errorf("powersample: channel %q value out of range", name)
	}
	values[name] = value * scale
	return nil
}

// Close releases the subscription. It is safe to call more than once.
func (c *Counters) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	cfRelease(uintptr(c.channels))
	cfRelease(c.sub)
	c.channels, c.sub = 0, 0
	return nil
}
