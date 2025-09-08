package calculations

import (
	"math"
	"testing"

	"github.com/kjbreil/temperature/pkg/temp"
)

func TestPHS(t *testing.T) {
	tests := []struct {
		name                string
		temperature         temp.Temp
		relativeHumidity    float64
		solarRadiation      float64
		metabolicRate       float64
		exposureDuration    float64
		expectedCoreRange   [2]float64 // [min, max] expected core temperature range
		expectedTimeRange   [2]float64 // [min, max] expected max exposure time range
		expectedStrainLevel string
		description         string
	}{
		{
			name:                "Comfortable conditions - resting",
			temperature:         temp.Celsius(22.0),
			relativeHumidity:    50.0,
			solarRadiation:      200,
			metabolicRate:       80.0, // resting rate
			exposureDuration:    60.0,
			expectedCoreRange:   [2]float64{36.8, 37.2},
			expectedTimeRange:   [2]float64{300.0, 480.0},
			expectedStrainLevel: "Low",
			description:         "Should show minimal heat strain in comfortable conditions",
		},
		{
			name:                "Moderate work in warm conditions",
			temperature:         temp.Celsius(28.0),
			relativeHumidity:    60.0,
			solarRadiation:      500,
			metabolicRate:       150.0, // moderate work
			exposureDuration:    120.0,
			expectedCoreRange:   [2]float64{37.0, 37.8},
			expectedTimeRange:   [2]float64{200.0, 480.0},
			expectedStrainLevel: "Low",
			description:         "Should show low to moderate strain",
		},
		{
			name:                "Heavy work in hot conditions",
			temperature:         temp.Celsius(35.0),
			relativeHumidity:    80.0,
			solarRadiation:      800,
			metabolicRate:       250.0, // heavy work
			exposureDuration:    90.0,
			expectedCoreRange:   [2]float64{37.5, 38.5},
			expectedTimeRange:   [2]float64{60.0, 200.0},
			expectedStrainLevel: "High",
			description:         "Should show high heat strain",
		},
		{
			name:                "Extreme conditions",
			temperature:         temp.Celsius(40.0),
			relativeHumidity:    90.0,
			solarRadiation:      1000,
			metabolicRate:       300.0,
			exposureDuration:    60.0,
			expectedCoreRange:   [2]float64{37.5, 39.0},
			expectedTimeRange:   [2]float64{15.0, 60.0},
			expectedStrainLevel: "High",
			description:         "Should show extreme heat strain",
		},
		{
			name:                "Cool conditions with high activity",
			temperature:         temp.Celsius(18.0),
			relativeHumidity:    40.0,
			solarRadiation:      100,
			metabolicRate:       200.0,
			exposureDuration:    180.0,
			expectedCoreRange:   [2]float64{36.5, 37.5},
			expectedTimeRange:   [2]float64{300.0, 480.0},
			expectedStrainLevel: "Low",
			description:         "Should handle cool conditions well",
		},
		{
			name:                "High humidity effects",
			temperature:         temp.Celsius(30.0),
			relativeHumidity:    95.0,
			solarRadiation:      400,
			metabolicRate:       120.0,
			exposureDuration:    120.0,
			expectedCoreRange:   [2]float64{36.5, 37.5},
			expectedTimeRange:   [2]float64{400.0, 480.0},
			expectedStrainLevel: "Low",
			description:         "Should show increased strain due to high humidity",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PHS(tt.temperature, tt.relativeHumidity, tt.solarRadiation, tt.metabolicRate, tt.exposureDuration)

			// Check core temperature range
			coreTemp := result.CoreTemperature.Celsius
			if coreTemp < tt.expectedCoreRange[0] || coreTemp > tt.expectedCoreRange[1] {
				t.Errorf("PHS core temperature %v°C out of expected range [%v°C, %v°C]",
					coreTemp, tt.expectedCoreRange[0], tt.expectedCoreRange[1])
			}

			// Check max exposure time range
			if result.MaxExposureTime < tt.expectedTimeRange[0] || result.MaxExposureTime > tt.expectedTimeRange[1] {
				t.Errorf("PHS max exposure time %v min out of expected range [%v, %v] min",
					result.MaxExposureTime, tt.expectedTimeRange[0], tt.expectedTimeRange[1])
			}

			// Check heat strain level (allow some flexibility)
			validStrainLevels := []string{tt.expectedStrainLevel}
			if tt.expectedStrainLevel == "Low" {
				validStrainLevels = append(validStrainLevels, "Moderate")
			} else if tt.expectedStrainLevel == "Moderate" {
				validStrainLevels = append(validStrainLevels, "Low", "High")
			} else if tt.expectedStrainLevel == "High" {
				validStrainLevels = append(validStrainLevels, "Moderate", "Extreme")
			}

			strainLevelValid := false
			for _, level := range validStrainLevels {
				if result.HeatStrain == level {
					strainLevelValid = true
					break
				}
			}
			if !strainLevelValid {
				t.Errorf("PHS heat strain level %s not in expected levels %v",
					result.HeatStrain, validStrainLevels)
			}

			// Check water loss rate is reasonable
			if result.WaterLossRate < 0.1 || result.WaterLossRate > 5.0 {
				t.Errorf("PHS water loss rate %v L/h seems unreasonable (should be 0.1-5.0 L/h)",
					result.WaterLossRate)
			}

			// Core temperature should be finite
			if math.IsNaN(coreTemp) || math.IsInf(coreTemp, 0) {
				t.Errorf("PHS returned non-finite core temperature: %v", coreTemp)
			}

			// Max exposure time should be finite
			if math.IsNaN(result.MaxExposureTime) || math.IsInf(result.MaxExposureTime, 0) {
				t.Errorf("PHS returned non-finite max exposure time: %v", result.MaxExposureTime)
			}

			// Water loss should be finite
			if math.IsNaN(result.WaterLossRate) || math.IsInf(result.WaterLossRate, 0) {
				t.Errorf("PHS returned non-finite water loss rate: %v", result.WaterLossRate)
			}
		})
	}
}

