package calculations

import (
	"math"

	"github.com/kjbreil/temperature/pkg/temp"
)

const (
	// Default/environment constants.
	minAirSpeed = 0.1
	defaultMet  = 1.1
	defaultClo  = 0.5
	standardAtm = 1.0

	// Clothing and body constants.
	kCloConst    = 0.25
	bodyWeightKg = 70.0
	metToWm2     = 58.2
	sbcConst     = 0.000000056697
	cSwCoeff     = 170.0
	cDilCoeff    = 120.0
	cStrCoeff    = 0.5

	// Neutral state.
	tempSkinNeutralC          = 33.7
	tempCoreNeutralC          = 36.8
	alphaInitial              = 0.1
	skinBloodFlowNeutralConst = 6.3

	// Evaporation/respiration.
	eSkinInitialFactor        = 0.1
	clothingAreaIncreaseCoeff = 0.15
	lewisRatioNumerator       = 2.2
	comfortEvapCoeff          = 0.42

	// Permeation efficiencies.
	permeationNaked   = 1.0
	permeationClothed = 0.45

	// Critical skin wettedness.
	wMaxNakedCoeff   = 0.38
	wMaxNakedExp     = -0.29
	wMaxClothedCoeff = 0.59
	wMaxClothedExp   = -0.08

	// Convective heat transfer.
	hCcBase      = 3.0
	pressureExp  = 0.53
	hFcCoeff     = 8.600001
	metThreshold = 0.85
	hCMetCoeff   = 5.66
	hCMetExp     = 0.39

	// Radiative heat transfer.
	clothingEmissivity     = 0.95
	radiationAreaRatio     = 0.73
	setKelvinOffset        = 273.15
	linearizedRadiativeHTC = 4.7
	radiantPowerExponent   = 3.0

	// Saturation vapor pressure (Tetens).
	esA     = 18.6686
	esB     = 4030.183
	esC     = 235.0
	percent = 100.0

	// Respiration constants.
	latentRespCoeff   = 0.0023
	latentRespTemp    = 44.0
	sensibleRespCoeff = 0.0014
	sensibleRespTemp  = 34.0

	// Simulation/iteration.
	simulationMinutes = 60
	tClTolerance      = 0.01
	setMaxIterations  = 150

	// Heat transport constants.
	hfCsConst             = 5.28
	hfCsMblCoeff          = 1.163
	thermalCapacityFactor = 0.97
	tempRateScale         = 1.8258
	secondsPerMinute      = 60.0

	// Blood flow limits.
	mBlMin = 0.5
	mBlMax = 90.0

	// Sweating and evaporation.
	sweatWarmSkDiv = 10.7
	mRswMax        = 500.0
	eRswCoeff      = 0.68
	skinWetBase    = 0.06
	skinWetSlope   = 0.94
	eMaxZeroGuard  = 0.001
	oneHalf        = 0.5

	// Shivering and alpha update.
	metShiveringCoeff = 19.4
	alphaUpdateA0     = 0.0417737
	alphaUpdateA1     = 0.7451833
	alphaUpdateA2     = 0.585417

	// Standard environment.
	hCSMin    = 3.0
	rCloSNum  = 1.52
	rCloSAdd  = 0.6944
	rCloSSub  = 0.1835
	rClFactor = 0.155

	// SET iteration.
	setDelta        = 0.0001
	setDxInit       = 100.0
	setRound2Factor = 100.0
	setSetTolerance = 0.01

	// Output bounds and rounding.
	setMinC       = -10.0
	setMaxC       = 60.0
	round1Decimal = 10.0
)

