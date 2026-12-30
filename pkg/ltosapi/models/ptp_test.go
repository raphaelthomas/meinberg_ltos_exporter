package models

import (
	"encoding/json"
	"testing"
)

func TestPTPInstanceID_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  PTPInstanceID
		expectErr bool
	}{
		{"zero", `"instance0"`, 0, false},
		{"multi-digit", `"instance12"`, 12, false},
		{"no number", `"instance"`, 0, true},
		{"not a number", `"instanceX"`, 0, true},
		{"negative", `"instance-1"`, 0, true},
		{"wrong prefix", `"priority0"`, 0, true},
		{"empty", `""`, 0, true},
		{"not a string", `0`, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i PTPInstanceID
			err := json.Unmarshal([]byte(tt.input), &i)
			if tt.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if i != tt.expected {
				t.Errorf("got %d, want %d", i, tt.expected)
			}
		})
	}
}
