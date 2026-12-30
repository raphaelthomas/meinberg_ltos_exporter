package collector_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/raphaelthomas/meinberg_ltos_exporter/pkg/collector"
	"github.com/raphaelthomas/meinberg_ltos_exporter/pkg/ltosapi"
	"github.com/raphaelthomas/meinberg_ltos_exporter/pkg/ltosapi/models"
)

type mockFetcher struct {
	target   string
	response *models.StatusResponse
	err      error
}

func (m *mockFetcher) FetchStatus(_ context.Context, _ *slog.Logger) (*models.StatusResponse, error) {
	return m.response, m.err
}

func (m *mockFetcher) Target() string {
	return m.target
}

func allEnabledConfig() collector.Config {
	return collector.Config{
		Timeout:      5 * time.Second,
		System:       true,
		Notification: true,
		Network:      true,
		Storage:      true,
		Clock:        true,
		Receiver:     true,
		MRS:          true,
		PTP:          true,
		NTP:          true,
		Power:        true,
	}
}

// collectMetrics gathers all metrics from the collector and returns them
// as a map of metric name to list of sample lines.
func collectMetrics(t *testing.T, c *collector.Collector) map[string][]string {
	t.Helper()
	raw := gatherMetrics(t, c)
	result := make(map[string][]string)
	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}
		name := metricName(line)
		result[name] = append(result[name], line)
	}
	return result
}

func TestCollect_DeviceUnreachable(t *testing.T) {
	mock := &mockFetcher{
		target: "https://unreachable.example.com",
		err:    fmt.Errorf("connection refused"),
	}
	c := collector.NewCollector(allEnabledConfig(), mock, slog.New(slog.DiscardHandler))
	metrics := collectMetrics(t, c)

	// Must report up=0
	upSamples := metrics["meinberg_ltos_up"]
	if len(upSamples) != 1 {
		t.Fatalf("expected 1 up sample, got %d", len(upSamples))
	}
	if !strings.HasSuffix(upSamples[0], " 0") {
		t.Errorf("expected up=0, got: %s", upSamples[0])
	}

	// Must still report scrape duration
	if _, ok := metrics["meinberg_ltos_scrape_duration_seconds"]; !ok {
		t.Error("expected scrape_duration_seconds metric even on failure")
	}

	// Must NOT report build_info (device was unreachable)
	if _, ok := metrics["meinberg_ltos_build_info"]; ok {
		t.Error("did not expect build_info when device is unreachable")
	}
}

func TestCollect_APIReachability(t *testing.T) {
	ok := &models.StatusResponse{
		SystemInformation: models.SystemInformation{Hostname: "clock1"},
	}
	respErr := func(code int) error {
		return &ltosapi.APIResponseError{StatusCode: code, Err: errors.New("test")}
	}

	tests := []struct {
		name          string
		response      *models.StatusResponse
		err           error
		wantUp        string
		wantReachable string
		wantStatus    string // empty if absent
	}{
		{"all good", ok, nil, "1", "1", "200"},
		{"no response", nil, errors.New("connection refused"), "0", "0", ""},
		{"wrong credentials", nil, respErr(401), "0", "1", "401"},
		{"missing role", nil, respErr(403), "0", "1", "403"},
		{"device problem", nil, respErr(503), "0", "1", "503"},
		{"unprocessable response", nil, respErr(200), "0", "1", "200"},
		{"wrapped response error", nil, fmt.Errorf("wrapped: %w", respErr(401)), "0", "1", "401"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockFetcher{target: "https://clock.example.com", response: tt.response, err: tt.err}
			c := collector.NewCollector(allEnabledConfig(), mock, slog.New(slog.DiscardHandler))
			metrics := collectMetrics(t, c)

			for name, want := range map[string]string{
				"meinberg_ltos_up":                   tt.wantUp,
				"meinberg_ltos_api_reachable":        tt.wantReachable,
				"meinberg_ltos_api_http_status_code": tt.wantStatus,
			} {
				samples := metrics[name]
				if want == "" {
					if len(samples) != 0 {
						t.Errorf("did not expect %s, got: %v", name, samples)
					}
					continue
				}
				if len(samples) != 1 {
					t.Fatalf("expected 1 %s sample, got %d", name, len(samples))
				}
				if !strings.HasSuffix(samples[0], " "+want) {
					t.Errorf("expected %s=%s, got: %s", name, want, samples[0])
				}
			}
		})
	}
}

