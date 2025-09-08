package unit

import "math"

const (
	// Temperature conversion constants.
	fahrenheitScale    = 1.8    // ratio between Celsius and Fahrenheit scales
	fahrenheitFreezing = 32.0   // 0°C in Fahrenheit
	kelvinOffset       = 273.15 // 0°C in Kelvin
)

var Multiple = 1000 //nolint:gochecknoglobals // Multiple is a test configuration variable used to control rounding precision

func FahrenheitToCelsius(f float64) float64 {
	return Round((f - fahrenheitFreezing) / fahrenheitScale)
}

func FahrenheitToKelvin(f float64) float64 {
	return Round(FahrenheitToCelsius(f) + kelvinOffset)
}
func CelsiusToFahrenheit(c float64) float64 {
	return Round(c*fahrenheitScale + fahrenheitFreezing)
}

func CelsiusToKelvin(c float64) float64 {
	return Round(c + kelvinOffset)
}

func KelvinToCelsius(k float64) float64 {
	return Round(k - kelvinOffset)
}

func KelvinToFahrenheit(k float64) float64 {
	return Round(CelsiusToFahrenheit(k - kelvinOffset))
}

func Round(input float64) float64 {
	return math.Round(input*float64(Multiple)) / float64(Multiple)
}
