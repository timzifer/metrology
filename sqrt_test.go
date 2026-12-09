package metrology_test

import (
	"errors"
	"testing"

	"github.com/timzifer/metrology"
	"github.com/timzifer/metrology/dimension"
	"github.com/timzifer/metrology/symbol"
)

var (
	hertz = metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.T.Reciprocal(), Quantity: "frequency", Symbol: symbol.SI("Hz"),
	})
	volt = metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.New(dimension.Exponents{Length: 2, Mass: 1, Time: -3, ElectricCurrent: -1}),
		Symbol:    symbol.SI("V"),
	})
)

// unitWithFactor builds an interval unit on T⁻¹ with the given factor.
func unitWithFactor(t *testing.T, text, num, den string, pi int) metrology.Unit {
	t.Helper()
	u, err := metrology.NewUnit(metrology.UnitDef{
		Dimension: dimension.T.Reciprocal(), Symbol: symbol.Static(text),
		Numerator: num, Denominator: den, Pi: pi,
	})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// D22: the root of the hertz is the unit a noise density is read per, and the
// density it builds converts exactly.
func TestUnitSqrt(t *testing.T) {
	rootHertz, err := hertz.Sqrt()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rootHertz.String(), "√Hz"; got != want {
		t.Errorf("symbol = %q, want %q", got, want)
	}
	if got, want := rootHertz.Dimension().String(), "T⁻¹ᐟ²"; got != want {
		t.Errorf("dimension = %s, want %s", got, want)
	}
	// A root drops the tag the way a power does (D6).
	if rootHertz.Quantity() != "" {
		t.Errorf("√Hz carries the tag %q", rootHertz.Quantity())
	}
	// Its square is the dimension it came from.
	square, err := rootHertz.Pow(2)
	if err != nil {
		t.Fatal(err)
	}
	if square.Dimension() != hertz.Dimension() {
		t.Errorf("(√Hz)² = %s, want %s", square.Dimension(), hertz.Dimension())
	}
	if got, want := square.String(), "(√Hz)²"; got != want {
		t.Errorf("(√Hz)² renders %q, want %q", got, want)
	}

	density, err := volt.Per(rootHertz)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := density.String(), "V/√Hz"; got != want {
		t.Errorf("symbol = %q, want %q", got, want)
	}
	if got, want := density.Dimension().String(), "L²M¹T⁻⁵ᐟ²I⁻¹"; got != want {
		t.Errorf("dimension = %s, want %s", got, want)
	}
	m := density.Of(0.0000000042)
	if got, want := m.Prefixed(), "4.2 nV/√Hz"; got != want {
		t.Errorf("Prefixed = %q, want %q", got, want)
	}
	// A product of two roots is the dimension of the radicand and nothing is
	// left over, so V/√Hz squared is a power density V²/Hz.
	psd, err := m.Mul(m)
	if err != nil {
		t.Fatal(err)
	}
	perHertz, err := volt.Pow(2)
	if err != nil {
		t.Fatal(err)
	}
	perHertz, err = perHertz.Per(hertz)
	if err != nil {
		t.Fatal(err)
	}
	inPSD, err := psd.To(perHertz)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := inPSD.String(), "0.00000000000000001764 V²/Hz"; got != want {
		t.Errorf("(4.2 nV/√Hz)² = %q, want %q", got, want)
	}
	// The half is in the dimension, so a density without its root is another
	// dimension and says so with both.
	//unitvet:ignore the assertion is that this conversion fails
	if _, err := m.To(volt); !errors.Is(err, metrology.ErrDimension) {
		t.Errorf("V/√Hz converted to V: %v", err)
	}
}

// The factor of a root is exact or the root is an error (D4).
func TestUnitSqrtFactor(t *testing.T) {
	for _, tc := range []struct {
		name, num, den string
		pi             int
		want           string // the magnitude of 1 in the root, read in √Hz
	}{
		{"a square", "1000000", "1", 0, "1000"},
		{"a square fraction", "1", "1000000", 0, "0.001"},
		{"a decimal square", "0.25", "1", 0, "0.5"},
		{"an odd decimal exponent", "1000", "10", 0, "10"},
		{"not in lowest terms", "8", "2", 0, "2"},
		{"squares only together", "2", "8", 0, "0.5"},
		{"an even π exponent", "1", "1", 2, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := unitWithFactor(t, "x", tc.num, tc.den, tc.pi)
			root, err := u.Sqrt()
			if err != nil {
				t.Fatal(err)
			}
			if tc.pi != 0 {
				if got := root.Factor().Pi; got != tc.pi/2 {
					t.Errorf("π exponent = %d, want %d", got, tc.pi/2)
				}
				return
			}
			rootHertz, err := hertz.Sqrt()
			if err != nil {
				t.Fatal(err)
			}
			got, err := root.Of(1).To(rootHertz)
			if err != nil {
				t.Fatal(err)
			}
			if got.Decimal().Text('f') != tc.want {
				t.Errorf("1 √x = %s, want %s √Hz", got, tc.want)
			}
		})
	}
	for _, tc := range []struct {
		name, num, den string
		pi             int
	}{
		{"the kilohertz", "1000", "1", 0},
		{"a fraction", "1", "1000", 0},
		{"three point six", "3.6", "1", 0},
		{"an odd π exponent", "1", "180", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := unitWithFactor(t, "x", tc.num, tc.den, tc.pi)
			_, err := u.Sqrt()
			var irrational *metrology.IrrationalError
			if !errors.As(err, &irrational) || !errors.Is(err, metrology.ErrIrrational) {
				t.Fatalf("error = %v, want an IrrationalError", err)
			}
			if irrational.Op != "Sqrt" || irrational.Unit != "x" {
				t.Errorf("error = %+v", irrational)
			}
		})
	}
	u := unitWithFactor(t, "x", "1", "180", 1)
	_, err := u.Sqrt()
	if got, want := err.Error(), "metrology: Sqrt: the square root of x is not exact: its factor 1/180·π¹ has none that a fraction holds"; got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
}

func TestUnitSqrtErrors(t *testing.T) {
	if _, err := (metrology.Unit{}).Sqrt(); !errors.Is(err, metrology.ErrNoScale) {
		t.Errorf("zero Unit: %v", err)
	}
	if _, err := Celsius.Sqrt(); !errors.Is(err, metrology.ErrKind) {
		t.Errorf("√°C: %v", err)
	}
	rootHertz, err := hertz.Sqrt()
	if err != nil {
		t.Fatal(err)
	}
	// A quarter is not a dimension.
	_, err = rootHertz.Sqrt()
	if !errors.Is(err, metrology.ErrRange) {
		t.Fatalf("√√Hz: %v, want ErrRange", err)
	}
	if got, want := err.Error(), "metrology: Sqrt: √T⁻¹ᐟ² does not fit a dimension: its exponents would be quarters"; got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
}
