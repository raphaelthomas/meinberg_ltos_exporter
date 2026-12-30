package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTimeQuality_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  time.Duration
		expectErr bool
	}{
		{"microseconds", `"less-than-100µs"`, 100 * time.Microsecond, false},
		{"milliseconds", `"less-than-25ms"`, 25 * time.Millisecond, false},
		{"uppercase prefix", `"Less-Than-1s"`, 1 * time.Second, false},
		{"no prefix", `"500ms"`, 500 * time.Millisecond, false},
		{"invalid duration", `"not-a-duration"`, 0, true},
		{"not a string", `123`, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var tq TimeQuality
			err := json.Unmarshal([]byte(tt.input), &tq)
			if tt.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if time.Duration(tq) != tt.expected {
				t.Errorf("got %v, want %v", time.Duration(tq), tt.expected)
			}
		})
	}
}

func TestTimeQuality_Seconds(t *testing.T) {
	tq := TimeQuality(100 * time.Microsecond)
	got := tq.Seconds()
	want := 0.0001
	if got != want {
		t.Errorf("got %f, want %f", got, want)
	}
}

func TestClockStatus_IsSynchronized(t *testing.T) {
	if !(ClockStatus{Clock: "synchronized"}).IsSynchronized() {
		t.Error("expected true for 'synchronized'")
	}
	if (ClockStatus{Clock: "not-synchronized"}).IsSynchronized() {
		t.Error("expected false for 'not-synchronized'")
	}
}

func TestClockStatus_IsOscillatorWarmedUp(t *testing.T) {
	if !(ClockStatus{Oscillator: "warmed-up"}).IsOscillatorWarmedUp() {
		t.Error("expected true for 'warmed-up'")
	}
	if (ClockStatus{Oscillator: "warming-up"}).IsOscillatorWarmedUp() {
		t.Error("expected false for 'warming-up'")
	}
}

func TestSlotModule_GNSSReceiver(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		synced bool
		isNil  bool
	}{
		{"grc", `{"grc": {"receiver": {"synchronized": true}}}`, true, false},
		{"gps", `{"gps": {"receiver": {"synchronized": true}}}`, true, false},
		{"grc without receiver falls back to gps", `{"grc": {}, "gps": {"receiver": {"synchronized": true}}}`, true, false},
		{"gps without receiver", `{"gps": {}}`, false, true},
		{"neither", `{}`, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m SlotModule
			if err := json.Unmarshal([]byte(tt.input), &m); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := m.GNSSReceiver()
			if tt.isNil {
				if got != nil {
					t.Fatalf("got %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("got nil, want receiver")
			}
			if got.IsSynchronized != tt.synced {
				t.Errorf("IsSynchronized = %v, want %v", got.IsSynchronized, tt.synced)
			}
		})
	}
}

func TestMRSPriority_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  MRSPriority
		expectErr bool
	}{
		{"zero", `"priority0"`, 0, false},
		{"multi-digit", `"priority12"`, 12, false},
		{"no number", `"priority"`, 0, true},
		{"not a number", `"priorityX"`, 0, true},
		{"negative", `"priority-1"`, 0, true},
		{"signed", `"priority+1"`, 0, true},
		{"wrong prefix", `"source0"`, 0, true},
		{"empty", `""`, 0, true},
		{"not a string", `0`, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p MRSPriority
			err := json.Unmarshal([]byte(tt.input), &p)
			if tt.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if p != tt.expected {
				t.Errorf("got %d, want %d", p, tt.expected)
			}
		})
	}
}

func TestSlotModule_GNSSAntenna(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		connected    bool
		shortCircuit bool
		isNil        bool
	}{
		{"grc connected", `{"grc": {"antenna": {"connected": true, "short-circuit": false}}}`, true, false, false},
		{"grc disconnected", `{"grc": {"antenna": {"connected": false, "short-circuit": true}}}`, false, true, false},
		{"gps connected", `{"gps": {"antenna": {"no-antenna": false, "short-circuit": false}}}`, true, false, false},
		{"gps missing", `{"gps": {"antenna": {"no-antenna": true, "short-circuit": true}}}`, false, true, false},
		{"grc without antenna falls back to gps", `{"grc": {}, "gps": {"antenna": {"no-antenna": false}}}`, true, false, false},
		{"gps without antenna", `{"gps": {}}`, false, false, true},
		{"neither", `{}`, false, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m SlotModule
			if err := json.Unmarshal([]byte(tt.input), &m); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := m.GNSSAntenna()
			if tt.isNil {
				if got != nil {
					t.Fatalf("got %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("got nil, want antenna")
			}
			if got.IsConnected != tt.connected {
				t.Errorf("IsConnected = %v, want %v", got.IsConnected, tt.connected)
			}
			if got.HasShortCircuit != tt.shortCircuit {
				t.Errorf("HasShortCircuit = %v, want %v", got.HasShortCircuit, tt.shortCircuit)
			}
		})
	}
}