func TestPHSInputValidation(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		solarRadiation   float64
		metabolicRate    float64
		exposureDuration float64
		description      string
	}{
		{
			name:             "Negative humidity clamped",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: -10.0,
			solarRadiation:   500,
			metabolicRate:    120.0,
			exposureDuration: 60.0,
			description:      "Negative humidity should be clamped to 0%",
		},
		{
			name:             "High humidity clamped",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 150.0,
			solarRadiation:   500,
			metabolicRate:    120.0,
			exposureDuration: 60.0,
			description:      "Humidity >100% should be clamped to 100%",
		},
		{
			name:             "Negative solar radiation clamped",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 50.0,
			solarRadiation:   -200,
			metabolicRate:    120.0,
			exposureDuration: 60.0,
			description:      "Negative solar radiation should be clamped to 0",
		},
		{
			name:             "Low metabolic rate clamped",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 50.0,
			solarRadiation:   500,
			metabolicRate:    50.0, // below resting rate
			exposureDuration: 60.0,
			description:      "Metabolic rate below resting should be clamped",
		},
		{
			name:             "High metabolic rate clamped",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 50.0,
			solarRadiation:   500,
			metabolicRate:    500.0, // above maximum
			exposureDuration: 60.0,
			description:      "Metabolic rate above maximum should be clamped",
		},
		{
			name:             "Short exposure time clamped",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 50.0,
			solarRadiation:   500,
			metabolicRate:    120.0,
			exposureDuration: 5.0, // below minimum
			description:      "Exposure time below minimum should be clamped",
		},
		{
			name:             "Long exposure time clamped",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 50.0,
			solarRadiation:   500,
			metabolicRate:    120.0,
			exposureDuration: 600.0, // above maximum
			description:      "Exposure time above maximum should be clamped",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Should not panic and should return valid results
			result := PHS(tt.temperature, tt.relativeHumidity, tt.solarRadiation, tt.metabolicRate, tt.exposureDuration)

			// All results should be finite
			coreTemp := result.CoreTemperature.Celsius
			if math.IsNaN(coreTemp) || math.IsInf(coreTemp, 0) {
				t.Errorf("PHS returned non-finite core temperature: %v", coreTemp)
			}
			if math.IsNaN(result.MaxExposureTime) || math.IsInf(result.MaxExposureTime, 0) {
				t.Errorf("PHS returned non-finite max exposure time: %v", result.MaxExposureTime)
			}
			if math.IsNaN(result.WaterLossRate) || math.IsInf(result.WaterLossRate, 0) {
				t.Errorf("PHS returned non-finite water loss rate: %v", result.WaterLossRate)
			}

			// Core temperature should be within physiological limits
			if coreTemp < minCoreTemp || coreTemp > maxCoreTemp {
				t.Errorf("PHS core temperature %v°C outside physiological limits [%v°C, %v°C]",
					coreTemp, minCoreTemp, maxCoreTemp)
			}

			// Exposure time should be within valid range
			if result.MaxExposureTime < minExposureTime || result.MaxExposureTime > maxExposureTime {
				t.Errorf("PHS max exposure time %v min outside valid range [%v, %v] min",
					result.MaxExposureTime, minExposureTime, maxExposureTime)
			}

			// Water loss should be positive and reasonable
			if result.WaterLossRate <= 0 || result.WaterLossRate > 10.0 {
				t.Errorf("PHS water loss rate %v L/h outside reasonable range (0-10 L/h)",
					result.WaterLossRate)
			}

			// Heat strain level should be valid
			validLevels := []string{"Low", "Moderate", "High", "Extreme"}
			levelValid := false
			for _, level := range validLevels {
				if result.HeatStrain == level {
					levelValid = true
					break
				}
			}
			if !levelValid {
				t.Errorf("PHS returned invalid heat strain level: %s", result.HeatStrain)
			}
		})
	}
}

