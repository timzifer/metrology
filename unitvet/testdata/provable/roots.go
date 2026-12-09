package provable

import (
	"github.com/timzifer/metrology/units/frequency"
	"github.com/timzifer/metrology/units/temperature"
	"github.com/timzifer/metrology/units/voltage"
)

// D22: a root carries a half in its dimension, and the walk follows it into
// what is built from it.
func aDensityIsNotAVoltage() {
	rootHertz, _ := frequency.Hertz.Sqrt()
	density, _ := voltage.Volt.Per(rootHertz)
	_, _ = density.Of(4.2).To(voltage.Volt) // want `To on incompatible dimensions: L²M¹T⁻⁵ᐟ²I⁻¹ and L²M¹T⁻³I⁻¹`
}

// The run time refuses a root of a point on a scale and a root of a half, and
// both are decided by the dimension alone.
func rootsTheRunTimeRefuses() {
	_, _ = temperature.Celsius.Sqrt() // want `Sqrt on an absolute unit; a point on a scale has no root`
	rootHertz, _ := frequency.Hertz.Sqrt()
	_, _ = rootHertz.Sqrt() // want `Sqrt of T⁻¹ᐟ²: its exponents would be quarters, which no dimension holds`
}

// A refused root has no unit to be wrong about afterwards: one mistake, one
// diagnostic.
func aForbiddenRootDoesNotCascade() {
	u, _ := temperature.Celsius.Sqrt() // want `Sqrt on an absolute unit; a point on a scale has no root`
	_, _ = u.Of(1).Add(frequency.Hertz.Of(1))
	rootHertz, _ := frequency.Hertz.Sqrt()
	quarter, _ := rootHertz.Sqrt() // want `Sqrt of T⁻¹ᐟ²: its exponents would be quarters, which no dimension holds`
	_, _ = quarter.Of(1).Add(frequency.Hertz.Of(1))
}
