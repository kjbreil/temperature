package calculations

import (
	"math"

	"github.com/kjbreil/temperature/pkg/temp"
)

// Work capacity calculation constants.
const (
	// WBGT comfort zones for work capacity assessment.
	wbgtComfortable = 21.0 // °C - comfortable working conditions
	wbgtModerate    = 26.0 // °C - moderate heat stress
	wbgtHigh        = 32.0 // °C - high heat stress
	wbgtExtreme     = 35.0 // °C - extreme heat stress

	// Work capacity adjustment factors.
	minWorkCapacity = 0.0   // Minimum work capacity (0%)
	maxWorkCapacity = 100.0 // Maximum work capacity (100%)

	// NIOSH recommended action limits (WBGT °C).
	nioshLightWork    = 30.0 // Light work WBGT limit
	nioshModerateWork = 26.7 // Moderate work WBGT limit
	nioshHeavyWork    = 25.0 // Heavy work WBGT limit

	// ISO work capacity thresholds.
	isoReference = 28.0 // ISO reference WBGT for 100% capacity

	// WBGT calculation coefficients.
	wbgtWetBulbCoeff = 0.7 // Wet bulb temperature coefficient
	wbgtGlobeCoeff   = 0.2 // Globe temperature coefficient
	wbgtDryBulbCoeff = 0.1 // Dry bulb temperature coefficient

	// Wet bulb approximation constants.
	wetBulbDivisor = 5.0 // Humidity effect divisor

	// Solar radiation scaling constants.
	solarRadiationBase = 800.0 // Base solar radiation for scaling
	solarEffectGeneral = 5.0   // Solar effect multiplier for general capacity
	solarEffectISO     = 4.0   // Solar effect multiplier for ISO capacity
	solarEffectNIOSH   = 3.5   // Solar effect multiplier for NIOSH capacity

	// Exponential decay constant for ISO model.
	isoDecayConstant = 4.0 // Decay constant in °C

	// NIOSH capacity reduction thresholds.
	nioshThreshold1 = 2.0  // First reduction threshold
	nioshThreshold2 = 4.0  // Second reduction threshold
	nioshThreshold3 = 6.0  // Third reduction threshold
	nioshCapacity1  = 75.0 // First reduced capacity
	nioshCapacity2  = 50.0 // Second reduced capacity
	nioshCapacity3  = 25.0 // Third reduced capacity
)

// WorkCapacityGeneral calculates general work capacity based on environmental conditions.
// This is a simplified model based on WBGT-like assessment combining temperature,
// humidity, and solar radiation effects on work performance.
//
// Parameters:
//   - temperature: ambient air temperature
//   - relativeHumidity: relative humidity as percentage (0-100%)
//   - solarRadiation: global solar radiation in W/m²
//
// Returns work capacity as percentage (0-100%).
func WorkCapacityGeneral(temperature temp.Temp, relativeHumidity, solarRadiation float64) float64 {
	// Input validation
	if relativeHumidity < 0.0 {
		relativeHumidity = 0.0
	}
	if relativeHumidity > maxWorkCapacity {
		relativeHumidity = 100.0
	}
	if solarRadiation < 0.0 {
		solarRadiation = 0.0
	}

	// Calculate a WBGT-like index combining temperature, humidity, and solar effects
	tempCelsius := temperature.Celsius

	// Simplified WBGT approximation
	// WBGT ≈ 0.7*Tw + 0.2*Tg + 0.1*Ta
	// For simplification, we estimate wet bulb temperature from dry bulb and RH
	// and globe temperature from air temperature and solar radiation

	// Approximate wet bulb temperature using Magnus formula components
	wetBulbApprox := tempCelsius - ((maxWorkCapacity - relativeHumidity) / wetBulbDivisor)

	// Approximate globe temperature effect from solar radiation
	solarEffect := solarRadiation / solarRadiationBase * solarEffectGeneral
	globeTempApprox := tempCelsius + solarEffect

	// Calculate WBGT-like index
	wbgtIndex := wbgtWetBulbCoeff*wetBulbApprox + wbgtGlobeCoeff*globeTempApprox + wbgtDryBulbCoeff*tempCelsius

	// Convert WBGT index to work capacity percentage
	var workCapacity float64

	switch {
	case wbgtIndex <= wbgtComfortable:
		workCapacity = maxWorkCapacity
	case wbgtIndex >= wbgtExtreme:
		workCapacity = minWorkCapacity
	default:
		// Linear interpolation between comfort and extreme zones
		capacityRange := maxWorkCapacity - minWorkCapacity
		tempRange := wbgtExtreme - wbgtComfortable
		reduction := (wbgtIndex - wbgtComfortable) / tempRange
		workCapacity = maxWorkCapacity - (reduction * capacityRange)
	}

	return math.Max(minWorkCapacity, math.Min(maxWorkCapacity, workCapacity))
}

