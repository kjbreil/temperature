package calculations

import (
	"math"

	"github.com/kjbreil/temperature/pkg/temp"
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

	met := 1.1 // Default metabolic rate

	clo := 0.5 // Default clothing insulation

	wme := 0.0 // Default external work

	// Implement the exact Gagge Two-Node model calculation for SET
	// Based on pythermalcomfort implementation

	// Constants and initial variables as defined in ASHRAE 55-2020
	airSpeed := math.Max(v, 0.1)
	kClo := 0.25
	bodyWeight := 70.0    // body weight in kg
	metFactor := 58.2     // met conversion factor
	sbc := 0.000000056697 // Stefan-Boltzmann constant (W/m²K⁴)
	cSw := 170.0          // driving coefficient for regulatory sweating
	cDil := 120.0         // driving coefficient for vasodilation
	cStr := 0.5           // driving coefficient for vasoconstriction

	tempSkinNeutral := 33.7
	tempCoreNeutral := 36.8
	alfa := 0.1
	tempBodyNeutral := alfa*tempSkinNeutral + (1.0-alfa)*tempCoreNeutral
	skinBloodFlowNeutral := 6.3

	tSkin := tempSkinNeutral
	tCore := tempCoreNeutral
	mBl := skinBloodFlowNeutral

	// Initialize variables
	eSkin := 0.1 * met // total evaporative heat loss, W
	qSensible := 0.0   // total sensible heat loss, W
	w := 0.0           // skin wettedness
	set := 0.0         // standard effective temperature
	eRsw := 0.0        // heat lost by vaporization sweat
	eDiff := 0.0       // vapor diffusion through skin
	eMax := 0.0        // maximum evaporative capacity
	mRsw := 0.0        // regulatory sweating
	qRes := 0.0        // heat loss due to respiration
	cRes := 0.0        // convective heat loss respiration

	pressureInAtmospheres := 101325.0 / 101325.0 // p_atm normalized
	lengthTimeSimulation := 60                   // length time simulation
	nSimulation := 1

	rClo := 0.155 * clo               // thermal resistance of clothing, °C M²/W
	fACl := 1.0 + 0.15*clo            // increase in body surface area due to clothing
	lr := 2.2 / pressureInAtmospheres // Lewis ratio
	rm := (met - wme) * metFactor     // metabolic rate
	m := met * metFactor              // metabolic rate

	eComfort := 0.42 * (rm - metFactor) // evaporative heat loss during comfort
	if eComfort < 0 {
		eComfort = 0
	}

	iCl := 1.0 // permeation efficiency of water vapour naked skin
	if clo > 0 {
		iCl = 0.45 // permeation efficiency of water vapour through clothing layer
	}

	wMax := 0.38 * math.Pow(airSpeed, -0.29) // critical skin wettedness naked
	if clo > 0 {
		wMax = 0.59 * math.Pow(airSpeed, -0.08) // critical skin wettedness clothed
	}

	// h_cc corrected convective heat transfer coefficient
	hCc := 3.0 * math.Pow(pressureInAtmospheres, 0.53)
	// h_fc forced convective heat transfer coefficient, W/(m² °C)
	hFc := 8.600001 * math.Pow(airSpeed*pressureInAtmospheres, 0.53)
	hCc = math.Max(hCc, hFc)
	if met > 0.85 {
		hCMet := 5.66 * math.Pow(met-0.85, 0.39)
		hCc = math.Max(hCc, hCMet)
	}

	hR := 4.7                     // linearized radiative heat transfer coefficient
	hT := hR + hCc                // sum of convective and radiant heat transfer coefficient W/(m²*K)
	rA := 1.0 / (fACl * hT)       // resistance of air layer to dry heat
	tOp := (hR*tr + hCc*tdb) / hT // operative temperature

	// Calculate vapor pressure
	vaporPressure := rh * math.Exp(18.6686-4030.183/(tdb+235.0)) / 100.0

	tBody := alfa*tSkin + (1.0-alfa)*tCore // mean body temperature, °C

	// Respiration
	qRes = 0.0023 * m * (44.0 - vaporPressure) // latent heat loss due to respiration
	cRes = 0.0014 * m * (34.0 - tdb)           // sensible convective heat loss respiration

	// Main simulation loop
	for nSimulation < lengthTimeSimulation {
		nSimulation++

		iterationLimit := 150
		// t_cl temperature of the outer surface of clothing
		tCl := (rA*tSkin + rClo*tOp) / (rA + rClo) // initial guess
		nIterations := 0
		tcConverged := false

		for !tcConverged {
			// 0.95 is the clothing emissivity from ASHRAE fundamentals Ch. 9.7 Eq. 35
			// 0.73 ratio between radiation area of the body and the body area (standing)
			hR = 4.0 * 0.95 * sbc * math.Pow((tCl+tr)/2.0+273.15, 3.0) * 0.73
			hT = hR + hCc
			rA = 1.0 / (fACl * hT)
			tOp = (hR*tr + hCc*tdb) / hT
			tClNew := (rA*tSkin + rClo*tOp) / (rA + rClo)
			if math.Abs(tClNew-tCl) <= 0.01 {
				tcConverged = true
			}
			tCl = tClNew
			nIterations++

			if nIterations > iterationLimit {
				return temp.Temp{}
			}
		}

		qSensible = (tSkin - tOp) / (rA + rClo) // total sensible heat loss, W
		// hf_cs rate of energy transport between core and skin, W
		hfCs := (tCore - tSkin) * (5.28 + 1.163*mBl)
		sCore := m - hfCs - qRes - cRes - wme*metFactor // rate of energy storage in the core
		sSkin := hfCs - qSensible - eSkin               // rate of energy storage in the skin
		tcSk := 0.97 * alfa * bodyWeight                // thermal capacity skin
		tcCr := 0.97 * (1.0 - alfa) * bodyWeight        // thermal capacity core
		dTSk := (sSkin * 1.8258) / (tcSk * 60.0)        // rate of change skin temperature °C per minute
		dTCr := (sCore * 1.8258) / (tcCr * 60.0)        // rate of change core temperature °C per minute
		tSkin = tSkin + dTSk
		tCore = tCore + dTCr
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
		mBl = math.Max(0.5, math.Min(90.0, mBl))

		mRsw = cSw * warmB * math.Exp(warmSk/10.7) // regulatory sweating
		if mRsw > 500.0 {
			mRsw = 500.0
		}
		eRsw = 0.68 * mRsw             // heat lost by vaporization sweat
		rEa := 1.0 / (lr * fACl * hCc) // evaporative resistance air layer
		rEcl := rClo / (lr * iCl)
		_ = rm - qRes - cRes - qSensible // evaporative heat loss required for tmp regulation (not used in SET calc)
		eMax = (math.Exp(18.6686-4030.183/(tSkin+235.0)) - vaporPressure) / (rEa + rEcl)
		if eMax == 0 {
			eMax = 0.001
		}
		pRsw := eRsw / eMax   // ratio heat loss sweating to max heat loss sweating
		w = 0.06 + 0.94*pRsw  // skin wetness
		eDiff = w*eMax - eRsw // vapor diffusion through skin
		if w > wMax {
			w = wMax
			pRsw = wMax / 0.94
			eRsw = pRsw * eMax
			eDiff = 0.06 * (1.0 - pRsw) * eMax
		}
		if eMax < 0 {
			eDiff = 0
			eRsw = 0
			w = wMax
		}
		eSkin = eRsw + eDiff                 // total evaporative heat loss sweating and vapor diffusion
		mRsw = eRsw / 0.68                   // back calculating the mass of regulatory sweating
		metShivering := 19.4 * colds * cCold // met shivering W/m²
		m = rm + metShivering
		alfa = 0.0417737 + 0.7451833/(mBl+0.585417)
	}

	qSkin := qSensible + eSkin // total heat loss from skin, W
	// p_s_sk saturation vapour pressure of water of the skin
	pSSk := math.Exp(18.6686 - 4030.183/(tSkin+235.0))

	// Standard environment calculations
	hRS := hR // standard environment radiative heat transfer coefficient
	hCS := 3.0 * math.Pow(pressureInAtmospheres, 0.53)
	if met > 0.85 {
		hCMet := 5.66 * math.Pow(met-0.85, 0.39)
		hCS = math.Max(hCS, hCMet)
	}
	if hCS < 3.0 {
		hCS = 3.0
	}

	hTS := hCS + hRS                                              // sum of convective and radiant heat transfer coefficient W/(m²*K)
	rCloS := 1.52/((met-wme/metFactor)+0.6944) - 0.1835           // thermal resistance of clothing, °C M²/W
	rClS := 0.155 * rCloS                                         // thermal insulation of the clothing in M²K/W
	fAClS := 1.0 + kClo*rCloS                                     // increase in body surface area due to clothing
	fClS := 1.0 / (1.0 + 0.155*fAClS*hTS*rCloS)                   // ratio of surface clothed body over nude body
	iMS := 0.45                                                   // permeation efficiency of water vapour through the clothing layer
	iClS := iMS * hCS / hTS * (1.0 - fClS) / (hCS/hTS - fClS*iMS) // clothing vapor permeation efficiency
	rAS := 1.0 / (fAClS * hTS)                                    // resistance of air layer to dry heat
	rEaS := 1.0 / (lr * fAClS * hCS)
	rEclS := rClS / (lr * iClS)
	hDS := 1.0 / (rAS + rClS)
	hES := 1.0 / (rEaS + rEclS)

	// Calculate Standard Effective Temperature (SET) using Newton-Raphson iteration
	delta := 0.0001
	dx := 100.0
	setOld := math.Round((tSkin-qSkin/hDS)*100) / 100

	for math.Abs(dx) > 0.01 {
		err1 := qSkin - hDS*(tSkin-setOld) - w*hES*(pSSk-0.5*(math.Exp(18.6686-4030.183/(setOld+235.0))))
		err2 := qSkin - hDS*(tSkin-(setOld+delta)) - w*hES*(pSSk-0.5*(math.Exp(18.6686-4030.183/(setOld+delta+235.0))))
		set = setOld - delta*err1/(err2-err1)
		dx = set - setOld
		setOld = set
	}

	// Ensure reasonable bounds
	set = math.Max(set, -10.0)
	set = math.Min(set, 60.0)

	return temp.Celsius(math.Round(set*10) / 10)
}