func TestCollect_DeviceReachable(t *testing.T) {
	mock := &mockFetcher{
		target: "https://clock.example.com",
		response: &models.StatusResponse{
			SystemInformation: models.SystemInformation{
				Hostname: "clock1",
				Version:  "fw_7.10.008",
				Model:    "M600",
			},
			Data: models.StatusData{
				RestAPI: models.RestAPI{Version: "20.05.013"},
				System: models.System{
					UptimeSeconds: 12345,
					CPULoad:       models.CPULoad{Load1: 0.1, Load5: 0.2, Load15: 0.3},
					Memory:        models.Memory{Total: 228428 * 1024, Free: 161732 * 1024},
					Firmware:      models.Firmware{Arch: "x32"},
				},
			},
		},
	}

	c := collector.NewCollector(allEnabledConfig(), mock, slog.New(slog.DiscardHandler))
	metrics := collectMetrics(t, c)

	// Must report up=1
	upSamples := metrics["meinberg_ltos_up"]
	if len(upSamples) != 1 {
		t.Fatalf("expected 1 up sample, got %d", len(upSamples))
	}
	if !strings.HasSuffix(upSamples[0], " 1") {
		t.Errorf("expected up=1, got: %s", upSamples[0])
	}

	// Must report build_info, with the prefix stripped
	buildInfo := metrics["meinberg_ltos_build_info"]
	if len(buildInfo) != 1 {
		t.Fatalf("expected 1 build_info sample, got %d", len(buildInfo))
	}
	for _, want := range []string{`firmware_version="7.10.008"`, `firmware_arch="x32"`} {
		if !strings.Contains(buildInfo[0], want) {
			t.Errorf("expected build_info to contain %s, got: %s", want, buildInfo[0])
		}
	}

	// Must report system metrics
	if _, ok := metrics["meinberg_ltos_system_uptime_seconds"]; !ok {
		t.Error("expected system_uptime_seconds metric")
	}
}

func TestCollect_CollectorsDisabled(t *testing.T) {
	mock := &mockFetcher{
		target: "https://clock.example.com",
		response: &models.StatusResponse{
			SystemInformation: models.SystemInformation{Hostname: "clock1"},
			Data: models.StatusData{
				RestAPI: models.RestAPI{Version: "20.05.013"},
				System: models.System{
					UptimeSeconds: 100,
					CPULoad:       models.CPULoad{Load1: 0.1, Load5: 0.2, Load15: 0.3},
					Memory:        models.Memory{Total: 1024, Free: 512},
				},
				Notification: models.Notification{
					Events: []models.Event{{Type: "test", Name: "test-event"}},
				},
			},
		},
	}

	// Disable all subsystem collectors
	cfg := collector.Config{
		Timeout:      5 * time.Second,
		System:       false,
		Notification: false,
		Network:      false,
		Storage:      false,
		Clock:        false,
		Receiver:     false,
		MRS:          false,
		PTP:          false,
		NTP:          false,
		Power:        false,
	}

	c := collector.NewCollector(cfg, mock, slog.New(slog.DiscardHandler))
	metrics := collectMetrics(t, c)

	// Core metrics must still be present
	if _, ok := metrics["meinberg_ltos_up"]; !ok {
		t.Error("expected up metric even with all collectors disabled")
	}
	if _, ok := metrics["meinberg_ltos_build_info"]; !ok {
		t.Error("expected build_info even with all collectors disabled")
	}

	// Subsystem metrics must be absent
	subsystemPrefixes := []string{
		"meinberg_ltos_system_",
		"meinberg_ltos_notification_",
		"meinberg_ltos_network_port_",
		"meinberg_ltos_storage_",
		"meinberg_ltos_clock_",
		"meinberg_ltos_clock_receiver_gnss_",
		"meinberg_ltos_clock_receiver_dcf77_",
		"meinberg_ltos_clock_mrs_",
		"meinberg_ltos_ntp_sys_",
		"meinberg_ltos_ntp_peer_",
		"meinberg_ltos_power_",
		"meinberg_ltos_ptp_",
	}

	for name := range metrics {
		for _, prefix := range subsystemPrefixes {
			if strings.HasPrefix(name, prefix) {
				t.Errorf("unexpected subsystem metric %q when all collectors disabled", name)
			}
		}
	}
}

