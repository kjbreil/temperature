package calculations

import (
	"errors"
	"math"
	"reflect"

	"github.com/kjbreil/temperature/pkg/temp"
)

// ExtendedHeatIndex implements the Lu and Romps (2022) extended heat index model
// Based on "Extending the Heat Index" published in Journal of Applied Meteorology and Climatology
// Source: https://romps.org/papers/pubdata/2020/heatindex/heatindex.py
// Paper: https://romps.berkeley.edu/papers/pubdata/2020/heatindex/20heatindex.pdf
//
// The extended heat index addresses limitations of the traditional heat index by:
// 1. Extending coverage to extreme temperature/humidity combinations
// 2. Using physiological modeling to determine optimal behavioral/physiological responses
// 3. Dividing the temperature-humidity space into regions based on human thermoregulation
//
// The model considers:
// - Core temperature regulation (maintained at 310K for healthy humans)
// - Clothing fraction (φ) - fraction of skin covered by clothing
// - Skin resistance (Rs) - related to blood flow controlling heat/mass transfer
// - Fabric resistance (Rf) - proportional to clothing thickness
// - Various boundary layer resistances for heat and mass transfer.
func ExtendedHeatIndex(temperature temp.Temp, relativeHumidity float64) (temp.Temp, error) {
	// Convert relative humidity from percentage to fraction
	relativeHumidityFraction := relativeHumidity / percentToFraction

	// Find the equilibrium physiological state and determine which physiological region we're in
	equilibriumState, err := findEquilibriumState(temperature.Kelvin, relativeHumidityFraction)
	if err != nil {
		return temp.Temp{}, err
	}

	// Calculate the heat index temperature based on the equilibrium physiological state
	var heatIndexTemperature float64
	switch equilibriumState.region {
	case RegionPhi, RegionRf, RegionRs, RegionRsStar, RegionDTcdt:
		heatIndexTemperature, err = findHeatIndexTemperature(equilibriumState)
		if err != nil {
			return temp.Temp{}, err
		}
	case RegionUnknown:
		return temp.Temp{}, errors.New("unknown physiological region from equilibrium state")
	default:
		// Safety fallback for any future enum values
		return temp.Temp{}, errors.New("unsupported physiological region")
	}

	// Handle edge case where input temperature is absolute zero
	if temperature.Kelvin == 0.0 {
		heatIndexTemperature = 0.0
	}

	return temp.Kelvin(heatIndexTemperature), nil
}

// Conversion and calculation constants.
const (
	percentToFraction                 = 100.0
	coreTemperatureKelvin             = 310.0
	skinHeatResistanceDefault         = 0.0387
	powerExponentBodySurface          = 5
	bodyMassExponent                  = 0.425
	bodyHeightExponent                = 0.725
	minValueClamp                     = 0.0
	bodySurfaceAreaCoefficient        = 0.202
	standardMassTransferResistance    = 52.1
	massTransferResistanceCoefficient = 600000000.0
	bisectionMidpointDivisor          = 2.0
	clothingThicknessConversionFactor = 1000.0
	bloodFlowConversionFactor         = 60.0
	temperatureRateConversionFactor   = 3600.0
	massTransferBaseResistance        = 60.6
)

// Heat transfer coefficients for different surface layers.
const (
	convectiveCoeffExposed       = 17.4
	radiationViewFactorExposed   = 0.85
	convectiveCoeffClothed       = 11.6
	radiationViewFactorClothed   = 0.79
	convectiveCoeffUnclothed     = 12.3
	radiationViewFactorUnclothed = 0.8
	convectiveCoeffDefault       = 12.0
	radiationViewFactorDefault   = 0.8
)

// Physical constants for thermodynamic calculations.
const (
	// Triple point temperature (K) - temperature where all three phases coexist.
	triplePointTempK = 273.16

	// Triple point pressure (Pa) - pressure at the triple point.
	triplePointPressurePa = 611.65

	// Latent heat of vaporization at triple point (J/kg).
	latentHeatVaporization = 2374000.0

	// Latent heat of sublimation at triple point (J/kg).
	latentHeatSublimation = 333700.0

	// Specific gas constant for dry air (J/(kg·K)).
	gasConstantDryAir = 287.04

	// Specific gas constant for water vapor (J/(kg·K)).
	gasConstantWaterVapor = 461.0

	// Specific heat capacity of dry air at constant volume (J/(kg·K)).
	specificHeatDryAirConstantVolume = 719.0

	// Specific heat capacity of water vapor at constant volume (J/(kg·K)).
	specificHeatWaterVaporConstantVolume = 1418.0

	// Specific heat capacity of liquid water at constant volume (J/(kg·K)).
	specificHeatLiquidWaterConstantVolume = 4119.0

	// Specific heat capacity of solid ice at constant volume (J/(kg·K)).
	specificHeatIceConstantVolume = 1861.0

	// Specific heat capacity of dry air at constant pressure (J/(kg·K)).
	specificHeatDryAirConstantPressure = specificHeatDryAirConstantVolume + gasConstantDryAir

	// Specific heat capacity of water vapor at constant pressure (J/(kg·K)).
	specificHeatWaterVaporConstantPressure = specificHeatWaterVaporConstantVolume + gasConstantWaterVapor

	// Lewis number for heat and mass transfer (dimensionless).
	lewisNumber = 124.0

	// Effective relative humidity of saline solution (dimensionless)
	// Represents the reduced water activity due to salt in human sweat.
	effectiveRelativeHumiditySaline = 0.9

	// Normal human core temperature (K).
	coreTempK = 310.0
)

// Numerical solution parameters.
const (
	// Maximum iterations for numerical root finding.
	maxIterations = 100
	// Reference vapor pressure for heat-index search humidity (Pa).
	referenceVaporPressurePa = 1600.0
)

