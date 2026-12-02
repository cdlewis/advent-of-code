package two

import "testing"

func TestTwo(t *testing.T) {
	result := Two()
	if result != 6097 { // Replace with actual expected value
		t.Errorf("Expected 6097, got %d", result)
	}
}
