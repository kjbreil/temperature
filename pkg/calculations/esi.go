package calculations

import (
	"github.com/kjbreil/temperature/pkg/temp"
)

// ESI formula constants based on Moran et al. research.
const (
	esiTempCoeff     = 0.63   // Temperature coefficient
	esiHumidityCoeff = -0.03  // Relative humidity coefficient (negative)
	esiSolarCoeff    = 0.002  // Solar radiation coefficient
	esiTempHumCoeff  = 0.0054 // Temperature × humidity interaction coefficient
	esiSolarDenom    = -0.073 // Solar radiation denominator coefficient (negative)
	esiSolarOffset   = 0.1    // Solar radiation offset in denominator
	maxHumidity      = 100.0  // Maximum relative humidity percentage
)

// ESI calculates the Environmental Stress Index.
// ESI is a heat stress assessment tool that combines ambient temperature,
// relative humidity, and solar radiation into a single index.
//
// The ESI formula: ESI = 0.63*Ta - 0.03*RH + 0.002*SR + 0.0054*(Ta*RH) - 0.073/(0.1+SR)
// Where:
//   - Ta = ambient temperature (°C)
//   - RH = relative humidity (%)
//   - SR = solar radiation (W/m²)
//
// Parameters:
//   - temperature: ambient air temperature
//   - relativeHumidity: relative humidity as percentage (0-100%)
//   - solarRadiation: global solar radiation in W/m²
//
// Returns the Environmental Stress Index as a temperature value.
func ESI(temperature temp.Temp, relativeHumidity, solarRadiation float64) temp.Temp {
	// Input validation
	if relativeHumidity < 0.0 {
		relativeHumidity = 0.0
	}
	if relativeHumidity > maxHumidity {
		relativeHumidity = maxHumidity
	}
	if solarRadiation < 0.0 {
		solarRadiation = 0.0
	}

	tempCelsius := temperature.Celsius

	// ESI calculation using the refined formula
	esi := esiTempCoeff*tempCelsius +
		esiHumidityCoeff*relativeHumidity +
		esiSolarCoeff*solarRadiation +
		esiTempHumCoeff*(tempCelsius*relativeHumidity) +
		esiSolarDenom/(esiSolarOffset+solarRadiation)

	return temp.Celsius(esi)
}
