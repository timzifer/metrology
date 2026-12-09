package symbol_test

import (
	"github.com/cockroachdb/apd/v3"
	"testing"

	"github.com/timzifer/metrology/symbol"
)

func TestString(t *testing.T) {
	for _, tc := range []struct {
		name string
		s    symbol.Symbol
		want string
	}{
		{"zero value renders empty", symbol.Symbol{}, ""},
		{"static", symbol.Static("°C"), "°C"},
		{"si", symbol.SI("Pa"), "Pa"},
		{"si squared", symbol.SIPow("m", 2), "m²"},
		{"si cubed", symbol.SIPow("m", 3), "m³"},
		{"si to the first power has no suffix", symbol.SIPow("m", 1), "m"},
		{"negative power", symbol.SIPow("m", -1), "m⁻¹"},
		// The kilogram names itself with its prefix; the unprefixed form of the
		// SI base unit of mass is kg, not g.
		{"gram", symbol.Gram(), "kg"},
		{"litre", symbol.Litre(), "L"},
		{"product", symbol.Product(symbol.SI("N"), symbol.SI("m")), "N·m"},
		{"product of three", symbol.Product(symbol.SI("N"), symbol.SI("m"), symbol.SI("s")), "N·m·s"},
		// Repeated multiplicands gather into a power, so that Times spells what
		// Pow spells and one scale has one rendering (D12).
		{"a repeated multiplicand gathers", symbol.Product(symbol.SI("m"), symbol.SI("m")), "m²"},
		{"and gathers onto a power it already has", symbol.Product(symbol.SIPow("m", 2), symbol.SI("m")), "m³"},
		{"wherever the repetition sits", symbol.Product(symbol.SI("m"), symbol.SI("s"), symbol.SI("m")), "m²·s"},
		// Only a prefixable symbol gathers. A static carries its power in its
		// text, so a static that has been raised cannot be recognised as a
		// power of anything again — and gathering it would make one spelling
		// read back as another (D12).
		{"a static symbol does not gather", symbol.Product(symbol.Static("torr"), symbol.Static("torr")), "torr·torr"},
		{"nor does the kilogram", symbol.Product(symbol.Gram(), symbol.Gram()), "kg·kg"},
		{"different bases do not gather", symbol.Product(symbol.SI("N"), symbol.SI("N"), symbol.SI("m")), "N²·m"},
		// A base that cancels drops out rather than rendering as a factor of
		// one, and a product of one multiplicand is that multiplicand.
		{"opposite powers cancel", symbol.Product(symbol.SI("m"), symbol.SIPow("m", -1)), "1"},
		{"a cancelled base leaves the rest", symbol.Product(symbol.SI("m"), symbol.SI("s"), symbol.SIPow("m", -1)), "s"},
		{"one multiplicand is not a product", symbol.Product(symbol.SI("m")), "m"},
		// A solidus binds from the left, so N·m/s reads back as (N·m)/s. A
		// quotient in any but the first place has to bracket itself.
		{"a quotient multiplicand is parenthesised", symbol.Product(
			symbol.SI("N"), symbol.Quotient(symbol.SI("m"), symbol.SI("s")),
		), "N·(m/s)"},
		{"the first multiplicand needs no brackets", symbol.Product(
			symbol.Quotient(symbol.SI("m"), symbol.SI("s")), symbol.SI("N"),
		), "m/s·N"},
		{"empty product", symbol.Product(), ""},
		{"quotient", symbol.Quotient(symbol.SI("m"), symbol.SI("s")), "m/s"},
		{"quotient with a squared numerator", symbol.Quotient(symbol.SIPow("m", 2), symbol.SI("s")), "m²/s"},
		// J/(kg·K) must not read as (J/kg)·K.
		{"product denominator is parenthesised", symbol.Quotient(
			symbol.SI("J"), symbol.Product(symbol.Gram(), symbol.SI("K")),
		), "J/(kg·K)"},
		// A solidus binds from the left, so an unbracketed m/s/A would read
		// back as (m/s)/A — a different dimension from the one written.
		{"quotient denominator is parenthesised", symbol.Quotient(
			symbol.SI("m"), symbol.Quotient(symbol.SI("s"), symbol.SI("A")),
		), "m/(s/A)"},
		// The same holds for a static symbol that joins two units itself.
		{"composite static denominator is parenthesised", symbol.Quotient(
			symbol.Static("b"), symbol.Static("km/h"),
		), "b/(km/h)"},
		// An exponent binds to its own symbol, so J/m² needs no brackets.
		{"an exponent in the denominator does not", symbol.Quotient(
			symbol.SI("J"), symbol.SIPow("m", 2),
		), "J/m²"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.s.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestEqual(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b symbol.Symbol
		want bool
	}{
		{"same static", symbol.Static("°C"), symbol.Static("°C"), true},
		{"different text", symbol.Static("°C"), symbol.Static("°F"), false},
		// A static "m" prints "m" but never "km"; the forms are not
		// interchangeable even where the text agrees.
		{"different form, same text", symbol.Static("m"), symbol.SI("m"), false},
		{"different power", symbol.SIPow("m", 2), symbol.SIPow("m", 3), false},
		{"same product", symbol.Product(symbol.SI("N"), symbol.SI("m")),
			symbol.Product(symbol.SI("N"), symbol.SI("m")), true},
		{"product order matters", symbol.Product(symbol.SI("N"), symbol.SI("m")),
			symbol.Product(symbol.SI("m"), symbol.SI("N")), false},
		{"different part count", symbol.Product(symbol.SI("N"), symbol.SI("m")),
			symbol.Product(symbol.SI("N"), symbol.SI("m"), symbol.SI("s")), false},
		// A product of one multiplicand is that multiplicand, so the two are
		// not merely equal, they are the same value.
		{"a product of one is its multiplicand", symbol.Product(symbol.SI("N")),
			symbol.SI("N"), true},
		{"same quotient", symbol.Quotient(symbol.SI("m"), symbol.SI("s")),
			symbol.Quotient(symbol.SI("m"), symbol.SI("s")), true},
		{"different denominator", symbol.Quotient(symbol.SI("m"), symbol.SI("s")),
			symbol.Quotient(symbol.SI("m"), symbol.SI("A")), false},
		// The promise Equal makes is that two symbols rendering alike are
		// alike, and gathering is what lets it keep the promise here: m·m and
		// m² are one spelling now, so they are one symbol (D12).
		{"a gathered product equals the power it spells", symbol.Product(symbol.SI("m"), symbol.SI("m")),
			symbol.SIPow("m", 2), true},
		{"gram equals gram", symbol.Gram(), symbol.Gram(), true},
		{"litre equals litre", symbol.Litre(), symbol.Litre(), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.a.Equal(tc.b); got != tc.want {
				t.Errorf("Equal() = %v, want %v", got, tc.want)
			}
		})
	}
}

// Product copies its argument slice, so that a caller reusing the slice cannot
// change a symbol after the fact (D3).
func TestProductCopiesItsArgument(t *testing.T) {
	parts := []symbol.Symbol{symbol.SI("N"), symbol.SI("m")}
	s := symbol.Product(parts...)
	parts[1] = symbol.SI("s")
	if got := s.String(); got != "N·m" {
		t.Errorf("mutating the argument slice changed the symbol to %q", got)
	}
}

// D22: a root renders with its radicand bracketed where the radicand joins
// units or carries an exponent, takes no prefix inside or out, and brackets
// itself before it is raised.
func TestSqrt(t *testing.T) {
	hz := symbol.SI("Hz")
	for _, tc := range []struct {
		s    symbol.Symbol
		want string
	}{
		{symbol.Sqrt(hz), "√Hz"},
		{symbol.Sqrt(symbol.Quotient(symbol.SI("m"), symbol.SI("s"))), "√(m/s)"},
		{symbol.Sqrt(symbol.SIPow("m", 3)), "√(m³)"},
		{symbol.Quotient(symbol.SI("V"), symbol.Sqrt(hz)), "V/√Hz"},
		// A root brackets its own radicand and is one unit wherever it stands.
		{symbol.Quotient(symbol.SI("V"), symbol.Sqrt(symbol.Quotient(symbol.SI("m"), symbol.SI("s")))), "V/√(m/s)"},
		{symbol.Product(symbol.SI("N"), symbol.Sqrt(symbol.Quotient(symbol.SI("m"), symbol.SI("s")))), "N·√(m/s)"},
		// Not gathered: a root carries its power in its text.
		{symbol.Product(symbol.Sqrt(hz), symbol.Sqrt(hz)), "√Hz·√Hz"},
		{symbol.Sqrt(hz).Pow(2), "(√Hz)²"},
	} {
		if got := tc.s.String(); got != tc.want {
			t.Errorf("String() = %q, want %q", got, tc.want)
		}
	}

	root := symbol.Sqrt(hz)
	if got := root.Spellings(); len(got) != 1 || got[0] != (symbol.Spelling{Text: "√Hz"}) {
		t.Errorf("Spellings() = %v, want √Hz alone", got)
	}
	// The prefix of a density goes on the numerator, never into the root.
	density := symbol.Quotient(symbol.SI("V"), root)
	v, text := density.Scale(apd.New(42, -10))
	if got := v.String() + " " + text; got != "4.2 nV/√Hz" {
		t.Errorf("Scale = %q, want \"4.2 nV/√Hz\"", got)
	}
	v, text = root.Scale(apd.New(5000, 0))
	if got := v.String() + " " + text; got != "5000 √Hz" {
		t.Errorf("Scale = %q, want \"5000 √Hz\"", got)
	}
	if !root.Equal(symbol.Sqrt(symbol.SI("Hz"))) || root.Equal(hz) || root.Equal(symbol.Sqrt(symbol.SI("s"))) {
		t.Error("Equal does not tell roots apart by their radicand")
	}
}