func TestCollect_SlotModuleWithoutInfo(t *testing.T) {
	mock := &mockFetcher{
		target: "https://clock.example.com",
		response: &models.StatusResponse{
			SystemInformation: models.SystemInformation{Hostname: "clock1"},
			Data: models.StatusData{
				RestAPI: models.RestAPI{Version: "20.05.013"},
				Chassis: models.Chassis{
					Slots: []models.Slot{
						{
							Type: models.SlotTypeClock,
							Name: "clk1",
							Module: &models.SlotModule{
								SyncStatus: &models.SyncStatus{
									OscillatorType: "ocxo-hq",
									ClockStatus: models.ClockStatus{
										Clock:      "synchronized",
										Oscillator: "warmed-up",
									},
								},
							},
						},
						{
							Type:   models.SlotTypeCPU,
							Name:   "cpu0",
							Module: &models.SlotModule{},
						},
					},
				},
			},
		},
	}

	c := collector.NewCollector(allEnabledConfig(), mock, slog.New(slog.DiscardHandler))
	metrics := collectMetrics(t, c)

	// Must still report sync status, which does not depend on module info
	syncSamples := metrics["meinberg_ltos_clock_synchronized"]
	if len(syncSamples) != 1 {
		t.Fatalf("expected 1 clock_synchronized sample, got %d", len(syncSamples))
	}
	if !strings.Contains(syncSamples[0], `clock_id="clk1"`) || !strings.HasSuffix(syncSamples[0], " 1") {
		t.Errorf("expected clock_synchronized=1 for clk1, got: %s", syncSamples[0])
	}

	// Must NOT report info metrics for modules without info
	for _, name := range []string{"meinberg_ltos_clock_info", "meinberg_ltos_system_cpu_info"} {
		if _, ok := metrics[name]; ok {
			t.Errorf("did not expect %s for a module without info", name)
		}
	}
}

func TestCollect_Power(t *testing.T) {
	tests := []struct {
		name  string
		power *models.Power
		want  map[string]string // empty value: absent
	}{
		{
			"reported",
			&models.Power{ConsumptionWatts: 30.9, CapacityWatts: 100, RedundancyAvailable: true},
			map[string]string{
				"meinberg_ltos_power_consumption_watts":    "30.9",
				"meinberg_ltos_power_capacity_watts":       "100",
				"meinberg_ltos_power_redundancy_available": "1",
			},
		},
		{
			"without redundancy",
			&models.Power{ConsumptionWatts: 60, CapacityWatts: 50},
			map[string]string{
				"meinberg_ltos_power_redundancy_available": "0",
			},
		},
		{
			"not reported",
			nil,
			map[string]string{
				"meinberg_ltos_power_consumption_watts":    "",
				"meinberg_ltos_power_capacity_watts":       "",
				"meinberg_ltos_power_redundancy_available": "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockFetcher{
				target: "https://clock.example.com",
				response: &models.StatusResponse{
					SystemInformation: models.SystemInformation{Hostname: "clock1"},
					Data: models.StatusData{
						System: models.System{Power: tt.power},
					},
				},
			}
			c := collector.NewCollector(allEnabledConfig(), mock, slog.New(slog.DiscardHandler))
			metrics := collectMetrics(t, c)

			for name, want := range tt.want {
				samples := metrics[name]
				if want == "" {
					if len(samples) != 0 {
						t.Errorf("did not expect %s, got: %v", name, samples)
					}
					continue
				}
				if len(samples) != 1 {
					t.Fatalf("expected 1 %s sample, got %d", name, len(samples))
				}
				if !strings.HasSuffix(samples[0], " "+want) {
					t.Errorf("expected %s=%s, got: %s", name, want, samples[0])
				}
			}
		})
	}
}

