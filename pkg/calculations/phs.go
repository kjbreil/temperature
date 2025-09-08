package calculations

import (
	"math"

	"github.com/kjbreil/temperature/pkg/temp"
)

// PHS calculation constants based on simplified heat balance model.
const (
	// Normal and critical core temperatures.
	normalCoreTemp   = 37.0 // °C - normal core temperature
	criticalCoreTemp = 38.0 // °C - critical core temperature limit
	maxCoreTemp      = 42.0 // °C - maximum survivable core temperature
	minCoreTemp      = 35.0 // °C - minimum safe core temperature

	// Metabolic rate constants.
	restingMetabolicRate = 80.0  // W/m² - resting metabolic rate
	maxMetabolicRate     = 400.0 // W/m² - maximum sustainable metabolic rate
	metabolicHeatFactor  = 0.8   // Fraction of metabolic rate converted to heat

	// Heat transfer coefficients.
	environmentalHeatCoeff = 0.15  // Environmental heat transfer coefficient
	metabolicCoolingCoeff  = 0.25  // Metabolic cooling efficiency coefficient
	solarHeatCoeff         = 0.006 // Solar radiation heat coefficient
	humidityHeatCoeff      = 0.02  // Humidity heat stress coefficient

	// Cooling capacity constants.
	baseCoolingCapacity = 150.0 // W/m² - base evaporative cooling capacity
	maxCoolingCapacity  = 600.0 // W/m² - maximum cooling capacity
	coolingEfficiency   = 0.7   // Cooling system efficiency

	// Water loss constants.
	baseWaterLoss        = 0.5 // L/hour - base water loss rate
	metabolicWaterLoss   = 0.3 // L/hour per 100 W/m² metabolic rate
	environmentWaterLoss = 0.4 // L/hour per °C environmental stress

	// Time and exposure constants.
	minExposureTime = 15.0   // minutes - minimum meaningful exposure time
	maxExposureTime = 480.0  // minutes - maximum realistic exposure time (8 hours)
	heatCapacity    = 3500.0 // J/kg/°C - body heat capacity
	bodyMassDefault = 70.0   // kg - default body mass
	bodySurface     = 1.8    // m² - default body surface area

	// Environmental limits for model validity.
	minValidTemp     = 15.0   // °C - minimum valid temperature
	maxValidTemp     = 50.0   // °C - maximum valid temperature
	maxValidHumidity = 100.0  // % - maximum valid humidity
	maxValidSolar    = 1500.0 // W/m² - maximum valid solar radiation

	// WBGT calculation coefficients (reused from work_capacity.go).
	phsWetBulbCoeff   = 0.7 // Wet bulb temperature coefficient
	phsGlobeCoeff     = 0.2 // Globe temperature coefficient
	phsDryBulbCoeff   = 0.1 // Dry bulb temperature coefficient
	phsWetBulbDivisor = 5.0 // Humidity effect divisor

	// Time conversion constants.
	minutesToHours = 60.0   // Minutes to hours conversion
	hoursToSeconds = 3600.0 // Hours to seconds conversion

	// Water loss calculation constants.
	metabolicRateBase   = 100.0 // Base metabolic rate for water loss calculation
	humidityWaterFactor = 0.5   // Humidity effect on water loss

	// Heat strain temperature thresholds.
	lowStrainThreshold      = 37.5 // °C - low heat strain threshold
	moderateStrainThreshold = 38.0 // °C - moderate heat strain threshold
	highStrainThreshold     = 38.5 // °C - high heat strain threshold
)

// PHSResult represents the results of Predicted Heat Strain calculation.
type PHSResult struct {
	CoreTemperature temp.Temp // Predicted core temperature after exposure
	MaxExposureTime float64   // Maximum safe exposure time in minutes
	WaterLossRate   float64   // Predicted water loss rate in L/hour
	HeatStrain      string    // Heat strain assessment level
}

