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
// If airspeed is not set assumes still air
func ApparentTemperature(temperature temp.Temp, relativeHumidity, relativeAirSpeed float64) temp.Temp {
	// dividing Pressure of water vapor by 100 since the at equation requires pVap to be in hPa
	pVap := PressureVapor(temperature, relativeHumidity) / 100

	var at float64
	// if t.options.NetRadiationAbsorbed != nil {
	// 	at = t.Temperature.Celsius + 0.348*pVap - 0.7*+0.7**t.options.NetRadiationAbsorbed/(relativeAirSpeed+10) - 4.25
	// } else {
	at = temperature.Celsius + 0.33*pVap - 0.7*relativeAirSpeed - 4.00
	// }
	return temp.Celsius(at)
}

// PressureVapor partial pressure of water vapor in moist air
// If humidity has not been set assumes a 50% humidity
func PressureVapor(temperature temp.Temp, relativeHumidity float64) float64 {
	return relativeHumidity / 100 * PressureSaturation(temperature)
}

func PressureSaturation(temperature temp.Temp) float64 {
	unroundedKelvin := temperature.Celsius + 273.15
	c1 := -5674.5359
	c2 := 6.3925247
	c3 := -0.9677843 * math.Pow(10, -2)
	c4 := 0.62215701 * math.Pow(10, -6)
	c5 := 0.20747825 * math.Pow(10, -8)
	c6 := -0.9484024 * math.Pow(10, -12)
	c7 := 4.1635019
	c8 := -5800.2206
	c9 := 1.391499321
	c10 := -0.048640239
	c11 := 0.41764768 * math.Pow(10, -4)
	c12 := -0.14452093 * math.Pow(10, -7)
	c13 := 6.5459673

	preExp := c8/unroundedKelvin + c9 + unroundedKelvin*(c10+unroundedKelvin*(c11+unroundedKelvin*c12)) + c13*math.Log(unroundedKelvin)
	pascals := math.Exp(preExp)
	if unroundedKelvin < 273.15 {
		pascals = math.Exp(c1/unroundedKelvin + c2 + unroundedKelvin*(c3+unroundedKelvin*(c4+temperature.Kelvin*(c5+c6*unroundedKelvin))) + c7*math.Log(unroundedKelvin))
	}

	return unit.Round(pascals)
}

// Humidex Calculates the humidex (short for "humidity index"). It has been  developed by the Canadian Meteorological
// service. It was introduced in 1965 and then it was revised by Masterson and Richardson (1979). . It aims  to
// describe how hot, humid weather is felt by the average person. The Humidex differs from the heat index in being
// related to the dew point rather than relative humidity.
func Humidex(temperature temp.Temp, relativeHumidity float64) temp.Temp {
	hd := temperature.Celsius + float64(5)/float64(9)*(6.112*math.Pow(10, 7.5*float64(temperature.Celsius)/(237.7+float64(temperature.Celsius)))*relativeHumidity/float64(100)-10)
	return temp.Celsius(hd)
}

// Net calculates the Normal Effective Temperature from Missenard (1993) equation.
func Net(temperature temp.Temp, relativeHumidity float64) temp.Temp {
	v := 0.0
	frac := 1.0 / (1.76 + 1.4*math.Pow(v, 0.75))
	n := unit.Round(37 - (37-temperature.Celsius)/(0.68-0.0014*relativeHumidity+frac) - 0.29*temperature.Celsius*(1-0.01*relativeHumidity))
	return temp.Celsius(n)
}
