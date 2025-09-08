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
	v := relativeAirSpeed
	rh := relativeHumidity
	tr := temperature.Celsius // mean radiant temp equals air temp by default
	met := defaultMet         // metabolic rate
	clo := defaultClo         // clothing insulation
	wme := 0.0                // external work

	// Run the Two-Node model simulation to obtain end-of-period state
	tSkin, qSensible, eSkin, hR, w, ok := simulateTwoNode(tdb, tr, math.Max(v, minAirSpeed), met, clo, rh, wme)
	if !ok {
		return temp.Temp{Celsius: 0, Fahrenheit: 0, Kelvin: 0}
	}

	// Total skin heat loss and saturation vapor pressure at the skin
	qSkin := qSensible + eSkin

	// Standard environment and Newton-Raphson solve for SET
	hDS, hES := standardEnvCoefficients(hR, met, wme)
	set := newtonSolveSET(tSkin, qSkin, w, hDS, hES)

	// Bounds and rounding
	set = math.Max(set, setMinC)
	set = math.Min(set, setMaxC)
	return temp.Celsius(math.Round(set*round1Decimal) / round1Decimal)
}

// simulateTwoNode runs the core Gagge Two-Node model over the simulation period
// returning the final skin temperature, sensible and evaporative skin heat losses,
// the final radiative heat transfer coefficient hR, and the final skin wettedness w.
// If the internal clothing surface temperature iteration does not converge within
// the limit, ok will be false.
func simulateTwoNode(tdb, tr, airSpeed, met, clo, rh, wme float64) (float64, float64, float64, float64, float64, bool) {
	// Initialize simulation state
	st := initSimState(tdb, tr, airSpeed, met, clo, rh, wme)
	// Perform simulation minutes-1 steps (to match original loop semantics)
	for i := 1; i < simulationMinutes; i++ {
		if !performSimulationStep(&st) {
			return 0, 0, 0, 0, 0, false
		}
	}
	return st.tSkin, st.qSensible, st.eSkin, st.hR, st.w, true
}

// iterateClothingTemperature iterates to solve for clothing surface temperature and
// updates radiative/operative heat transfer related variables. Returns ok=false if
// convergence is not reached within setMaxIterations.
func iterateClothingTemperature(
	tSkin, rClo, fACL, tr, tdb, hCc, hR, sbc float64,
) (float64, float64, float64, float64, float64, bool) {
	iterationLimit := setMaxIterations
	rA := 1.0 / (fACL * (hR + hCc))
	tOp := (hR*tr + hCc*tdb) / (hR + hCc)
	tCl := (rA*tSkin + rClo*tOp) / (rA + rClo)
	nIterations := 0
	for {
		// 0.95 clothing emissivity and 0.73 radiation area ratio
		hR = 4.0 * clothingEmissivity * sbc * math.Pow(
			(tCl+tr)*oneHalf+setKelvinOffset,
			radiantPowerExponent,
		) * radiationAreaRatio
		hT := hR + hCc
		rA = 1.0 / (fACL * hT)
		tOp = (hR*tr + hCc*tdb) / hT
		tClNew := (rA*tSkin + rClo*tOp) / (rA + rClo)
		if math.Abs(tClNew-tCl) <= tClTolerance {
			return tClNew, hR, hT, rA, tOp, true
		}
		tCl = tClNew
		nIterations++
		if nIterations > iterationLimit {
			return 0, 0, 0, 0, 0, false
		}
	}
}

// computeHCc calculates the corrected convective heat transfer coefficient.
func computeHCc(airSpeed, met, pressureInAtmospheres float64) float64 {
	hCc := hCcBase * math.Pow(pressureInAtmospheres, pressureExp)
	hFc := hFcCoeff * math.Pow(airSpeed*pressureInAtmospheres, pressureExp)
	if hFc > hCc {
		hCc = hFc
	}
	if met > metThreshold {
		hCMet := hCMetCoeff * math.Pow(met-metThreshold, hCMetExp)
		if hCMet > hCc {
			hCc = hCMet
		}
	}
	return hCc
}

// computeVaporPressure calculates vapor pressure based on air temperature and RH.
func computeVaporPressure(tdb, rh float64) float64 {
	return rh * math.Exp(esA-esB/(tdb+esC)) / percent
}

