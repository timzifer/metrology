// Package dimension packs the seven SI base-quantity exponents into one
// comparable integer.
//
// A [Dimension] is a value: copyable, comparable with ==, usable as a map key
// and free of allocation. It carries no kind — the absolute/interval marker and
// the collision resolution of D6 live next to it in the core, not inside the
// word (D5). Keeping kind out of the word is what makes the arithmetic here
// total: every operation is defined on all seven axes and has no second field
// to preserve, mask or accidentally drop.
package dimension

import "github.com/timzifer/metrology/internal/superscript"

// Exponent is the power of one base quantity. Physical dimensions stay far
// inside the int8 range — L³ is the largest exponent in the SI catalogue.
type Exponent int8

// Dimension is seven int8 exponents packed into one word (D5), and a half
// beside each of them (D22).
//
// Bits 56–62 hold one flag per axis, in the order of the axes: set, the axis
// carries an additional ½, so that T⁻⁵ᐟ² is stored as −3 and a half. Bit 63 is
// reserved. Every flag is zero for a Dimension built by [New], so an integral
// dimension is the same word it was before halves existed. A half exponent is
// only ever made by [Dimension.Sqrt] — the noise density of an amplifier,
// V/√Hz, is the case that needs one.
//
// A half is not visible through [Dimension.Time] and its siblings, which return
// an integer and therefore the floor of a half exponent. Code that takes a
// dimension apart asks [Dimension.IsIntegral] first and [Dimension.Halves]
// where the answer is no. Comparison, [Dimension.String] and the arithmetic
// need no such care: they see the whole word.
type Dimension uint64

// Bit offsets of the seven axes, in the order of D5.
const (
	shiftTime = 8 * iota
	shiftLength
	shiftMass
	shiftElectricCurrent
	shiftTemperature
	shiftAmountOfSubstance
	shiftLuminousIntensity
)

// shiftHalves is the offset of the seven half flags, one bit per axis in the
// order of the shifts above (D22). Bit 63 stays reserved.
const (
	shiftHalves = 56
	halvesMask  = Dimension(0x7f) << shiftHalves
)

// One is the dimensionless dimension: every exponent zero.
const One Dimension = 0

// The seven base dimensions. They are constants rather than variables so that
// no package-level state exists to be mutated (D7).
const (
	T Dimension = 1 << shiftTime              // time
	L Dimension = 1 << shiftLength            // length
	M Dimension = 1 << shiftMass              // mass
	I Dimension = 1 << shiftElectricCurrent   // electric current
	Θ Dimension = 1 << shiftTemperature       // thermodynamic temperature
	N Dimension = 1 << shiftAmountOfSubstance // amount of substance
	J Dimension = 1 << shiftLuminousIntensity // luminous intensity
)

// Exponents names the seven axes. It is the argument of [New] and the result of
// [Dimension.Exponents], so that constructing and destructuring a dimension
// read the same way and neither depends on positional order.
type Exponents struct {
	Time              Exponent
	Length            Exponent
	Mass              Exponent
	ElectricCurrent   Exponent
	Temperature       Exponent
	AmountOfSubstance Exponent
	LuminousIntensity Exponent
}

// New packs e into a Dimension.
func New(e Exponents) Dimension {
	// The cast to uint8 before widening is what carries the sign: converting a
	// negative Exponent straight to Dimension would sign-extend across all
	// seven axes.
	return Dimension(uint8(e.Time))<<shiftTime |
		Dimension(uint8(e.Length))<<shiftLength |
		Dimension(uint8(e.Mass))<<shiftMass |
		Dimension(uint8(e.ElectricCurrent))<<shiftElectricCurrent |
		Dimension(uint8(e.Temperature))<<shiftTemperature |
		Dimension(uint8(e.AmountOfSubstance))<<shiftAmountOfSubstance |
		Dimension(uint8(e.LuminousIntensity))<<shiftLuminousIntensity
}

// The accessors below return the integer part of an exponent, which for a half
// exponent is its floor: T⁻⁵ᐟ² reads as −3 here and as 1 in [Dimension.Halves].

// Time returns the exponent of the time axis.
func (d Dimension) Time() Exponent { return Exponent(uint8(d >> shiftTime)) }

// Length returns the exponent of the length axis.
func (d Dimension) Length() Exponent { return Exponent(uint8(d >> shiftLength)) }

// Mass returns the exponent of the mass axis.
func (d Dimension) Mass() Exponent { return Exponent(uint8(d >> shiftMass)) }

// ElectricCurrent returns the exponent of the electric current axis.
func (d Dimension) ElectricCurrent() Exponent {
	return Exponent(uint8(d >> shiftElectricCurrent))
}

// Temperature returns the exponent of the thermodynamic temperature axis.
func (d Dimension) Temperature() Exponent { return Exponent(uint8(d >> shiftTemperature)) }

// AmountOfSubstance returns the exponent of the amount of substance axis.
func (d Dimension) AmountOfSubstance() Exponent {
	return Exponent(uint8(d >> shiftAmountOfSubstance))
}

// LuminousIntensity returns the exponent of the luminous intensity axis.
func (d Dimension) LuminousIntensity() Exponent {
	return Exponent(uint8(d >> shiftLuminousIntensity))
}

// Exponents unpacks d into its seven axes.
//
// For a dimension with a half exponent the result is the floor of each axis and
// not the dimension: [New] of it is a different dimension. [Dimension.IsIntegral]
// says whether that can happen, and [Dimension.Halves] holds what is missing.
func (d Dimension) Exponents() Exponents {
	return Exponents{
		Time:              d.Time(),
		Length:            d.Length(),
		Mass:              d.Mass(),
		ElectricCurrent:   d.ElectricCurrent(),
		Temperature:       d.Temperature(),
		AmountOfSubstance: d.AmountOfSubstance(),
		LuminousIntensity: d.LuminousIntensity(),
	}
}

