package calculations

import (
	"testing"

	"github.com/kjbreil/temperature/pkg/temp"
	"github.com/kjbreil/temperature/pkg/unit"
)

func TestAdaptiveEN_Basic(t *testing.T) {
	// Basic case with low air speed, ensure tCmf and Category I acceptance
	temperature := temp.Celsius(24.0)
	meanRadiantTemp := temp.Celsius(24.0)
	relativeAirSpeed := 0.1
	runningMean := temp.Celsius(20.0)
	standard := "iso"

	tCmf, iLow, iUp, iiLow, iiUp, iiiLow, iiiUp, accI, accII, accIII := AdaptiveEN(
		temperature, meanRadiantTemp, relativeAirSpeed, runningMean, standard,
	)

	expectedTCmf := unit.Round(0.33*runningMean.Celsius + 18.8) // 25.4
	if tCmf != expectedTCmf {
		t.Fatalf("AdaptiveEN() tCmf = %v, want %v", tCmf, expectedTCmf)
	}

	// Check category order (I narrower than II, III)
	if !(iLow > iiLow && iiLow > iiiLow) {
		t.Fatalf("Category lower bounds should be ordered i>ii>iii, got i:%v ii:%v iii:%v", iLow, iiLow, iiiLow)
	}
	if !(iUp < iiUp && iiUp < iiiUp) {
		t.Fatalf("Category upper bounds should be ordered i<ii<iii, got i:%v ii:%v iii:%v", iUp, iiUp, iiiUp)
	}

	// Check acceptability flags (to with ISO at v=0.1 equals avg of tdb and tr = 24)
	if !accI || !accII || !accIII {
		t.Fatalf("Expected acceptance for all categories, got I:%v II:%v III:%v", accI, accII, accIII)
	}
}

func TestAdaptiveEN_CoolingEffectTiers(t *testing.T) {
	// Use warm operative temperature to trigger CE tiers
	runningMean := temp.Celsius(20.0)
	standard := "iso"

	// Helper to compute category I upper bound expected with given v
	check := func(v float64, expectedCE float64) {
		t.Helper()
		tCmf, _, iUp, _, _, _, _, _, _, _ := AdaptiveEN(
			temp.Celsius(28.0), temp.Celsius(28.0), v, runningMean, standard,
		)
		expectedIUp := unit.Round(tCmf + 2.0 + expectedCE)
		if iUp != expectedIUp {
			t.Fatalf("v=%.2f expected ce=%.1f -> iUp=%v want %v", v, expectedCE, iUp, expectedIUp)
		}
	}

	check(0.7, 1.2)
	check(1.1, 1.8)
	check(1.3, 2.2)
}

func TestAdaptiveEN_Fahrenheit(t *testing.T) {
	// Validate F conversion wrapper
	temperature := temp.Fahrenheit(75.0)
	meanRadiantTemp := temp.Fahrenheit(75.0)
	relativeAirSpeed := 0.1
	runningMean := temp.Fahrenheit(68.0)
	standard := "iso"

	tCmfF, _, _, _, _, _, _, _, _, _ := AdaptiveENF(
		temperature,
		meanRadiantTemp,
		relativeAirSpeed,
		runningMean,
		standard,
	)
	tCmfC, _, _, _, _, _, _, _, _, _ := AdaptiveEN(
		temperature,
		meanRadiantTemp,
		relativeAirSpeed,
		runningMean,
		standard,
	)

	expectedTCmfF := unit.CelsiusToFahrenheit(tCmfC)
	if tCmfF != expectedTCmfF {
		t.Fatalf("AdaptiveENF() tCmfF = %v, want %v", tCmfF, expectedTCmfF)
	}
}