// String constants for consistency.
const (
	// unknownString represents unknown values in string representations.
	unknownString = "unknown"
)

// Human physiological parameters.
const (
	// Metabolic rate per unit skin area for walking (W/m²)
	// Represents the heat production rate of the human body during moderate activity.
	metabolicRateWPerM2 = 180.0

	// Average human body mass (kg)
	// Used for calculating body surface area and heat capacity.
	averageBodyMassKg = 83.6

	// Average human height (m)
	// Used for calculating body surface area using the DuBois formula.
	averageBodyHeightM = 1.69
)

// coreVaporPressurePa returns the vapor pressure at core temperature modified by saline effect.
// This is calculated dynamically since it depends on function calls.
func coreVaporPressurePa() float64 {
	return effectiveRelativeHumiditySaline * saturatedVaporPressure(coreTempK)
}

// saturatedVaporPressure calculates the saturated vapor pressure at temperature T
// using the Clausius-Clapeyron equation with temperature-dependent heat capacity
// Returns saturated vapor pressure in Pa.
//
// Plain English explanation:
//   - This function gives the pressure of water vapor that would be in equilibrium
//     with liquid (or ice) water at a given temperature. It's the maximum amount
//     of moisture air can hold at that temperature before condensation (or frost)
//     forms. Scientists use this value to turn relative humidity into an absolute
//     vapor pressure (how much water is actually in the air).
//   - We treat temperatures below the water triple point (273.16 K) differently
//     because water is solid (ice) there, so the formula includes the energy to
//     sublimate ice. Above the triple point the formula uses the evaporation
//     energy for liquid water.
func saturatedVaporPressure(temperatureK float64) float64 {
	switch {
	case temperatureK == 0:
		return 0.0
	case temperatureK < triplePointTempK:
		// Below triple point: sublimation (solid to vapor)
		return triplePointPressurePa *
			math.Pow(
				temperatureK/triplePointTempK,
				(specificHeatWaterVaporConstantPressure-specificHeatIceConstantVolume)/gasConstantWaterVapor,
			) *
			math.Exp(
				(latentHeatVaporization+latentHeatSublimation-(specificHeatWaterVaporConstantVolume-specificHeatIceConstantVolume)*triplePointTempK)/gasConstantWaterVapor*(1.0/triplePointTempK-1.0/temperatureK),
			)
	default:
		// Above triple point: evaporation (liquid to vapor)
		return triplePointPressurePa *
			math.Pow(
				temperatureK/triplePointTempK,
				(specificHeatWaterVaporConstantPressure-specificHeatLiquidWaterConstantVolume)/gasConstantWaterVapor,
			) *
			math.Exp(
				(latentHeatVaporization-(specificHeatWaterVaporConstantVolume-specificHeatLiquidWaterConstantVolume)*triplePointTempK)/gasConstantWaterVapor*(1.0/triplePointTempK-1.0/temperatureK),
			)
	}
}

// latentHeatOfEvaporation calculates the latent heat of evaporation at temperature T
// Accounts for temperature dependence of the latent heat
// Returns latent heat in J/kg.
//
// Plain English explanation:
//   - Latent heat is the energy required to turn liquid water into vapor. This
//     energy depends slightly on temperature, and we adjust the standard number
//     to the current temperature. The value is used when converting between
//     water mass flux and energy (heat) flux during evaporation and respiration.
func latentHeatOfEvaporation(temperatureK float64) float64 {
	return latentHeatVaporization +
		(specificHeatWaterVaporConstantVolume-specificHeatLiquidWaterConstantVolume)*(temperatureK-triplePointTempK) +
		gasConstantWaterVapor*temperatureK
}

// respiratoryHeatLoss calculates the heat loss through respiration
// Based on the enthalpy difference between inspired and expired air
// Returns heat loss in W/m².
//
// Plain English explanation:
//   - When we breathe, we inhale air that is typically cooler and drier than our
//     body. As that air is warmed and humidified inside the lungs, some metabolic
//     heat is lost. This function estimates that loss per square meter of skin.
//   - The formula combines two effects: warming the inhaled air (sensible heat)
//     and evaporating water into it (latent heat). We multiply by a small
//     efficiency factor to represent that only a fraction of metabolic heat is
//     lost this way.
func respiratoryHeatLoss(ambientTempK float64, ambientVaporPressurePa float64) float64 {
	// Standard atmospheric pressure (Pa)
	standardAtmosphericPressurePa := 101300.0

	// Respiratory efficiency factor (dimensionless)
	// Represents the fraction of metabolic heat lost through respiration
	respiratoryEfficiency := 1.43e-06

	return respiratoryEfficiency * metabolicRateWPerM2 *
		(specificHeatDryAirConstantPressure*(coreTempK-ambientTempK) +
			latentHeatOfEvaporation(coreTemperatureKelvin)*gasConstantDryAir/(standardAtmosphericPressurePa*gasConstantWaterVapor)*(coreVaporPressurePa()-ambientVaporPressurePa))
}

// skinMassTransferResistance calculates the mass transfer resistance at the skin surface
// This is related to the skin's ability to transport water vapor
// Returns mass transfer resistance in s/m.
//
// Plain English explanation:
//   - This function converts a thermal resistance (how hard it is for heat to
//     leave the skin) into a mass-transfer resistance (how hard it is for water
//     vapor to leave the skin). The two processes are related but not identical.
//   - The code uses an empirical relationship (a physics-inspired fit) to map
//     skin heat resistance into an effective vapor transport resistance. A
//     special-case value is handled because that common value maps to a known
//     standard mass-transfer coefficient.
func skinMassTransferResistance(skinHeatResistanceKM2W float64) float64 {
	// Special case for standard skin resistance value
	if reflect.DeepEqual(skinHeatResistanceKM2W, skinHeatResistanceDefault) {
		return standardMassTransferResistance
	}
	// General relationship between heat and mass transfer resistance
	// Based on the Lewis analogy with an empirical correction factor
	return massTransferResistanceCoefficient * math.Pow(skinHeatResistanceKM2W, powerExponentBodySurface)
}

