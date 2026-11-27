package diago

import "testing"

// TestDialogMediaOnMediaUpdateReplacesTheCallback verifies that OnMediaUpdate
// sets the callback a media update calls, replacing the one set before, and
// that a nil callback calls nothing.
func TestDialogMediaOnMediaUpdateReplacesTheCallback(t *testing.T) {
	d := &DialogMedia{}
	var calls []string
	d.OnMediaUpdate(func(*DialogMedia) { calls = append(calls, "first") })
	d.OnMediaUpdate(func(*DialogMedia) { calls = append(calls, "second") })
	d.onMediaUpdate(d)
	if len(calls) != 1 || calls[0] != "second" {
		t.Fatalf("calls = %v, want [second]", calls)
	}
	d.OnMediaUpdate(nil)
	if d.onMediaUpdate != nil {
		t.Fatal("OnMediaUpdate(nil) left a callback")
	}
}