// standardEnvCoefficients computes standard environment coefficients hDS and hES
// used in the SET Newton-Raphson iteration.
func standardEnvCoefficients(hR, met, wme float64) (float64, float64) {
	pressureInAtmospheres := standardAtm
	lr := lewisRatioNumerator / pressureInAtmospheres
	kClo := kCloConst
	metFactor := metToWm2

	hCS := hCcBase * math.Pow(pressureInAtmospheres, pressureExp)
	if met > metThreshold {
		hCMet := hCMetCoeff * math.Pow(met-metThreshold, hCMetExp)
		if hCMet > hCS {
			hCS = hCMet
		}
	}
	if hCS < hCSMin {
		hCS = hCSMin
	}

	hTS := hCS + hR
	rCloS := rCloSNum/((met-wme/metFactor)+rCloSAdd) - rCloSSub
	rClS := rClFactor * rCloS
	fACLS := 1.0 + kClo*rCloS
	fClS := 1.0 / (1.0 + rClFactor*fACLS*hTS*rCloS)
	iMS := permeationClothed
	iClS := iMS * hCS / hTS * (1.0 - fClS) / (hCS/hTS - fClS*iMS)
	rAS := 1.0 / (fACLS * hTS)
	rEaS := 1.0 / (lr * fACLS * hCS)
	rEclS := rClS / (lr * iClS)
	hDS := 1.0 / (rAS + rClS)
	hES := 1.0 / (rEaS + rEclS)
	return hDS, hES
}

// newtonSolveSET solves for SET using the Newton-Raphson method.
func newtonSolveSET(tSkin, qSkin, w, hDS, hES float64) float64 {
	delta := setDelta
	dx := setDxInit
	setOld := math.Round((tSkin-qSkin/hDS)*setRound2Factor) / setRound2Factor
	pSSk := math.Exp(esA - esB/(tSkin+esC))
	var set float64
	for math.Abs(dx) > setSetTolerance {
		err1 := qSkin - hDS*(tSkin-setOld) - w*hES*(pSSk-oneHalf*(math.Exp(esA-esB/(setOld+esC))))
		err2 := qSkin - hDS*(tSkin-(setOld+delta)) - w*hES*(pSSk-oneHalf*(math.Exp(esA-esB/(setOld+delta+esC))))
		set = setOld - delta*err1/(err2-err1)
		dx = set - setOld
		setOld = set
	}
	return set
}

// simState holds the evolving state and constant parameters for the Two-Node simulation.
type simState struct {
	// Inputs
	tdb, tr, airSpeed, met, clo, rh, wme float64
	// Parameters/constants reused across steps
	metFactor, bodyWeight, lr, rClo, fACL, iCl, wMax, hCc, vaporPressure, rm float64
	sbc                                                                      float64
	// Dynamic state
	tSkin, tCore, mBl, alfa float64
	eSkin, qSensible, hR, w float64
	// Derived per step
	rA, tOp, qRes, cRes, m float64
}

// initSimState computes initial state and parameters before the simulation loop.
func initSimState(tdb, tr, airSpeed, met, clo, rh, wme float64) simState {
	metFactor := metToWm2
	bodyWeight := bodyWeightKg
	sbc := sbcConst
	pressureInAtmospheres := standardAtm

	rClo := rClFactor * clo
	fACL := 1.0 + clothingAreaIncreaseCoeff*clo
	lr := lewisRatioNumerator / pressureInAtmospheres
	rm := (met - wme) * metFactor
	m := met * metFactor

	// evaporative heat loss during comfort (not used in SET calculation)
	_ = comfortEvapCoeff * (rm - metFactor)

	iCl := permeationNaked
	if clo > 0 {
		iCl = permeationClothed
	}
	wMax := wMaxNakedCoeff * math.Pow(airSpeed, wMaxNakedExp)
	if clo > 0 {
		wMax = wMaxClothedCoeff * math.Pow(airSpeed, wMaxClothedExp)
	}
	hCc := computeHCc(airSpeed, met, pressureInAtmospheres)
	vaporPressure := computeVaporPressure(tdb, rh)

	// Respiration terms depend on m
	qRes := latentRespCoeff * m * (latentRespTemp - vaporPressure)
	cRes := sensibleRespCoeff * m * (sensibleRespTemp - tdb)

	return simState{
		// Inputs
		tdb: tdb, tr: tr, airSpeed: airSpeed, met: met, clo: clo, rh: rh, wme: wme,
		// Params
		metFactor: metFactor, bodyWeight: bodyWeight, lr: lr, rClo: rClo, fACL: fACL, iCl: iCl,
		wMax: wMax, hCc: hCc, vaporPressure: vaporPressure, rm: rm, sbc: sbc,
		// Dynamic state
		tSkin: tempSkinNeutralC, tCore: tempCoreNeutralC, mBl: skinBloodFlowNeutralConst, alfa: alphaInitial,
		eSkin: eSkinInitialFactor * met, qSensible: 0, hR: linearizedRadiativeHTC, w: 0,
		// Derived
		rA: 0, tOp: 0, qRes: qRes, cRes: cRes, m: m,
	}
}

