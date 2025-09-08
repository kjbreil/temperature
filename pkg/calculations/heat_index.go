package calculations

import (
	"math"

	"github.com/kjbreil/temperature/pkg/temp"
)

const (
	// Heat Index thresholds and coefficients (NOAA/NWS, Fahrenheit-based).
	hiNoEffectThresholdF   = 40.0
	hiSimpleBase           = 61.0
	hiSimpleTempOffsetF    = 68.0
	hiSimpleTempCoeff      = 1.2
	hiSimpleRhCoeff        = 0.094
	hiAverageWeight        = 0.5
	hiRegressionThresholdF = 79.0

	// Rothfusz regression coefficients.
	hiRegC0 = -42.379
	hiRegC1 = 2.04901523
	hiRegC2 = 10.14333127
	hiRegC3 = -0.22475541
	hiRegC4 = -0.00683783
	hiRegC5 = -0.05481717
	hiRegC6 = 0.00122874
	hiRegC7 = 0.00085282
	hiRegC8 = -0.00000199

	// Low humidity adjustment.
	hiLowRhThreshold = 13.0
	hiLowRhTempMinF  = 80.0
	hiLowRhTempMaxF  = 112.0
	hiLowRhCoeff     = 0.25
	hiLowRhSqrtBase  = 17.0
	hiLowRhTempBaseF = 95.0
	hiLowRhSqrtMult  = 0.05882

	// High humidity adjustment.
	hiHighRhThreshold = 85.0
	hiHighRhTempMinF  = 80.0
	hiHighRhTempMaxF  = 87.0
	hiHighRhCoeffA    = 0.1
	hiHighRhCoeffB    = 0.2

	// Blazejczyk Heat Index constants (Celsius-based).
	bhiBase      = -8.784695
	bhiT1        = 1.61139411
	bhiH1        = 2.338549
	bhiTH        = -0.14611605
	hiPowBase    = 10.0
	hiExpNeg2    = -2.0
	hiExpNeg3    = -3.0
	hiExpNeg4    = -4.0
	hiExpNeg6    = -6.0
	bhiT2Coeff   = -1.2308094
	bhiH2Coeff   = -1.6424828
	bhiT2HCoeff  = 2.211732
	bhiTH2Coeff  = 7.2546
	bhiT2H2Coeff = -3.582
)

// HeatIndex is the NOAA heat index based off Steadman's 1979 table
// Equations are from the source code for the US National Weather http://www.wpc.ncep.noaa.gov/html/heatindex.shtml
// More variations of equations to find Steadman's can be found at https://www.ncbi.nlm.nih.gov/pmc/articles/PMC3801457/#r39
// Currently uses the NWS Fahrenheit formula.
func HeatIndex(temperature temp.Temp, relativeHumidity float64) temp.Temp {
	heatIndex := temperature.Fahrenheit
	// Under 40 humidity has no effect on the Heat Index
	if heatIndex <= hiNoEffectThresholdF {
		return temperature
	}

	heatIndex = hiSimpleBase + ((temperature.Fahrenheit - hiSimpleTempOffsetF) * hiSimpleTempCoeff) + (relativeHumidity * hiSimpleRhCoeff)

	heatIndex = hiAverageWeight * (temperature.Fahrenheit + heatIndex)

	if heatIndex > hiRegressionThresholdF {
		heatIndex = hiRegC0 + hiRegC1*temperature.Fahrenheit
		heatIndex += hiRegC2 * relativeHumidity
		heatIndex -= hiRegC3 * temperature.Fahrenheit * relativeHumidity
		heatIndex -= hiRegC4 * temperature.Fahrenheit * temperature.Fahrenheit
		heatIndex -= hiRegC5 * relativeHumidity * relativeHumidity
		heatIndex += hiRegC6 * temperature.Fahrenheit * temperature.Fahrenheit * relativeHumidity
		heatIndex += hiRegC7 * temperature.Fahrenheit * relativeHumidity * relativeHumidity
		heatIndex -= hiRegC8 * temperature.Fahrenheit * temperature.Fahrenheit * relativeHumidity * relativeHumidity

		if relativeHumidity < hiLowRhThreshold && temperature.Fahrenheit >= hiLowRhTempMinF &&
			temperature.Fahrenheit <= hiLowRhTempMaxF {
			heatIndex -= ((hiLowRhThreshold - relativeHumidity) * hiLowRhCoeff) * math.Sqrt(
				(hiLowRhSqrtBase-math.Abs(temperature.Fahrenheit-hiLowRhTempBaseF))*hiLowRhSqrtMult,
			)
		} else if relativeHumidity > hiHighRhThreshold && temperature.Fahrenheit >= hiHighRhTempMinF && temperature.Fahrenheit <= hiHighRhTempMaxF {
			heatIndex += ((relativeHumidity - hiHighRhThreshold) * hiHighRhCoeffA) * ((hiHighRhTempMaxF - temperature.Fahrenheit) * hiHighRhCoeffB)
		}
	}

	return temp.Fahrenheit(heatIndex)
}

// BlazejczykHeatIndex is an equation based from Steadman's 1979 table From Blazejczyk et al. 2012a.
func BlazejczykHeatIndex(temperature temp.Temp, relativeHumidity float64) temp.Temp {
	hi := bhiBase + bhiT1*temperature.Celsius + bhiH1*relativeHumidity + bhiTH*temperature.Celsius*relativeHumidity
	hi += bhiT2Coeff*math.Pow(
		hiPowBase,
		hiExpNeg2,
	)*temperature.Celsius*temperature.Celsius + bhiH2Coeff*math.Pow(
		hiPowBase,
		hiExpNeg2,
	)*relativeHumidity*relativeHumidity
	hi += bhiT2HCoeff*math.Pow(
		hiPowBase,
		hiExpNeg3,
	)*temperature.Celsius*temperature.Celsius*relativeHumidity + bhiTH2Coeff*math.Pow(
		hiPowBase,
		hiExpNeg4,
	)*temperature.Celsius*relativeHumidity*relativeHumidity
	hi += bhiT2H2Coeff * math.Pow(
		hiPowBase,
		hiExpNeg6,
	) * temperature.Celsius * temperature.Celsius * relativeHumidity * relativeHumidity

	return temp.Celsius(hi)
}