// SET calculates the Standard Effective Temperature (SET) based on the Gagge Two-Node Model
// SET represents the temperature of an isothermal environment at 50% relative humidity,
// mean radiant temperature equal to air temperature, and air speed of 0.1 m/s,
// in which the total heat loss from the skin of an imaginary occupant wearing
// clothing standardized for the activity concerned is the same as that from
// a person in the actual environment.
func SET(temperature temp.Temp, relativeHumidity, relativeAirSpeed float64) temp.Temp {
	// Input parameters with defaults
	tdb := temperature.Celsius
	v := relativeAirSpeed // Use the provided relative air speed

	rh := relativeHumidity
	tr := temperature.Celsius // Default mean radiant temperature equals air temperature

	met := defaultMet // Default metabolic rate

	clo := defaultClo // Default clothing insulation

	wme := 0.0 // Default external work

	// Implement the exact Gagge Two-Node model calculation for SET
	// Based on pythermalcomfort implementation

	// Constants and initial variables as defined in ASHRAE 55-2020
	airSpeed := math.Max(v, minAirSpeed)
	kClo := kCloConst
	bodyWeight := bodyWeightKg // body weight in kg
	metFactor := metToWm2      // met conversion factor
	sbc := sbcConst            // Stefan-Boltzmann constant (W/m²K⁴)
	cSw := cSwCoeff            // driving coefficient for regulatory sweating
	cDil := cDilCoeff          // driving coefficient for vasodilation
	cStr := cStrCoeff          // driving coefficient for vasoconstriction

	tempSkinNeutral := tempSkinNeutralC
	tempCoreNeutral := tempCoreNeutralC
	alfa := alphaInitial
	tempBodyNeutral := alfa*tempSkinNeutral + (1.0-alfa)*tempCoreNeutral
	skinBloodFlowNeutral := skinBloodFlowNeutralConst

	tSkin := tempSkinNeutral
	tCore := tempCoreNeutral
	mBl := skinBloodFlowNeutral

	// Initialize variables
	eSkin := eSkinInitialFactor * met // total evaporative heat loss, W
	qSensible := 0.0                  // total sensible heat loss, W
	w := 0.0                          // skin wettedness
	set := 0.0                        // standard effective temperature
	var eRsw float64                  // heat lost by vaporization sweat
	var eDiff float64                 // vapor diffusion through skin
	var eMax float64                  // maximum evaporative capacity
	var mRsw float64                  // regulatory sweating
	var qRes float64                  // heat loss due to respiration
	var cRes float64                  // convective heat loss respiration

	pressureInAtmospheres := standardAtm      // p_atm normalized
	lengthTimeSimulation := simulationMinutes // length time simulation
	nSimulation := 1

	rClo := rClFactor * clo                           // thermal resistance of clothing, °C M²/W
	fACL := 1.0 + clothingAreaIncreaseCoeff*clo       // increase in body surface area due to clothing
	lr := lewisRatioNumerator / pressureInAtmospheres // Lewis ratio
	rm := (met - wme) * metFactor                     // metabolic rate
	m := met * metFactor                              // metabolic rate

	// evaporative heat loss during comfort (not used in SET calculation)
	_ = comfortEvapCoeff * (rm - metFactor)

	iCl := permeationNaked // permeation efficiency of water vapour naked skin
	if clo > 0 {
		iCl = permeationClothed // permeation efficiency of water vapour through clothing layer
	}

	wMax := wMaxNakedCoeff * math.Pow(airSpeed, wMaxNakedExp) // critical skin wettedness naked
	if clo > 0 {
		wMax = wMaxClothedCoeff * math.Pow(airSpeed, wMaxClothedExp) // critical skin wettedness clothed
	}

	// h_cc corrected convective heat transfer coefficient
	hCc := hCcBase * math.Pow(pressureInAtmospheres, pressureExp)
	// h_fc forced convective heat transfer coefficient, W/(m² °C)
	hFc := hFcCoeff * math.Pow(airSpeed*pressureInAtmospheres, pressureExp)
	hCc = math.Max(hCc, hFc)
	if met > metThreshold {
		hCMet := hCMetCoeff * math.Pow(met-metThreshold, hCMetExp)
		hCc = math.Max(hCc, hCMet)
	}

	hR := linearizedRadiativeHTC  // linearized radiative heat transfer coefficient
	hT := hR + hCc                // sum of convective and radiant heat transfer coefficient W/(m²*K)
	rA := 1.0 / (fACL * hT)       // resistance of air layer to dry heat
	tOp := (hR*tr + hCc*tdb) / hT // operative temperature

	// Calculate vapor pressure
	vaporPressure := rh * math.Exp(esA-esB/(tdb+esC)) / percent

	var tBody float64 // mean body temperature, °C

	// Respiration
	qRes = latentRespCoeff * m * (latentRespTemp - vaporPressure) // latent heat loss due to respiration
	cRes = sensibleRespCoeff * m * (sensibleRespTemp - tdb)       // sensible convective heat loss respiration

	// Main simulation loop
	for nSimulation < lengthTimeSimulation {
		nSimulation++

		iterationLimit := setMaxIterations
		// t_cl temperature of the outer surface of clothing
		tCl := (rA*tSkin + rClo*tOp) / (rA + rClo) // initial guess
		nIterations := 0
		tcConverged := false

		for !tcConverged {
			// 0.95 is the clothing emissivity from ASHRAE fundamentals Ch. 9.7 Eq. 35
			// 0.73 ratio between radiation area of the body and the body area (standing)
			hR = 4.0 * clothingEmissivity * sbc * math.Pow(
				(tCl+tr)*oneHalf+setKelvinOffset,
				radiantPowerExponent,
			) * radiationAreaRatio
			hT = hR + hCc
			rA = 1.0 / (fACL * hT)
			tOp = (hR*tr + hCc*tdb) / hT
			tClNew := (rA*tSkin + rClo*tOp) / (rA + rClo)
			if math.Abs(tClNew-tCl) <= tClTolerance {
				tcConverged = true
			}
			tCl = tClNew
			nIterations++

			if nIterations > iterationLimit {
				return temp.Temp{
					Celsius:    0,
					Fahrenheit: 0,
					Kelvin:     0,
				}
			}
		}

		qSensible = (tSkin - tOp) / (rA + rClo) // total sensible heat loss, W
		// hf_cs rate of energy transport between core and skin, W
		hfCs := (tCore - tSkin) * (hfCsConst + hfCsMblCoeff*mBl)
		sCore := m - hfCs - qRes - cRes - wme*metFactor             // rate of energy storage in the core
		sSkin := hfCs - qSensible - eSkin                           // rate of energy storage in the skin
		tcSk := thermalCapacityFactor * alfa * bodyWeight           // thermal capacity skin
		tcCr := thermalCapacityFactor * (1.0 - alfa) * bodyWeight   // thermal capacity core
		dTSk := (sSkin * tempRateScale) / (tcSk * secondsPerMinute) // rate of change skin temperature °C per minute
		dTCr := (sCore * tempRateScale) / (tcCr * secondsPerMinute) // rate of change core temperature °C per minute
		tSkin += dTSk
		tCore += dTCr
		tBody = alfa*tSkin + (1.0-alfa)*tCore

		// Thermoregulatory control signals
		skSig := tSkin - tempSkinNeutral
		warmSk := math.Max(0, skSig) // vasodilation signal
		colds := math.Max(0, -skSig) // vasoconstriction signal
		cRegSig := tCore - tempCoreNeutral
		cWarm := math.Max(0, cRegSig)  // vasodilation signal
		cCold := math.Max(0, -cRegSig) // vasoconstriction signal
		bdSig := tBody - tempBodyNeutral
		warmB := math.Max(0, bdSig)

		mBl = (skinBloodFlowNeutral + cDil*cWarm) / (1.0 + cStr*colds)
		mBl = math.Max(mBlMin, math.Min(mBlMax, mBl))

		mRsw = cSw * warmB * math.Exp(warmSk/sweatWarmSkDiv) // regulatory sweating
		if mRsw > mRswMax {
			mRsw = mRswMax
		}
		eRsw = eRswCoeff * mRsw        // heat lost by vaporization sweat
		rEa := 1.0 / (lr * fACL * hCc) // evaporative resistance air layer
		rEcl := rClo / (lr * iCl)
		_ = rm - qRes - cRes - qSensible // evaporative heat loss required for tmp regulation (not used in SET calc)
		eMax = (math.Exp(esA-esB/(tSkin+esC)) - vaporPressure) / (rEa + rEcl)
		if eMax == 0 {
			eMax = eMaxZeroGuard
		}
		pRsw := eRsw / eMax                 // ratio heat loss sweating to max heat loss sweating
		w = skinWetBase + skinWetSlope*pRsw // skin wetness
		eDiff = w*eMax - eRsw               // vapor diffusion through skin
		if w > wMax {
			w = wMax
			pRsw = wMax / skinWetSlope
			eRsw = pRsw * eMax
			eDiff = skinWetBase * (1.0 - pRsw) * eMax
		}
		if eMax < 0 {
			eDiff = 0
			eRsw = 0
			w = wMax
		}
		eSkin = eRsw + eDiff // total evaporative heat loss sweating and vapor diffusion
		// back calculating the mass of regulatory sweating (not used further)
		_ = eRsw / eRswCoeff
		metShivering := metShiveringCoeff * colds * cCold // met shivering W/m²
		m = rm + metShivering
		alfa = alphaUpdateA0 + alphaUpdateA1/(mBl+alphaUpdateA2)
	}

	qSkin := qSensible + eSkin // total heat loss from skin, W
	// p_s_sk saturation vapour pressure of water of the skin
	pSSk := math.Exp(esA - esB/(tSkin+esC))

	// Standard environment calculations
	hRS := hR // standard environment radiative heat transfer coefficient
	hCS := hCcBase * math.Pow(pressureInAtmospheres, pressureExp)
	if met > metThreshold {
		hCMet := hCMetCoeff * math.Pow(met-metThreshold, hCMetExp)
		hCS = math.Max(hCS, hCMet)
	}
	if hCS < hCSMin {
		hCS = hCSMin
	}

	hTS := hCS + hRS                                              // sum of convective and radiant heat transfer coefficient W/(m²*K)
	rCloS := rCloSNum/((met-wme/metFactor)+rCloSAdd) - rCloSSub   // thermal resistance of clothing, °C M²/W
	rClS := rClFactor * rCloS                                     // thermal insulation of the clothing in M²K/W
	fACLS := 1.0 + kClo*rCloS                                     // increase in body surface area due to clothing
	fClS := 1.0 / (1.0 + rClFactor*fACLS*hTS*rCloS)               // ratio of surface clothed body over nude body
	iMS := permeationClothed                                      // permeation efficiency of water vapour through the clothing layer
	iClS := iMS * hCS / hTS * (1.0 - fClS) / (hCS/hTS - fClS*iMS) // clothing vapor permeation efficiency
	rAS := 1.0 / (fACLS * hTS)                                    // resistance of air layer to dry heat
	rEaS := 1.0 / (lr * fACLS * hCS)
	rEclS := rClS / (lr * iClS)
	hDS := 1.0 / (rAS + rClS)
	hES := 1.0 / (rEaS + rEclS)

	// Calculate Standard Effective Temperature (SET) using Newton-Raphson iteration
	delta := setDelta
	dx := setDxInit
	setOld := math.Round((tSkin-qSkin/hDS)*setRound2Factor) / setRound2Factor

	for math.Abs(dx) > setSetTolerance {
		err1 := qSkin - hDS*(tSkin-setOld) - w*hES*(pSSk-oneHalf*(math.Exp(esA-esB/(setOld+esC))))
		err2 := qSkin - hDS*(tSkin-(setOld+delta)) - w*hES*(pSSk-oneHalf*(math.Exp(esA-esB/(setOld+delta+esC))))
		set = setOld - delta*err1/(err2-err1)
		dx = set - setOld
		setOld = set
	}

	// Ensure reasonable bounds
	set = math.Max(set, setMinC)
	set = math.Min(set, setMaxC)

	return temp.Celsius(math.Round(set*round1Decimal) / round1Decimal)
}
