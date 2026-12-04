package four

import "testing"

func TestFour(t *testing.T) {
	if Four() != 1581 {
		t.Errorf("Expected 1581")
	}
}
