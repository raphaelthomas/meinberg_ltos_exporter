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
	powerSupplyInstalled = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, powerSubsystem, "supply_installed"),
			"Whether a power supply is installed in the slot (1 = installed, 0 = empty)",
			[]string{"host", "slot"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
	powerSupplyRunning = typedDesc{
		desc: prometheus.NewDesc(
			prometheus.BuildFQName(MetricNamespace, powerSubsystem, "supply_running"),
			"Whether the power supply in the slot is running and delivers power (1 = running, 0 = not running)",
			[]string{"host", "slot"},
			nil,
		),
		valueType: prometheus.GaugeValue,
	}
)

func describePower(ch chan<- *prometheus.Desc) {
	ch <- powerConsumption.desc
	ch <- powerCapacity.desc
	ch <- powerRedundancyAvailable.desc
	ch <- powerSupplyInstalled.desc
	ch <- powerSupplyRunning.desc
}

func (c *Collector) collectPower(ch chan<- prometheus.Metric, host string, power *models.Power, slots []models.Slot) {
	if power != nil {
		ch <- powerConsumption.mustNewConstMetric(power.ConsumptionWatts, host)
		ch <- powerCapacity.mustNewConstMetric(power.CapacityWatts, host)
		ch <- powerRedundancyAvailable.mustNewConstMetric(boolToFloat64(power.RedundancyAvailable), host)
	}

	forEachPowerSlot(slots, func(slot models.Slot) {
		ch <- powerSupplyInstalled.mustNewConstMetric(boolToFloat64(slot.Module.Info != nil), host, slot.Name)
		if slot.Module.PowerAvailable != nil {
			ch <- powerSupplyRunning.mustNewConstMetric(boolToFloat64(*slot.Module.PowerAvailable), host, slot.Name)
		}
	})
}
