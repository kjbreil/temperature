package calculations

import (
	"fmt"
	"math"
	"strings"

	"github.com/kjbreil/temperature/pkg/temp"
	"github.com/kjbreil/temperature/pkg/unit"
)

const (
	standardASHRAE = "ashrae"
)

// Pmv calculates the Predicted Mean Vote (PMV) based on the ASHRAE 55 standard
// PMV predicts the mean thermal sensation vote on the standard ASHRAE thermal sensation scale
// Returns a value between -3 (cold) and +3 (hot), where 0 represents thermal neutrality.
func Pmv(
	temperature, meanRadiantTemp temp.Temp,
	relativeHumidity, relativeAirSpeed, metabolicRate, clothingInsulation, externalWork float64,
) float64 {
	tdb := temperature.Celsius
	tr := meanRadiantTemp.Celsius
	vr := relativeAirSpeed
	rh := relativeHumidity
	met := metabolicRate
	clo := clothingInsulation
	wme := externalWork

	var fCl float64
	pa := rh * 10 * math.Exp(16.6536-4030.183/(tr+235))
	icl := 0.155 * clo
	m := met * 58.15
	w := wme * 58.15
	mw := m - w
	if icl <= 0.078 {
		fCl = 1 + 1.29*icl
	} else {
		fCl = 1.05 + 0.645*icl
	}
	hcf := 12.1 * math.Sqrt(vr)
	hc := hcf
	taa := tdb + 273
	tra := tr + 273
	tCla := taa + (35.5-tdb)/(3.5*icl+0.1)
	p1 := icl * fCl
	p2 := p1 * 3.96
	p3 := p1 * 100
	p4 := p1 * taa
	p5 := 308.7 - 0.028*mw + p2*math.Pow(float64(tra)/100.0, 4)
	xn := tCla / 100
	xf := tCla / 50
	eps := 0.00015
	n := 0
	for math.Abs(xn-xf) > eps {
		xf = (xf + xn) / 2
		hcn := 2.38 * math.Pow(math.Abs(100.0*xf-taa), 0.25)
		if hcf > hcn {
			hc = hcf
		} else {
			hc = hcn
		}
		xn = (p5 + p4*hc - p2*math.Pow(xf, 4)) / (100 + p3*hc)
		n++
		if n > 150 {
			panic(fmt.Errorf("StopIteration: %v", "Max iterations exceeded"))
		}
	}
	tcl := 100*xn - 273
	hl1 := 3.05 * 0.001 * float64(5733-6.99*mw-pa)
	hl2 := 0.0
	if mw > 58.15 {
		hl2 = 0.42 * (mw - 58.15)
	}
	hl3 := 1.7 * 1e-05 * m * (5867 - pa)
	hl4 := 0.0014 * m * (34 - tdb)
	hl5 := 3.96 * fCl * (math.Pow(xn, 4) - math.Pow(float64(tra)/100.0, 4))
	hl6 := fCl * hc * (tcl - tdb)
	ts := 0.303*math.Exp(-0.036*m) + 0.028
	pmv := ts * (mw - hl1 - hl2 - hl3 - hl4 - hl5 - hl6)
	return unit.Round(pmv)
}

// PmvPpd calculates both the PMV and PPD (Predicted Percentage Dissatisfied)
// PPD predicts the percentage of people dissatisfied with the thermal environment
// Returns PMV and PPD (0-100%).
func PmvPpd(
	temperature, meanRadiantTemp temp.Temp,
	relativeHumidity, relativeAirSpeed, metabolicRate, clothingInsulation, externalWork float64,
) (float64, float64) {
	pmv := Pmv(
		temperature,
		meanRadiantTemp,
		relativeHumidity,
		relativeAirSpeed,
		metabolicRate,
		clothingInsulation,
		externalWork,
	)
	ppd := 100.0 - 95.0*math.Exp(-0.03353*math.Pow(pmv, 4.0)-0.2179*math.Pow(pmv, 2.0))
	return pmv, unit.Round(ppd)
}

// Apmv calculates the Adaptive PMV using an adaptive coefficient
// This adjusts PMV values for occupants who have adapted to their thermal environment.
func Apmv(
	temperature, meanRadiantTemp temp.Temp,
	relativeHumidity, relativeAirSpeed, metabolicRate, clothingInsulation, externalWork, adaptiveCoefficient float64,
) float64 {
	pmv := Pmv(
		temperature,
		meanRadiantTemp,
		relativeHumidity,
		relativeAirSpeed,
		metabolicRate,
		clothingInsulation,
		externalWork,
	)
	return unit.Round(pmv / (1 + adaptiveCoefficient*pmv))
}