func TestCollect_PowerSupplies(t *testing.T) {
	yes, no := true, false
	mock := &mockFetcher{
		target: "https://clock.example.com",
		response: &models.StatusResponse{
			SystemInformation: models.SystemInformation{Hostname: "clock1"},
			Data: models.StatusData{
				Chassis: models.Chassis{
					Slots: []models.Slot{
						{Type: models.SlotTypePower, Name: "pwr1", Module: &models.SlotModule{
							Info: &models.SlotModuleInfo{Model: "psu"}, PowerAvailable: &yes,
						}},
						{Type: models.SlotTypePower, Name: "pwr2", Module: &models.SlotModule{PowerAvailable: &no}},
						{Type: models.SlotTypePower, Name: "pwr3", Module: &models.SlotModule{}},
						{Type: models.SlotTypePower, Name: "pwr4"},
					},
				},
			},
		},
	}
	c := collector.NewCollector(allEnabledConfig(), mock, slog.New(slog.DiscardHandler))
	metrics := collectMetrics(t, c)

	for name, want := range map[string][]string{
		"meinberg_ltos_power_supply_installed": {
			`meinberg_ltos_power_supply_installed{host="clock1",slot="pwr1"} 1`,
			`meinberg_ltos_power_supply_installed{host="clock1",slot="pwr2"} 0`,
			`meinberg_ltos_power_supply_installed{host="clock1",slot="pwr3"} 0`,
		},
		"meinberg_ltos_power_supply_running": {
			`meinberg_ltos_power_supply_running{host="clock1",slot="pwr1"} 1`,
			`meinberg_ltos_power_supply_running{host="clock1",slot="pwr2"} 0`,
		},
	} {
		if got := metrics[name]; !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}

	// Power budget metrics need system.power, which this response lacks
	if _, ok := metrics["meinberg_ltos_power_consumption_watts"]; ok {
		t.Error("did not expect power_consumption_watts without system.power")
	}
}

