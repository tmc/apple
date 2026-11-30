//go:build darwin && arm64

package smoketest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tmc/apple/swift/applearchive"
	"github.com/tmc/apple/swift/cryptokit"
	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/apple/swift/foundationmodels"
	"github.com/tmc/apple/swift/metal"
	"github.com/tmc/apple/swift/musickit"
	"github.com/tmc/apple/swift/network"
	"github.com/tmc/apple/swift/observation"
	"github.com/tmc/apple/swift/spatial"
	"github.com/tmc/apple/swift/synchronization"
	"github.com/tmc/apple/swift/tabulardata"
	"github.com/tmc/apple/swift/tipkit"
	"github.com/tmc/apple/swift/translation"
	"github.com/tmc/apple/swift/weatherkit"
	"github.com/tmc/apple/swift/widgetkit"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
)

const (
	targetEnv = "APPLE_SWIFT_SMOKE_TARGET"
	completed = "Swift framework smoke completed"
)

var targets = map[string]func() error{
	"applearchive":     loadMetadata(applearchive.Open, (*applearchive.Library).ArchiveHeaderEntryXATBlob),
	"cryptokit":        loadMetadata(cryptokit.Open, (*cryptokit.Library).SymmetricKey),
	"foundation":       loadMetadata(foundation.Open, (*foundation.Library).DateComponents),
	"foundationmodels": loadMetadata(foundationmodels.Open, (*foundationmodels.Library).SystemLanguageModelAvailability),
	"metal":            loadMetadata(metal.Open, (*metal.Library).MTLLogContainer),
	"musickit":         loadMetadata(musickit.Open, (*musickit.Library).MusicItemID),
	"network":          loadMetadata(network.Open, (*network.Library).NWEndpointPort),
	"observation":      loadMetadata(observation.Open, (*observation.Library).ObservationRegistrar),
	"spatial":          loadMetadata(spatial.Open, (*spatial.Library).Dimension3DSet),
	"synchronization":  loadMetadata(synchronization.Open, (*synchronization.Library).AtomicLoadOrdering),
	"tabulardata":      loadMetadata(tabulardata.Open, (*tabulardata.Library).DataFrame),
	"tipkit":           loadMetadata(tipkit.Open, (*tipkit.Library).TipsDonationLimit),
	"translation":      loadMetadata(translation.Open, (*translation.Library).TranslationSessionRequest),
	"weatherkit":       loadMetadata(weatherkit.Open, (*weatherkit.Library).CurrentWeather),
	"widgetkit":        loadMetadata(widgetkit.Open, (*widgetkit.Library).TimelineEntryRelevance),
}

func loadMetadata[L interface{ Close() error }, N interface {
	SwiftType() (swiftruntime.Type, error)
}](open func(...swiftgo.Option) (L, error), namespace func(L) N) func() error {
	return func() (err error) {
		lib, err := open()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, lib.Close()) }()
		typ, err := namespace(lib).SwiftType()
		if err != nil {
			return fmt.Errorf("resolve Swift metadata: %w", err)
		}
		if !typ.Valid() {
			return errors.New("invalid Swift metadata")
		}
		return nil
	}
}

// TestFrameworkSmoke isolates each framework load and metadata call in a subprocess.
func TestFrameworkSmoke(t *testing.T) {
	if name, ok := os.LookupEnv(targetEnv); ok {
		run, ok := targets[name]
		if !ok {
			t.Fatalf("unknown Swift smoke target %q", name)
		}
		if err := run(); err != nil {
			t.Fatal(err)
		}
		fmt.Println(completed)
		return
	}

	dirs, err := os.ReadDir("../..")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, dir := range dirs {
		if !dir.IsDir() || dir.Name() == "internal" || strings.HasPrefix(dir.Name(), ".") {
			continue
		}
		names = append(names, dir.Name())
	}
	slices.Sort(names)
	if len(names) != len(targets) {
		t.Errorf("public Swift packages %v differ from %d configured smoke targets", names, len(targets))
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			if _, ok := targets[name]; !ok {
				t.Fatal("missing smoke target")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFrameworkSmoke$")
			cmd.Env = append(os.Environ(), targetEnv+"="+name)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("framework subprocess: %v (context %v)\n%s", err, ctx.Err(), out)
			}
			if !slices.Contains(strings.Split(string(out), "\n"), completed) {
				t.Fatalf("framework subprocess exited before reporting success\n%s", out)
			}
		})
	}
}
