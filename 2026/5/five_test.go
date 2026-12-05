package five

import "testing"

func TestFive(t *testing.T) {
	result := Five()
	if result != 38437889 {
		t.Errorf("Expected 38437889, got %d", result)
	}
}
