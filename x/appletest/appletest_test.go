package appletest

import (
	"runtime"
	"strings"
	"testing"
)

func TestPlist(t *testing.T) {
	got := string(Plist(Hypervisor, Virtualization))
	for _, want := range []string{
		"<key>com.apple.security.hypervisor</key>",
		"<key>com.apple.security.virtualization</key>",
		"<true/>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Plist() missing %q:\n%s", want, got)
		}
	}
}

func TestPlistEscapesXML(t *testing.T) {
	got := string(Plist("com.example.<foo&bar>"))
	if !strings.Contains(got, "<key>com.example.&lt;foo&amp;bar&gt;</key>") {
		t.Fatalf("Plist() did not escape XML:\n%s", got)
	}
}

func TestParseOSVersion(t *testing.T) {
	tests := []struct {
		in                      string
		wantMaj, wantMin, wantP int
	}{
		{"15.8.3", 15, 8, 3},
		{"27.2.1", 27, 2, 1},
		{"15.0", 15, 0, 0},
		{"26", 26, 0, 0},
		{"15.8.3\x00\n", 15, 8, 3},
		{"", 0, 0, 0},
		{"invalid", 0, 0, 0},
		{"0.1.2", 0, 0, 0},
	}
	for _, tt := range tests {
		maj, min, patch := parseOSVersion(tt.in)
		if maj != tt.wantMaj || min != tt.wantMin || patch != tt.wantP {
			t.Errorf("parseOSVersion(%q) = (%d, %d, %d), want (%d, %d, %d)",
				tt.in, maj, min, patch, tt.wantMaj, tt.wantMin, tt.wantP)
		}
	}
}

func TestVersionAtLeast(t *testing.T) {
	tests := []struct {
		curMaj, curMin   int
		wantMaj, wantMin int
		want             bool
	}{
		{15, 8, 15, 8, true},
		{15, 8, 15, 0, true},
		{27, 2, 26, 0, true},
		{15, 8, 15, 9, false},
		{15, 8, 26, 0, false},
	}
	for _, tt := range tests {
		got := versionAtLeast(tt.curMaj, tt.curMin, tt.wantMaj, tt.wantMin)
		if got != tt.want {
			t.Errorf("versionAtLeast(%d, %d, %d, %d) = %v, want %v",
				tt.curMaj, tt.curMin, tt.wantMaj, tt.wantMin, got, tt.want)
		}
	}
}

func TestMacOSVersion(t *testing.T) {
	maj, min, patch := MacOSVersion()
	if runtime.GOOS == "darwin" {
		if maj <= 0 {
			t.Fatalf("MacOSVersion() = (%d, %d, %d), want major > 0 on darwin", maj, min, patch)
		}
		maj2, min2, patch2 := MacOSVersion()
		if maj != maj2 || min != min2 || patch != patch2 {
			t.Errorf("cached MacOSVersion() = (%d, %d, %d), want (%d, %d, %d)",
				maj2, min2, patch2, maj, min, patch)
		}
		t.Logf("macOS %d.%d.%d", maj, min, patch)
	} else if maj != 0 || min != 0 || patch != 0 {
		t.Errorf("MacOSVersion() = (%d, %d, %d), want (0, 0, 0) on %s", maj, min, patch, runtime.GOOS)
	}
}

func TestRequireMacOS(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Run("satisfied", func(t *testing.T) {
			RequireMacOS(t, 1, 0)
		})
	}
	t.Run("skipped", func(t *testing.T) {
		RequireMacOS(t, 999, 0)
		t.Fatal("RequireMacOS(t, 999, 0) did not skip")
	})
}

func TestHasGUISessionAndRequireGUI(t *testing.T) {
	t.Run("ssh_connection_disables_gui", func(t *testing.T) {
		t.Setenv("SSH_CONNECTION", "127.0.0.1 12345 127.0.0.1 22")
		if HasGUISession() {
			t.Error("HasGUISession() = true with SSH_CONNECTION set, want false")
		}
		t.Run("RequireGUI_skips", func(t *testing.T) {
			RequireGUI(t)
			t.Fatal("RequireGUI(t) did not skip with SSH_CONNECTION set")
		})
	})

	t.Run("ssh_tty_disables_gui", func(t *testing.T) {
		t.Setenv("SSH_TTY", "/dev/ttys001")
		if HasGUISession() {
			t.Error("HasGUISession() = true with SSH_TTY set, want false")
		}
	})
}
