package one

import "testing"

func TestOne(t *testing.T) {
	result := One()
	if result != 39373224 {
		t.Errorf("Expected 39373224, got %d", result)
	}
}
