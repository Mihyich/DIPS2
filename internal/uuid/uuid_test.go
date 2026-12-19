package uuid

import "testing"

func TestNewGeneratesUniqueValidUUIDs(t *testing.T) {
	seen := make(map[string]bool, 1000)
	for i := 0; i < 1000; i++ {
		value := New()
		if !Valid(value) {
			t.Fatalf("generated value is not a valid UUID: %q", value)
		}
		if seen[value] {
			t.Fatalf("duplicate UUID generated: %q", value)
		}
		seen[value] = true
	}
}

func TestValid(t *testing.T) {
	if !Valid("109b42f3-198d-4c89-9276-a7520a7120ab") {
		t.Fatal("valid UUID was rejected")
	}
	if Valid("109b42f3-198d-4c89-9276-a7520a7120a") {
		t.Fatal("short UUID was accepted")
	}
	if Valid("") {
		t.Fatal("empty string was accepted")
	}
}