// IsIntegral reports whether every exponent of d is an integer — whether
// [Dimension.Exponents] describes d completely. It is true of every dimension
// [New] builds.
func (d Dimension) IsIntegral() bool { return d&halvesMask == 0 }

// Halves reports, per axis, whether the exponent carries an additional ½: 1 if
// it does and 0 if not. The exponent of an axis is its value in
// [Dimension.Exponents] plus a half of its value here, so V/√Hz, L²M¹T⁻⁵ᐟ²I⁻¹,
// is Time −3 with a half.
func (d Dimension) Halves() Exponents {
	return Exponents{
		Time:              d.half(shiftTime),
		Length:            d.half(shiftLength),
		Mass:              d.half(shiftMass),
		ElectricCurrent:   d.half(shiftElectricCurrent),
		Temperature:       d.half(shiftTemperature),
		AmountOfSubstance: d.half(shiftAmountOfSubstance),
		LuminousIntensity: d.half(shiftLuminousIntensity),
	}
}

// half reads the flag of the axis stored at shift.
func (d Dimension) half(shift int) Exponent {
	return Exponent(d >> (shiftHalves + shift/8) & 1)
}

// doubled is d with every exponent counted in halves: twice the integer part
// plus the flag. It is the form every operation on a possibly half dimension
// computes in, because in halves the arithmetic is the integer arithmetic it
// always was.
type doubled [7]int

// double unpacks d into halves.
func (d Dimension) double() doubled {
	e, h := d.Exponents(), d.Halves()
	return doubled{
		2*int(e.Time) + int(h.Time),
		2*int(e.Length) + int(h.Length),
		2*int(e.Mass) + int(h.Mass),
		2*int(e.ElectricCurrent) + int(h.ElectricCurrent),
		2*int(e.Temperature) + int(h.Temperature),
		2*int(e.AmountOfSubstance) + int(h.AmountOfSubstance),
		2*int(e.LuminousIntensity) + int(h.LuminousIntensity),
	}
}

// pack builds the dimension of exponents counted in halves. The integer part is
// the floor — an arithmetic shift — so that the flag is always a positive half,
// and it wraps at the int8 boundary exactly as an integral exponent always has
// (D5): for an even count the result is int8(n/2), the value the integer
// arithmetic produced before halves existed.
func (h doubled) pack() Dimension {
	var d Dimension
	for axis, n := range h {
		shift := 8 * axis
		d |= Dimension(uint8(int8(n>>1))) << shift
		d |= Dimension(n&1) << (shiftHalves + axis)
	}
	return d
}

// Sqrt returns the square root of d: the dimension whose square is d. The
// square root of T⁻¹ is T⁻¹ᐟ², which is what √Hz measures.
//
// It reports false where the root is a quarter on some axis, which no
// Dimension holds: the square root of a dimension that already carries a half
// (D22). Halves are the fractional exponents the units in use need — the noise
// density of an amplifier, a correlation in m·s⁻¹ᐟ² — and quarters are not.
func (d Dimension) Sqrt() (Dimension, bool) {
	if !d.IsIntegral() {
		return 0, false
	}
	h := d.double()
	for axis := range h {
		// Counted in halves, the root of an integer exponent n is n halves.
		h[axis] /= 2
	}
	return h.pack(), true
}

// IsOne reports whether d is dimensionless.
func (d Dimension) IsOne() bool { return d == One }

// axes is the display order of D11: L²M¹T⁻² rather than T⁻²L²M¹. It is fixed
// rather than sorted by exponent so that two dimensions differing in one
// exponent produce two strings differing in one place — the error message of
// D11 is read by someone comparing them.
var axes = [...]struct {
	symbol   rune
	exponent func(Dimension) Exponent
	half     func(Dimension) Exponent
}{
	{'L', Dimension.Length, func(d Dimension) Exponent { return d.Halves().Length }},
	{'M', Dimension.Mass, func(d Dimension) Exponent { return d.Halves().Mass }},
	{'T', Dimension.Time, func(d Dimension) Exponent { return d.Halves().Time }},
	{'I', Dimension.ElectricCurrent, func(d Dimension) Exponent { return d.Halves().ElectricCurrent }},
	{'Θ', Dimension.Temperature, func(d Dimension) Exponent { return d.Halves().Temperature }},
	{'N', Dimension.AmountOfSubstance, func(d Dimension) Exponent { return d.Halves().AmountOfSubstance }},
	{'J', Dimension.LuminousIntensity, func(d Dimension) Exponent { return d.Halves().LuminousIntensity }},
}

// String renders d in the form L²M¹T⁻², the notation D11 requires of dimension
// errors. The dimensionless dimension renders as "1".
func (d Dimension) String() string {
	if d.IsOne() {
		return "1"
	}
	var out []rune
	for _, axis := range axes {
		e := axis.exponent(d)
		half := axis.half(d)
		if e == 0 && half == 0 {
			continue
		}
		out = append(out, axis.symbol)
		if half == 0 {
			out = append(out, []rune(superscript.Itoa(int(e)))...)
			continue
		}
		// D22: a half exponent is written as a fraction, T⁻⁵ᐟ², because no
		// decimal point is a superscript and T⁻²·⁵ would read as a product.
		out = append(out, []rune(superscript.Itoa(2*int(e)+1)+"ᐟ²")...)
	}
	return string(out)
}