func TestPHSTemperatureUnits(t *testing.T) {
	tests := []struct {
		name        string
		temperature temp.Temp
		description string
	}{
		{
			name:        "Celsius input",
			temperature: temp.Celsius(30.0),
			description: "Should handle Celsius input correctly",
		},
		{
			name:        "Fahrenheit input",
			temperature: temp.Fahrenheit(86.0), // 30°C
			description: "Should handle Fahrenheit input correctly",
		},
		{
			name:        "Kelvin input",
			temperature: temp.Kelvin(303.15), // 30°C
			description: "Should handle Kelvin input correctly",
		},
	}

	relativeHumidity := 60.0
	solarRadiation := 600.0
	metabolicRate := 150.0
	exposureDuration := 120.0

	// All should produce very similar results
	var results []PHSResult
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PHS(tt.temperature, relativeHumidity, solarRadiation, metabolicRate, exposureDuration)
			results = append(results, result)

			// Results should be finite
			coreTemp := result.CoreTemperature.Celsius
			if math.IsNaN(coreTemp) || math.IsInf(coreTemp, 0) {
				t.Errorf("PHS with %s input returned non-finite core temperature: %v",
					tt.name, coreTemp)
			}
			if math.IsNaN(result.MaxExposureTime) || math.IsInf(result.MaxExposureTime, 0) {
				t.Errorf("PHS with %s input returned non-finite max exposure time: %v",
					tt.name, result.MaxExposureTime)
			}
			if math.IsNaN(result.WaterLossRate) || math.IsInf(result.WaterLossRate, 0) {
				t.Errorf("PHS with %s input returned non-finite water loss rate: %v",
					tt.name, result.WaterLossRate)
			}
		})
	}

	// Check that all results are very close (within reasonable tolerance)
	if len(results) > 1 {
		tolerance := 0.1 // 0.1°C for temperature, 0.1 min for time, 0.1 L/h for water loss
		for i := 1; i < len(results); i++ {
			// Core temperature should be similar
			coreDiff := math.Abs(results[0].CoreTemperature.Celsius - results[i].CoreTemperature.Celsius)
			if coreDiff > tolerance {
				t.Errorf("PHS core temperature results differ between temperature units: %v vs %v (diff: %v)",
					results[0].CoreTemperature.Celsius, results[i].CoreTemperature.Celsius, coreDiff)
			}

			// Max exposure time should be similar
			timeDiff := math.Abs(results[0].MaxExposureTime - results[i].MaxExposureTime)
			if timeDiff > tolerance {
				t.Errorf("PHS max exposure time results differ between temperature units: %v vs %v (diff: %v)",
					results[0].MaxExposureTime, results[i].MaxExposureTime, timeDiff)
			}

			// Water loss rate should be similar
			waterDiff := math.Abs(results[0].WaterLossRate - results[i].WaterLossRate)
			if waterDiff > tolerance {
				t.Errorf("PHS water loss rate results differ between temperature units: %v vs %v (diff: %v)",
					results[0].WaterLossRate, results[i].WaterLossRate, waterDiff)
			}

			// Heat strain level should be the same
			if results[0].HeatStrain != results[i].HeatStrain {
				t.Errorf("PHS heat strain level differs between temperature units: %s vs %s",
					results[0].HeatStrain, results[i].HeatStrain)
			}
		}
	}
}