// PHS calculates the Predicted Heat Strain based on environmental conditions.
// This is a simplified implementation based on heat balance principles from ISO 7933.
//
// The model predicts core temperature rise, maximum safe exposure time, and water loss
// rate for a standard person in hot environments. It accounts for environmental heat load,
// metabolic heat production, and human cooling capacity.
//
// Parameters:
//   - temperature: ambient air temperature
//   - relativeHumidity: relative humidity as percentage (0-100%)
//   - solarRadiation: global solar radiation in W/m²
//   - metabolicRate: metabolic heat production in W/m²
//   - exposureDuration: exposure time in minutes
//
// Returns PHSResult with predicted core temperature, maximum exposure time, and water loss rate.
func PHS(temperature temp.Temp, relativeHumidity, solarRadiation, metabolicRate, exposureDuration float64) PHSResult {
	// Input validation
	if relativeHumidity < 0.0 {
		relativeHumidity = 0.0
	}
	if relativeHumidity > maxValidHumidity {
		relativeHumidity = maxValidHumidity
	}
	if solarRadiation < 0.0 {
		solarRadiation = 0.0
	}
	if solarRadiation > maxValidSolar {
		solarRadiation = maxValidSolar
	}
	if metabolicRate < restingMetabolicRate {
		metabolicRate = restingMetabolicRate
	}
	if metabolicRate > maxMetabolicRate {
		metabolicRate = maxMetabolicRate
	}
	if exposureDuration < minExposureTime {
		exposureDuration = minExposureTime
	}
	if exposureDuration > maxExposureTime {
		exposureDuration = maxExposureTime
	}

	tempCelsius := temperature.Celsius

	// Validate temperature range
	if tempCelsius < minValidTemp {
		tempCelsius = minValidTemp
	}
	if tempCelsius > maxValidTemp {
		tempCelsius = maxValidTemp
	}

	// Calculate environmental index using WBGT-like assessment
	wetBulbApprox := tempCelsius - ((maxValidHumidity - relativeHumidity) / phsWetBulbDivisor)
	solarEffect := solarRadiation * solarHeatCoeff
	globeTempApprox := tempCelsius + solarEffect
	environmentalIndex := phsWetBulbCoeff*wetBulbApprox + phsGlobeCoeff*globeTempApprox + phsDryBulbCoeff*tempCelsius

	// Calculate heat loads
	environmentalHeatLoad := math.Max(0, (environmentalIndex-normalCoreTemp)*environmentalHeatCoeff*bodySurface)
	metabolicHeatLoad := (metabolicRate - restingMetabolicRate) * metabolicHeatFactor
	solarHeatLoad := solarRadiation * solarHeatCoeff * bodySurface
	humidityStress := relativeHumidity * humidityHeatCoeff
	totalHeatLoad := environmentalHeatLoad + metabolicHeatLoad + solarHeatLoad + humidityStress

	// Calculate cooling capacity
	coolingReduction := math.Min(relativeHumidity/maxValidHumidity, 1.0)
	availableCooling := baseCoolingCapacity * (1.0 - coolingReduction*coolingEfficiency)
	effectiveCooling := math.Min(availableCooling, maxCoolingCapacity) * bodySurface

	// Net heat accumulation
	netHeatLoad := math.Max(0, totalHeatLoad-effectiveCooling)

	// Calculate core temperature
	timeHours := exposureDuration / minutesToHours
	heatAccumulated := netHeatLoad * timeHours * hoursToSeconds
	temperatureRise := heatAccumulated / (bodyMassDefault * heatCapacity)
	predictedCoreTemp := normalCoreTemp + temperatureRise

	// Clamp to physiological limits
	if predictedCoreTemp < minCoreTemp {
		predictedCoreTemp = minCoreTemp
	}
	if predictedCoreTemp > maxCoreTemp {
		predictedCoreTemp = maxCoreTemp
	}

	// Calculate maximum safe exposure time
	var maxExposure float64
	if netHeatLoad > 0 {
		allowedTempRise := criticalCoreTemp - normalCoreTemp
		allowedHeatAccumulation := allowedTempRise * bodyMassDefault * heatCapacity
		maxExposureHours := allowedHeatAccumulation / (netHeatLoad * hoursToSeconds)
		maxExposure = maxExposureHours * minutesToHours

		if maxExposure > maxExposureTime {
			maxExposure = maxExposureTime
		}
		if maxExposure < minExposureTime {
			maxExposure = minExposureTime
		}
	} else {
		maxExposure = maxExposureTime
	}

	// Calculate water loss rate
	baseWaterLossRate := baseWaterLoss
	metabolicWaterLossRate := (metabolicRate / metabolicRateBase) * metabolicWaterLoss
	environmentWaterLossRate := math.Max(0, environmentalIndex-normalCoreTemp) * environmentWaterLoss
	totalWaterLoss := baseWaterLossRate + metabolicWaterLossRate + environmentWaterLossRate

	// Adjust for humidity
	humidityFactor := 1.0 + (relativeHumidity/maxValidHumidity)*humidityWaterFactor
	totalWaterLoss *= humidityFactor

	// Determine heat strain level
	var strainLevel string
	switch {
	case predictedCoreTemp < lowStrainThreshold:
		strainLevel = "Low"
	case predictedCoreTemp < moderateStrainThreshold:
		strainLevel = "Moderate"
	case predictedCoreTemp < highStrainThreshold:
		strainLevel = "High"
	default:
		strainLevel = "Extreme"
	}

	return PHSResult{
		CoreTemperature: temp.Celsius(predictedCoreTemp),
		MaxExposureTime: maxExposure,
		WaterLossRate:   totalWaterLoss,
		HeatStrain:      strainLevel,
	}
}