// calculateThermalResistance computes the combined convective and radiative thermal resistance
// Uses the linearized radiation heat transfer coefficient
// Returns thermal resistance in K·m²/W.
//
// Plain English explanation:
//   - Heat leaves the skin (or clothing surface) by two main routes: convection
//     (air flowing past the surface) and radiation (infrared emission). This
//     function calculates the combined effect as a thermal resistance — a higher
//     value means it's harder for heat to leave.
//   - The code linearizes the radiation term so it can be added to the convection
//     coefficient, returning the reciprocal as the resistance.
func calculateThermalResistance(surfaceTempK, ambientTempK,
	convectiveCoefficient, radiationViewFactor float64) float64 {
	// Stefan-Boltzmann constant (W/(m²·K⁴))
	stefanBoltzmannConstant := 5.67e-08

	// Skin emissivity (dimensionless)
	// Human skin has high emissivity in the thermal infrared range
	skinEmissivity := 0.97

	// Linearized radiation heat transfer coefficient (W/(m²·K))
	// Approximates radiation heat transfer as linear in temperature difference
	radiationHeatTransferCoefficient := skinEmissivity * radiationViewFactor *
		stefanBoltzmannConstant * (surfaceTempK*surfaceTempK + ambientTempK*ambientTempK) *
		(surfaceTempK + ambientTempK)

	// Combined heat transfer coefficient (convection + radiation)
	totalHeatTransferCoefficient := convectiveCoefficient + radiationHeatTransferCoefficient

	// Thermal resistance is the reciprocal of heat transfer coefficient
	return 1.0 / totalHeatTransferCoefficient
}

// SurfaceLayer classifies the boundary-layer context used for heat/mass transfer
// around the skin or clothing. Centralizing these improves readability and keeps
// coefficients consistent across calculations.
type SurfaceLayer int

const (
	SurfaceUnknown   SurfaceLayer = iota
	SurfaceExposed                // exposed skin in typical conditions
	SurfaceClothed                // skin covered by fabric/clothing
	SurfaceUnclothed              // naked skin in stressed/extreme conditions (different flow/view)
)

// layerProps returns the convective coefficient (W/m²·K) and radiation view factor
// for a given surface layer.
func layerProps(layer SurfaceLayer) (float64, float64) {
	switch layer {
	case SurfaceExposed:
		return convectiveCoeffExposed, radiationViewFactorExposed
	case SurfaceClothed:
		return convectiveCoeffClothed, radiationViewFactorClothed
	case SurfaceUnclothed:
		return convectiveCoeffUnclothed, radiationViewFactorUnclothed
	case SurfaceUnknown:
		// conservative fallback for unknown surface types
		return convectiveCoeffDefault, radiationViewFactorDefault
	default:
		// conservative fallback
		return convectiveCoeffDefault, radiationViewFactorDefault
	}
}

// String implements fmt.Stringer for SurfaceLayer for easier debugging and logs.
func (l SurfaceLayer) String() string {
	switch l {
	case SurfaceExposed:
		return "exposed"
	case SurfaceClothed:
		return "clothed"
	case SurfaceUnclothed:
		return "unclothed"
	case SurfaceUnknown:
		return unknownString
	default:
		return unknownString
	}
}

// thermalResistanceForLayer computes the air-side thermal resistance for a layer.
func thermalResistanceForLayer(surfaceTempK, ambientTempK float64, layer SurfaceLayer) float64 {
	h, vf := layerProps(layer)
	return calculateThermalResistance(surfaceTempK, ambientTempK, h, vf)
}

// massTransferResistanceForLayer returns the air-side mass-transfer resistance (s/m)
// derived from the same convective coefficient via the Lewis analogy constants used here.
func massTransferResistanceForLayer(layer SurfaceLayer) float64 {
	h, _ := layerProps(layer)
	return massTransferBaseResistance / h
}

// Region represents the physiological region classification for thermoregulation.
// Possible values: phi (behavioral/clothing), Rf (fabric resistance), Rs (skin resistance),
// Rs* (skin resistance limited by saline saturation), dTcdt (core temp rate cannot be maintained).
// Using an int-backed enum for compactness and performance.
type Region int

const (
	RegionUnknown Region = iota
	RegionPhi
	RegionRf
	RegionRs
	RegionRsStar
	RegionDTcdt
)

// String returns a human-readable identifier for the Region.
func (r Region) String() string {
	switch r {
	case RegionPhi:
		return "phi"
	case RegionRf:
		return "Rf"
	case RegionRs:
		return "Rs"
	case RegionRsStar:
		return "Rs*"
	case RegionDTcdt:
		return "dTcdt"
	case RegionUnknown:
		return unknownString
	default:
		return unknownString
	}
}

// PhysiologicalState represents the human body's physiological response to environmental conditions
// Each field corresponds to a variable that the body can adjust to maintain thermal equilibrium.
type PhysiologicalState struct {
	// region identifies which physiological region the body is operating in
	// Possible values: RegionPhi, RegionRf, RegionRs, RegionRsStar, RegionDTcdt
	region Region

	// clothingCoverageFraction represents the fraction of skin covered by clothing (0-1)
	// In region "phi", this is the primary variable adjusted by behavior
	clothingCoverageFraction float64

	// fabricThermalResistance is the thermal resistance of clothing fabric (K·m²/W)
	// In region "Rf", this is adjusted by wearing appropriate clothing layers
	fabricThermalResistance float64

	// skinThermalResistance is the thermal resistance related to skin blood flow (K·m²/W)
	// In regions "Rs" and "Rs*", this is adjusted by physiological vasodilation
	skinThermalResistance float64

	// coreTempRateKS is the rate of change of core temperature (K/s)
	// In region "dTcdt", the body cannot maintain thermal equilibrium
	coreTempRateKS float64
}

