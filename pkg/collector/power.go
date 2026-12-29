package collector

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/raphaelthomas/meinberg_ltos_exporter/pkg/ltosapi/models"
)

const powerSubsystem = "power"

var (
	powerConsumption = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, powerSubsystem, "consumption_watts"),
			"Power consumption of the device in watts",
			[]string{"host"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	powerCapacity = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, powerSubsystem, "capacity_watts"),
			"Total power the power supplies can deliver in watts",
			[]string{"host"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	powerRedundancyAvailable = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, powerSubsystem, "redundancy_available"),
			"Whether the device keeps running when one power supply fails (1 = yes, 0 = no)",
			[]string{"host"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
)

func describePower(ch chan<- *prometheus.Desc) {
	ch <- powerConsumption.desc
	ch <- powerCapacity.desc
	ch <- powerRedundancyAvailable.desc
}

func (c *Collector) collectPower(ch chan<- prometheus.Metric, host string, power *models.Power) {
	if power == nil {
		return
	}
	ch <- powerConsumption.mustNewConstMetric(power.ConsumptionWatts, host)
	ch <- powerCapacity.mustNewConstMetric(power.CapacityWatts, host)
	ch <- powerRedundancyAvailable.mustNewConstMetric(boolToFloat64(power.RedundancyAvailable), host)
}