func TestCollect_MRS(t *testing.T) {
	mock := &mockFetcher{
		target: "https://clock.example.com",
		response: &models.StatusResponse{
			SystemInformation: models.SystemInformation{Hostname: "clock1"},
			Data: models.StatusData{
				Chassis: models.Chassis{
					Slots: []models.Slot{
						{Type: models.SlotTypeClock, Name: "clk1", Module: &models.SlotModule{
							MRS: []models.MRSSource{
								{Priority: 0, Status: &models.MRSStatus{Offset: 1e-09, ID: models.MRSSourceID{Type: "gps"},
									Flags: &models.MRSFlags{IsConnected: true, SignalAvailable: true, IsMaster: true, IsLocked: true,
										IsAccurate: true, IsSettled: true, IsPhaseLocked: true, HasLowJitter: true}}},
								{Priority: 1, Status: &models.MRSStatus{Offset: -2e-06, ID: models.MRSSourceID{Type: "ntp", Instance: 1},
									Flags: &models.MRSFlags{IsConnected: true, HasLowJitter: true}}},
								{Priority: 2, Status: &models.MRSStatus{ID: models.MRSSourceID{Type: "osc"}}},
								{Priority: 3},
							},
						}},
					},
				},
			},
		},
	}
	c := collector.NewCollector(allEnabledConfig(), mock, slog.New(slog.DiscardHandler))
	metrics := collectMetrics(t, c)

	for name, want := range map[string][]string{
		"meinberg_ltos_clock_mrs_offset_seconds": {
			`meinberg_ltos_clock_mrs_offset_seconds{clock_id="clk1",host="clock1",instance="0",source="gps"} 1e-09`,
			`meinberg_ltos_clock_mrs_offset_seconds{clock_id="clk1",host="clock1",instance="0",source="osc"} 0`,
			`meinberg_ltos_clock_mrs_offset_seconds{clock_id="clk1",host="clock1",instance="1",source="ntp"} -2e-06`,
		},
		"meinberg_ltos_clock_mrs_priority": {
			`meinberg_ltos_clock_mrs_priority{clock_id="clk1",host="clock1",instance="0",source="gps"} 0`,
			`meinberg_ltos_clock_mrs_priority{clock_id="clk1",host="clock1",instance="0",source="osc"} 2`,
			`meinberg_ltos_clock_mrs_priority{clock_id="clk1",host="clock1",instance="1",source="ntp"} 1`,
		},
		"meinberg_ltos_clock_mrs_master": {
			`meinberg_ltos_clock_mrs_master{clock_id="clk1",host="clock1",instance="0",source="gps"} 1`,
			`meinberg_ltos_clock_mrs_master{clock_id="clk1",host="clock1",instance="1",source="ntp"} 0`,
		},
		"meinberg_ltos_clock_mrs_locked": {
			`meinberg_ltos_clock_mrs_locked{clock_id="clk1",host="clock1",instance="0",source="gps"} 1`,
			`meinberg_ltos_clock_mrs_locked{clock_id="clk1",host="clock1",instance="1",source="ntp"} 0`,
		},
		"meinberg_ltos_clock_mrs_signal_available": {
			`meinberg_ltos_clock_mrs_signal_available{clock_id="clk1",host="clock1",instance="0",source="gps"} 1`,
			`meinberg_ltos_clock_mrs_signal_available{clock_id="clk1",host="clock1",instance="1",source="ntp"} 0`,
		},
		"meinberg_ltos_clock_mrs_connected": {
			`meinberg_ltos_clock_mrs_connected{clock_id="clk1",host="clock1",instance="0",source="gps"} 1`,
			`meinberg_ltos_clock_mrs_connected{clock_id="clk1",host="clock1",instance="1",source="ntp"} 1`,
		},
		"meinberg_ltos_clock_mrs_accurate": {
			`meinberg_ltos_clock_mrs_accurate{clock_id="clk1",host="clock1",instance="0",source="gps"} 1`,
			`meinberg_ltos_clock_mrs_accurate{clock_id="clk1",host="clock1",instance="1",source="ntp"} 0`,
		},
		"meinberg_ltos_clock_mrs_settled": {
			`meinberg_ltos_clock_mrs_settled{clock_id="clk1",host="clock1",instance="0",source="gps"} 1`,
			`meinberg_ltos_clock_mrs_settled{clock_id="clk1",host="clock1",instance="1",source="ntp"} 0`,
		},
		"meinberg_ltos_clock_mrs_phase_locked": {
			`meinberg_ltos_clock_mrs_phase_locked{clock_id="clk1",host="clock1",instance="0",source="gps"} 1`,
			`meinberg_ltos_clock_mrs_phase_locked{clock_id="clk1",host="clock1",instance="1",source="ntp"} 0`,
		},
		"meinberg_ltos_clock_mrs_low_jitter": {
			`meinberg_ltos_clock_mrs_low_jitter{clock_id="clk1",host="clock1",instance="0",source="gps"} 1`,
			`meinberg_ltos_clock_mrs_low_jitter{clock_id="clk1",host="clock1",instance="1",source="ntp"} 1`,
		},
	} {
		if got := metrics[name]; !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

func TestCollect_PTP(t *testing.T) {
	mock := &mockFetcher{
		target: "https://clock.example.com",
		response: &models.StatusResponse{
			SystemInformation: models.SystemInformation{Hostname: "clock1"},
			Data: models.StatusData{
				Chassis: models.Chassis{
					Slots: []models.Slot{
						{Type: "mri", Name: "mri1", Module: &models.SlotModule{
							PTPv2: &models.PTPv2{Instances: []models.PTPInstance{
								{Instance: 0, Network: &models.PTPNetwork{PortLink: true}, Global: &models.PTPGlobal{PortState: "master"},
									Datasets: &models.PTPDatasets{Default: &models.PTPDefaultDataset{ClockQuality: &models.PTPClockQuality{
										ClockClass: 6, ClockAccuracy: models.TimeQuality(100 * time.Nanosecond),
									}}},
									Info: &models.PTPInfo{
										MessagesReceived: map[string]float64{"delayreq": 34},
										MessagesSent:     map[string]float64{"sync": 72, "delayresp": 34},
										UnicastClients:   3, UnicastClientsMax: 256,
										PacketEngineUtilization: 35, PacketEngineUtilizationMax: 32768,
									}},
								{Instance: 1, Network: &models.PTPNetwork{}, Global: &models.PTPGlobal{}},
								{Instance: 2},
							}},
						}},
						{Type: "io", Name: "io1", Module: &models.SlotModule{
							PTPv2: &models.PTPv2{Instances: []models.PTPInstance{
								{Instance: 0, Network: &models.PTPNetwork{PortLink: true}, Global: &models.PTPGlobal{PortState: "slave"},
									Datasets: &models.PTPDatasets{Default: &models.PTPDefaultDataset{}}},
							}},
						}},
						{Type: "esi", Name: "esi1", Module: &models.SlotModule{}},
						{Type: "esi", Name: "esi2"},
					},
				},
			},
		},
	}
	c := collector.NewCollector(allEnabledConfig(), mock, slog.New(slog.DiscardHandler))
	metrics := collectMetrics(t, c)

	for name, want := range map[string][]string{
		"meinberg_ltos_ptp_port_state": {
			`meinberg_ltos_ptp_port_state{host="clock1",instance="0",slot="io1",state="slave"} 1`,
			`meinberg_ltos_ptp_port_state{host="clock1",instance="0",slot="mri1",state="master"} 1`,
		},
		"meinberg_ltos_ptp_port_link_up": {
			`meinberg_ltos_ptp_port_link_up{host="clock1",instance="0",slot="io1"} 1`,
			`meinberg_ltos_ptp_port_link_up{host="clock1",instance="0",slot="mri1"} 1`,
			`meinberg_ltos_ptp_port_link_up{host="clock1",instance="1",slot="mri1"} 0`,
		},
		"meinberg_ltos_ptp_clock_class": {
			`meinberg_ltos_ptp_clock_class{host="clock1",instance="0",slot="mri1"} 6`,
		},
		"meinberg_ltos_ptp_clock_accuracy_seconds": {
			`meinberg_ltos_ptp_clock_accuracy_seconds{host="clock1",instance="0",slot="mri1"} 1e-07`,
		},
		"meinberg_ltos_ptp_messages_received_total": {
			`meinberg_ltos_ptp_messages_received_total{host="clock1",instance="0",slot="mri1",type="delayreq"} 34`,
		},
		"meinberg_ltos_ptp_messages_sent_total": {
			`meinberg_ltos_ptp_messages_sent_total{host="clock1",instance="0",slot="mri1",type="delayresp"} 34`,
			`meinberg_ltos_ptp_messages_sent_total{host="clock1",instance="0",slot="mri1",type="sync"} 72`,
		},
		"meinberg_ltos_ptp_unicast_clients": {
			`meinberg_ltos_ptp_unicast_clients{host="clock1",instance="0",slot="mri1"} 3`,
		},
		"meinberg_ltos_ptp_unicast_clients_max": {
			`meinberg_ltos_ptp_unicast_clients_max{host="clock1",instance="0",slot="mri1"} 256`,
		},
		"meinberg_ltos_ptp_packet_engine_utilization": {
			`meinberg_ltos_ptp_packet_engine_utilization{host="clock1",instance="0",slot="mri1"} 35`,
		},
		"meinberg_ltos_ptp_packet_engine_utilization_max": {
			`meinberg_ltos_ptp_packet_engine_utilization_max{host="clock1",instance="0",slot="mri1"} 32768`,
		},
	} {
		if got := metrics[name]; !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

// Any status response that decodes is collected without a panic.
func FuzzCollect(f *testing.F) {
	addFuzzSeeds(f)
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, body []byte) {
		var resp models.StatusResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			return
		}
		mock := &mockFetcher{target: "https://device.example.com", response: &resp}
		reg := prometheus.NewPedanticRegistry()
		reg.MustRegister(collector.NewCollector(allEnabledConfig(), mock, slog.New(slog.DiscardHandler)))
		_, _ = reg.Gather()
	})
}

func addFuzzSeeds(f *testing.F) {
	files, err := filepath.Glob("../../tests/testdata/fuzz/*.json")
	if err != nil || len(files) == 0 {
		f.Fatalf("no fuzz seeds: %v", err)
	}
	for _, file := range files {
		body, err := os.ReadFile(file)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(body)
	}
}
