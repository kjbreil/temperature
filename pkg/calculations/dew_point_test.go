package calculations

import (
	"math"
	"testing"

	"github.com/kjbreil/temperature/pkg/temp"
)

func TestDewPoint(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		expectedDewPoint float64
		tolerance        float64
	}{
		{
			name:             "Standard condition - 25°C, 60% RH",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 60.0,
			expectedDewPoint: 16.7, // Expected dew point
			tolerance:        0.5,
		},

		{
			name:             "High humidity - 30°C, 80% RH",
			temperature:      temp.Celsius(30.0),
			relativeHumidity: 80.0,
			expectedDewPoint: 26.2, // Expected dew point
			tolerance:        0.5,
		},
		{
			name:             "Low humidity - 20°C, 30% RH",
			temperature:      temp.Celsius(20.0),
			relativeHumidity: 30.0,
			expectedDewPoint: 1.9, // Expected dew point
			tolerance:        0.5,
		},
		{
			name:             "Freezing conditions - 0°C, 50% RH",
			temperature:      temp.Celsius(0.0),
			relativeHumidity: 50.0,
			expectedDewPoint: -9.3, // Expected dew point
			tolerance:        0.5,
		},
		{
			name:             "Saturated air - 15°C, 100% RH",
			temperature:      temp.Celsius(15.0),
			relativeHumidity: 100.0,
			expectedDewPoint: 15.0, // Dew point equals temperature at 100% RH
			tolerance:        0.1,
		},
		{
			name:             "Hot and humid - 35°C, 90% RH",
			temperature:      temp.Celsius(35.0),
			relativeHumidity: 90.0,
			expectedDewPoint: 33.4, // Expected dew point
			tolerance:        0.5,
		},
		{
			name:             "Cold and dry - -10°C, 40% RH",
			temperature:      temp.Celsius(-10.0),
			relativeHumidity: 40.0,
			expectedDewPoint: -21.1, // Expected dew point
			tolerance:        0.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DewPoint(tt.temperature, tt.relativeHumidity)
			actualDewPoint := result.Celsius

			if math.Abs(actualDewPoint-tt.expectedDewPoint) > tt.tolerance {
				t.Errorf("DewPoint(%v, %v) = %v°C, expected %v°C (±%v°C)",
					tt.temperature.Celsius, tt.relativeHumidity, actualDewPoint, tt.expectedDewPoint, tt.tolerance)
			}
		})
	}
}

func TestDewPointEdgeCases(t *testing.T) {
	tests := []struct {
		name             string
		temperature      temp.Temp
		relativeHumidity float64
		description      string
	}{
		{
			name:             "Zero humidity",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 0.0,
			description:      "Should handle 0% humidity without error",
		},
		{
			name:             "Negative humidity",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: -10.0,
			description:      "Should clamp negative humidity to minimum value",
		},
		{
			name:             "Over 100% humidity",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 110.0,
			description:      "Should clamp humidity over 100% to 100%",
		},
		{
			name:             "Very low humidity",
			temperature:      temp.Celsius(25.0),
			relativeHumidity: 0.01,
			description:      "Should handle very low humidity",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Should not panic
			result := DewPoint(tt.temperature, tt.relativeHumidity)

			// Result should be finite
			if math.IsNaN(result.Celsius) || math.IsInf(result.Celsius, 0) {
				t.Errorf("DewPoint(%v, %v) returned invalid result: %v",
					tt.temperature.Celsius, tt.relativeHumidity, result.Celsius)
			}

			// Dew point should be less than or equal to air temperature
			if result.Celsius > tt.temperature.Celsius+0.1 { // Small tolerance for floating point
				t.Errorf("DewPoint(%v, %v) = %v°C, which is higher than air temperature",
					tt.temperature.Celsius, tt.relativeHumidity, result.Celsius)
			}
		})
	}
}

func TestDewPointVsTemperatureRelationship(t *testing.T) {
	temperature := temp.Celsius(25.0)

	// Test that as humidity increases, dew point approaches air temperature
	humidities := []float64{10, 30, 50, 70, 90, 100}
	var prevDewPoint float64

	for i, humidity := range humidities {
		dewPoint := DewPoint(temperature, humidity).Celsius

		if i > 0 && dewPoint <= prevDewPoint {
			t.Errorf("Expected dew point to increase with humidity, but got %v°C at %v%% RH vs %v°C at %v%% RH",
				dewPoint, humidity, prevDewPoint, humidities[i-1])
		}

		prevDewPoint = dewPoint
	}

	// At 100% RH, dew point should equal air temperature
	dewPointAt100 := DewPoint(temperature, 100.0).Celsius
	if math.Abs(dewPointAt100-temperature.Celsius) > 0.01 {
		t.Errorf("At 100%% RH, dew point (%v°C) should equal air temperature (%v°C)",
			dewPointAt100, temperature.Celsius)
	}
}

func BenchmarkDewPoint(b *testing.B) {
	temperature := temp.Celsius(25.0)
	humidity := 60.0

	for i := 0; i < b.N; i++ {
		DewPoint(temperature, humidity)
	}
}