// findEquilibriumState computes the physiological equilibrium for a human exposed to
// a given ambient temperature and humidity. It returns a PhysiologicalState describing
// how the body would respond (behaviorally and physiologically) to try to maintain
// a stable core temperature.
//
// High-level, plain-English overview of what this function does:
//   - The human body exchanges heat and moisture with the environment through
//     several pathways: skin conduction/convection/radiation, evaporation (sweating),
//     and respiration. The body can adjust some things to help regulate temperature:
//     change how much skin is covered by clothing, alter blood flow to the skin (so
//     called "skin resistance"), or pick clothing with different insulation.
//   - This function builds simple but physically motivated equations for the heat
//     and moisture balances at the skin and clothing surfaces and then solves those
//     equations to find temperatures and resistances where the net heat flux is zero
//     (or to determine that the body cannot maintain equilibrium).
//   - The function divides conditions into regions that correspond to different
//     regulatory strategies (from the Lu & Romps paper):
//   - Region I (phi): Adjust clothing coverage fraction (behavioral)
//   - Region II (Rf): Adjust fabric/clothing resistance (choose thicker/thinner clothes)
//   - Region III (Rs): Adjust skin thermal resistance via blood flow
//   - Region IV (Rs*): Similar to Region III but with a limit on evaporation due to saline
//   - Region V (dTcdt): Unable to maintain core temperature; core temperature will rise
//
// Step-by-step (non-mathematician):
//  1. Convert relative humidity into an absolute vapor pressure (how much water is actually in the air).
//  2. Use simple physical formulas to estimate how heat and moisture move from the body to the air
//     for both exposed and clothed skin. These formulas include conduction/convection, radiation,
//     and evaporation terms.
//  3. Solve a small set of nonlinear equations (using the numerical solver) to find the skin and
//     fabric temperatures that make the heat and moisture flows consistent with the body's heat
//     production and the chosen control strategy.
//  4. Compare a few different clothing scenarios (fully exposed, mixed exposed+clothed, or naked)
//     and pick the one that can achieve equilibrium. If none can, compute how fast the core temperature
//     will rise (Region V).
//
// The implementation is deliberately approximate: it's intended to capture the physical
// behaviour qualitatively and to provide a robust mapping to the extended heat index,
// not to be a full clinical thermal model.
// calculateInitialParameters calculates initial physiological parameters for equilibrium state.
func calculateInitialParameters(
	ambientTempK, relativeHumidityFraction float64,
) (float64, float64, float64, float64, float64, float64, float64, float64, float64) {
	// Calculate ambient vapor pressure from relative humidity
	ambientVaporPressurePa := relativeHumidityFraction * saturatedVaporPressure(ambientTempK)

	// Initial values for physiological parameters
	skinThermalResistance := 0.0387  // Standard skin resistance (K·m²/W)
	clothingCoverageFraction := 0.84 // Standard clothing fraction (dimensionless)
	numericalTolerance := 1e-08      // Convergence tolerance for numerical solver

	// Mass transfer resistances for different skin configurations using centralized layer props
	unclothedMassTransferResistance := massTransferResistanceForLayer(SurfaceUnclothed)
	exposedMassTransferResistance := massTransferResistanceForLayer(SurfaceExposed)
	clothedMassTransferResistance := massTransferResistanceForLayer(SurfaceClothed)

	// Calculate body surface area using the DuBois formula
	bodySurfaceAreaM2 := bodySurfaceAreaCoefficient * math.Pow(
		averageBodyMassKg,
		bodyMassExponent,
	) * math.Pow(
		averageBodyHeightM,
		bodyHeightExponent,
	)

	// Specific heat capacity of human body core (J/(kg·K))
	specificCoreHeatCapacity := 3492.0

	// Heat capacity of the body core per unit skin area (J/(m²·K))
	coreHeatCapacityPerSkinArea := averageBodyMassKg * specificCoreHeatCapacity / bodySurfaceAreaM2

	return ambientVaporPressurePa, skinThermalResistance, clothingCoverageFraction, numericalTolerance,
		unclothedMassTransferResistance, exposedMassTransferResistance, clothedMassTransferResistance,
		bodySurfaceAreaM2, coreHeatCapacityPerSkinArea
}

