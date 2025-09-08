package calculations

import (
	"math"
	"testing"

	"github.com/kjbreil/temperature/pkg/temp"
)

func TestWorkCapacityGeneral(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		solarRadiation   float64
		expectedRange    [2]float64 // [min, max] expected range
		description      string
	}{
		{
			name:             "Comfortable conditions - 22°C, 50% RH, 200 W/m²",
			temperature:      temp.Celsius(22.0),
			relativeHumidity: 50.0,
			solarRadiation:   200,
			expectedRange:    [2]float64{90.0, 100.0},
			description:      "Should provide high work capacity",
		},
		{
			name:             "Moderate heat stress - 28°C, 70% RH, 600 W/m²",
			temperature:      temp.Celsius(28.0),
			relativeHumidity: 70.0,
			solarRadiation:   600,
			expectedRange:    [2]float64{60.0, 90.0},
			description:      "Should provide moderate work capacity",
		},
		{
			name:             "High heat stress - 35°C, 80% RH, 1000 W/m²",
			temperature:      temp.Celsius(35.0),
			relativeHumidity: 80.0,
			solarRadiation:   1000,
			expectedRange:    [2]float64{10.0, 50.0},
			description:      "Should provide low work capacity",
		},
		{
			name:             "Extreme conditions - 40°C, 90% RH, 1200 W/m²",
			temperature:      temp.Celsius(40.0),
			relativeHumidity: 90.0,
			solarRadiation:   1200,
			expectedRange:    [2]float64{0.0, 20.0},
			description:      "Should provide minimal work capacity",
		},
		{
			name:             "Cool conditions - 15°C, 40% RH, 100 W/m²",
			temperature:      temp.Celsius(15.0),
			relativeHumidity: 40.0,
			solarRadiation:   100,
			expectedRange:    [2]float64{95.0, 100.0},
			description:      "Should provide maximum work capacity",
		},
		{
			name:             "No solar radiation - 25°C, 60% RH, 0 W/m²",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 60.0,
			solarRadiation:   0.0,
			expectedRange:    [2]float64{70.0, 100.0},
			description:      "Should handle no solar radiation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := WorkCapacityGeneral(tt.temperature, tt.relativeHumidity, tt.solarRadiation)

			// Check that result is within expected range
			if result < tt.expectedRange[0] || result > tt.expectedRange[1] {
				t.Errorf("WorkCapacityGeneral(%v, %v, %v) = %v%%, expected range [%v%%, %v%%]",
					tt.temperature.Celsius, tt.relativeHumidity, tt.solarRadiation,
					result, tt.expectedRange[0], tt.expectedRange[1])
			}

			// Result should be between 0 and 100
			if result < 0.0 || result > 100.0 {
				t.Errorf("WorkCapacityGeneral returned out of bounds value: %v%% (should be 0-100%%)", result)
			}

			// Result should be finite
			if math.IsNaN(result) || math.IsInf(result, 0) {
				t.Errorf("WorkCapacityGeneral returned non-finite result: %v", result)
			}
		})
	}
}

func TestWorkCapacityISO(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		solarRadiation   float64
		expectedRange    [2]float64
		description      string
	}{
		{
			name:             "ISO reference condition - 28°C, 50% RH, 400 W/m²",
			temperature:      temp.Celsius(28.0),
			relativeHumidity: 50.0,
			solarRadiation:   400,
			expectedRange:    [2]float64{85.0, 100.0},
			description:      "Near ISO reference should give high capacity",
		},
		{
			name:             "Above ISO reference - 32°C, 70% RH, 800 W/m²",
			temperature:      temp.Celsius(32.0),
			relativeHumidity: 70.0,
			solarRadiation:   800,
			expectedRange:    [2]float64{80.0, 95.0},
			description:      "Above reference should show exponential decay",
		},
		{
			name:             "Well above ISO reference - 38°C, 85% RH, 1000 W/m²",
			temperature:      temp.Celsius(38.0),
			relativeHumidity: 85.0,
			solarRadiation:   1000,
			expectedRange:    [2]float64{5.0, 25.0},
			description:      "Well above reference should show significant decay",
		},
		{
			name:             "Below ISO reference - 24°C, 40% RH, 200 W/m²",
			temperature:      temp.Celsius(24.0),
			relativeHumidity: 40.0,
			solarRadiation:   200,
			expectedRange:    [2]float64{95.0, 100.0},
			description:      "Below reference should give full capacity",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := WorkCapacityISO(tt.temperature, tt.relativeHumidity, tt.solarRadiation)

			// Check that result is within expected range
			if result < tt.expectedRange[0] || result > tt.expectedRange[1] {
				t.Errorf("WorkCapacityISO(%v, %v, %v) = %v%%, expected range [%v%%, %v%%]",
					tt.temperature.Celsius, tt.relativeHumidity, tt.solarRadiation,
					result, tt.expectedRange[0], tt.expectedRange[1])
			}

			// Result should be between 0 and 100
			if result < 0.0 || result > 100.0 {
				t.Errorf("WorkCapacityISO returned out of bounds value: %v%% (should be 0-100%%)", result)
			}

			// Result should be finite
			if math.IsNaN(result) || math.IsInf(result, 0) {
				t.Errorf("WorkCapacityISO returned non-finite result: %v", result)
			}
		})
	}
}

