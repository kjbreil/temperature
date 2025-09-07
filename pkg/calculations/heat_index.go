package calculations

import (
	"math"

	"github.com/kjbreil/temperature/pkg/temp"
)

// HeatIndex is the NOAA heat index based off Steadman's 1979 table
// Equations are from the source code for the US National Weather http://www.wpc.ncep.noaa.gov/html/heatindex.shtml
// More variations of equations to find Steadman's can be found at https://www.ncbi.nlm.nih.gov/pmc/articles/PMC3801457/#r39
// Currently uses the NWS Fahrenheit formula.
func HeatIndex(temperature temp.Temp, relativeHumidity float64) temp.Temp {
	heatIndex := temperature.Fahrenheit
	// Under 40 humidity has no effect on the Heat Index
	if heatIndex <= 40.0 {
		return temperature
	}

	heatIndex = 61.0 + ((temperature.Fahrenheit - 68.0) * 1.2) + (relativeHumidity * 0.094)

	heatIndex = 0.5 * (temperature.Fahrenheit + heatIndex)

	if heatIndex > 79 {
		heatIndex = -42.379 + 2.04901523*temperature.Fahrenheit
		heatIndex += 10.14333127 * relativeHumidity
		heatIndex -= 0.22475541 * temperature.Fahrenheit * relativeHumidity
		heatIndex -= 0.00683783 * temperature.Fahrenheit * temperature.Fahrenheit
		heatIndex -= 0.05481717 * relativeHumidity * relativeHumidity
		heatIndex += 0.00122874 * temperature.Fahrenheit * temperature.Fahrenheit * relativeHumidity
		heatIndex += 0.00085282 * temperature.Fahrenheit * relativeHumidity * relativeHumidity
		heatIndex -= 0.00000199 * temperature.Fahrenheit * temperature.Fahrenheit * relativeHumidity * relativeHumidity

		if relativeHumidity < 13 && temperature.Fahrenheit >= 80 && temperature.Fahrenheit <= 112 {
			heatIndex -= ((13 - relativeHumidity) * 0.25) * math.Sqrt((17-math.Abs(temperature.Fahrenheit-95))*0.05882)
		} else if relativeHumidity > 85 && temperature.Fahrenheit >= 80 && temperature.Fahrenheit <= 87 {
			heatIndex += ((relativeHumidity - 85) * 0.1) * ((87 - temperature.Fahrenheit) * 0.2)
		}
	}

	return temp.Fahrenheit(heatIndex)
}

// BlazejczykHeatIndex is an equation based from Steadman's 1979 table From Blazejczyk et al. 2012a.
func BlazejczykHeatIndex(temperature temp.Temp, relativeHumidity float64) temp.Temp {
	hi := -8.784695 + 1.61139411*temperature.Celsius + 2.338549*relativeHumidity - 0.14611605*temperature.Celsius*relativeHumidity
	hi += -1.2308094*math.Pow(
		10,
		-2,
	)*temperature.Celsius*temperature.Celsius - 1.6424828*math.Pow(
		10,
		-2,
	)*relativeHumidity*relativeHumidity
	hi += 2.211732*math.Pow(
		10,
		-3,
	)*temperature.Celsius*temperature.Celsius*relativeHumidity + 7.2546*math.Pow(
		10,
		-4,
	)*temperature.Celsius*relativeHumidity*relativeHumidity
	hi += -3.582 * math.Pow(10, -6) * temperature.Celsius * temperature.Celsius * relativeHumidity * relativeHumidity

	return temp.Celsius(hi)
}
