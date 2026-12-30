package collector

import (
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/raphaelthomas/meinberg_ltos_exporter/pkg/ltosapi/models"
)

const mrsSubsystem = "clock_mrs"

var (
	clkMRSOffset = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "offset_seconds"),
			"Offset in seconds between the MRS (multi reference source) time source and the clock",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	clkMRSPriority = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "priority"),
			"Priority of the MRS (multi reference source) time source (0 = highest)",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	clkMRSMaster = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "master"),
			"Whether the MRS (multi reference source) time source is the one the clock follows (1 = master, 0 = not master)",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	clkMRSLocked = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "locked"),
			"Whether the MRS (multi reference source) time source is locked (1 = locked, 0 = not locked)",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	clkMRSSignalAvailable = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "signal_available"),
			"Whether the MRS (multi reference source) time source delivers a signal (1 = available, 0 = not available)",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	clkMRSConnected = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "connected"),
			"Whether the MRS (multi reference source) time source is connected (1 = connected, 0 = not connected)",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	clkMRSAccurate = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "accurate"),
			"Whether the MRS (multi reference source) time source is accurate (1 = accurate, 0 = not accurate)",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	clkMRSSettled = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "settled"),
			"Whether the MRS (multi reference source) time source is settled (1 = settled, 0 = not settled)",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	clkMRSPhaseLocked = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "phase_locked"),
			"Whether the MRS (multi reference source) time source is phase-locked (1 = phase-locked, 0 = not phase-locked)",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	clkMRSLowJitter = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, mrsSubsystem, "low_jitter"),
			"Whether the MRS (multi reference source) time source has low jitter (1 = low jitter, 0 = not low jitter)",
			[]string{"host", "clock_id", "source", "instance"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
)

func describeMRS(ch chan<- *prometheus.Desc) {
	ch <- clkMRSOffset.desc
	ch <- clkMRSPriority.desc
	ch <- clkMRSMaster.desc
	ch <- clkMRSLocked.desc
	ch <- clkMRSSignalAvailable.desc
	ch <- clkMRSConnected.desc
	ch <- clkMRSAccurate.desc
	ch <- clkMRSSettled.desc
	ch <- clkMRSPhaseLocked.desc
	ch <- clkMRSLowJitter.desc
}

func (c *Collector) collectMRS(ch chan<- prometheus.Metric, host string, slots []models.Slot) {
	forEachClockSlot(slots, func(slot models.Slot) {
		for _, src := range slot.Module.MRS {
			if src.Status == nil {
				continue
			}
			labels := []string{host, slot.Name, src.Status.ID.Type, strconv.Itoa(src.Status.ID.Instance)}
			ch <- clkMRSOffset.mustNewConstMetric(src.Status.Offset, labels...)
			if priority, ok := src.Priority(); ok {
				ch <- clkMRSPriority.mustNewConstMetric(float64(priority), labels...)
			}
			if flags := src.Status.Flags; flags != nil {
				ch <- clkMRSMaster.mustNewConstMetric(boolToFloat64(flags.IsMaster), labels...)
				ch <- clkMRSLocked.mustNewConstMetric(boolToFloat64(flags.IsLocked), labels...)
				ch <- clkMRSSignalAvailable.mustNewConstMetric(boolToFloat64(flags.SignalAvailable), labels...)
				ch <- clkMRSConnected.mustNewConstMetric(boolToFloat64(flags.IsConnected), labels...)
				ch <- clkMRSAccurate.mustNewConstMetric(boolToFloat64(flags.IsAccurate), labels...)
				ch <- clkMRSSettled.mustNewConstMetric(boolToFloat64(flags.IsSettled), labels...)
				ch <- clkMRSPhaseLocked.mustNewConstMetric(boolToFloat64(flags.IsPhaseLocked), labels...)
				ch <- clkMRSLowJitter.mustNewConstMetric(boolToFloat64(flags.HasLowJitter), labels...)
			}
		}
	})
}