func TestWorkCapacityNIOSH(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		solarRadiation   float64
		workLoad         string
		expectedRange    [2]float64
		description      string
	}{
		{
			name:             "Light work - comfortable conditions",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 50.0,
			solarRadiation:   300,
			workLoad:         "light",
			expectedRange:    [2]float64{95.0, 100.0},
			description:      "Light work in comfortable conditions",
		},
		{
			name:             "Light work - at threshold",
			temperature:      temp.Celsius(30.0),
			relativeHumidity: 60.0,
			solarRadiation:   500,
			workLoad:         "light",
			expectedRange:    [2]float64{75.0, 100.0},
			description:      "Light work near NIOSH threshold",
		},
		{
			name:             "Moderate work - comfortable conditions",
			temperature:      temp.Celsius(24.0),
			relativeHumidity: 50.0,
			solarRadiation:   300,
			workLoad:         "moderate",
			expectedRange:    [2]float64{95.0, 100.0},
			description:      "Moderate work in comfortable conditions",
		},
		{
			name:             "Moderate work - above threshold",
			temperature:      temp.Celsius(30.0),
			relativeHumidity: 70.0,
			solarRadiation:   600,
			workLoad:         "moderate",
			expectedRange:    [2]float64{90.0, 100.0},
			description:      "Moderate work above NIOSH threshold",
		},
		{
			name:             "Heavy work - comfortable conditions",
			temperature:      temp.Celsius(22.0),
			relativeHumidity: 45.0,
			solarRadiation:   200,
			workLoad:         "heavy",
			expectedRange:    [2]float64{95.0, 100.0},
			description:      "Heavy work in comfortable conditions",
		},
		{
			name:             "Heavy work - above threshold",
			temperature:      temp.Celsius(28.0),
			relativeHumidity: 75.0,
			solarRadiation:   700,
			workLoad:         "heavy",
			expectedRange:    [2]float64{25.0, 75.0},
			description:      "Heavy work above NIOSH threshold",
		},
		{
			name:             "Invalid work load - defaults to moderate",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 60.0,
			solarRadiation:   400,
			workLoad:         "invalid",
			expectedRange:    [2]float64{75.0, 100.0},
			description:      "Invalid work load should default to moderate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := WorkCapacityNIOSH(tt.temperature, tt.relativeHumidity, tt.solarRadiation, tt.workLoad)

			// Check that result is within expected range
			if result < tt.expectedRange[0] || result > tt.expectedRange[1] {
				t.Errorf("WorkCapacityNIOSH(%v, %v, %v, %s) = %v%%, expected range [%v%%, %v%%]",
					tt.temperature.Celsius, tt.relativeHumidity, tt.solarRadiation, tt.workLoad,
					result, tt.expectedRange[0], tt.expectedRange[1])
			}

			// Result should be between 0 and 100
			if result < 0.0 || result > 100.0 {
				t.Errorf("WorkCapacityNIOSH returned out of bounds value: %v%% (should be 0-100%%)", result)
			}

			// Result should be finite
			if math.IsNaN(result) || math.IsInf(result, 0) {
				t.Errorf("WorkCapacityNIOSH returned non-finite result: %v", result)
			}
		})
	}
}