// calculateSkinAndFabricTemperatures calculates skin and fabric temperatures for equilibrium state.
func calculateSkinAndFabricTemperatures(
	ambientTempK, ambientVaporPressurePa, skinThermalResistance, numericalTolerance float64,
	exposedMassTransferResistance, clothedMassTransferResistance float64,
) (float64, float64, error) {
	// Mass transfer rates for different skin configurations
	massTransferRateExposed := (coreVaporPressurePa() - ambientVaporPressurePa) / (skinMassTransferResistance(skinThermalResistance) + exposedMassTransferResistance)
	massTransferRateClothed := (coreVaporPressurePa() - ambientVaporPressurePa) / (skinMassTransferResistance(skinThermalResistance) + clothedMassTransferResistance)

	// Solve for skin temperature in exposed skin configuration
	skinTempK, err := numericalSolve(func(skinTemp float64) (float64, error) {
		return (skinTemp-ambientTempK)/exposedSkinAirResistance(skinTemp, ambientTempK) +
			(coreVaporPressurePa()-ambientVaporPressurePa)/(skinMassTransferResistance(skinThermalResistance)+exposedMassTransferResistance) -
			(coreTempK-skinTemp)/skinThermalResistance, nil
	},
		math.Max(0, math.Min(coreTempK, ambientTempK)-skinThermalResistance*math.Abs(massTransferRateExposed)),
		math.Max(coreTempK, ambientTempK)+skinThermalResistance*math.Abs(massTransferRateExposed),
		numericalTolerance,
	)
	if err != nil {
		return 0, 0, err
	}

	// Solve for fabric temperature in clothed skin configuration
	fabricTempK, err := numericalSolve(
		func(fabricTemp float64) (float64, error) {
			return (fabricTemp-ambientTempK)/clothedSkinAirResistance(fabricTemp, ambientTempK) +
				(coreVaporPressurePa()-ambientVaporPressurePa)/(skinMassTransferResistance(skinThermalResistance)+clothedMassTransferResistance) -
				(coreTempK-fabricTemp)/skinThermalResistance, nil
		},
		math.Max(
			minValueClamp,
			math.Min(coreTempK, ambientTempK)-skinThermalResistance*math.Abs(massTransferRateClothed),
		),
		math.Max(coreTempK, ambientTempK)+skinThermalResistance*math.Abs(massTransferRateClothed),
		numericalTolerance,
	)
	if err != nil {
		return 0, 0, err
	}

	return skinTempK, fabricTempK, nil
}

// calculateHeatFluxes calculates heat fluxes for different clothing configurations.
func calculateHeatFluxes(
	ambientTempK, ambientVaporPressurePa, skinTempK, fabricTempK, clothingCoverageFraction, skinThermalResistance float64,
	unclothedMassTransferResistance float64,
) (float64, float64, float64) {
	// Calculate heat fluxes for different clothing configurations
	// Flux1: heat flux with exposed skin only
	heatFluxExposedSkin := metabolicRateWPerM2 - respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa) -
		(1.0-clothingCoverageFraction)*(coreTempK-skinTempK)/skinThermalResistance

	// Flux2: heat flux with both exposed and clothed skin
	heatFluxMixedClothing := metabolicRateWPerM2 - respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa) -
		(1.0-clothingCoverageFraction)*(coreTempK-skinTempK)/skinThermalResistance -
		clothingCoverageFraction*(coreTempK-fabricTempK)/skinThermalResistance

	// Calculate heat flux for naked body (no clothing)
	heatFluxNaked := metabolicRateWPerM2 - respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa) -
		(coreTempK-ambientTempK)/unclothedSkinAirResistance(coreTempK, ambientTempK) -
		(effectiveRelativeHumiditySaline*saturatedVaporPressure(coreTempK)-ambientVaporPressurePa)/unclothedMassTransferResistance

	return heatFluxExposedSkin, heatFluxMixedClothing, heatFluxNaked
}

// handleExtremeThermalConditions handles regions III, IV, and V for extreme thermal conditions.
func handleExtremeThermalConditions(
	ambientTempK, ambientVaporPressurePa, numericalTolerance float64,
	unclothedMassTransferResistance, coreHeatCapacityPerSkinArea, heatFluxNaked float64,
) (PhysiologicalState, error) {
	fabricThermalResistance := 0.0
	clothingCoverageFraction := 0.84 // Standard clothing fraction
	coreTempRateKS := 0.0
	var skinThermalResistance float64

	if heatFluxNaked < 0.0 {
		// Region III or IV: Adjust skin resistance (blood flow)
		skinTempK, err := numericalSolve(func(skinTemp float64) (float64, error) {
			return (skinTemp-ambientTempK)/unclothedSkinAirResistance(skinTemp, ambientTempK) +
				(coreVaporPressurePa()-ambientVaporPressurePa)/(skinMassTransferResistance((coreTempK-skinTemp)/(metabolicRateWPerM2-respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa)))+unclothedMassTransferResistance) -
				(metabolicRateWPerM2 - respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa)), nil
		}, 0.0, coreTempK, numericalTolerance)
		if err != nil {
			return PhysiologicalState{}, err
		}

		// Calculate required skin resistance
		skinThermalResistance = (coreTempK - skinTempK) / (metabolicRateWPerM2 - respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa))
		regionName := RegionRs

		// Check if skin vapor pressure exceeds saline saturation limit
		skinVaporPressurePa := coreVaporPressurePa() - (coreVaporPressurePa()-ambientVaporPressurePa)*skinMassTransferResistance(
			skinThermalResistance,
		)/(skinMassTransferResistance(skinThermalResistance)+unclothedMassTransferResistance)
		if skinVaporPressurePa > effectiveRelativeHumiditySaline*saturatedVaporPressure(skinTempK) {
			// Region IV: Skin vapor pressure limited by saline saturation
			skinTempK, err = numericalSolve(func(skinTemp float64) (float64, error) {
				return (skinTemp-ambientTempK)/unclothedSkinAirResistance(skinTemp, ambientTempK) +
					(effectiveRelativeHumiditySaline*saturatedVaporPressure(skinTemp)-ambientVaporPressurePa)/unclothedMassTransferResistance -
					(metabolicRateWPerM2 - respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa)), nil
			}, 0.0, coreTempK, numericalTolerance)
			if err != nil {
				return PhysiologicalState{}, err
			}
			skinThermalResistance = (coreTempK - skinTempK) / (metabolicRateWPerM2 - respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa))
			regionName = RegionRsStar
		}

		return PhysiologicalState{
			region:                   regionName,
			clothingCoverageFraction: clothingCoverageFraction,
			fabricThermalResistance:  fabricThermalResistance,
			skinThermalResistance:    skinThermalResistance,
			coreTempRateKS:           coreTempRateKS,
		}, nil
	}

	// Region V: Heat stress - core temperature cannot be maintained
	skinThermalResistance = 0.0
	regionName := RegionDTcdt
	// Calculate rate of core temperature rise
	coreTempRateKS = 1.0 / coreHeatCapacityPerSkinArea * heatFluxNaked

	return PhysiologicalState{
		region:                   regionName,
		clothingCoverageFraction: clothingCoverageFraction,
		fabricThermalResistance:  fabricThermalResistance,
		skinThermalResistance:    skinThermalResistance,
		coreTempRateKS:           coreTempRateKS,
	}, nil
}

