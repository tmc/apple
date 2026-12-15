package viewbridge

import "testing"

func TestViewBridgeClassesLoaded(t *testing.T) {
	if cls := GetNSRemoteViewClass(); cls.Class() == 0 {
		t.Fatal("NSRemoteView ObjC class not loaded")
	}
	if cls := GetNSServiceViewControllerClass(); cls.Class() == 0 {
		t.Fatal("NSServiceViewController ObjC class not loaded")
	}
}
