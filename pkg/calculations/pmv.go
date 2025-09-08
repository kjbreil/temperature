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
	standardISO    = "iso"

	// Constants for magic number fixes.
	humidityConversionFactor  = 10.0     // conversion factor for humidity
	expCoeff1                 = 16.6536  // exponential coefficient 1
	expCoeff2                 = 4030.183 // exponential coefficient 2
	tempOffset                = 235.0    // temperature offset
	clothingThermalResistance = 0.155    // clothing thermal resistance
	metToWattConversion       = 58.15    // metabolic rate conversion
	clothingThreshold         = 0.078    // clothing threshold
	baseClothingFactor        = 1.0      // base clothing factor
	clothingCoeff1            = 1.29     // clothing coefficient 1
	clothingCoeff2            = 1.05     // clothing coefficient 2
	clothingCoeff3            = 0.645    // clothing coefficient 3
	convectiveHeatCoeff       = 12.1     // convective heat coefficient
	celsiusToKelvin           = 273      // Celsius to Kelvin
	skinTempCoeff             = 35.5     // skin temperature coefficient
	thermalCoeff1             = 3.5      // thermal coefficient 1
	thermalCoeff2             = 0.1      // thermal coefficient 2
	radiativeCoeff            = 3.96     // radiative coefficient
	hundredConstant           = 100.0    // hundred constant
	thermalCoeff3             = 308.7    // thermal coefficient 3
	thermalCoeff4             = 0.028    // thermal coefficient 4
	powerExponent             = 4.0      // power exponent
	maxPMVIterations          = 150      // max iterations
	iterationBlend            = 2.0      // iteration blend factor
	naturalConvectionCoeff    = 2.38     // natural convection coefficient
	powerExp025               = 0.25     // 0.25 power exponent
	fiftyConstant             = 50.0     // fifty constant
	markerValue               = 999      // marker value
	comfortTempCoeff1         = 0.31     // comfort temperature coefficient
	comfortTempCoeff2         = 17.8     // comfort temperature coefficient
	comfortBand80Upper        = 3.5      // 80% comfort band upper
	comfortBand90Upper        = 2.5      // 90% comfort band upper
	isoAirSpeedCoeff          = 10.0     // ISO air speed coefficient
	ashreAirSpeedThreshold1   = 0.6      // ASHRAE air speed threshold 1
	ashreAirSpeedThreshold2   = 0.2      // ASHRAE air speed threshold 2

	// Additional constants for remaining magic numbers.
	convergenceEpsilon      = 0.00015    // convergence epsilon
	tcl100Constant          = 100        // tcl calculation constant
	tclKelvinOffset         = 273        // tcl Kelvin offset
	hl1Coeff1               = 3.05       // heat loss coefficient 1
	hl1Coeff2               = 0.001      // heat loss coefficient 2
	hl1Const1               = 5733       // heat loss constant 1
	hl1Coeff3               = 6.99       // heat loss coefficient 3
	hl2Threshold            = 58.15      // heat loss 2 threshold
	hl2Coeff                = 0.42       // heat loss 2 coefficient
	hl3Coeff1               = 1.7        // heat loss 3 coefficient 1
	hl3Coeff2               = 1e-05      // heat loss 3 coefficient 2
	hl3Const                = 5867       // heat loss 3 constant
	hl4Coeff                = 0.0014     // heat loss 4 coefficient
	hl4TempConst            = 34         // heat loss 4 temperature constant
	hl5RadiativeCoeff       = 3.96       // heat loss 5 radiative coefficient
	hl5PowerExp             = 4          // heat loss 5 power exponent
	hl5DivisorConst         = 100.0      // heat loss 5 divisor constant
	tsCoeff1                = 0.303      // thermal sensation coefficient 1
	tsCoeff2                = -0.036     // thermal sensation coefficient 2
	tsCoeff3                = 0.028      // thermal sensation coefficient 3
	ppdConst1               = 100.0      // PPD constant 1
	ppdConst2               = 95.0       // PPD constant 2
	ppdExpCoeff1            = -0.03353   // PPD exponential coefficient 1
	ppdExpCoeff2            = -0.2179    // PPD exponential coefficient 2
	ppdPowerExp1            = 4.0        // PPD power exponent 1
	ppdPowerExp2            = 2.0        // PPD power exponent 2
	airSpeedThresholdHigh   = 25.0       // high air speed threshold
	airSpeedThreshold09     = 0.9        // air speed threshold 0.9
	airSpeedThreshold12     = 1.2        // air speed threshold 1.2
	ceValue12               = 1.2        // cooling effect value 1.2
	ceValue18               = 1.8        // cooling effect value 1.8
	ceValue22               = 2.2        // cooling effect value 2.2
	thermalAdaptCoeff1      = 0.234      // thermal adaptation coefficient 1
	thermalAdaptCoeff2      = 58.2       // thermal adaptation coefficient 2
	cloAdaptCoeff1          = 10         // clothing adaptation coefficient 1
	cloAdaptBase            = -0.17168   // clothing adaptation base
	cloAdaptCoeff2          = -0.000485  // clothing adaptation coefficient 2
	cloAdaptCoeff3          = 0.08176    // clothing adaptation coefficient 3
	cloAdaptCoeff4          = -0.00527   // clothing adaptation coefficient 4
	athbCoeff1              = 1.484      // ATHB coefficient 1
	athbCoeff2              = 0.0276     // ATHB coefficient 2
	athbCoeff3              = -0.9602    // ATHB coefficient 3
	athbCoeff4              = -0.0342    // ATHB coefficient 4
	athbCoeff5              = 0.0002264  // ATHB coefficient 5
	athbCoeff6              = 0.018696   // ATHB coefficient 6
	athbCoeff7              = -0.0002909 // ATHB coefficient 7
	operativeAirSpeedCoeff  = 0.7        // operative air speed coefficient
	operativeAirSpeedAlt    = 0.5        // operative air speed alternative
	clothingAdjustCoeff1    = 0.6        // clothing adjustment coefficient 1
	clothingAdjustCoeff2    = 0.4        // clothing adjustment coefficient 2
	clothingAdjustThreshold = 1          // clothing adjustment threshold

	// EN 16798-1 adaptive model coefficients.
	enComfortTempCoeff  = 0.33 // coefficient for running mean temperature
	enComfortTempBase   = 18.8 // base temperature offset
	enCatILowerOffset   = 3.0  // Category I lower offset
	enCatIUpperOffset   = 2.0  // Category I upper offset (plus CE)
	enCatIILowerOffset  = 4.0  // Category II lower offset
	enCatIIUpperOffset  = 3.0  // Category II upper offset (plus CE)
	enCatIIILowerOffset = 5.0  // Category III lower offset
	enCatIIIUpperOffset = 4.0  // Category III upper offset (plus CE)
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
	pa := rh * humidityConversionFactor * math.Exp(expCoeff1-expCoeff2/(tr+tempOffset))
	icl := clothingThermalResistance * clo
	m := met * metToWattConversion
	w := wme * metToWattConversion
	mw := m - w
	if icl <= clothingThreshold {
		fCl = baseClothingFactor + clothingCoeff1*icl
	} else {
		fCl = clothingCoeff2 + clothingCoeff3*icl
	}
	hcf := convectiveHeatCoeff * math.Sqrt(vr)
	hc := hcf
	taa := tdb + celsiusToKelvin
	tra := tr + celsiusToKelvin
	tCla := taa + (skinTempCoeff-tdb)/(thermalCoeff1*icl+thermalCoeff2)
	p1 := icl * fCl
	p2 := p1 * radiativeCoeff
	p3 := p1 * hundredConstant
	p4 := p1 * taa
	p5 := thermalCoeff3 - thermalCoeff4*mw + p2*math.Pow(float64(tra)/hundredConstant, powerExponent)
	xn := tCla / hundredConstant
	xf := tCla / fiftyConstant
	eps := convergenceEpsilon
	n := 0
	for math.Abs(xn-xf) > eps {
		xf = (xf + xn) / iterationBlend
		hcn := naturalConvectionCoeff * math.Pow(math.Abs(hundredConstant*xf-taa), powerExp025)
		if hcf > hcn {
			hc = hcf
		} else {
			hc = hcn
		}
		xn = (p5 + p4*hc - p2*math.Pow(xf, powerExponent)) / (hundredConstant + p3*hc)
		n++
		if n > maxPMVIterations {
			panic(fmt.Errorf("StopIteration: %v", "Max iterations exceeded"))
		}
	}
	tcl := tcl100Constant*xn - tclKelvinOffset
	hl1 := hl1Coeff1 * hl1Coeff2 * float64(hl1Const1-hl1Coeff3*mw-pa)
	hl2 := 0.0
	if mw > hl2Threshold {
		hl2 = hl2Coeff * (mw - hl2Threshold)
	}
	hl3 := hl3Coeff1 * hl3Coeff2 * m * (hl3Const - pa)
	hl4 := hl4Coeff * m * (hl4TempConst - tdb)
	hl5 := hl5RadiativeCoeff * fCl * (math.Pow(xn, hl5PowerExp) - math.Pow(float64(tra)/hl5DivisorConst, hl5PowerExp))
	hl6 := fCl * hc * (tcl - tdb)
	ts := tsCoeff1*math.Exp(tsCoeff2*m) + tsCoeff3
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
	ppd := ppdConst1 - ppdConst2*math.Exp(
		ppdExpCoeff1*math.Pow(pmv, ppdPowerExp1)+ppdExpCoeff2*math.Pow(pmv, ppdPowerExp2),
	)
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

	if v >= ashreAirSpeedThreshold1 && to >= airSpeedThresholdHigh {
		ce = 999
	}
	if v < airSpeedThreshold09 && ce == markerValue {
		ce = ceValue12
	}
	if v < airSpeedThreshold12 && ce == markerValue {
		ce = ceValue18
	}
	if ce == markerValue {
		ce = ceValue22
	}

	tCmf := comfortTempCoeff1*tRunningMean + comfortTempCoeff2

	tCmf = math.Round(tCmf)
	tmpCmf80Low := tCmf - comfortBand80Upper
	tmpCmf90Low := tCmf - comfortBand90Upper
	tmpCmf80Up := tCmf + comfortBand80Upper + ce
	tmpCmf90Up := tCmf + comfortBand90Upper + ce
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

