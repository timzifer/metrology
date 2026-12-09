package metrology

import (
	"math/big"
	"strconv"

	"github.com/cockroachdb/apd/v3"
	"github.com/timzifer/metrology/dimension"
	"github.com/timzifer/metrology/internal/superscript"
	"github.com/timzifer/metrology/symbol"
)

// MaxPower is the largest power [Unit.Pow] accepts, in either direction.
//
// A dimension holds seven int8 exponents (D5), so a power beyond this range
// cannot be represented at all — and no quantity comes within two orders of
// magnitude of it. A reader of unit expressions needs the same bound, to refuse
// a power before computing it: raising a unit to the 127th and that result to
// the 127th again is a factor with sixty million digits, written in fourteen
// characters.
const MaxPower = 127

// Times returns the unit of a product: the newton times the metre is N·m.
//
// This is the unit half of [Measurement.Mul], available on its own for the
// cases where a unit has to be built before there is a magnitude to put on it —
// a parser reading "N·m", or a program naming the result of a computation.
//
// The result carries neither kind nor quantity (D6): a product of a force and a
// length is not a torque until someone says so, and a system that guesses here
// guesses wrong. A point on a scale has no product at all, and saying so is
// what the kind is for.
func (u Unit) Times(other Unit) (Unit, error) {
	if err := intervalUnits("Times", u, other); err != nil {
		return Unit{}, err
	}
	return u.times(other), nil
}

// Per returns the unit of a quotient: the metre per the second is m/s.
//
// It is [Unit.Times] the other way round, and drops kind and quantity for the
// same reason.
func (u Unit) Per(other Unit) (Unit, error) {
	if err := intervalUnits("Per", u, other); err != nil {
		return Unit{}, err
	}
	return u.byUnit(other), nil
}

// Pow returns the unit raised to the n-th power: the metre cubed is m³, the
// second to the −1 is s⁻¹, and any unit to the 0 is the dimensionless one.
//
// Any unit, and not the zero [Unit], which is not one: the zeroth power needs
// no factor and could have answered without reading it, but a rule with an
// exception in it is a rule nobody remembers. It returns [ErrNoScale] like
// every other power.
//
// The factor is raised exactly, by repeated multiplication rather than by a
// logarithm: (101325/760)² is a fraction of two integers and stays one (D4).
// A π exponent is multiplied by n for the same reason and with the same
// exactness — the square degree is the degree squared (D20).
// As with [Unit.Times] the result carries neither kind nor quantity.
func (u Unit) Pow(n int) (Unit, error) {
	if !u.hasScale() {
		return Unit{}, &NoScaleError{Op: "Pow"}
	}
	if u.kind == Absolute {
		return Unit{}, &KindError{
			Op: "Pow", Left: u.kind, Right: u.kind,
			Why: "a point on a scale has no power",
		}
	}
	if n < -MaxPower || n > MaxPower {
		return Unit{}, &RangeError{Op: "Pow", Value: strconv.Itoa(n), Type: "a dimension exponent"}
	}
	if n == 0 {
		// Every unit to the zeroth power is the same dimensionless one, and
		// the factor of the base is gone with the dimension: m⁰ is 1, not
		// 1 m⁰ worth of metres.
		return Unit{
			dim:    dimension.One,
			sym:    u.sym.Pow(0),
			num:    apd.New(1, 0),
			den:    apd.New(1, 0),
			offset: apd.New(0, 0),
		}, nil
	}
	num, den := powExact(u.num, n), powExact(u.den, n)
	if n < 0 {
		num, den = den, num
	}
	return Unit{
		dim:    u.dim.Pow(dimension.Exponent(n)),
		sym:    u.sym.Pow(n),
		num:    num,
		den:    den,
		pi:     int8(int(u.pi) * n),
		offset: apd.New(0, 0),
	}, nil
}