// performSimulationStep executes one simulation minute of the Two-Node model.
func performSimulationStep(st *simState) bool {
	if !updateClothingAndEnvironment(st) {
		return false
	}
	updateHeatTransport(st)
	updateThermoregulation(st)
	return true
}

// updateClothingAndEnvironment iterates clothing surface temperature and updates hR, rA, and tOp.
func updateClothingAndEnvironment(st *simState) bool {
	if _, hRNew, _, rANew, tOpNew, ok := iterateClothingTemperature(st.tSkin, st.rClo, st.fACL, st.tr, st.tdb, st.hCc, st.hR, st.sbc); ok {
		st.hR = hRNew
		st.rA = rANew
		st.tOp = tOpNew
		return true
	}
	return false
}

// updateHeatTransport updates sensible heat loss and core/skin temperatures.
func updateHeatTransport(st *simState) {
	st.qSensible = (st.tSkin - st.tOp) / (st.rA + st.rClo)
	hfCs := (st.tCore - st.tSkin) * (hfCsConst + hfCsMblCoeff*st.mBl)
	sCore := st.m - hfCs - st.qRes - st.cRes - st.wme*st.metFactor
	// Note: st.met*st.metFactor equals m; we keep rm separately for regulation.
	sSkin := hfCs - st.qSensible - st.eSkin
	tcSk := thermalCapacityFactor * st.alfa * st.bodyWeight
	tcCr := thermalCapacityFactor * (1.0 - st.alfa) * st.bodyWeight
	dTSk := (sSkin * tempRateScale) / (tcSk * secondsPerMinute)
	dTCr := (sCore * tempRateScale) / (tcCr * secondsPerMinute)
	st.tSkin += dTSk
	st.tCore += dTCr
}

// updateThermoregulation updates skin blood flow, sweating/evaporation, shivering metabolism, and alpha.
func updateThermoregulation(st *simState) {
	tBody := st.alfa*st.tSkin + (1.0-st.alfa)*st.tCore
	// Control signals
	skSig := st.tSkin - tempSkinNeutralC
	warmSk := math.Max(0, skSig)
	colds := math.Max(0, -skSig)
	cRegSig := st.tCore - tempCoreNeutralC
	cWarm := math.Max(0, cRegSig)
	cCold := math.Max(0, -cRegSig)
	bdSig := tBody - (alphaInitial*tempSkinNeutralC + (1.0-alphaInitial)*tempCoreNeutralC)
	warmB := math.Max(0, bdSig)

	// Blood flow
	st.mBl = (skinBloodFlowNeutralConst + cDilCoeff*cWarm) / (1.0 + cStrCoeff*colds)
	st.mBl = math.Max(mBlMin, math.Min(mBlMax, st.mBl))

	// Sweating/evaporation
	mRsw := cSwCoeff * warmB * math.Exp(warmSk/sweatWarmSkDiv)
	if mRsw > mRswMax {
		mRsw = mRswMax
	}
	eRsw := eRswCoeff * mRsw
	rEa := 1.0 / (st.lr * st.fACL * st.hCc)
	rEcl := st.rClo / (st.lr * st.iCl)
	_ = st.rm - st.qRes - st.cRes - st.qSensible
	eMax := (math.Exp(esA-esB/(st.tSkin+esC)) - st.vaporPressure) / (rEa + rEcl)
	if eMax == 0 {
		eMax = eMaxZeroGuard
	}
	pRsw := eRsw / eMax
	st.w = skinWetBase + skinWetSlope*pRsw
	eDiff := st.w*eMax - eRsw
	if st.w > st.wMax {
		st.w = st.wMax
		pRsw = st.wMax / skinWetSlope
		eRsw = pRsw * eMax
		eDiff = skinWetBase * (1.0 - pRsw) * eMax
	}
	if eMax < 0 {
		eDiff = 0
		eRsw = 0
		st.w = st.wMax
	}
	st.eSkin = eRsw + eDiff
	_ = eRsw / eRswCoeff

	// Metabolism/shivering and alpha update
	metShivering := metShiveringCoeff * colds * cCold
	m := st.rm + metShivering
	st.m = m
	st.alfa = alphaUpdateA0 + alphaUpdateA1/(st.mBl+alphaUpdateA2)

	// Update respiration terms for next step with new m
	st.qRes = latentRespCoeff * m * (latentRespTemp - st.vaporPressure)
	st.cRes = sensibleRespCoeff * m * (sensibleRespTemp - st.tdb)
}