// AdaptiveASHRAE implements the ASHRAE 55 adaptive comfort model
// Returns comfort temperature, 80% and 90% acceptability limits, and acceptability status
// standard should be "ashrae" or "iso".
func AdaptiveASHRAE(
	temperature, meanRadiantTemp temp.Temp,
	relativeAirSpeed float64,
	runningMean temp.Temp,
	standard string,
) (float64, float64, float64, float64, float64, bool, bool) {
	tdb := temperature.Celsius
	tr := meanRadiantTemp.Celsius
	v := relativeAirSpeed
	tRunningMean := runningMean.Celsius

	to := OperativeTemperature(tdb, tr, v, standard)
	ce := 0.0

	if v >= 0.6 && to >= 25.0 {
		ce = 999
	}
	if v < 0.9 && ce == 999 {
		ce = 1.2
	}
	if v < 1.2 && ce == 999 {
		ce = 1.8
	}
	if ce == 999 {
		ce = 2.2
	}

	tCmf := 0.31*tRunningMean + 17.8

	tCmf = math.Round(tCmf)
	tmpCmf80Low := tCmf - 3.5
	tmpCmf90Low := tCmf - 2.5
	tmpCmf80Up := tCmf + 3.5 + ce
	tmpCmf90Up := tCmf + 2.5 + ce
	acceptability80 := tmpCmf80Low <= to && to <= tmpCmf80Up
	acceptability90 := tmpCmf90Low <= to && to <= tmpCmf90Up

	return tCmf, tmpCmf80Low, tmpCmf80Up, tmpCmf90Low, tmpCmf90Up, acceptability80, acceptability90
}

// AdaptiveASHRAEF same as AdaptiveASHRAE but returns values in Fahrenheit.
func AdaptiveASHRAEF(
	temperature, meanRadiantTemp temp.Temp,
	relativeAirSpeed float64,
	runningMean temp.Temp,
	standard string,
) (float64, float64, float64, float64, float64, bool, bool) {
	tCmf, tmpCmf80Low, tmpCmf80Up, tmpCmf90Low, tmpCmf90Up, acceptability80, acceptability90 := AdaptiveASHRAE(
		temperature,
		meanRadiantTemp,
		relativeAirSpeed,
		runningMean,
		standard,
	)

	return unit.CelsiusToFahrenheit(
			tCmf,
		), unit.CelsiusToFahrenheit(
			tmpCmf80Low,
		), unit.CelsiusToFahrenheit(
			tmpCmf80Up,
		), unit.CelsiusToFahrenheit(
			tmpCmf90Low,
		), unit.CelsiusToFahrenheit(
			tmpCmf90Up,
		), acceptability80, acceptability90
}

// AdaptiveThermalHeatBalance calculates the adaptive thermal heat balance
// This accounts for behavioral and physiological adaptations in buildings.
func AdaptiveThermalHeatBalance(
	temperature, meanRadiantTemp temp.Temp,
	relativeHumidity, relativeAirSpeed, metabolicRate, clothingInsulation, externalWork float64,
	runningMean temp.Temp,
) float64 {
	met := metabolicRate
	tRunningMean := runningMean.Celsius

	metAdapted := met - 0.234*tRunningMean/58.2

	// Calculate clothing adaptation
	cloAdapted := math.Pow(10, -0.17168-0.000485*tRunningMean+0.08176*metAdapted-0.00527*tRunningMean*metAdapted)

	// Calculate PMV with adapted parameters
	pmvRes := Pmv(
		temperature,
		meanRadiantTemp,
		relativeHumidity,
		relativeAirSpeed,
		metAdapted,
		cloAdapted,
		externalWork,
	)

	ts := 0.303*math.Exp(-0.036*metAdapted*58.15) + 0.028
	lAdapted := pmvRes / ts
	athb := 1.484 + 0.0276*lAdapted - 0.9602*metAdapted - 0.0342*tRunningMean + 0.0002264*lAdapted*tRunningMean + 0.018696*metAdapted*tRunningMean - 0.0002909*lAdapted*metAdapted*tRunningMean

	return unit.Round(athb)
}

// OperativeTemperature calculates the operative temperature
// Combines air temperature and mean radiant temperature based on air movement.
func OperativeTemperature(tdb, tr, v float64, standard string) float64 {
	if strings.ToLower(standard) == "iso" {
		return (tdb*math.Sqrt(10*v) + tr) / (1 + math.Sqrt(10*v))
	} else if strings.ToLower(standard) == standardASHRAE {
		var a float64
		if v < 0.6 {
			a = 0.6
		} else {
			a = 0.7
		}
		if v < 0.2 {
			a = 0.5
		}

		return (a * tdb) + (1-a)*tr
	}
	return 0
}

// ClothingAdjustment adjusts clothing insulation based on metabolic rate.
func ClothingAdjustment(clo, met float64) float64 {
	if met > 1 {
		return clo * (0.6 + 0.4/met)
	}
	return clo
}
