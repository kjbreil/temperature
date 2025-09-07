package unit

import "math"

var Multiple = 1000 //nolint:gochecknoglobals // Multiple is a test configuration variable used to control rounding precision

func FahrenheitToCelsius(f float64) float64 {
	return Round((f - 32) / 1.8)
}

func FahrenheitToKelvin(f float64) float64 {
	return Round(FahrenheitToCelsius(f) + 273.15)
}
func CelsiusToFahrenheit(c float64) float64 {
	return Round(c*1.8 + 32)
}

func CelsiusToKelvin(c float64) float64 {
	return Round(c + 273.15)
}

func KelvinToCelsius(k float64) float64 {
	return Round(k - 273.15)
}

func KelvinToFahrenheit(k float64) float64 {
	return Round(CelsiusToFahrenheit(k - 273.15))
}

func Round(input float64) float64 {
	return math.Round(input*float64(Multiple)) / float64(Multiple)
}