func findEquilibriumState(ambientTempK float64, relativeHumidityFraction float64) (PhysiologicalState, error) {
	// Calculate initial parameters
	ambientVaporPressurePa, skinThermalResistance, clothingCoverageFraction, numericalTolerance,
		unclothedMassTransferResistance, exposedMassTransferResistance, clothedMassTransferResistance,
		_, coreHeatCapacityPerSkinArea := calculateInitialParameters(ambientTempK, relativeHumidityFraction)

	// Calculate skin and fabric temperatures
	skinTempK, fabricTempK, err := calculateSkinAndFabricTemperatures(
		ambientTempK,
		ambientVaporPressurePa,
		skinThermalResistance,
		numericalTolerance,
		exposedMassTransferResistance,
		clothedMassTransferResistance,
	)
	if err != nil {
		return PhysiologicalState{}, err
	}

	// Calculate heat fluxes for different configurations
	heatFluxExposedSkin, heatFluxMixedClothing, heatFluxNaked := calculateHeatFluxes(
		ambientTempK,
		ambientVaporPressurePa,
		skinTempK,
		fabricTempK,
		clothingCoverageFraction,
		skinThermalResistance,
		unclothedMassTransferResistance,
	)

	// Determine which physiological region we're in based on heat flux balance
	switch {
	case heatFluxExposedSkin <= 0.0:
		// Region I: Adjust clothing fraction to maintain thermal equilibrium
		clothingCoverageFraction = 1.0 - (metabolicRateWPerM2-respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa))*skinThermalResistance/(coreTempK-skinTempK)
		fabricThermalResistance := math.Inf(1) // Infinite resistance (perfect insulation)
		return PhysiologicalState{
			region:                   RegionPhi,
			clothingCoverageFraction: clothingCoverageFraction,
			fabricThermalResistance:  fabricThermalResistance,
			skinThermalResistance:    skinThermalResistance,
			coreTempRateKS:           0.0,
		}, nil

	case heatFluxMixedClothing <= 0.0:
		// Region II: Adjust fabric resistance by choosing appropriate clothing
		effectiveSkinTempK := coreTempK - (metabolicRateWPerM2-respiratoryHeatLoss(ambientTempK, ambientVaporPressurePa))*skinThermalResistance/clothingCoverageFraction +
			(1.0/clothingCoverageFraction-1.0)*(coreTempK-skinTempK)

		// Solve for fabric temperature with variable fabric resistance
		fabricTempK, err = numericalSolve(func(fabricTemp float64) (float64, error) {
			return (fabricTemp-ambientTempK)/clothedSkinAirResistance(fabricTemp, ambientTempK) +
				(coreVaporPressurePa()-ambientVaporPressurePa)*(fabricTemp-ambientTempK)/((skinMassTransferResistance(skinThermalResistance)+clothedMassTransferResistance)*(fabricTemp-ambientTempK)+lewisNumber*clothedSkinAirResistance(fabricTemp, ambientTempK)*(effectiveSkinTempK-fabricTemp)) -
				(coreTempK-effectiveSkinTempK)/skinThermalResistance, nil
		}, ambientTempK, effectiveSkinTempK, numericalTolerance)
		if err != nil {
			return PhysiologicalState{}, err
		}

		// Calculate required fabric resistance
		fabricThermalResistance := clothedSkinAirResistance(
			fabricTempK,
			ambientTempK,
		) * (effectiveSkinTempK - fabricTempK) / (fabricTempK - ambientTempK)
		return PhysiologicalState{
			region:                   RegionRf,
			clothingCoverageFraction: clothingCoverageFraction,
			fabricThermalResistance:  fabricThermalResistance,
			skinThermalResistance:    skinThermalResistance,
			coreTempRateKS:           0.0,
		}, nil

	default:
		// Regions III, IV, and V: Extreme conditions requiring physiological adjustments
		return handleExtremeThermalConditions(
			ambientTempK,
			ambientVaporPressurePa,
			numericalTolerance,
			unclothedMassTransferResistance,
			coreHeatCapacityPerSkinArea,
			heatFluxNaked,
		)
	}
}

