package models

import (
	"encoding/json"
	"maps"
	"testing"
	"time"
)

func TestPTPClockQuality_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		class     uint
		accuracy  time.Duration
		expectErr bool
	}{
		{"valid", `{"clock-class": 6, "clock-accuracy": "less-than-100ns", "log-variance": 13056}`, 6, 100 * time.Nanosecond, false},
		{"missing class", `{"clock-accuracy": "less-than-100ns"}`, 0, 0, true},
		{"missing accuracy", `{"clock-class": 6}`, 0, 0, true},
		{"null accuracy", `{"clock-class": 6, "clock-accuracy": null}`, 0, 0, true},
		{"invalid accuracy", `{"clock-class": 6, "clock-accuracy": "not-a-duration"}`, 0, 0, true},
		{"negative class", `{"clock-class": -1, "clock-accuracy": "less-than-100ns"}`, 0, 0, true},
		{"not an object", `6`, 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q PTPClockQuality
			err := json.Unmarshal([]byte(tt.input), &q)
			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected error, got %+v", q)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if q.ClockClass != tt.class || time.Duration(q.ClockAccuracy) != tt.accuracy {
				t.Errorf("got {%d, %v}, want {%d, %v}", q.ClockClass, time.Duration(q.ClockAccuracy), tt.class, tt.accuracy)
			}
		})
	}
}

// ptpUtilization holds the utilization keys every PTP info must have.
const ptpUtilization = `"unicast-client-utilization": 0, "unicast-client-utilization-max": 256,
	"packet-engine-utilization": 35, "packet-engine-utilization-max": 32768`

func TestPTPInfo_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		received  map[string]float64
		sent      map[string]float64
		expectErr bool
	}{
		{
			"counters by type",
			`{"sync-msg-rx": 1, "sync-msg-rx-sec": 9, "sync-msg-tx": 2, "delayreq-msg-rx": 3,
			  "msg-rx-total": 4, "msg-tx-total": 2, ` + ptpUtilization + `}`,
			map[string]float64{"sync": 1, "delayreq": 3},
			map[string]float64{"sync": 2},
			false,
		},
		{"no counters", `{` + ptpUtilization + `}`, map[string]float64{}, map[string]float64{}, false},
		{"no message type", `{"-msg-rx": 1, ` + ptpUtilization + `}`, nil, nil, true},
		{"not a number", `{"sync-msg-tx": "many", ` + ptpUtilization + `}`, nil, nil, true},
		{"not an object", `1`, nil, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i PTPInfo
			err := json.Unmarshal([]byte(tt.input), &i)
			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected error, got %+v", i)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !maps.Equal(i.MessagesReceived, tt.received) {
				t.Errorf("received = %v, want %v", i.MessagesReceived, tt.received)
			}
			if !maps.Equal(i.MessagesSent, tt.sent) {
				t.Errorf("sent = %v, want %v", i.MessagesSent, tt.sent)
			}
		})
	}
}

func TestPTPInfo_Utilization(t *testing.T) {
	var i PTPInfo
	if err := json.Unmarshal([]byte(`{`+ptpUtilization+`}`), &i); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if i.UnicastClients != 0 || i.UnicastClientsMax != 256 ||
		i.PacketEngineUtilization != 35 || i.PacketEngineUtilizationMax != 32768 {
		t.Errorf("got %+v, want unicast 0 of 256, packet engine 35 of 32768", i)
	}

	for _, input := range []string{
		`{"unicast-client-utilization-max": 256, "packet-engine-utilization": 35, "packet-engine-utilization-max": 32768}`,
		`{"unicast-client-utilization": null, "unicast-client-utilization-max": 256,
		  "packet-engine-utilization": 35, "packet-engine-utilization-max": 32768}`,
		`{"unicast-client-utilization": "none", "unicast-client-utilization-max": 256,
		  "packet-engine-utilization": 35, "packet-engine-utilization-max": 32768}`,
	} {
		var i PTPInfo
		if err := json.Unmarshal([]byte(input), &i); err == nil {
			t.Errorf("expected error for %s, got %+v", input, i)
		}
	}
}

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