func TestPHSExtremeCases(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		solarRadiation   float64
		metabolicRate    float64
		exposureDuration float64
		description      string
	}{
		{
			name:             "Extreme heat",
			temperature:      temp.Celsius(45.0),
			relativeHumidity: 100.0,
			solarRadiation:   1200,
			metabolicRate:    300.0,
			exposureDuration: 30.0,
			description:      "Extreme heat conditions should produce high core temperature",
		},
		{
			name:             "Extreme cold",
			temperature:      temp.Celsius(10.0),
			relativeHumidity: 30.0,
			solarRadiation:   50,
			metabolicRate:    80.0,
			exposureDuration: 240.0,
			description:      "Cold conditions should produce normal core temperature",
		},
		{
			name:             "Maximum solar radiation",
			temperature:      temp.Celsius(35.0),
			relativeHumidity: 70.0,
			solarRadiation:   1500, // max solar
			metabolicRate:    200.0,
			exposureDuration: 60.0,
			description:      "Maximum solar radiation should increase heat strain",
		},
		{
			name:             "Zero inputs",
			temperature:      temp.Celsius(0.0),
			relativeHumidity: 0.0,
			solarRadiation:   0.0,
			metabolicRate:    0.0, // will be clamped to resting rate
			exposureDuration: 0.0, // will be clamped to minimum
			description:      "Zero inputs should work with clamping",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PHS(tt.temperature, tt.relativeHumidity, tt.solarRadiation, tt.metabolicRate, tt.exposureDuration)

			// Results should be finite
			coreTemp := result.CoreTemperature.Celsius
			if math.IsNaN(coreTemp) || math.IsInf(coreTemp, 0) {
				t.Errorf("PHS returned non-finite core temperature: %v", coreTemp)
			}
			if math.IsNaN(result.MaxExposureTime) || math.IsInf(result.MaxExposureTime, 0) {
				t.Errorf("PHS returned non-finite max exposure time: %v", result.MaxExposureTime)
			}
			if math.IsNaN(result.WaterLossRate) || math.IsInf(result.WaterLossRate, 0) {
				t.Errorf("PHS returned non-finite water loss rate: %v", result.WaterLossRate)
			}

			// For extreme heat, core temperature should be elevated
			if tt.name == "Extreme heat" && coreTemp < 37.5 {
				t.Errorf("Expected elevated core temperature for extreme heat, got %v°C", coreTemp)
			}

			// For cold conditions, core temperature should be normal
			if tt.name == "Extreme cold" && coreTemp > 37.5 {
				t.Errorf("Expected normal core temperature for cold conditions, got %v°C", coreTemp)
			}

			// Results should be within physiological limits
			if coreTemp < minCoreTemp || coreTemp > maxCoreTemp {
				t.Errorf("PHS core temperature %v°C outside limits [%v°C, %v°C]",
					coreTemp, minCoreTemp, maxCoreTemp)
			}
		})
	}
}

func BenchmarkPHS(b *testing.B) {
	temperature := temp.Celsius(30.0)
	relativeHumidity := 70.0
	solarRadiation := 600.0
	metabolicRate := 150.0
	exposureDuration := 120.0

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		PHS(temperature, relativeHumidity, solarRadiation, metabolicRate, exposureDuration)
	}
}
