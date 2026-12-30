package models

import (
	"encoding/json"
	"fmt"
	"strings"
)

type PTPv2 struct {
	Instances []PTPInstance `json:"instances"`
}

type PTPInstance struct {
	Instance PTPInstanceID `json:"object-id"`
	Network  *PTPNetwork   `json:"network,omitempty"`
	Global   *PTPGlobal    `json:"global,omitempty"`
	Datasets *PTPDatasets  `json:"datasets,omitempty"`
	Info     *PTPInfo      `json:"info,omitempty"`
}

type PTPInfo struct {
	MessagesReceived map[string]float64
	MessagesSent     map[string]float64

	UnicastClients             float64
	UnicastClientsMax          float64
	PacketEngineUtilization    float64
	PacketEngineUtilizationMax float64
}

// UnmarshalJSON collects the message counters by type from keys of raw form
// "sync-msg-rx" and "sync-msg-tx", so that no list of types is assumed.
func (i *PTPInfo) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("failed to unmarshal PTP info: %w", err)
	}

	for key, dst := range map[string]*float64{
		"unicast-client-utilization":     &i.UnicastClients,
		"unicast-client-utilization-max": &i.UnicastClientsMax,
		"packet-engine-utilization":      &i.PacketEngineUtilization,
		"packet-engine-utilization-max":  &i.PacketEngineUtilizationMax,
	} {
		value, ok := raw[key]
		if !ok || string(value) == "null" {
			return fmt.Errorf("failed to parse PTP info: %q is missing", key)
		}
		if err := json.Unmarshal(value, dst); err != nil {
			return fmt.Errorf("failed to parse PTP info %q: %w", key, err)
		}
	}

	i.MessagesReceived = map[string]float64{}
	i.MessagesSent = map[string]float64{}
	for key, value := range raw {
		counters := i.MessagesReceived
		msgType, ok := strings.CutSuffix(key, "-msg-rx")
		if !ok {
			counters = i.MessagesSent
			if msgType, ok = strings.CutSuffix(key, "-msg-tx"); !ok {
				continue
			}
		}
		if msgType == "" {
			return fmt.Errorf("failed to parse PTP message counter %q: no message type", key)
		}
		var n float64
		if err := json.Unmarshal(value, &n); err != nil {
			return fmt.Errorf("failed to parse PTP message counter %q: %w", key, err)
		}
		counters[msgType] = n
	}

	return nil
}

// PTPInstanceID is parsed from the object ID of raw form "instance0".
type PTPInstanceID uint

func (i *PTPInstanceID) UnmarshalJSON(data []byte) error {
	v, err := parseObjectIDIndex(data, "instance", "PTP instance")
	if err != nil {
		return err
	}

	*i = PTPInstanceID(v)

	return nil
}

type PTPNetwork struct {
	PortLink bool `json:"port-link"`
}

type PTPGlobal struct {
	PortState string `json:"port-state"`
}

type PTPDatasets struct {
	Default *PTPDefaultDataset `json:"default,omitempty"`
}

type PTPDefaultDataset struct {
	ClockQuality *PTPClockQuality `json:"clock-quality,omitempty"`
}

type PTPClockQuality struct {
	ClockClass    uint
	ClockAccuracy TimeQuality
}

// UnmarshalJSON fails on a missing class or accuracy, which would otherwise
// read as 0, a perfect accuracy.
func (q *PTPClockQuality) UnmarshalJSON(data []byte) error {
	var raw struct {
		ClockClass    *uint        `json:"clock-class"`
		ClockAccuracy *TimeQuality `json:"clock-accuracy"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("failed to unmarshal PTP clock quality: %w", err)
	}
	if raw.ClockClass == nil {
		return fmt.Errorf("failed to parse PTP clock quality: clock class is missing")
	}
	if raw.ClockAccuracy == nil {
		return fmt.Errorf("failed to parse PTP clock quality: clock accuracy is missing")
	}

	q.ClockClass = *raw.ClockClass
	q.ClockAccuracy = *raw.ClockAccuracy

	return nil
}