// AdaptiveEN implements the EN 16798-1 adaptive comfort model (Categories I/II/III).
// Returns comfort temperature, Category I/II/III lower and upper limits, and acceptability flags.
// The operative temperature calculation can follow either "iso" or "ashrae" conventions via the standard parameter.
func AdaptiveEN(
	temperature, meanRadiantTemp temp.Temp,
	relativeAirSpeed float64,
	runningMean temp.Temp,
	standard string,
) (float64, float64, float64, float64, float64, float64, float64, bool, bool, bool) {
	tdb := temperature.Celsius
	tr := meanRadiantTemp.Celsius
	v := relativeAirSpeed
	tRunningMean := runningMean.Celsius

	// Operative temperature per selected standard (EN recommends ISO formulation)
	to := OperativeTemperature(tdb, tr, v, standard)

	// Cooling effect (ce) of elevated air speed when to > 25 °C
	ce := 0.0
	if v >= ashreAirSpeedThreshold1 && to >= airSpeedThresholdHigh {
		ce = markerValue // 999 sentinel to follow staged assignment as in ASHRAE model
	}
	if v < airSpeedThreshold09 && ce == markerValue {
		ce = ceValue12
	}
	if v < airSpeedThreshold12 && ce == markerValue {
		ce = ceValue18
	}
	if ce == markerValue {
		ce = ceValue22
	}

	// Comfort temperature per EN 16798-1
	tCmf := enComfortTempCoeff*tRunningMean + enComfortTempBase

	// Category limits
	tCmfILow := tCmf - enCatILowerOffset
	tCmfIILow := tCmf - enCatIILowerOffset
	tCmfIIILow := tCmf - enCatIIILowerOffset
	tCmfIUp := tCmf + enCatIUpperOffset + ce
	tCmfIIUp := tCmf + enCatIIUpperOffset + ce
	tCmfIIIUp := tCmf + enCatIIIUpperOffset + ce

	// Acceptability checks
	acceptI := tCmfILow <= to && to <= tCmfIUp
	acceptII := tCmfIILow <= to && to <= tCmfIIUp
	acceptIII := tCmfIIILow <= to && to <= tCmfIIIUp

	return unit.Round(tCmf),
		unit.Round(tCmfILow), unit.Round(tCmfIUp),
		unit.Round(tCmfIILow), unit.Round(tCmfIIUp),
		unit.Round(tCmfIIILow), unit.Round(tCmfIIIUp),
		acceptI, acceptII, acceptIII
}