// WorkCapacityISO calculates work capacity based on ISO heat stress guidelines.
// This implements a simplified version of ISO work capacity assessment.
//
// Parameters:
//   - temperature: ambient air temperature
//   - relativeHumidity: relative humidity as percentage (0-100%)
//   - solarRadiation: global solar radiation in W/m²
//
// Returns work capacity as percentage (0-100%).
func WorkCapacityISO(temperature temp.Temp, relativeHumidity, solarRadiation float64) float64 {
	// Input validation
	if relativeHumidity < 0.0 {
		relativeHumidity = 0.0
	}
	if relativeHumidity > maxWorkCapacity {
		relativeHumidity = 100.0
	}
	if solarRadiation < 0.0 {
		solarRadiation = 0.0
	}

	// Calculate WBGT-like index for ISO assessment
	tempCelsius := temperature.Celsius
	wetBulbApprox := tempCelsius - ((maxWorkCapacity - relativeHumidity) / wetBulbDivisor)
	solarEffect := solarRadiation / solarRadiationBase * solarEffectISO
	globeTempApprox := tempCelsius + solarEffect
	wbgtIndex := wbgtWetBulbCoeff*wetBulbApprox + wbgtGlobeCoeff*globeTempApprox + wbgtDryBulbCoeff*tempCelsius

	// ISO-based work capacity calculation
	// Uses reference temperature for 100% capacity with exponential decay
	var workCapacity float64

	if wbgtIndex <= isoReference {
		workCapacity = maxWorkCapacity
	} else {
		// Exponential decrease above reference temperature
		excessTemp := wbgtIndex - isoReference
		decayFactor := math.Exp(-excessTemp / isoDecayConstant)
		workCapacity = maxWorkCapacity * decayFactor
	}

	return math.Max(minWorkCapacity, math.Min(maxWorkCapacity, workCapacity))
}

// WorkCapacityNIOSH calculates work capacity based on NIOSH occupational guidelines.
// This implements work capacity limits for different activity levels.
//
// Parameters:
//   - temperature: ambient air temperature
//   - relativeHumidity: relative humidity as percentage (0-100%)
//   - solarRadiation: global solar radiation in W/m²
//   - workLoad: work intensity ("light", "moderate", "heavy")
//
// Returns work capacity as percentage (0-100%).
func WorkCapacityNIOSH(temperature temp.Temp, relativeHumidity, solarRadiation float64, workLoad string) float64 {
	// Input validation
	if relativeHumidity < 0.0 {
		relativeHumidity = 0.0
	}
	if relativeHumidity > maxWorkCapacity {
		relativeHumidity = 100.0
	}
	if solarRadiation < 0.0 {
		solarRadiation = 0.0
	}

	// Calculate WBGT-like index
	tempCelsius := temperature.Celsius
	wetBulbApprox := tempCelsius - ((maxWorkCapacity - relativeHumidity) / wetBulbDivisor)
	solarEffect := solarRadiation / solarRadiationBase * solarEffectNIOSH
	globeTempApprox := tempCelsius + solarEffect
	wbgtIndex := wbgtWetBulbCoeff*wetBulbApprox + wbgtGlobeCoeff*globeTempApprox + wbgtDryBulbCoeff*tempCelsius

	// Determine NIOSH threshold based on work load
	var threshold float64
	switch workLoad {
	case "light":
		threshold = nioshLightWork
	case "moderate":
		threshold = nioshModerateWork
	case "heavy":
		threshold = nioshHeavyWork
	default:
		threshold = nioshModerateWork // Default to moderate work
	}

	// Calculate work capacity based on NIOSH guidelines
	var workCapacity float64

	if wbgtIndex <= threshold {
		workCapacity = maxWorkCapacity
	} else {
		// Stepped reduction above threshold
		excessTemp := wbgtIndex - threshold
		switch {
		case excessTemp <= nioshThreshold1:
			workCapacity = nioshCapacity1
		case excessTemp <= nioshThreshold2:
			workCapacity = nioshCapacity2
		case excessTemp <= nioshThreshold3:
			workCapacity = nioshCapacity3
		default:
			workCapacity = minWorkCapacity
		}
	}

	return math.Max(minWorkCapacity, math.Min(maxWorkCapacity, workCapacity))
}