// findHeatIndexTemperature determines the "heat index" temperature that corresponds
// to a previously computed physiological state. The function takes a PhysiologicalState
// (which encodes how a hypothetical healthy human would respond to an environment)
// and finds the air temperature (in Kelvin) at which someone would experience the
// same physiological response if the humidity were set to a specific reference.
//
// Plain English description of what this function does:
//   - We already computed how a human would behave/adjust in a particular environment
//     (for example: how much skin is covered by clothing, how much blood flow increases,
//     how quickly core temperature would rise, etc.). That behavior is captured in
//     the PhysiologicalState argument.
//   - This function asks: "At what air temperature would a standard reference humidity
//     produce the same physiological behavior?" The answer is the extended heat index
//     temperature for that physiological state.
//
// How it works (non-mathematician summary):
//  1. The function uses a numerical root-finding routine (a simple bisection solver)
//     to search for a temperature where a target quantity from a newly computed
//     equilibrium state equals the same quantity in the supplied physiological state.
//     For example, if the supplied state indicates a clothingCoverageFraction of 0.6,
//     we search for the temperature where a freshly computed equilibrium has that
//     same clothingCoverageFraction.
//  2. Different physiological regions correspond to different quantities that the
//     body adjusts. The function switches on the region and searches for a temperature
//     that matches the relevant quantity:
//     - RegionPhi: behavioral/clothing region — match clothing coverage fraction
//     - RegionRf: fabric/clothing thickness region — match fabric (clothing) resistance
//     - RegionRs / RegionRsStar: skin/blood-flow regions — match skin thermal resistance
//     - RegionDTcdt: overwhelmed region — match the rate of change of core temperature
//  3. Where applicable, the function uses a fixed reference vapor pressure to
//     set the humidity used during the search. This provides consistent comparisons
//     across regions.
//
// Important notes for readers without deep math background:
//   - The function does not directly compute the heat index via a closed-form
//     formula. Instead it asks a helper (findEquilibriumState) to recompute the
//     physiological equilibrium at many trial temperatures until the desired
//     physiological quantity lines up — that trial temperature is the answer.
//   - The numerical search bounds and reference vapor pressure are chosen to
//     bracket realistic physical values and make the search robust.
func findHeatIndexTemperature(physiologicalState PhysiologicalState) (float64, error) {
	var heatIndexTemp float64
	var err error

	// Numerical solution parameters for heat index calculation
	temperatureTolerance := 1e-08

	// Centralize search bounds per region for readability
	type bounds struct{ lo, hi float64 }
	regionBounds := map[Region]bounds{
		RegionPhi:     {0.0, 240.0},
		RegionRf:      {230.0, 300.0},
		RegionRs:      {295.0, 350.0},
		RegionRsStar:  {295.0, 350.0},
		RegionDTcdt:   {340.0, 1000.0},
		RegionUnknown: {273.0, 373.0}, // reasonable fallback range
	}

	switch physiologicalState.region {
	case RegionPhi:
		// Region I: behavioral/clothing control
		heatIndexTemp, err = numericalSolve(func(temperature float64) (float64, error) {
			var state PhysiologicalState
			state, err = findEquilibriumState(temperature, 1.0)
			return state.clothingCoverageFraction - physiologicalState.clothingCoverageFraction, err
		}, regionBounds[RegionPhi].lo, regionBounds[RegionPhi].hi, temperatureTolerance)
		if err != nil {
			return 0, err
		}

	case RegionRf:
		// Region II: clothing/fabric resistance control
		heatIndexTemp, err = numericalSolve(func(temperature float64) (float64, error) {
			var state PhysiologicalState
			state, err = findEquilibriumState(
				temperature,
				math.Min(1.0, referenceVaporPressurePa/saturatedVaporPressure(temperature)),
			)
			return state.fabricThermalResistance - physiologicalState.fabricThermalResistance, err
		}, regionBounds[RegionRf].lo, regionBounds[RegionRf].hi, temperatureTolerance)
		if err != nil {
			return 0, err
		}

	case RegionRs, RegionRsStar:
		// Regions III & IV: skin/blood-flow control
		heatIndexTemp, err = numericalSolve(func(temperature float64) (float64, error) {
			var state PhysiologicalState
			state, err = findEquilibriumState(
				temperature,
				referenceVaporPressurePa/saturatedVaporPressure(temperature),
			)
			return state.skinThermalResistance - physiologicalState.skinThermalResistance, err
		}, regionBounds[physiologicalState.region].lo, regionBounds[physiologicalState.region].hi, temperatureTolerance)
		if err != nil {
			return 0, err
		}

	case RegionDTcdt:
		// Region V: core temperature cannot be maintained
		heatIndexTemp, err = numericalSolve(func(temperature float64) (float64, error) {
			var state PhysiologicalState
			state, err = findEquilibriumState(
				temperature,
				referenceVaporPressurePa/saturatedVaporPressure(temperature),
			)
			return state.coreTempRateKS - physiologicalState.coreTempRateKS, err
		}, regionBounds[RegionDTcdt].lo, regionBounds[RegionDTcdt].hi, temperatureTolerance)
		if err != nil {
			return 0, err
		}
	case RegionUnknown:
		// Defensive: if we ever receive an unknown region, return a clear error
		return 0, errors.New("unknown physiological region in heat index temperature calculation")
	default:
		// Defensive: any future region values are treated as unsupported for now
		return 0, errors.New("unsupported physiological region in heat index temperature calculation")
	}
	return heatIndexTemp, nil
}

// numericalSolve is a simple bisection root-finder used throughout this file.
//
// Plain English explanation:
//   - Many equations in the model cannot be solved with a simple algebraic formula.
//     Instead we ask: "At what temperature (or other variable) does some expression
//     become zero?" The bisection method brackets a root between lowerBound and
//     upperBound and repeatedly halves the interval until it's small enough.
//   - The function expects the caller to provide an interval where the expression
//     changes sign (one end positive, the other negative). It then narrows the
//     interval until the width is below the requested tolerance or until it runs
//     out of iterations.
func numericalSolve(
	f func(temperature float64) (float64, error),
	lowerBound float64,
	upperBound float64,
	tolerance float64,
) (float64, error) {
	var err error
	var functionValueLower, functionValueUpper, functionValueMid float64

	// Evaluate function at bounds
	functionValueLower, err = f(lowerBound)
	if err != nil {
		return 0, err
	}
	functionValueUpper, err = f(upperBound)
	if err != nil {
		return 0, err
	}

	// Check that bounds bracket a root
	if functionValueLower*functionValueUpper > 0.0 {
		return 0, errors.New("initial bounds do not bracket a root in numerical solver")
	}

	// Bisection method iteration
	for iteration := 0; iteration < maxIterations; iteration++ {
		// Calculate midpoint
		midpoint := (lowerBound + upperBound) / bisectionMidpointDivisor

		// Evaluate function at midpoint
		functionValueMid, err = f(midpoint)
		if err != nil {
			return 0, err
		}

		// Update bounds based on sign of function values
		if functionValueUpper*functionValueMid > 0.0 {
			upperBound = midpoint
			functionValueUpper = functionValueMid
		} else {
			lowerBound = midpoint
			// functionValueLower assignment removed as it's never used after this point
		}

		// Check convergence
		if math.Abs(lowerBound-upperBound) < tolerance {
			return midpoint, nil
		}

		// Check for maximum iterations
		if iteration == maxIterations-1 {
			return 0, errors.New("maximum iterations reached in numerical solver")
		}
	}

	return 0, errors.New("numerical solver failed to converge")
}

