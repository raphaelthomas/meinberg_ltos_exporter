package collector

import (
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/raphaelthomas/meinberg_ltos_exporter/pkg/ltosapi/models"
)

const ptpSubsystem = "ptp"

var (
	ptpPortState = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, ptpSubsystem, "port_state"),
			"PTP port state of the instance as a label, as the device reports it",
			[]string{"host", "slot", "instance", "state"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	ptpPortLinkUp = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, ptpSubsystem, "port_link_up"),
			"PTP port link status of the instance (1 = up, 0 = down)",
			[]string{"host", "slot", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	ptpClockClass = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, ptpSubsystem, "clock_class"),
			"PTP clock class the instance announces as its own",
			[]string{"host", "slot", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	ptpClockAccuracy = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, ptpSubsystem, "clock_accuracy_seconds"),
			"Upper bound in seconds on the PTP clock accuracy the instance announces as its own",
			[]string{"host", "slot", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
)

func describePTP(ch chan<- *prometheus.Desc) {
	ch <- ptpPortState.desc
	ch <- ptpPortLinkUp.desc
	ch <- ptpClockClass.desc
	ch <- ptpClockAccuracy.desc
}

func (c *Collector) collectPTP(ch chan<- prometheus.Metric, host string, slots []models.Slot) {
	for _, slot := range slots {
		if slot.Module == nil || slot.Module.PTPv2 == nil {
			continue
		}
		for _, inst := range slot.Module.PTPv2.Instances {
			instance := strconv.FormatUint(uint64(inst.Instance), 10)
			if inst.Global != nil && inst.Global.PortState != "" {
				ch <- ptpPortState.mustNewConstMetric(1.0, host, slot.Name, instance, inst.Global.PortState)
			}
			if inst.Network != nil {
				ch <- ptpPortLinkUp.mustNewConstMetric(boolToFloat64(inst.Network.PortLink), host, slot.Name, instance)
			}
			if d := inst.Datasets; d != nil && d.Default != nil && d.Default.ClockQuality != nil {
				q := d.Default.ClockQuality
				ch <- ptpClockClass.mustNewConstMetric(float64(q.ClockClass), host, slot.Name, instance)
				ch <- ptpClockAccuracy.mustNewConstMetric(q.ClockAccuracy.Seconds(), host, slot.Name, instance)
			}
		}
	}
}