// Sqrt returns the square root of the unit: √Hz, the unit a noise density is
// read per — 5 nV/√Hz is a magnitude on the volt divided by it (D22).
//
// The root is exact or it is an error. Its dimension carries a half
// (see [dimension.Dimension.Sqrt]); the root of a dimension that already
// carries one would be a quarter, which no dimension holds, and is a
// [RangeError]. Its factor is the exact square root of the fraction — √MHz is
// a thousand √Hz — and where there is none, as for √kHz, the result is an
// [IrrationalError] rather than a rounded factor (D4). A π exponent halves the
// same way and only when it is even (D20).
//
// As with [Unit.Pow], the result carries neither kind nor quantity, and a point
// on a scale has no root.
func (u Unit) Sqrt() (Unit, error) {
	if !u.hasScale() {
		return Unit{}, &NoScaleError{Op: "Sqrt"}
	}
	if u.kind == Absolute {
		return Unit{}, &KindError{
			Op: "Sqrt", Left: u.kind, Right: u.kind,
			Why: "a point on a scale has no root",
		}
	}
	dim, ok := u.dim.Sqrt()
	if !ok {
		return Unit{}, &RangeError{Op: "Sqrt", Value: "√" + u.dim.String(), Type: "a dimension: its exponents would be quarters"}
	}
	num, den, ok := sqrtFraction(u.num, u.den)
	if !ok || u.pi%2 != 0 {
		return Unit{}, &IrrationalError{Op: "Sqrt", Unit: u.sym.String(), Factor: factorText(u.num, u.den, u.pi)}
	}
	return Unit{
		dim:    dim,
		sym:    symbol.Sqrt(u.sym),
		num:    num,
		den:    den,
		pi:     u.pi / 2,
		offset: apd.New(0, 0),
	}, nil
}

// factorText writes a factor the way the catalogue does, 1000/1 or 1/180·π¹,
// for an error message to show what had no root.
func factorText(num, den *apd.Decimal, pi int8) string {
	text := num.Text('f') + "/" + den.Text('f')
	if pi != 0 {
		text += "·π" + superscript.Itoa(int(pi))
	}
	return text
}

// sqrtFraction returns the exact square root of num/den, or reports that the
// fraction has none.
//
// The fraction need not be in lowest terms — 3.6/1 is 18/5 — so the two roots
// are not tried alone: √(num/den) is √(num·den)/den, which is a fraction
// exactly when num·den is a square. Where both parts are squares on their own
// the simpler form is kept, so that √(1/1000000) is 1/1000 and not 1000/1000000.
func sqrtFraction(num, den *apd.Decimal) (*apd.Decimal, *apd.Decimal, bool) {
	if n, ok := sqrtDecimal(num); ok {
		if d, ok := sqrtDecimal(den); ok {
			return n, d, true
		}
	}
	root, ok := sqrtDecimal(mulExact(num, den))
	if !ok {
		return nil, nil, false
	}
	return root, mulExact(den, apd.New(1, 0)), true
}

// sqrtDecimal returns the exact square root of a positive finite decimal, or
// reports that it has none. c·10^e is a square exactly when e is even and c a
// square, or e odd and 10·c a square; the root is then √c·10^(e/2). All of it is
// integer arithmetic — no rounding mode is involved, which is also why apd's
// Sqrt, which ignores the one it is given, is not used here (D21 measured it).
func sqrtDecimal(d *apd.Decimal) (*apd.Decimal, bool) {
	coeff := d.Coeff.MathBigInt()
	exp := int(d.Exponent)
	if exp%2 != 0 {
		coeff.Mul(coeff, big.NewInt(10))
		exp--
	}
	root := new(big.Int).Sqrt(coeff)
	if new(big.Int).Mul(root, root).Cmp(coeff) != 0 {
		return nil, false
	}
	return apd.NewWithBigInt(new(apd.BigInt).SetMathBigInt(root), int32(exp/2)), true
}

// powExact raises a finite decimal to the |n|-th power without rounding.
//
// The exponent is small — a dimension exponent — so the loop is shorter than
// the square-and-multiply that would replace it, and every step is an exact
// multiplication of two finite decimals (D4).
func powExact(d *apd.Decimal, n int) *apd.Decimal {
	if n < 0 {
		n = -n
	}
	out := apd.New(1, 0)
	for i := 0; i < n; i++ {
		out = mulExact(out, d)
	}
	return out
}

// intervalUnits rejects composing a scale whose zero is a convention (D6): the
// square of 20 °C is not 400 of anything, and neither is 20 °C per second.
//
// It is the check behind [Unit.Times] and [Unit.Per] and behind
// [Measurement.Mul] and [Measurement.Div], which is why it takes units rather
// than measurements: the four ask the same question and one wording of the
// answer is one place for it to be wrong.
func intervalUnits(op string, left, right Unit) error {
	if !left.hasScale() || !right.hasScale() {
		// Asked before the kind, because "is this a unit at all" is the coarser
		// mistake, the way sameQuantity asks for the dimension before the tag.
		return &NoScaleError{Op: op}
	}
	if left.kind == Absolute || right.kind == Absolute {
		return &KindError{
			Op: op, Left: left.kind, Right: right.kind,
			Why: "a point on a scale has no product",
		}
	}
	return nil
}