// AdaptiveENF same as AdaptiveEN but returns values in Fahrenheit.
func AdaptiveENF(
	temperature, meanRadiantTemp temp.Temp,
	relativeAirSpeed float64,
	runningMean temp.Temp,
	standard string,
) (float64, float64, float64, float64, float64, float64, float64, bool, bool, bool) {
	tCmf, iLow, iUp, iiLow, iiUp, iiiLow, iiiUp, accI, accII, accIII := AdaptiveEN(
		temperature,
		meanRadiantTemp,
		relativeAirSpeed,
		runningMean,
		standard,
	)

	return unit.CelsiusToFahrenheit(tCmf),
		unit.CelsiusToFahrenheit(iLow), unit.CelsiusToFahrenheit(iUp),
		unit.CelsiusToFahrenheit(iiLow), unit.CelsiusToFahrenheit(iiUp),
		unit.CelsiusToFahrenheit(iiiLow), unit.CelsiusToFahrenheit(iiiUp),
		accI, accII, accIII
}

// AdaptiveThermalHeatBalance calculates the adaptive thermal heat balance
// This accounts for behavioral and physiological adaptations in buildings.
func AdaptiveThermalHeatBalance(
	temperature, meanRadiantTemp temp.Temp,
	relativeHumidity, relativeAirSpeed, metabolicRate, externalWork float64,
	runningMean temp.Temp,
) float64 {
	met := metabolicRate
	tRunningMean := runningMean.Celsius

	metAdapted := met - thermalAdaptCoeff1*tRunningMean/thermalAdaptCoeff2

	// Calculate clothing adaptation
	cloAdapted := math.Pow(
		cloAdaptCoeff1,
		cloAdaptBase+cloAdaptCoeff2*tRunningMean+cloAdaptCoeff3*metAdapted+cloAdaptCoeff4*tRunningMean*metAdapted,
	)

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

	ts := tsCoeff1*math.Exp(tsCoeff2*metAdapted*metToWattConversion) + tsCoeff3
	lAdapted := pmvRes / ts
	athb := athbCoeff1 + athbCoeff2*lAdapted + athbCoeff3*metAdapted + athbCoeff4*tRunningMean + athbCoeff5*lAdapted*tRunningMean + athbCoeff6*metAdapted*tRunningMean + athbCoeff7*lAdapted*metAdapted*tRunningMean

	return unit.Round(athb)
}

// OperativeTemperature calculates the operative temperature
// Combines air temperature and mean radiant temperature based on air movement.
func OperativeTemperature(tdb, tr, v float64, standard string) float64 {
	if strings.ToLower(standard) == standardISO {
		return (tdb*math.Sqrt(isoAirSpeedCoeff*v) + tr) / (1 + math.Sqrt(isoAirSpeedCoeff*v))
	} else if strings.ToLower(standard) == standardASHRAE {
		var a float64
		if v < ashreAirSpeedThreshold1 {
			a = ashreAirSpeedThreshold1
		} else {
			a = operativeAirSpeedCoeff
		}
		if v < ashreAirSpeedThreshold2 {
			a = operativeAirSpeedAlt
		}

		return (a * tdb) + (1-a)*tr
	}
	return 0
}

// ClothingAdjustment adjusts clothing insulation based on metabolic rate.
func ClothingAdjustment(clo, met float64) float64 {
	if met > clothingAdjustThreshold {
		return clo * (clothingAdjustCoeff1 + clothingAdjustCoeff2/met)
	}
	return clo
}
