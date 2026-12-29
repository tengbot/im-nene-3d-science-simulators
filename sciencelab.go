// Package sciencelab provides zero-dependency physics and biology formulas
// for interactive browser-based virtual labs and educational experiments.
//
// Companion browser simulators and illustrated explanations are hosted on
// https://nene.im/.
package sciencelab

import (
	"errors"
	"math"
)

const (
	// GravitationalConstant is the Newtonian constant of gravitation (m^3 kg^-1 s^-2).
	GravitationalConstant = 6.67430e-11
	// StandardGravity is standard acceleration due to gravity on Earth (m/s^2).
	StandardGravity = 9.80665
	// IdealGasConstant is the universal gas constant R (J mol^-1 K^-1).
	IdealGasConstant = 8.314462618
)

// PendulumPeriod returns the small-angle oscillation period (seconds) of a simple
// pendulum of lengthL (meters) under gravitational acceleration g (m/s^2).
func PendulumPeriod(lengthL, g float64) (float64, error) {
	if lengthL <= 0 {
		return 0, errors.New("length must be positive")
	}
	if g <= 0 {
		return 0, errors.New("gravity must be positive")
	}
	return 2 * math.Pi * math.Sqrt(lengthL/g), nil
}

// EscapeVelocity returns the escape velocity (m/s) from a spherical body of
// massKg (kg) and radiusM (meters).
func EscapeVelocity(massKg, radiusM float64) (float64, error) {
	if massKg <= 0 || radiusM <= 0 {
		return 0, errors.New("mass and radius must be positive")
	}
	return math.Sqrt(2 * GravitationalConstant * massKg / radiusM), nil
}

// SnellRefraction returns the refracted angle in radians using Snell's law:
// n1 * sin(theta1) = n2 * sin(theta2). Returns an error on total internal reflection.
func SnellRefraction(n1, theta1Rad, n2 float64) (float64, error) {
	if n1 <= 0 || n2 <= 0 {
		return 0, errors.New("refractive indices must be positive")
	}
	sinTheta2 := (n1 / n2) * math.Sin(theta1Rad)
	if sinTheta2 < -1 || sinTheta2 > 1 {
		return 0, errors.New("total internal reflection")
	}
	return math.Asin(sinTheta2), nil
}

// IdealGasPressure returns pressure (Pa) for n moles of an ideal gas at
// temperature K (kelvin) in volume V (m^3).
func IdealGasPressure(moles, tempK, volumeM3 float64) (float64, error) {
	if moles < 0 || tempK < 0 || volumeM3 <= 0 {
		return 0, errors.New("invalid ideal gas inputs")
	}
	return (moles * IdealGasConstant * tempK) / volumeM3, nil
}

// LogisticStep advances a population by one discrete time step using the
// logistic growth model: dP = r * P * (1 - P/K).
func LogisticStep(pop, growthRate, carryingCapacity float64) (float64, error) {
	if pop < 0 || carryingCapacity <= 0 {
		return 0, errors.New("population must be non-negative and capacity positive")
	}
	next := pop + growthRate*pop*(1-pop/carryingCapacity)
	if next < 0 {
		return 0, nil
	}
	return next, nil
}
