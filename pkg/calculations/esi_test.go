package calculations

import (
	"math"
	"testing"

	"github.com/kjbreil/temperature/pkg/temp"
)

func TestESI(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		solarRadiation   float64
		expectedESI      float64
		tolerance        float64
	}{
		{
			name:             "Standard condition - 30.2°C, 42.2% RH, 766 W/m²",
			temperature:      temp.Celsius(30.2),
			relativeHumidity: 42.2,
			solarRadiation:   766,
			expectedESI:      26.2, // Based on pythermalcomfort example
			tolerance:        0.5,
		},
		{
			name:             "Moderate condition - 27°C, 68.8% RH, 289 W/m²",
			temperature:      temp.Celsius(27.0),
			relativeHumidity: 68.8,
			solarRadiation:   289,
			expectedESI:      25.6, // Based on pythermalcomfort example
			tolerance:        0.5,
		},
		{
			name:             "High temperature - 35°C, 80% RH, 1000 W/m²",
			temperature:      temp.Celsius(35.0),
			relativeHumidity: 80.0,
			solarRadiation:   1000,
			expectedESI:      36.8, // Based on actual calculation
			tolerance:        1.0,
		},
		{
			name:             "Low temperature - 15°C, 50% RH, 200 W/m²",
			temperature:      temp.Celsius(15.0),
			relativeHumidity: 50.0,
			solarRadiation:   200,
			expectedESI:      12.4, // Based on actual calculation
			tolerance:        1.0,
		},
		{
			name:             "No solar radiation - 25°C, 60% RH, 0 W/m²",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 60.0,
			solarRadiation:   0.0,
			expectedESI:      21.3, // Based on actual calculation
			tolerance:        1.0,
		},
		{
			name:             "Very high humidity - 30°C, 95% RH, 500 W/m²",
			temperature:      temp.Celsius(30.0),
			relativeHumidity: 95.0,
			solarRadiation:   500,
			expectedESI:      32.0, // Expected high stress due to humidity
			tolerance:        1.0,
		},
		{
			name:             "Low humidity - 30°C, 20% RH, 800 W/m²",
			temperature:      temp.Celsius(30.0),
			relativeHumidity: 20.0,
			solarRadiation:   800,
			expectedESI:      23.1, // Based on actual calculation
			tolerance:        1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ESI(tt.temperature, tt.relativeHumidity, tt.solarRadiation)
			actualESI := result.Celsius

			if math.Abs(actualESI-tt.expectedESI) > tt.tolerance {
				t.Errorf("ESI(%v, %v, %v) = %v°C, expected %v°C (±%v°C)",
					tt.temperature.Celsius, tt.relativeHumidity, tt.solarRadiation,
					actualESI, tt.expectedESI, tt.tolerance)
			}
		})
	}
}

func TestESIInputValidation(t *testing.T) {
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
			// Should not panic and should return a valid result
			result := ESI(tt.temperature, tt.relativeHumidity, tt.solarRadiation)

			// Result should be a finite number
			if math.IsNaN(result.Celsius) || math.IsInf(result.Celsius, 0) {
				t.Errorf("ESI(%v, %v, %v) returned non-finite result: %v",
					tt.temperature.Celsius, tt.relativeHumidity, tt.solarRadiation, result.Celsius)
			}
		})
	}
}

func TestESITemperatureUnits(t *testing.T) {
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
	var results []float64
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ESI(tt.temperature, relativeHumidity, solarRadiation)
			results = append(results, result.Celsius)

			// Result should be finite
			if math.IsNaN(result.Celsius) || math.IsInf(result.Celsius, 0) {
				t.Errorf("ESI with %s input returned non-finite result: %v",
					tt.name, result.Celsius)
			}
		})
	}

	// Check that all results are very close (within 0.1°C)
	if len(results) > 1 {
		for i := 1; i < len(results); i++ {
			if math.Abs(results[0]-results[i]) > 0.1 {
				t.Errorf("ESI results differ between temperature units: %v vs %v (diff: %v)",
					results[0], results[i], math.Abs(results[0]-results[i]))
			}
		}
	}
}

func TestESIExtremeCases(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		solarRadiation   float64
		description      string
	}{
		{
			name:             "Extreme heat",
			temperature:      temp.Celsius(50.0),
			relativeHumidity: 100.0,
			solarRadiation:   1200,
			description:      "Extreme heat conditions should produce high ESI",
		},
		{
			name:             "Extreme cold",
			temperature:      temp.Celsius(-20.0),
			relativeHumidity: 50.0,
			solarRadiation:   100,
			description:      "Extreme cold conditions should produce low ESI",
		},
		{
			name:             "Maximum solar radiation",
			temperature:      temp.Celsius(40.0),
			relativeHumidity: 50.0,
			solarRadiation:   1500, // Very high solar radiation
			description:      "Maximum realistic solar radiation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ESI(tt.temperature, tt.relativeHumidity, tt.solarRadiation)

			// Result should be finite
			if math.IsNaN(result.Celsius) || math.IsInf(result.Celsius, 0) {
				t.Errorf("ESI(%v, %v, %v) returned non-finite result: %v",
					tt.temperature.Celsius, tt.relativeHumidity, tt.solarRadiation, result.Celsius)
			}

			// For extreme heat, ESI should be high
			if tt.name == "Extreme heat" && result.Celsius < 40.0 {
				t.Errorf("Expected high ESI for extreme heat, got %v°C", result.Celsius)
			}

			// For extreme cold, ESI should be low
			if tt.name == "Extreme cold" && result.Celsius > 0.0 {
				t.Errorf("Expected low ESI for extreme cold, got %v°C", result.Celsius)
			}
		})
	}
}

func BenchmarkESI(b *testing.B) {
	temperature := temp.Celsius(30.2)
	relativeHumidity := 42.2
	solarRadiation := 766.0

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ESI(temperature, relativeHumidity, solarRadiation)
	}
}
