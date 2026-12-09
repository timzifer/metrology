package dimension_test

import (
	"math/rand/v2"
	"testing"

	"github.com/timzifer/metrology/dimension"
)

// randomDimension draws an integral dimension with exponents small enough that
// no product or power in these tests reaches the int8 wrap of D5.
func randomDimension(r *rand.Rand) dimension.Dimension {
	e := func() dimension.Exponent { return dimension.Exponent(r.IntN(9) - 4) }
	return dimension.New(dimension.Exponents{
		Time: e(), Length: e(), Mass: e(), ElectricCurrent: e(),
		Temperature: e(), AmountOfSubstance: e(), LuminousIntensity: e(),
	})
}

// D22: the square root is the inverse of the square, for every integral
// dimension — and the square root is a half exactly where the exponent is odd.
func TestSqrtInvertsTheSquare(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 2000 {
		d := randomDimension(r)
		root, ok := d.Sqrt()
		if !ok {
			t.Fatalf("%s has no square root", d)
		}
		if got := root.Pow(2); got != d {
			t.Fatalf("(√%s)² = %s", d, got)
		}
		if got := dimension.Product(root, root); got != d {
			t.Fatalf("√%s·√%s = %s", d, d, got)
		}
		// The square root of a square is the dimension itself, and integral.
		square := d.Pow(2)
		back, ok := square.Sqrt()
		if !ok || back != d {
			t.Fatalf("√(%s²) = %s, %v", d, back, ok)
		}
	}
}

// Counted in halves the arithmetic is the integer arithmetic, so the group
// laws of the integral dimensions hold for the half ones too.
func TestHalvesFormAGroup(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	half := func() dimension.Dimension {
		root, ok := randomDimension(r).Sqrt()
		if !ok {
			t.Fatal("an integral dimension has no square root")
		}
		return root
	}
	for range 2000 {
		a, b, c := half(), half(), half()
		if dimension.Product(a, a.Reciprocal()) != dimension.One {
			t.Fatalf("%s·%s⁻¹ is not one", a, a)
		}
		if dimension.Product(dimension.Product(a, b), c) != dimension.Product(a, dimension.Product(b, c)) {
			t.Fatalf("product of %s, %s, %s is not associative", a, b, c)
		}
		if dimension.Product(a, b) != dimension.Product(b, a) {
			t.Fatalf("product of %s and %s is not commutative", a, b)
		}
		if dimension.Quotient(dimension.Product(a, b), b) != a {
			t.Fatalf("(%s·%s)/%s is not %s", a, b, b, a)
		}
		if a.Pow(3) != dimension.Product(a, a, a) {
			t.Fatalf("%s³ is not %s·%s·%s", a, a, a, a)
		}
	}
}

// Nothing that existed before halves changes: an integral dimension is the word
// it was, Exponents describes it completely, and it has no halves.
func TestIntegralDimensionsAreUnchanged(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for range 2000 {
		d := randomDimension(r)
		if !d.IsIntegral() {
			t.Fatalf("%s built by New is not integral", d)
		}
		if d.Halves() != (dimension.Exponents{}) {
			t.Fatalf("%s built by New has halves %+v", d, d.Halves())
		}
		if dimension.New(d.Exponents()) != d {
			t.Fatalf("%s does not round-trip through Exponents", d)
		}
		if uint64(d)>>56 != 0 {
			t.Fatalf("%s sets a bit above the seven axes", d)
		}
	}
}

func TestHalfExponents(t *testing.T) {
	rootHertz, ok := dimension.T.Reciprocal().Sqrt()
	if !ok {
		t.Fatal("T⁻¹ has no square root")
	}
	if rootHertz.IsIntegral() {
		t.Error("T⁻¹ᐟ² is integral")
	}
	// The integer part is the floor, and the half is the rest of it.
	if got, want := rootHertz.Time(), dimension.Exponent(-1); got != want {
		t.Errorf("Time() of T⁻¹ᐟ² = %d, want the floor %d", got, want)
	}
	if got, want := rootHertz.Halves(), (dimension.Exponents{Time: 1}); got != want {
		t.Errorf("Halves() of T⁻¹ᐟ² = %+v, want %+v", got, want)
	}
	// A half exponent is a different dimension from its floor: Exponents does
	// not describe it, and IsIntegral is how a caller finds out.
	if dimension.New(rootHertz.Exponents()) == rootHertz {
		t.Error("T⁻¹ᐟ² equals the dimension of its floor")
	}

	volt := dimension.New(dimension.Exponents{Length: 2, Mass: 1, Time: -3, ElectricCurrent: -1})
	// V/√Hz: the root of a hertz divides.
	density := dimension.Quotient(volt, rootHertz)
	for _, tc := range []struct {
		d    dimension.Dimension
		want string
	}{
		{rootHertz, "T⁻¹ᐟ²"},
		{rootHertz.Reciprocal(), "T¹ᐟ²"},
		{density, "L²M¹T⁻⁵ᐟ²I⁻¹"},
		{dimension.Product(density, density), "L⁴M²T⁻⁵I⁻²"},
		{rootHertz.Pow(3), "T⁻³ᐟ²"},
		{rootHertz.Pow(0), "1"},
	} {
		if got := tc.d.String(); got != tc.want {
			t.Errorf("String() = %q, want %q", got, tc.want)
		}
	}
	// Every axis carries its own half.
	all := dimension.New(dimension.Exponents{
		Time: 1, Length: 1, Mass: 1, ElectricCurrent: 1,
		Temperature: 1, AmountOfSubstance: 1, LuminousIntensity: 1,
	})
	root, ok := all.Sqrt()
	if !ok {
		t.Fatal("no square root")
	}
	want := dimension.Exponents{
		Time: 1, Length: 1, Mass: 1, ElectricCurrent: 1,
		Temperature: 1, AmountOfSubstance: 1, LuminousIntensity: 1,
	}
	if got := root.Halves(); got != want {
		t.Errorf("Halves() = %+v, want %+v", got, want)
	}
	if got := root.String(); got != "L¹ᐟ²M¹ᐟ²T¹ᐟ²I¹ᐟ²Θ¹ᐟ²N¹ᐟ²J¹ᐟ²" {
		t.Errorf("String() = %q", got)
	}
}

// A quarter is not a dimension: the root of a half has none.
func TestSqrtOfAHalfIsRefused(t *testing.T) {
	half, _ := dimension.T.Sqrt()
	if got, ok := half.Sqrt(); ok {
		t.Errorf("√T¹ᐟ² = %s, want no answer", got)
	}
}
