package coregraphics

import "testing"

func TestSessionKeys(t *testing.T) {
	want := map[string]string{
		"KCGSessionUserIDKey":      "kCGSSessionUserIDKey",
		"KCGSessionUserNameKey":    "kCGSSessionUserNameKey",
		"KCGSessionConsoleSetKey":  "kCGSSessionConsoleSetKey",
		"KCGSessionOnConsoleKey":   "kCGSSessionOnConsoleKey",
		"KCGSessionLoginDoneKey":   "kCGSessionLoginDoneKey",
		"CGSSessionScreenIsLocked": "CGSSessionScreenIsLocked",
	}
	got := map[string]string{
		"KCGSessionUserIDKey":      KCGSessionUserIDKey,
		"KCGSessionUserNameKey":    KCGSessionUserNameKey,
		"KCGSessionConsoleSetKey":  KCGSessionConsoleSetKey,
		"KCGSessionOnConsoleKey":   KCGSessionOnConsoleKey,
		"KCGSessionLoginDoneKey":   KCGSessionLoginDoneKey,
		"CGSSessionScreenIsLocked": CGSSessionScreenIsLocked,
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s = %q, want %q", k, got[k], w)
		}
	}
}
