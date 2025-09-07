package calculations

import (
	"math"

	"github.com/kjbreil/temperature/pkg/temp"
	"github.com/kjbreil/temperature/pkg/unit"
)

// ApparentTemperature is from the Australian Bureau of Meteorology
// wind velocity is taken into account but for indoor 0.0 fits well
// Closely matches Steadman 1994 and works well for indoor temperatures
// http://www.bom.gov.au/info/thermal_stress/
// If airspeed is not set assumes still air.
// Mathematical constants for apparent temperature calculations.
const (
	powerBase              = 10.0
	powerExponentNegTwo    = -2
	powerExponentNegSix    = -6
	powerExponentNegEight  = -8
	powerExponentNegTwelve = -12
	powerExponentNegFour   = -4
	powerExponentNegSeven  = -7
	windSpeedExponent      = 0.75
	temperatureDifference  = 5.0
	temperatureDifference2 = 9.0
	humidityDivisor        = 100.0
	vaporPressureBase      = 10.0
	fractionCoeff1         = 1.76
	fractionCoeff2         = 1.4
	kelvinOffset           = 273.15
	humidexVaporBase       = 6.112
	humidexTempCoeff       = 7.5
	humidexTempOffset      = 237.7
	humidexVaporOffset     = 10.0
	netBodyTemp            = 37.0
	netHumidityCoeff1      = 0.68
	netHumidityCoeff2      = 0.0014
	netTempCoeff1          = 0.29
	netHumidityCoeff3      = 0.01
	apparentTempCoeff1     = 0.33
	apparentTempCoeff2     = 0.7
	apparentTempOffset     = 4.00
	// Pressure saturation constants.
	pressureCoeff1  = -5674.5359
	pressureCoeff2  = 6.3925247
	pressureCoeff3  = -0.9677843
	pressureCoeff4  = 0.62215701
	pressureCoeff5  = 0.20747825
	pressureCoeff6  = -0.9484024
	pressureCoeff7  = 4.1635019
	pressureCoeff8  = -5800.2206
	pressureCoeff9  = 1.391499321
	pressureCoeff10 = -0.048640239
	pressureCoeff11 = 0.41764768
	pressureCoeff12 = -0.14452093
	pressureCoeff13 = 6.5459673
)

func ApparentTemperature(temperature temp.Temp, relativeHumidity, relativeAirSpeed float64) temp.Temp {
	// dividing Pressure of water vapor by 100 since the at equation requires pVap to be in hPa
	pVap := PressureVapor(temperature, relativeHumidity) / humidityDivisor

	var at = temperature.Celsius + apparentTempCoeff1*pVap - apparentTempCoeff2*relativeAirSpeed - apparentTempOffset
	// }
	return temp.Celsius(at)
}

// PressureVapor partial pressure of water vapor in moist air
// If humidity has not been set assumes a 50% humidity.
func PressureVapor(temperature temp.Temp, relativeHumidity float64) float64 {
	return relativeHumidity / humidityDivisor * PressureSaturation(temperature)
}

func PressureSaturation(temperature temp.Temp) float64 {
	unroundedKelvin := temperature.Celsius + kelvinOffset
	c1 := pressureCoeff1
	c2 := pressureCoeff2
	c3 := pressureCoeff3 * math.Pow(powerBase, powerExponentNegTwo)
	c4 := pressureCoeff4 * math.Pow(powerBase, powerExponentNegSix)
	c5 := pressureCoeff5 * math.Pow(powerBase, powerExponentNegEight)
	c6 := pressureCoeff6 * math.Pow(powerBase, powerExponentNegTwelve)
	c7 := pressureCoeff7
	c8 := pressureCoeff8
	c9 := pressureCoeff9
	c10 := pressureCoeff10
	c11 := pressureCoeff11 * math.Pow(powerBase, powerExponentNegFour)
	c12 := pressureCoeff12 * math.Pow(powerBase, powerExponentNegSeven)
	c13 := pressureCoeff13

	preExp := c8/unroundedKelvin + c9 + unroundedKelvin*(c10+unroundedKelvin*(c11+unroundedKelvin*c12)) + c13*math.Log(
		unroundedKelvin,
	)
	pascals := math.Exp(preExp)
	if unroundedKelvin < kelvinOffset {
		pascals = math.Exp(
			c1/unroundedKelvin + c2 + unroundedKelvin*(c3+unroundedKelvin*(c4+temperature.Kelvin*(c5+c6*unroundedKelvin))) + c7*math.Log(
				unroundedKelvin,
			),
		)
	}

	return unit.Round(pascals)
}

// Humidex Calculates the humidex (short for "humidity index"). It has been  developed by the Canadian Meteorological
// service. It was introduced in 1965 and then it was revised by Masterson and Richardson (1979). . It aims  to
// describe how hot, humid weather is felt by the average person. The Humidex differs from the heat index in being
// related to the dew point rather than relative humidity.
func Humidex(temperature temp.Temp, relativeHumidity float64) temp.Temp {
	hd := temperature.Celsius + float64(
		temperatureDifference,
	)/float64(
		temperatureDifference2,
	)*(humidexVaporBase*math.Pow(vaporPressureBase, humidexTempCoeff*float64(temperature.Celsius)/(humidexTempOffset+float64(temperature.Celsius)))*relativeHumidity/humidityDivisor-humidexVaporOffset)
	return temp.Celsius(hd)
}

// Net calculates the Normal Effective Temperature from Missenard (1993) equation.
func Net(temperature temp.Temp, relativeHumidity float64) temp.Temp {
	v := 0.0
	frac := 1.0 / (fractionCoeff1 + fractionCoeff2*math.Pow(v, windSpeedExponent))
	n := unit.Round(
		netBodyTemp - (netBodyTemp-temperature.Celsius)/(netHumidityCoeff1-netHumidityCoeff2*relativeHumidity+frac) - netTempCoeff1*temperature.Celsius*(1-netHumidityCoeff3*relativeHumidity),
	)
	return temp.Celsius(n)
}
