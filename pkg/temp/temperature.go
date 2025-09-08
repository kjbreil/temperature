package temp

import (
	"math"

	"github.com/kjbreil/temperature/pkg/unit"
)

const (
	// Kelvin offset and power base for calculations.
	kelvinOffset      = 273.15
	powerBase         = 10.0
	maxKelvinExponent = 32.0

	// Exponents used in pressure saturation powers of 10.
	powNegTwo    = -2.0
	powNegFour   = -4.0
	powNegSix    = -6.0
	powNegSeven  = -7.0
	powNegEight  = -8.0
	powNegTwelve = -12.0

	// Pressure saturation constants.
	psCoeff1  = -5674.5359
	psCoeff2  = 6.3925247
	psCoeff3  = -0.9677843
	psCoeff4  = 0.62215701
	psCoeff5  = 0.20747825
	psCoeff6  = -0.9484024
	psCoeff7  = 4.1635019
	psCoeff8  = -5800.2206
	psCoeff9  = 1.391499321
	psCoeff10 = -0.048640239
	psCoeff11 = 0.41764768
	psCoeff12 = -0.14452093
	psCoeff13 = 6.5459673
)

type Temp struct {
	Celsius    float64
	Fahrenheit float64
	Kelvin     float64
}

func Fahrenheit(f float64) Temp {
	return Temp{
		Fahrenheit: unit.Round(f),
		Celsius:    unit.FahrenheitToCelsius(f),
		Kelvin:     unit.FahrenheitToKelvin(f),
	}
}

func Celsius(c float64) Temp {
	return Temp{
		Fahrenheit: unit.CelsiusToFahrenheit(c),
		Celsius:    unit.Round(c),
		Kelvin:     unit.CelsiusToKelvin(c),
	}
}

func Kelvin(k float64) Temp {
	return Temp{
		Fahrenheit: unit.KelvinToFahrenheit(k),
		Celsius:    unit.KelvinToCelsius(k),
		Kelvin:     unit.Round(k),
	}
}

func MinTemperature() Temp {
	return Kelvin(0)
}

func MaxTemperature() Temp {
	return Kelvin(math.Pow(powerBase, maxKelvinExponent))
}

func (t Temp) LessThan(c Temp) bool {
	return t.Kelvin < c.Kelvin
}

func (t Temp) GreaterThan(c Temp) bool {
	return t.Kelvin > c.Kelvin
}

// PressureSaturation calculates vapour pressure of water at different temperatures
// Requires the air temperature only.
func (t Temp) PressureSaturation() float64 {
	unroundedKelvin := t.Celsius + kelvinOffset
	c1 := psCoeff1
	c2 := psCoeff2
	c3 := psCoeff3 * math.Pow(powerBase, powNegTwo)
	c4 := psCoeff4 * math.Pow(powerBase, powNegSix)
	c5 := psCoeff5 * math.Pow(powerBase, powNegEight)
	c6 := psCoeff6 * math.Pow(powerBase, powNegTwelve)
	c7 := psCoeff7
	c8 := psCoeff8
	c9 := psCoeff9
	c10 := psCoeff10
	c11 := psCoeff11 * math.Pow(powerBase, powNegFour)
	c12 := psCoeff12 * math.Pow(powerBase, powNegSeven)
	c13 := psCoeff13

	preExp := c8/unroundedKelvin + c9 + unroundedKelvin*(c10+unroundedKelvin*(c11+unroundedKelvin*c12)) + c13*math.Log(
		unroundedKelvin,
	)
	pascals := math.Exp(preExp)
	if unroundedKelvin < kelvinOffset {
		pascals = math.Exp(
			c1/unroundedKelvin + c2 + unroundedKelvin*(c3+unroundedKelvin*(c4+t.Kelvin*(c5+c6*unroundedKelvin))) + c7*math.Log(
				unroundedKelvin,
			),
		)
	}

	return unit.Round(pascals)
}
