package three

import "testing"

func TestThree(t *testing.T) {
	result := Three()
	if result != 1865 {
		t.Errorf("Expected 1865, got %d", result)
	}
}