// ExtendedHeatIndexResult holds the heat index temperature along with detailed physiological information.
type ExtendedHeatIndexResult struct {
	Temperature       *temp.Temp
	Region            string
	ClothingFraction  float64
	ClothingThickness float64
	BloodFlowRate     float64
	CoreTempRate      float64
	Description       string
}

// ExtendedHeatIndexWithInfo calculates the Extended Heat Index and returns detailed physiological information
// similar to the show_info functionality in the original Python implementation.
func ExtendedHeatIndexWithInfo(temperature temp.Temp, relativeHumidity float64) (*ExtendedHeatIndexResult, error) {
	// Calculate the basic heat index
	heatIndexTemp, err := ExtendedHeatIndex(temperature, relativeHumidity)
	if err != nil {
		return nil, err
	}

	// Convert relative humidity from percentage to fraction
	relativeHumidityFraction := relativeHumidity / percentToFraction

	// Find the equilibrium physiological state to get information
	equilibriumState, err := findEquilibriumState(temperature.Kelvin, relativeHumidityFraction)
	if err != nil {
		return nil, err
	}

	result := &ExtendedHeatIndexResult{
		Temperature:       &heatIndexTemp,
		Region:            equilibriumState.region.String(),
		ClothingFraction:  0,
		ClothingThickness: 0,
		BloodFlowRate:     0,
		CoreTempRate:      0,
		Description:       "",
	}

	// Convert physiological values to human-readable units based on region
	switch equilibriumState.region {
	case RegionPhi:
		result.ClothingFraction = equilibriumState.clothingCoverageFraction
		result.Description = "Clothing fraction (fraction of skin covered)"
	case RegionRf:
		// Convert fabric resistance to clothing thickness in cm
		result.ClothingThickness = equilibriumState.fabricThermalResistance * clothingThicknessConversionFactor // Convert to cm equivalent
		result.Description = "Clothing thickness (fabric resistance)"
	case RegionRs, RegionRsStar:
		// Convert skin resistance to blood flow rate in L/min
		result.BloodFlowRate = 1.0 / (equilibriumState.skinThermalResistance * bloodFlowConversionFactor) // Approximate conversion
		result.Description = "Blood flow rate (vasodilation response)"
	case RegionDTcdt:
		// Convert core temperature rate from K/s to K/hour
		result.CoreTempRate = equilibriumState.coreTempRateKS * temperatureRateConversionFactor
		result.Description = "Core temperature rate change (K/hour)"
	case RegionUnknown:
		result.Description = "Unknown physiological region"
	}

	return result, nil
}

// exposedSkinAirResistance calculates the thermal resistance of the air boundary layer
// in contact with exposed skin (used in physiological regions II and III)
// Returns thermal resistance in K·m²/W.
//
// Plain English explanation:
//   - This helper estimates how hard it is for heat to leave an uncovered patch of skin
//     into the surrounding air. It combines a typical convective coefficient (how well
//     the moving air carries heat away) with a view factor for radiation exchange.
//   - The numbers used here (convective coefficient ~17.4, radiation view factor ~0.85)
//     represent a reasonable average for human skin in normal air movement. A larger
//     convective coefficient means heat is removed more easily (lower resistance).
func exposedSkinAirResistance(skinTempK, ambientTempK float64) float64 {
	return thermalResistanceForLayer(skinTempK, ambientTempK, SurfaceExposed)
}

// clothedSkinAirResistance calculates the thermal resistance of the air boundary layer
// in contact with clothing (used in physiological regions II and III)
// Returns thermal resistance in K·m²/W.
//
// Plain English explanation:
//   - When skin is covered by clothing, the immediate air layer moves less and the
//     clothing geometry reduces direct radiation exchange. This helper uses a smaller
//     convective coefficient (~11.6) and a slightly reduced radiation view factor (~0.79)
//     to represent that the air layer next to fabric removes heat less effectively than
//     air next to bare skin. The output is a thermal resistance appropriate for a
//     clothed surface.
func clothedSkinAirResistance(fabricTempK, ambientTempK float64) float64 {
	return thermalResistanceForLayer(fabricTempK, ambientTempK, SurfaceClothed)
}

// unclothedSkinAirResistance calculates the thermal resistance of the air boundary layer
// in contact with exposed skin in extreme conditions (used in physiological regions IV and V)
// Returns thermal resistance in K·m²/W.
//
// Plain English explanation:
//   - This helper represents an intermediate condition used for extreme cases: the skin
//     is exposed but the flow and radiation conditions differ slightly from the normal
//     exposed-skin case (e.g., different posture, sweating, or microclimate). The
//     convective coefficient (~12.3) and view factor (~0.8) are tuned to reflect that
//     intermediate situation. Use this when modeling naked skin heat exchange under
//     stressed conditions.
func unclothedSkinAirResistance(skinTempK, ambientTempK float64) float64 {
	return thermalResistanceForLayer(skinTempK, ambientTempK, SurfaceUnclothed)
}
