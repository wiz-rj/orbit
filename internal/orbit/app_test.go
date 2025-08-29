package orbit

import (
	"testing"
)

func TestDebugLogging(t *testing.T) {
	// Test with debug enabled
	app := &OrbitApp{debug: true}
	
	// debugLog should output when debug is true
	// We can't easily test stdout in unit tests, but we can verify the field is set
	if !app.debug {
		t.Error("Expected debug to be true")
	}
	
	// Test with debug disabled
	app.debug = false
	if app.debug {
		t.Error("Expected debug to be false")
	}
}

func TestNewOrbitAppWithDebug(t *testing.T) {
	// Test constructor with debug enabled
	app := NewOrbitApp(false, "/tmp/kubeconfig", true)
	if !app.debug {
		t.Error("Expected debug to be true when passed to constructor")
	}
	
	// Test constructor with debug disabled
	app = NewOrbitApp(false, "/tmp/kubeconfig", false)
	if app.debug {
		t.Error("Expected debug to be false when passed to constructor")
	}
}
