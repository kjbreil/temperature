package calculations

import (
	"math"

	"github.com/kjbreil/temperature/pkg/temp"
)

func DewPoint(temperature temp.Temp, relativeHumidity float64) temp.Temp {
	// Validate input: relative humidity should be between 0 and 100
	if relativeHumidity <= 0 {
		relativeHumidity = 0.01 // Use minimum value to avoid log(0)
	}
	if relativeHumidity > 100 {
		relativeHumidity = 100
	}

	// Magnus-Tetens formula constants
	const b = 17.625
	const c = 243.04

	t := temperature.Celsius
	rh := relativeHumidity / 100.0

	// Calculate gamma
	gamma := math.Log(rh) + (b*t)/(c+t)

	// Calculate dew point using Magnus-Tetens formula
	dewPoint := (c * gamma) / (b - gamma)

	return temp.Celsius(dewPoint)
}