func TestWorkCapacityInputValidation(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		solarRadiation   float64
		description      string
	}{
		{
			name:             "Negative humidity clamped to 0",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: -10.0,
			solarRadiation:   500,
			description:      "Negative humidity should be clamped to 0%",
		},
		{
			name:             "High humidity clamped to 100",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 150.0,
			solarRadiation:   500,
			description:      "Humidity >100% should be clamped to 100%",
		},
		{
			name:             "Negative solar radiation clamped to 0",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 50.0,
			solarRadiation:   -100,
			description:      "Negative solar radiation should be clamped to 0",
		},
		{
			name:             "Zero values",
			temperature:      temp.Celsius(0.0),
			relativeHumidity: 0.0,
			solarRadiation:   0.0,
			description:      "All zero inputs should work",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test all three functions with validation inputs
			resultGeneral := WorkCapacityGeneral(tt.temperature, tt.relativeHumidity, tt.solarRadiation)
			resultISO := WorkCapacityISO(tt.temperature, tt.relativeHumidity, tt.solarRadiation)
			resultNIOSH := WorkCapacityNIOSH(tt.temperature, tt.relativeHumidity, tt.solarRadiation, "moderate")

			// All results should be finite numbers
			results := []struct {
				name   string
				result float64
			}{
				{"General", resultGeneral},
				{"ISO", resultISO},
				{"NIOSH", resultNIOSH},
			}

			for _, r := range results {
				if math.IsNaN(r.result) || math.IsInf(r.result, 0) {
					t.Errorf("WorkCapacity%s(%v, %v, %v) returned non-finite result: %v",
						r.name, tt.temperature.Celsius, tt.relativeHumidity, tt.solarRadiation, r.result)
				}

				// Results should be between 0 and 100
				if r.result < 0.0 || r.result > 100.0 {
					t.Errorf("WorkCapacity%s returned out of bounds value: %v%% (should be 0-100%%)",
						r.name, r.result)
				}
			}
		})
	}
}

func TestWorkCapacityTemperatureUnits(t *testing.T) {
	tests := []struct {
		name        string
		temperature temp.Temp
		description string
	}{
		{
			name:        "Celsius input",
			temperature: temp.Celsius(25.0),
			description: "Should handle Celsius input correctly",
		},
		{
			name:        "Fahrenheit input",
			temperature: temp.Fahrenheit(77.0), // 25°C
			description: "Should handle Fahrenheit input correctly",
		},
		{
			name:        "Kelvin input",
			temperature: temp.Kelvin(298.15), // 25°C
			description: "Should handle Kelvin input correctly",
		},
	}

	relativeHumidity := 60.0
	solarRadiation := 500.0

	// All should produce very similar results since they represent the same temperature
	var generalResults []float64
	var isoResults []float64
	var nioshResults []float64

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generalResult := WorkCapacityGeneral(tt.temperature, relativeHumidity, solarRadiation)
			isoResult := WorkCapacityISO(tt.temperature, relativeHumidity, solarRadiation)
			nioshResult := WorkCapacityNIOSH(tt.temperature, relativeHumidity, solarRadiation, "moderate")

			generalResults = append(generalResults, generalResult)
			isoResults = append(isoResults, isoResult)
			nioshResults = append(nioshResults, nioshResult)

			// Results should be finite
			if math.IsNaN(generalResult) || math.IsInf(generalResult, 0) {
				t.Errorf("WorkCapacityGeneral with %s input returned non-finite result: %v",
					tt.name, generalResult)
			}
			if math.IsNaN(isoResult) || math.IsInf(isoResult, 0) {
				t.Errorf("WorkCapacityISO with %s input returned non-finite result: %v",
					tt.name, isoResult)
			}
			if math.IsNaN(nioshResult) || math.IsInf(nioshResult, 0) {
				t.Errorf("WorkCapacityNIOSH with %s input returned non-finite result: %v",
					tt.name, nioshResult)
			}
		})
	}

	// Check that all results are very close (within 0.5% for each function)
	tolerance := 0.5
	checkResults := []struct {
		name    string
		results []float64
	}{
		{"General", generalResults},
		{"ISO", isoResults},
		{"NIOSH", nioshResults},
	}

	for _, cr := range checkResults {
		if len(cr.results) > 1 {
			for i := 1; i < len(cr.results); i++ {
				if math.Abs(cr.results[0]-cr.results[i]) > tolerance {
					t.Errorf("WorkCapacity%s results differ between temperature units: %v vs %v (diff: %v)",
						cr.name, cr.results[0], cr.results[i], math.Abs(cr.results[0]-cr.results[i]))
				}
			}
		}
	}
}

func BenchmarkWorkCapacityGeneral(b *testing.B) {
	temperature := temp.Celsius(30.0)
	relativeHumidity := 70.0
	solarRadiation := 600.0

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		WorkCapacityGeneral(temperature, relativeHumidity, solarRadiation)
	}
}

func BenchmarkWorkCapacityISO(b *testing.B) {
	temperature := temp.Celsius(30.0)
	relativeHumidity := 70.0
	solarRadiation := 600.0

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		WorkCapacityISO(temperature, relativeHumidity, solarRadiation)
	}
}

func BenchmarkWorkCapacityNIOSH(b *testing.B) {
	temperature := temp.Celsius(30.0)
	relativeHumidity := 70.0
	solarRadiation := 600.0
	workLoad := "moderate"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		WorkCapacityNIOSH(temperature, relativeHumidity, solarRadiation, workLoad)
	}
}
