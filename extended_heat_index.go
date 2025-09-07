package temperature

import (
	"errors"
	"fmt"
	"math"
	"reflect"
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
func (t *Thermal) ExtendedHeatIndex() (*Temperature, error) {
	if t.options.RelativeHumidity == nil {
		return nil, errors.New("relative humidity needed for extended heat index calculation")
	}

	// Convert relative humidity from percentage to fraction
	relativeHumidityFraction := *t.options.RelativeHumidity / float64(100)

	// Find the equilibrium variable and determine which physiological region we're in
	equilibriumVariable, err := findEquilibriumVariable(t.Temperature.Kelvin, relativeHumidityFraction)
	if err != nil {
		return nil, err
	}

	// Calculate the heat index temperature based on the equilibrium variable
	var heatIndexTemperature float64
	switch equilibriumVariable.regionName {
	case "phi", "Rf", "Rs", "Rs*", "dTcdt":
		heatIndexTemperature, err = findHeatIndexTemperature(equilibriumVariable)
		if err != nil {
			return nil, err
		}
	}

	// Handle edge case where input temperature is absolute zero
	if t.Temperature.Kelvin == 0.0 {
		heatIndexTemperature = 0.0
	}

	return Kelvin(heatIndexTemperature), nil
}

// ExtendedHeatIndexWithInfo calculates the extended heat index and returns detailed physiological information
// Similar to the show_info functionality in the original Python implementation.
func (t *Thermal) ExtendedHeatIndexWithInfo() (*ExtendedHeatIndexResult, error) {
	if t.options.RelativeHumidity == nil {
		return nil, errors.New("relative humidity needed for extended heat index calculation")
	}

	// Convert relative humidity from percentage to fraction
	relativeHumidityFraction := *t.options.RelativeHumidity / float64(100)

	// Find the equilibrium variable and determine which physiological region we're in
	equilibriumVariable, err := findEquilibriumVariable(t.Temperature.Kelvin, relativeHumidityFraction)
	if err != nil {
		return nil, err
	}

	// Calculate the heat index temperature based on the equilibrium variable
	var heatIndexTemperature float64
	switch equilibriumVariable.regionName {
	case "phi", "Rf", "Rs", "Rs*", "dTcdt":
		heatIndexTemperature, err = findHeatIndexTemperature(equilibriumVariable)
		if err != nil {
			return nil, err
		}
	}

	// Handle edge case where input temperature is absolute zero
	if t.Temperature.Kelvin == 0.0 {
		heatIndexTemperature = 0.0
	}

	// Create the result with physiological information
	result := &ExtendedHeatIndexResult{
		Temperature: Kelvin(heatIndexTemperature),
		Region:      equilibriumVariable.regionName,
	}

	// Set the appropriate physiological values and description based on region
	switch equilibriumVariable.regionName {
	case "phi":
		result.ClothingFraction = equilibriumVariable.clothingFraction
		result.Description = fmt.Sprintf("Clothing fraction is %.3f", equilibriumVariable.clothingFraction)

	case "Rf":
		result.ClothingThickness = equilibriumVariable.toClothingThickness()
		result.Description = fmt.Sprintf("Clothing thickness is %.2f cm", result.ClothingThickness)

	case "Rs", "Rs*":
		result.BloodFlowRate = equilibriumVariable.toBloodFlowRate()
		result.Description = fmt.Sprintf("Blood flow is %.1f L/min", result.BloodFlowRate)

	case "dTcdt":
		result.CoreTempRate = equilibriumVariable.toCoreTemperatureRatePerHour()
		result.Description = fmt.Sprintf("dTc/dt = %.2f K/hour", result.CoreTempRate)

	default:
		result.Description = fmt.Sprintf("Region: %s", equilibriumVariable.regionName)
	}

	return result, nil
}

// Physical constants for thermodynamic calculations.
const (
	// Triple point temperature (K) - temperature where all three phases coexist.
	triplePointTemperature = 273.16

	// Triple point pressure (Pa) - pressure at the triple point.
	triplePointPressure = 611.65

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
	coreTemperature = 310.0
)

// Numerical solution parameters.
const (
	// Maximum iterations for numerical root finding.
	maxIterations = 100
)

// Human physiological parameters.
var (
	// Metabolic rate per unit skin area for walking (W/m²)
	// Represents the heat production rate of the human body during moderate activity.
	metabolicRatePerSkinArea = 180.0

	// Average human body mass (kg)
	// Used for calculating body surface area and heat capacity.
	averageBodyMass = 83.6

	// Average human height (m)
	// Used for calculating body surface area using the DuBois formula.
	averageBodyHeight = 1.69

	// Core vapor pressure (Pa)
	// Vapor pressure at core temperature modified by saline effect.
	coreVaporPressure = effectiveRelativeHumiditySaline * saturatedVaporPressure(coreTemperature)
)

// saturatedVaporPressure calculates the saturated vapor pressure at temperature T
// using the Clausius-Clapeyron equation with temperature-dependent heat capacity
// Returns saturated vapor pressure in Pa.
func saturatedVaporPressure(temperature float64) float64 {
	if temperature == 0 {
		return 0.0
	} else if temperature < triplePointTemperature {
		// Below triple point: sublimation (solid to vapor)
		return triplePointPressure *
			math.Pow(temperature/triplePointTemperature, (specificHeatWaterVaporConstantPressure-specificHeatIceConstantVolume)/gasConstantWaterVapor) *
			math.Exp((latentHeatVaporization+latentHeatSublimation-(specificHeatWaterVaporConstantVolume-specificHeatIceConstantVolume)*triplePointTemperature)/gasConstantWaterVapor*(1.0/triplePointTemperature-1.0/temperature))
	} else {
		// Above triple point: evaporation (liquid to vapor)
		return triplePointPressure *
			math.Pow(temperature/triplePointTemperature, (specificHeatWaterVaporConstantPressure-specificHeatLiquidWaterConstantVolume)/gasConstantWaterVapor) *
			math.Exp((latentHeatVaporization-(specificHeatWaterVaporConstantVolume-specificHeatLiquidWaterConstantVolume)*triplePointTemperature)/gasConstantWaterVapor*(1.0/triplePointTemperature-1.0/temperature))
	}
}

// latentHeatOfEvaporation calculates the latent heat of evaporation at temperature T
// Accounts for temperature dependence of the latent heat
// Returns latent heat in J/kg.
func latentHeatOfEvaporation(temperature float64) float64 {
	return latentHeatVaporization +
		(specificHeatWaterVaporConstantVolume-specificHeatLiquidWaterConstantVolume)*(temperature-triplePointTemperature) +
		gasConstantWaterVapor*temperature
}

// respiratoryHeatLoss calculates the heat loss through respiration
// Based on the enthalpy difference between inspired and expired air
// Returns heat loss in W/m².
func respiratoryHeatLoss(ambientTemperature float64, ambientVaporPressure float64) float64 {
	// Standard atmospheric pressure (Pa)
	standardAtmosphericPressure := 101300.0

	// Respiratory efficiency factor (dimensionless)
	// Represents the fraction of metabolic heat lost through respiration
	respiratoryEfficiency := 1.43e-06

	return respiratoryEfficiency * metabolicRatePerSkinArea *
		(specificHeatDryAirConstantPressure*(coreTemperature-ambientTemperature) +
			latentHeatOfEvaporation(310.0)*gasConstantDryAir/(standardAtmosphericPressure*gasConstantWaterVapor)*(coreVaporPressure-ambientVaporPressure))
}

// skinMassTransferResistance calculates the mass transfer resistance at the skin surface
// This is related to the skin's ability to transport water vapor
// Returns mass transfer resistance in s/m.
func skinMassTransferResistance(skinHeatResistance float64) float64 {
	// Special case for standard skin resistance value
	if reflect.DeepEqual(skinHeatResistance, 0.0387) {
		return 52.1
	}
	// General relationship between heat and mass transfer resistance
	// Based on the Lewis analogy with an empirical correction factor
	return 600000000.0 * math.Pow(skinHeatResistance, 5)
}

// exposedSkinAirResistance calculates the thermal resistance of the air boundary layer
// in contact with exposed skin (used in physiological regions II and III)
// Returns thermal resistance in K·m²/W.
func exposedSkinAirResistance(skinTemperature, ambientTemperature float64) float64 {
	// Convective heat transfer coefficient for exposed skin (W/(m²·K))
	convectiveHeatTransferCoefficient := 17.4

	// Radiation view factor for exposed skin (dimensionless)
	// Accounts for the fraction of radiation exchange with the environment
	radiationViewFactor := 0.85

	return calculateThermalResistance(skinTemperature, ambientTemperature,
		convectiveHeatTransferCoefficient, radiationViewFactor)
}

// clothedSkinAirResistance calculates the thermal resistance of the air boundary layer
// in contact with clothing (used in physiological regions II and III)
// Returns thermal resistance in K·m²/W.
func clothedSkinAirResistance(fabricTemperature, ambientTemperature float64) float64 {
	// Convective heat transfer coefficient for clothed skin (W/(m²·K))
	// Lower than exposed skin due to reduced air movement
	convectiveHeatTransferCoefficient := 11.6

	// Radiation view factor for clothed skin (dimensionless)
	// Slightly lower than exposed skin due to clothing geometry
	radiationViewFactor := 0.79

	return calculateThermalResistance(fabricTemperature, ambientTemperature,
		convectiveHeatTransferCoefficient, radiationViewFactor)
}

// unclothedSkinAirResistance calculates the thermal resistance of the air boundary layer
// in contact with exposed skin in extreme conditions (used in physiological regions IV and V)
// Returns thermal resistance in K·m²/W.
func unclothedSkinAirResistance(skinTemperature, ambientTemperature float64) float64 {
	// Convective heat transfer coefficient for unclothed skin in extreme conditions (W/(m²·K))
	// Intermediate value between clothed and normal exposed skin
	convectiveHeatTransferCoefficient := 12.3

	// Radiation view factor for unclothed skin (dimensionless)
	radiationViewFactor := 0.8

	return calculateThermalResistance(skinTemperature, ambientTemperature,
		convectiveHeatTransferCoefficient, radiationViewFactor)
}

// calculateThermalResistance computes the combined convective and radiative thermal resistance
// Uses the linearized radiation heat transfer coefficient
// Returns thermal resistance in K·m²/W.
func calculateThermalResistance(surfaceTemperature, ambientTemperature,
	convectiveCoefficient, radiationViewFactor float64) float64 {
	// Stefan-Boltzmann constant (W/(m²·K⁴))
	stefanBoltzmannConstant := 5.67e-08

	// Skin emissivity (dimensionless)
	// Human skin has high emissivity in the thermal infrared range
	skinEmissivity := 0.97

	// Linearized radiation heat transfer coefficient (W/(m²·K))
	// Approximates radiation heat transfer as linear in temperature difference
	radiationHeatTransferCoefficient := skinEmissivity * radiationViewFactor *
		stefanBoltzmannConstant * (surfaceTemperature*surfaceTemperature + ambientTemperature*ambientTemperature) *
		(surfaceTemperature + ambientTemperature)

	// Combined heat transfer coefficient (convection + radiation)
	totalHeatTransferCoefficient := convectiveCoefficient + radiationHeatTransferCoefficient

	// Thermal resistance is the reciprocal of heat transfer coefficient
	return 1.0 / totalHeatTransferCoefficient
}

// ExtendedHeatIndexResult contains the heat index temperature and detailed physiological information
// Similar to the show_info functionality in the original Python implementation.
type ExtendedHeatIndexResult struct {
	// Temperature is the calculated extended heat index temperature
	Temperature *Temperature

	// Region identifies which physiological region applies
	// Possible values: "phi", "Rf", "Rs", "Rs*", "dTcdt"
	Region string

	// ClothingFraction is the fraction of skin covered by clothing (0-1)
	// Only relevant in Region "phi"
	ClothingFraction float64

	// ClothingThickness is the effective clothing thickness in centimeters
	// Only relevant in Region "Rf"
	ClothingThickness float64

	// BloodFlowRate is the skin blood flow rate in liters per minute
	// Only relevant in Regions "Rs" and "Rs*"
	BloodFlowRate float64

	// CoreTempRate is the rate of core temperature change in K/hour
	// Only relevant in Region "dTcdt"
	CoreTempRate float64

	// Description provides a human-readable explanation of the physiological state
	Description string
}

// PhysiologicalState represents the human body's physiological response to environmental conditions
// Each field corresponds to a variable that the body can adjust to maintain thermal equilibrium.
type PhysiologicalState struct {
	// regionName identifies which physiological region the body is operating in
	// Possible values: "phi", "Rf", "Rs", "Rs*", "dTcdt"
	regionName string

	// clothingFraction represents the fraction of skin covered by clothing (0-1)
	// In region "phi", this is the primary variable adjusted by behavior
	clothingFraction float64

	// fabricResistance is the thermal resistance of clothing fabric (K·m²/W)
	// In region "Rf", this is adjusted by wearing appropriate clothing layers
	fabricResistance float64

	// skinResistance is the thermal resistance related to skin blood flow (K·m²/W)
	// In regions "Rs" and "Rs*", this is adjusted by physiological vasodilation
	skinResistance float64

	// coreTemperatureRate is the rate of change of core temperature (K/s)
	// In region "dTcdt", the body cannot maintain thermal equilibrium
	coreTemperatureRate float64
}

// toClothingThickness converts fabric resistance to clothing thickness in centimeters
// Based on empirical relationships from the Lu and Romps (2022) model.
func (ps *PhysiologicalState) toClothingThickness() float64 {
	// Convert thermal resistance (K·m²/W) to clothing thickness (cm)
	// This is based on typical fabric thermal conductivity values
	// Typical fabric thermal conductivity is around 0.04-0.08 W/(m·K)
	const fabricThermalConductivity = 0.06
	return ps.fabricResistance * fabricThermalConductivity * 100
}

// toBloodFlowRate converts skin resistance to blood flow rate in liters per minute
// Based on physiological relationships from the Lu and Romps (2022) model.
func (ps *PhysiologicalState) toBloodFlowRate() float64 {
	// Convert skin thermal resistance to blood flow rate
	// Based on empirical relationship: higher skin resistance = lower blood flow
	// Standard skin resistance of 0.0387 K·m²/W corresponds to ~5.8 L/min
	const standardSkinResistance = 0.0387
	const standardBloodFlow = 5.8
	if ps.skinResistance == 0 {
		return 0
	}
	return standardBloodFlow * (standardSkinResistance / ps.skinResistance)
}

// toCoreTemperatureRatePerHour converts core temperature rate from K/s to K/hour.
func (ps *PhysiologicalState) toCoreTemperatureRatePerHour() float64 {
	const secondsPerHour = 3600.0
	return ps.coreTemperatureRate * secondsPerHour
}

func findEquilibriumVariable(ambientTemperature float64, relativeHumidityFraction float64) (PhysiologicalState, error) {
	var fabricResistance float64
	var regionName string

	// Calculate ambient vapor pressure from relative humidity
	ambientVaporPressure := relativeHumidityFraction * saturatedVaporPressure(ambientTemperature)

	// Initial values for physiological parameters
	skinResistance := 0.0387    // Standard skin resistance (K·m²/W)
	clothingFraction := 0.84    // Standard clothing fraction (dimensionless)
	coreTemperatureRate := 0.0  // Initial core temperature rate (K/s)
	numericalTolerance := 1e-08 // Convergence tolerance for numerical solver

	// Mass transfer resistances for different skin configurations
	// Based on the Lewis analogy relating heat and mass transfer
	unclothedMassTransferResistance := 60.6 / 12.3 // Mass transfer resistance for unclothed skin (s/m)
	exposedMassTransferResistance := 60.6 / 17.4   // Mass transfer resistance for exposed skin (s/m)
	clothedMassTransferResistance := 60.6 / 11.6   // Mass transfer resistance for clothed skin (s/m)

	// Calculate body surface area using the DuBois formula
	bodySurfaceArea := 0.202 * math.Pow(averageBodyMass, 0.425) * math.Pow(averageBodyHeight, 0.725)

	// Specific heat capacity of human body core (J/(kg·K))
	specificCoreHeatCapacity := 3492.0

	// Heat capacity of the body core per unit skin area (J/(m²·K))
	coreHeatCapacityPerSkinArea := averageBodyMass * specificCoreHeatCapacity / bodySurfaceArea

	// Mass transfer rates for different skin configurations
	massTransferRateExposed := (coreVaporPressure - ambientVaporPressure) / (skinMassTransferResistance(skinResistance) + exposedMassTransferResistance)
	massTransferRateClothed := (coreVaporPressure - ambientVaporPressure) / (skinMassTransferResistance(skinResistance) + clothedMassTransferResistance)

	// Solve for skin temperature in exposed skin configuration
	skinTemperature, err := numericalSolve(func(skinTemp float64) (float64, error) {
		return (skinTemp-ambientTemperature)/exposedSkinAirResistance(skinTemp, ambientTemperature) +
			(coreVaporPressure-ambientVaporPressure)/(skinMassTransferResistance(skinResistance)+exposedMassTransferResistance) -
			(coreTemperature-skinTemp)/skinResistance, nil
	},
		maximum(0, minimum(coreTemperature, ambientTemperature)-skinResistance*math.Abs(massTransferRateExposed)),
		maximum(coreTemperature, ambientTemperature)+skinResistance*math.Abs(massTransferRateExposed),
		numericalTolerance,
		maxIterations,
	)
	if err != nil {
		return PhysiologicalState{}, err
	}

	// Solve for fabric temperature in clothed skin configuration
	fabricTemperature, err := numericalSolve(func(fabricTemp float64) (float64, error) {
		return (fabricTemp-ambientTemperature)/clothedSkinAirResistance(fabricTemp, ambientTemperature) +
			(coreVaporPressure-ambientVaporPressure)/(skinMassTransferResistance(skinResistance)+clothedMassTransferResistance) -
			(coreTemperature-fabricTemp)/skinResistance, nil
	},
		maximum(0., minimum(coreTemperature, ambientTemperature)-skinResistance*math.Abs(massTransferRateClothed)),
		maximum(coreTemperature, ambientTemperature)+skinResistance*math.Abs(massTransferRateClothed),
		numericalTolerance,
		maxIterations,
	)
	if err != nil {
		return PhysiologicalState{}, err
	}

	// Calculate heat fluxes for different clothing configurations
	// Flux1: heat flux with exposed skin only
	heatFluxExposedSkin := metabolicRatePerSkinArea - respiratoryHeatLoss(ambientTemperature, ambientVaporPressure) -
		(1.0-clothingFraction)*(coreTemperature-skinTemperature)/skinResistance

	// Flux2: heat flux with both exposed and clothed skin
	heatFluxMixedClothing := metabolicRatePerSkinArea - respiratoryHeatLoss(ambientTemperature, ambientVaporPressure) -
		(1.0-clothingFraction)*(coreTemperature-skinTemperature)/skinResistance -
		clothingFraction*(coreTemperature-fabricTemperature)/skinResistance

	// Determine which physiological region we're in based on heat flux balance
	switch {
	case heatFluxExposedSkin <= 0.0:
		// Region I: Adjust clothing fraction to maintain thermal equilibrium
		// The body can regulate temperature by changing clothing coverage
		clothingFraction = 1.0 - (metabolicRatePerSkinArea-respiratoryHeatLoss(ambientTemperature, ambientVaporPressure))*skinResistance/(coreTemperature-skinTemperature)
		fabricResistance = math.Inf(1) // Infinite resistance (perfect insulation)
		return PhysiologicalState{
			regionName:          "phi",
			clothingFraction:    clothingFraction,
			fabricResistance:    fabricResistance,
			skinResistance:      skinResistance,
			coreTemperatureRate: coreTemperatureRate,
		}, nil
	case heatFluxMixedClothing <= 0.0:
		// Region II: Adjust fabric resistance by choosing appropriate clothing
		// Calculate effective skin temperature under clothing
		effectiveSkinTemperature := coreTemperature - (metabolicRatePerSkinArea-respiratoryHeatLoss(ambientTemperature, ambientVaporPressure))*skinResistance/clothingFraction +
			(1.0/clothingFraction-1.0)*(coreTemperature-skinTemperature)

		// Solve for fabric temperature with variable fabric resistance
		fabricTemperature, err = numericalSolve(func(fabricTemp float64) (float64, error) {
			return (fabricTemp-ambientTemperature)/clothedSkinAirResistance(fabricTemp, ambientTemperature) +
				(coreVaporPressure-ambientVaporPressure)*(fabricTemp-ambientTemperature)/((skinMassTransferResistance(skinResistance)+clothedMassTransferResistance)*(fabricTemp-ambientTemperature)+lewisNumber*clothedSkinAirResistance(fabricTemp, ambientTemperature)*(effectiveSkinTemperature-fabricTemp)) -
				(coreTemperature-effectiveSkinTemperature)/skinResistance, nil
		}, ambientTemperature, effectiveSkinTemperature, numericalTolerance, maxIterations)
		if err != nil {
			return PhysiologicalState{}, err
		}

		// Calculate required fabric resistance
		fabricResistance = clothedSkinAirResistance(
			fabricTemperature,
			ambientTemperature,
		) * (effectiveSkinTemperature - fabricTemperature) / (fabricTemperature - ambientTemperature)
		return PhysiologicalState{
			regionName:          "Rf",
			clothingFraction:    clothingFraction,
			fabricResistance:    fabricResistance,
			skinResistance:      skinResistance,
			coreTemperatureRate: coreTemperatureRate,
		}, nil
	default:
		// Regions III, IV, and V: Extreme conditions requiring physiological adjustments
		fabricResistance = 0.0

		// Calculate heat flux for naked body (no clothing)
		heatFluxNaked := metabolicRatePerSkinArea - respiratoryHeatLoss(ambientTemperature, ambientVaporPressure) -
			(coreTemperature-ambientTemperature)/unclothedSkinAirResistance(coreTemperature, ambientTemperature) -
			(effectiveRelativeHumiditySaline*saturatedVaporPressure(coreTemperature)-ambientVaporPressure)/unclothedMassTransferResistance

		if heatFluxNaked < 0.0 {
			// Region III or IV: Adjust skin resistance (blood flow)
			skinTemperature, err = numericalSolve(func(skinTemp float64) (float64, error) {
				return (skinTemp-ambientTemperature)/unclothedSkinAirResistance(skinTemp, ambientTemperature) +
					(coreVaporPressure-ambientVaporPressure)/(skinMassTransferResistance((coreTemperature-skinTemp)/(metabolicRatePerSkinArea-respiratoryHeatLoss(ambientTemperature, ambientVaporPressure)))+unclothedMassTransferResistance) -
					(metabolicRatePerSkinArea - respiratoryHeatLoss(ambientTemperature, ambientVaporPressure)), nil
			}, 0.0, coreTemperature, numericalTolerance, maxIterations)
			if err != nil {
				return PhysiologicalState{}, err
			}

			// Calculate required skin resistance
			skinResistance = (coreTemperature - skinTemperature) / (metabolicRatePerSkinArea - respiratoryHeatLoss(ambientTemperature, ambientVaporPressure))
			regionName = "Rs"

			// Check if skin vapor pressure exceeds saline saturation limit
			skinVaporPressure := coreVaporPressure - (coreVaporPressure-ambientVaporPressure)*skinMassTransferResistance(
				skinResistance,
			)/(skinMassTransferResistance(skinResistance)+unclothedMassTransferResistance)
			if skinVaporPressure > effectiveRelativeHumiditySaline*saturatedVaporPressure(skinTemperature) {
				// Region IV: Skin vapor pressure limited by saline saturation
				skinTemperature, err = numericalSolve(func(skinTemp float64) (float64, error) {
					return (skinTemp-ambientTemperature)/unclothedSkinAirResistance(skinTemp, ambientTemperature) +
						(effectiveRelativeHumiditySaline*saturatedVaporPressure(skinTemp)-ambientVaporPressure)/unclothedMassTransferResistance -
						(metabolicRatePerSkinArea - respiratoryHeatLoss(ambientTemperature, ambientVaporPressure)), nil
				}, 0.0, coreTemperature, numericalTolerance, maxIterations)
				if err != nil {
					return PhysiologicalState{}, err
				}
				skinResistance = (coreTemperature - skinTemperature) / (metabolicRatePerSkinArea - respiratoryHeatLoss(ambientTemperature, ambientVaporPressure))
				regionName = "Rs*"
			}
		} else {
			// Region V: Heat stress - core temperature cannot be maintained
			skinResistance = 0.0
			regionName = "dTcdt"
			// Calculate rate of core temperature rise
			coreTemperatureRate = 1.0 / coreHeatCapacityPerSkinArea * heatFluxNaked
		}

		return PhysiologicalState{
			regionName:          regionName,
			clothingFraction:    clothingFraction,
			fabricResistance:    fabricResistance,
			skinResistance:      skinResistance,
			coreTemperatureRate: coreTemperatureRate,
		}, nil
	}
}

func findHeatIndexTemperature(physiologicalState PhysiologicalState) (float64, error) {
	var heatIndexTemp float64
	var err error

	// Numerical solution parameters for heat index calculation
	temperatureTolerance := 1e-08
	referenceVaporPressure := 1600.0 // Pa

	switch physiologicalState.regionName {
	case "phi":
		// Region I: Find temperature where clothing fraction matches target
		heatIndexTemp, err = numericalSolve(func(temperature float64) (float64, error) {
			state, err := findEquilibriumVariable(temperature, 1.0)
			return state.clothingFraction - physiologicalState.clothingFraction, err
		}, 0.0, 240.0, temperatureTolerance, maxIterations)
		if err != nil {
			return 0, err
		}

	case "Rf":
		// Region II: Find temperature where fabric resistance matches target
		heatIndexTemp, err = numericalSolve(func(temperature float64) (float64, error) {
			state, err := findEquilibriumVariable(
				temperature,
				minimum(1.0, referenceVaporPressure/saturatedVaporPressure(temperature)),
			)
			return state.fabricResistance - physiologicalState.fabricResistance, err
		}, 230.0, 300.0, temperatureTolerance, maxIterations)
		if err != nil {
			return 0, err
		}

	case "Rs", "Rs*":
		// Region III/IV: Find temperature where skin resistance matches target
		heatIndexTemp, err = numericalSolve(func(temperature float64) (float64, error) {
			state, err := findEquilibriumVariable(
				temperature,
				referenceVaporPressure/saturatedVaporPressure(temperature),
			)
			return state.skinResistance - physiologicalState.skinResistance, err
		}, 295.0, 350.0, temperatureTolerance, maxIterations)
		if err != nil {
			return 0, err
		}

	default:
		// Region V: Find temperature where core temperature rate matches target
		heatIndexTemp, err = numericalSolve(func(temperature float64) (float64, error) {
			state, err := findEquilibriumVariable(
				temperature,
				referenceVaporPressure/saturatedVaporPressure(temperature),
			)
			return state.coreTemperatureRate - physiologicalState.coreTemperatureRate, err
		}, 340.0, 1000.0, temperatureTolerance, maxIterations)
		if err != nil {
			return 0, err
		}
	}
	return heatIndexTemp, nil
}

func numericalSolve(
	f func(temperature float64) (float64, error),
	lowerBound float64,
	upperBound float64,
	tolerance float64,
	maxIterations int,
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
		midpoint := (lowerBound + upperBound) / 2.0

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
			functionValueLower = functionValueMid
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

func maximum(left, right float64) float64 {
	if left > right {
		return left
	}
	return right
}

func minimum(left, right float64) float64 {
	if left < right {
		return left
	}
	return right
}
