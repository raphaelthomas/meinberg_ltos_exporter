package models

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Chassis struct {
	BackplaneRevision string `json:"backplane-revision"`
	Slots             []Slot `json:"slots"`
}

type Slot struct {
	Type   string      `json:"slot-type"`
	Name   string      `json:"slot-id"`
	Module *SlotModule `json:"module,omitempty"`
}

const (
	SlotTypeCPU   = "cpu"
	SlotTypeClock = "clk"
	SlotTypePower = "pwr"
)

type SlotModule struct {
	Info       *SlotModuleInfo `json:"info,omitempty"`
	SyncStatus *SyncStatus     `json:"sync-status,omitempty"`

	Satellites *Satellites `json:"satellites,omitempty"`
	GRC        *GRC        `json:"grc,omitempty"`
	GPS        *GPS        `json:"gps,omitempty"`

	DCF77 *DCF77 `json:"dcf77,omitempty"`

	MRS []MRSSource `json:"mrs,omitempty"`

	PTPv2 *PTPv2 `json:"ptpv2,omitempty"`

	PowerAvailable *bool `json:"power-available,omitempty"`
}

// GNSSReceiver returns the GNSS receiver state, which GRC receivers (e.g.
// grc180) report under "grc" and GPS receivers (e.g. gps182) under "gps".
func (m SlotModule) GNSSReceiver() *Receiver {
	if m.GRC != nil && m.GRC.Receiver != nil {
		return m.GRC.Receiver
	}
	if m.GPS != nil {
		return m.GPS.Receiver
	}
	return nil
}

// GNSSAntenna returns the GNSS antenna state. GRC receivers (e.g. grc180)
// report it under "grc" as "connected", GPS receivers (e.g. gps182) under
// "gps" as the inverse "no-antenna".
func (m SlotModule) GNSSAntenna() *Antenna {
	if m.GRC != nil && m.GRC.Antenna != nil {
		return m.GRC.Antenna
	}
	if m.GPS != nil && m.GPS.Antenna != nil {
		return &Antenna{
			IsConnected:     !m.GPS.Antenna.IsMissing,
			HasShortCircuit: m.GPS.Antenna.HasShortCircuit,
		}
	}
	return nil
}

type SlotModuleInfo struct {
	Model            string       `json:"model"`
	SerialNumber     SerialNumber `json:"serial-number"`
	SoftwareRevision string       `json:"software-revision"`
	FirmwareImage    string       `json:"firmware-image"`
}

type SyncStatus struct {
	OscillatorType string       `json:"osc-type"`
	TimeQuality    *TimeQuality `json:"est-time-quality"`
	ClockStatus    ClockStatus  `json:"clock-status"`
}

type TimeQuality time.Duration

func (t TimeQuality) Seconds() float64 {
	return time.Duration(t).Seconds()
}

func (t *TimeQuality) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("failed to unmarshal time quality: %w", err)
	}

	trimmed := strings.TrimPrefix(strings.ToLower(raw), "less-than-")

	d, err := time.ParseDuration(trimmed)
	if err != nil {
		return fmt.Errorf("failed to parse time quality %q: %w", raw, err)
	}

	*t = TimeQuality(d)

	return nil
}

type ClockStatus struct {
	Clock      string `json:"clock"`
	Oscillator string `json:"oscillator"`
}

func (cs ClockStatus) IsSynchronized() bool {
	return cs.Clock == "synchronized"
}

func (cs ClockStatus) IsOscillatorWarmedUp() bool {
	return cs.Oscillator == "warmed-up"
}

type Satellites struct {
	InView    float64 `json:"satellites-in-view"`
	Good      float64 `json:"good-satellites"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Altitude  float64 `json:"altitude"`
}

type GRC struct {
	Antenna  *Antenna  `json:"antenna,omitempty"`
	Receiver *Receiver `json:"receiver,omitempty"`
}

type GPS struct {
	Antenna  *GPSAntenna `json:"antenna,omitempty"`
	Receiver *Receiver   `json:"receiver,omitempty"`
}

type GPSAntenna struct {
	IsMissing       bool `json:"no-antenna"`
	HasShortCircuit bool `json:"short-circuit"`
}

type Antenna struct {
	IsConnected     bool `json:"connected"`
	HasShortCircuit bool `json:"short-circuit"`
}

type Receiver struct {
	IsSynchronized bool `json:"synchronized"`
	IsTracking     bool `json:"tracking"`
	IsColdBooting  bool `json:"cold-boot"`
	IsWarmBooting  bool `json:"warm-boot"`
}

type MRSSource struct {
	Priority MRSPriority `json:"object-id"`
	Status   *MRSStatus  `json:"status,omitempty"`
}

// MRSPriority is parsed from the object ID of raw form "priority0", the only
// place the API reports it.
type MRSPriority uint

func (p *MRSPriority) UnmarshalJSON(data []byte) error {
	v, err := parseObjectIDIndex(data, "priority", "MRS priority")
	if err != nil {
		return err
	}

	*p = MRSPriority(v)

	return nil
}

// parseObjectIDIndex parses the number of an object ID of raw form
// "<prefix>N", such as "priority0" or "instance0".
func parseObjectIDIndex(data []byte, prefix, name string) (uint, error) {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return 0, fmt.Errorf("failed to unmarshal %s: %w", name, err)
	}

	n, ok := strings.CutPrefix(raw, prefix)
	if !ok {
		return 0, fmt.Errorf("failed to parse %s %q", name, raw)
	}
	v, err := strconv.ParseUint(n, 10, 0)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %s %q: %w", name, raw, err)
	}

	return uint(v), nil
}

type MRSStatus struct {
	Offset float64     `json:"offset"`
	ID     MRSSourceID `json:"id"`
	Flags  *MRSFlags   `json:"mrs-flags,omitempty"`
}

type MRSFlags struct {
	IsConnected     bool `json:"is-connected"`
	SignalAvailable bool `json:"signal-available"`
	IsMaster        bool `json:"is-master"`
	IsLocked        bool `json:"is-locked"`
	IsAccurate      bool `json:"is-accurate"`
	IsSettled       bool `json:"is-settled"`
	IsPhaseLocked   bool `json:"is-phase-locked"`
	HasLowJitter    bool `json:"low-jitter"`
}

type MRSSourceID struct {
	Type     string `json:"type"`
	Instance int    `json:"instance"`
}

type DCF77 struct {
	ID            string  `json:"type"`
	Name          string  `json:"ref-type"`
	Correlation   float64 `json:"correlation"`
	FieldStrength float64 `json:"field-strength"`
}
