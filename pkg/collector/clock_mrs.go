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
)

func describeMRS(ch chan<- *prometheus.Desc) {
	ch <- clkMRSOffset.desc
	ch <- clkMRSPriority.desc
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
		}
	})
}
