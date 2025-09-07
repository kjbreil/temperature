# Extended Heat Index (Lu & Romps)

This document summarizes the Extended Heat Index model by Lu & Romps (2022) and explains how this package maps the concepts to code.

References
- Paper: Extending the Heat Index (Journal of Applied Meteorology and Climatology)
- Source code companion (authors): https://romps.org/papers/pubdata/2020/heatindex/heatindex.py

Overview
- The traditional heat index breaks down for extreme temperature–humidity combinations. Lu & Romps extend it by modeling human thermoregulation and searching for an equivalent temperature at a standard humidity that produces the same physiological response.
- The model partitions temperature–humidity space into regions, corresponding to which control levers the human body (behavioral/physiological) would use to maintain safe core temperature.
- The five regions used by the paper and in this code:
  - Region I (phi): behavioral/clothing coverage fraction
  - Region II (Rf): clothing/fabric thermal resistance (thickness)
  - Region III (Rs): skin/blood-flow (skin thermal resistance)
  - Region IV (Rs*): Rs with a saline (sweat) vapor-pressure ceiling
  - Region V (dTcdt): core temperature cannot be maintained; core warms over time

Units and conventions
- Temperature: Kelvin (K)
- Pressure: Pascal (Pa); relative humidity is a fraction [0–1]
- Heat flux: W/m²; Thermal resistance: K·m²/W; Mass-transfer resistance: s/m
- Core temperature reference: 310 K
- Effective RH for saline: 0.9 (sweat water activity)
- Reference vapor pressure (for some region inversions): 1600 Pa
- Typical metabolic rate used: 180 W/m² (walking)

How the code maps to the paper
- ExtendedHeatIndex
  - Public entry point. Given an ambient temperature (temp.Temp) and relative humidity (%), it:
    1) Converts RH to a fraction and calls findEquilibriumState to determine the region and target physiological variable.
    2) Calls findHeatIndexTemperature to invert the problem and find the equivalent “heat index” temperature at a reference humidity.
- ExtendedHeatIndexWithInfo / ExtendedHeatIndexResult
  - Convenience function returning the heat index plus a human-readable summary of the controlling variable for the identified region (e.g., clothing fraction, fabric resistance, skin resistance, core warm-up rate).

Core solvers and physiology
- findEquilibriumState(ambientTempK, rhFraction) -> PhysiologicalState
  - Computes the body’s physiological equilibrium for the given environment.
  - Solves for skin/fabric temperatures and heat/mass fluxes; determines which region is active:
    - Region I: adjusts clothing coverage (phi)
    - Region II: adjusts clothing/fabric resistance (Rf)
    - Region III: adjusts skin resistance via blood flow (Rs)
    - Region IV: like III but caps skin vapor pressure at saline saturation (Rs*)
    - Region V: can’t maintain balance; computes dT_core/dt
  - Implements the decision logic based on heat balance similar to the Python reference; uses DuBois body area, metabolic rate, and simple boundary-layer models.
- findHeatIndexTemperature(state) -> heat-index temperature (K)
  - Inverts the problem: for the supplied PhysiologicalState, finds the air temperature at a standard humidity producing the same controlling variable.
  - Per region, it matches:
    - Region I: clothing coverage fraction
    - Region II: fabric/clothing resistance
    - Regions III/IV: skin thermal resistance
    - Region V: rate of core-temperature change
  - Uses a reference vapor pressure of 1600 Pa for the search in appropriate regions (as in the authors’ code).

Physical sub-models
- saturatedVaporPressure(T)
  - Clausius–Clapeyron with heat capacity terms; below/above triple point handled separately (sublimation vs. evaporation), as in the authors’ reference.
- latentHeatOfEvaporation(T)
  - Temperature-dependent latent heat used for converting moisture fluxes to energy.
- respiratoryHeatLoss(T, pv)
  - Estimates sensible + latent heat lost via breathing; includes a small efficiency factor times metabolic rate.
- skinMassTransferResistance(Rs)
  - Converts skin thermal resistance to a mass-transfer resistance via a Lewis-analogy-inspired fit; includes a standard-value special case (Rs=0.0387 -> 52.1 s/m) matching the Python reference.
- calculateThermalResistance(T_surface, T_air, h_conv, F_rad)
  - Combines convection and a linearized radiation coefficient into a single K·m²/W resistance used by the boundary-layer helpers.
- exposedSkinAirResistance / clothedSkinAirResistance / unclothedSkinAirResistance
  - Wrap calculateThermalResistance with empirically chosen coefficients for each situation (convective coefficients ~17.4, 11.6, 12.3 W/m²·K; view factors ~0.85, 0.79, 0.8).
- numericalSolve
  - Bisection root-finder used to robustly solve small nonlinear equations for unknown temperatures/variables.

Design choices and assumptions
- Aims for physical plausibility and robustness over exact clinical fidelity; matches the structure and constants of the authors’ reference implementation where possible.
- Healthy adult reference (mass, height, metabolic rate) via DuBois area; standard atmosphere; steady-state skin/clothing surface balances.
- Saline (sweat) effect handled via effective RH and a skin vapor-pressure cap in Region IV.

Practical usage
- To get a heat index with extended coverage:
  - Call ExtendedHeatIndex(temp.Temp, relativeHumidityPercent). The return temp.Temp is the equivalent temperature at the model’s reference humidity producing the same physiological response.
  - For additional insight, call ExtendedHeatIndexWithInfo to obtain the controlling variable and its interpretation per region.

Limitations
- Approximations in resistances, coefficients, and physiology; not a medical or individualized model.
- Uses simple boundary-layer and radiation linearization; air speed, posture, and clothing styles are not explicitly parameterized beyond fixed coefficients.

Testing and stability
- The implementation is covered by unit tests in this package and validated to compile and run across typical inputs used in tests. For edge cases (e.g., 0 K), defensive checks are included to avoid numerical issues.

