package powersample

import (
	"fmt"
	"math"
	"testing"
)

func TestAddCounter(t *testing.T) {
	for unit, want := range map[string]int64{"mJ": 7e6, "uJ": 7e3, "µJ": 7e3, "nJ": 7} {
		v := map[string]int64{}
		if err := addCounter(v, "GPU", unit, 7); err != nil || v["GPU"] != want {
			t.Errorf("%s: %v %v", unit, v, err)
		}
		if addCounter(v, "GPU", unit, 0) == nil {
			t.Error("accepted duplicate counter")
		}
	}
	for _, tc := range []struct {
		unit  string
		value int64
	}{{"mJ", math.MaxInt64}, {"mJ", -1}, {"mW", 0}, {"", 1}} {
		if addCounter(map[string]int64{}, "GPU", tc.unit, tc.value) == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
}

func TestCounters(t *testing.T) {
	for _, names := range [][]string{nil, {""}, {"ANE", "ANE"}} {
		if _, err := OpenCounters(names...); err == nil {
			t.Errorf("accepted %q", names)
		}
	}
	c, err := OpenCounters("GPU Energy", "no such channel")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if values, err := c.Read(); err == nil || values != nil {
		t.Fatal("accepted missing channel")
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Read(); err == nil {
		t.Fatal("read closed counters")
	}
}

func ExampleOpenCounters() {
	c, err := OpenCounters("GPU Energy")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer c.Close()
	values, err := c.Read()
	if err != nil {
		fmt.Println(err)
		return
	}
	_, ok := values["GPU Energy"]
	fmt.Println(ok)
	// Output: true
}

func ExampleCounters_Read() {
	var c Counters
	_, err := c.Read()
	fmt.Println(err)
	// Output: powersample: counters closed
}

func ExampleCounters_Close() {
	var c Counters
	fmt.Println(c.Close())
	// Output: <nil>
}
