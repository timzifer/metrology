package parse_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/timzifer/metrology"
	"github.com/timzifer/metrology/dimension"
	"github.com/timzifer/metrology/parse"
	"github.com/timzifer/metrology/symbol"
	"github.com/timzifer/metrology/units/datarate"
	"github.com/timzifer/metrology/units/duration"
	"github.com/timzifer/metrology/units/energy"
	"github.com/timzifer/metrology/units/frequency"
	"github.com/timzifer/metrology/units/interval"
	"github.com/timzifer/metrology/units/length"
	"github.com/timzifer/metrology/units/mass"
	"github.com/timzifer/metrology/units/pressure"
	"github.com/timzifer/metrology/units/temperature"
	"github.com/timzifer/metrology/units/volume"
)

// TestMeasurement reads the forms a program actually meets: what the library
// prints, what a data sheet writes, and what a configuration file holds.
func TestMeasurement(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		want string // the canonical form of what was read
	}{
		{"the canonical form", "2.5 bar", "2.5 bar"},
		{"a negative magnitude on an affine scale", "-40 °C", "-40 °C"},
		{"every digit survives", "2.500000000000000000000000000001 bar", "2.500000000000000000000000000001 bar"},
		{"an exponent", "1e3 Pa", "1000 Pa"},
		{"a prefixed symbol", "250 kPa", "250 kPa"},
		{"a prefix below the unit", "1000 mg", "1000 mg"},
		{"the gram, which is the prefixed spelling of the kilogram", "1 g", "1 g"},
		{"a litre prefix labels use", "0.5 dL", "0.5 dL"},
		{"no space is needed", "2.5bar", "2.5 bar"},
		{"nor before a degree sign", "-40°C", "-40 °C"},
		{"an e that is a unit and not an exponent", "1eV", "1 eV"},
		{"a unit that spells itself with a solidus", "3 m³/h", "3 m³/h"},
		{"a computed unit", "50 N/m²", "50 N/m²"},
		{"a product", "1 N·m", "1 N·m"},
		{"an asterisk for the middle dot", "1 N*m", "1 N·m"},
		{"a bracketed denominator", "1 J/(kg·K)", "1 J/(kg·K)"},
		{"a bracketed denominator that is itself a quotient", "1 m/(s/A)", "1 m/(s/A)"},
		{"an ASCII exponent", "1 m^3", "1 m³"},
		{"a negative exponent", "1 s⁻¹", "1 s⁻¹"},
		{"an ASCII negative exponent", "1 s^-1", "1 s⁻¹"},
		{"a bracketed expression raised to a power", "1 (m/s)²", "1 (m/s)²"},
		{"blanks around the operators", "1 N · m", "1 N·m"},
		{"the dimensionless unit is written 1", "2.5 1", "2.5 1"},
		{"surrounding space is ignored", "  2.5 bar  ", "2.5 bar"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := parse.Measurement(tc.text)
			if err != nil {
				t.Fatalf("parse %q: %v", tc.text, err)
			}
			if got := m.String(); got != tc.want {
				t.Errorf("parse %q = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}

// A parsed unit is the catalogue's own unit wherever the catalogue has one, so
// that what comes out of a configuration file is what a program compiled
// against.
func TestMeasurementResolvesCatalogueUnits(t *testing.T) {
	for _, tc := range []struct {
		text string
		unit metrology.Unit
	}{
		{"2.5 bar", pressure.Bar},
		{"1 km", length.Kilometre}, // the catalogue entry, not the prefixed metre
		{"1 kg", mass.Kilogram},
		{"1 L", volume.Litre},
		{"1 h", duration.Hour},
		{"1 kWh", energy.KilowattHour},
		{"20 °C", temperature.Celsius},
	} {
		m, err := parse.Measurement(tc.text)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.text, err)
		}
		if !m.Unit().Equal(tc.unit) {
			t.Errorf("parse %q gave unit %s, want %s", tc.text, m.Unit(), tc.unit)
		}
	}
}

// A prefix multiplies the unit exactly, and the value it stands for is what the
// conversion produces — no rounding anywhere in the path.
func TestMeasurementPrefixesAreExact(t *testing.T) {
	for _, tc := range []struct {
		text string
		in   metrology.Unit
		want string
	}{
		{"250 kPa", pressure.Pascal, "250000 Pa"},
		{"1 mm", length.Metre, "0.001 m"},
		{"1 µm", length.Metre, "0.000001 m"},
		{"1 Mg", mass.Kilogram, "1000 kg"},
		{"1 mg", mass.Kilogram, "0.000001 kg"},
		{"1 mL", volume.CubicMetre, "0.000001 m³"},
	} {
		m, err := parse.Measurement(tc.text)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.text, err)
		}
		converted, err := m.To(tc.in)
		if err != nil {
			t.Fatalf("convert %q: %v", tc.text, err)
		}
		if got := converted.String(); got != tc.want {
			t.Errorf("%q in %s = %q, want %q", tc.text, tc.in, got, tc.want)
		}
	}
}

// One prefix step on a squared symbol is a factor of a million, because a
// square kilometre is 10⁶ square metres.
func TestMeasurementPrefixedPower(t *testing.T) {
	m, err := parse.Measurement("1 km²")
	if err != nil {
		t.Fatal(err)
	}
	squareMetre, err := parse.Unit("m²")
	if err != nil {
		t.Fatal(err)
	}
	converted, err := m.To(squareMetre)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := converted.String(), "1000000 m²"; got != want {
		t.Errorf("1 km² = %q, want %q", got, want)
	}
}

func TestUnit(t *testing.T) {
	for _, tc := range []struct {
		text string
		want string
	}{
		{"Pa", "Pa"},
		{"kPa", "kPa"},
		{"m/s", "m/s"},
		{"N·m", "N·m"},
		{"m³", "m³"},
		{"kg·m/s²", "kg·m/s²"},
		{" m/s ", "m/s"},
	} {
		u, err := parse.Unit(tc.text)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.text, err)
		}
		if got := u.String(); got != tc.want {
			t.Errorf("parse %q = %q, want %q", tc.text, got, tc.want)
		}
	}
}

// An expression means what the operators say: · and / bind equally and from
// the left, which is what the bracketing of the renderer assumes.
func TestUnitExpressionDimensions(t *testing.T) {
	for _, tc := range []struct {
		text string
		want dimension.Dimension
	}{
		{"kg·m/s²", dimension.New(dimension.Exponents{Mass: 1, Length: 1, Time: -2})},
		{"J/(kg·K)", dimension.New(dimension.Exponents{Length: 2, Time: -2, Temperature: -1})},
		{"m/s/A", dimension.New(dimension.Exponents{Length: 1, Time: -1, ElectricCurrent: -1})},
		{"m/(s/A)", dimension.New(dimension.Exponents{Length: 1, Time: -1, ElectricCurrent: 1})},
		{"m·s⁻¹", dimension.New(dimension.Exponents{Length: 1, Time: -1})},
		{"(m/s)²", dimension.New(dimension.Exponents{Length: 2, Time: -2})},
		{"m⁰", dimension.One},
	} {
		u, err := parse.Unit(tc.text)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.text, err)
		}
		if got := u.Dimension(); got != tc.want {
			t.Errorf("parse %q has dimension %s, want %s", tc.text, got, tc.want)
		}
	}
}

// An expression carries no quantity tag, exactly as a computed magnitude does
// (D6) — so a result computed into m²/s can be named, and one read from a
// symbol the catalogue knows arrives tagged.
func TestQuantityTags(t *testing.T) {
	tagged, err := parse.Measurement("5 m²/s")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := tagged.Quantity(), metrology.Quantity("kinematic viscosity"); got != want {
		t.Errorf("quantity of %q = %q, want %q", "5 m²/s", got, want)
	}
	// m·m/s gathers into m²/s and is therefore the catalogue entry too (D12):
	// one scale, one spelling, one tag.
	gathered, err := parse.Measurement("5 m·m/s")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := gathered.Quantity(), metrology.Quantity("kinematic viscosity"); got != want {
		t.Errorf("quantity of %q = %q, want %q", "5 m·m/s", got, want)
	}

	// The substitution is on the spelling, and it goes no further: m²·s⁻¹ is
	// the same scale written another way, no catalogue entry spells it, and so
	// it stays untagged. Naming it is the caller's explicit step.
	computed, err := parse.Measurement("5 m²·s⁻¹")
	if err != nil {
		t.Fatal(err)
	}
	if got := computed.Quantity(); got != "" {
		t.Errorf("quantity of an expression = %q, want the empty one", got)
	}
	// Untagged converts into the tagged unit; that is what the empty tag is for.
	if _, err := computed.To(tagged.Unit()); err != nil {
		t.Errorf("naming a computed magnitude: %v", err)
	}
}

// The spelling is the statement (D12): "50 Hz" reads back a frequency and
// "50 s⁻¹" reads back a rate that says nothing about which quantity it is. They
// are one scale and two readings, and the reading a caller wanted is the one
// the caller asks for — To is the step that asks, and the step that refuses.
func TestTheSpellingIsTheStatement(t *testing.T) {
	tagged, err := parse.Measurement("50 Hz")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := tagged.Quantity(), frequency.Quantity; got != want {
		t.Errorf("quantity of %q = %q, want %q", "50 Hz", got, want)
	}

	// The same scale, spelled without naming a quantity.
	bare, err := parse.Measurement("50 s⁻¹")
	if err != nil {
		t.Fatal(err)
	}
	if got := bare.Quantity(); got != "" {
		t.Errorf("quantity of %q = %q, want the empty one", "50 s⁻¹", got)
	}
	if cmp, err := bare.Cmp(tagged); err != nil || cmp != 0 {
		t.Errorf("50 s⁻¹ against 50 Hz: cmp = %d, err = %v", cmp, err)
	}

	// A reader with an expectation states it, and gets it whichever spelling
	// arrived.
	named, err := bare.To(frequency.Hertz)
	if err != nil {
		t.Fatalf("naming an untagged rate: %v", err)
	}
	if got, want := named.Quantity(), frequency.Quantity; got != want {
		t.Errorf("quantity after To = %q, want %q", got, want)
	}

	// And a text that made a different claim is refused rather than
	// reinterpreted: this is the whole reason the tag is identity (D16).
	becquerel, err := parse.Measurement("50 Bq")
	if err != nil {
		t.Fatal(err)
	}
	//unitvet:ignore the assertion is that this conversion fails
	if _, err := becquerel.To(frequency.Hertz); !errors.Is(err, metrology.ErrQuantity) {
		t.Errorf("50 Bq named as hertz: %v", err)
	}
}

// "K" is a temperature and a temperature difference, and the text does not say
// which. The parser does.
func TestPreferKind(t *testing.T) {
	span, err := parse.Measurement("5 K")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := span.Kind(), metrology.Interval; got != want {
		t.Fatalf("kind of %q = %s, want %s", "5 K", got, want)
	}
	if !span.Unit().Equal(interval.Kelvin) {
		t.Errorf("%q gave %s, want the interval kelvin", "5 K", span.Unit())
	}
	// The reading that composes: 20 °C plus 5 K is 25 °C (D6).
	sum, err := temperature.Celsius.Of(20).Add(span)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sum.String(), "25 °C"; got != want {
		t.Errorf("20 °C + %q = %q, want %q", "5 K", got, want)
	}

	point, err := parse.Default().Prefer(metrology.Absolute).Measurement("5 K")
	if err != nil {
		t.Fatal(err)
	}
	if !point.Unit().Equal(temperature.Kelvin) {
		t.Errorf("preferring absolute gave %s, want the thermodynamic kelvin", point.Unit())
	}
	// A symbol with one reading is unaffected by the preference.
	celsius, err := parse.Default().Prefer(metrology.Interval).Measurement("20 °C")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := celsius.Kind(), metrology.Absolute; got != want {
		t.Errorf("kind of %q = %s, want %s", "20 °C", got, want)
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		text   string
		target error
	}{
		{"no magnitude", "bar", metrology.ErrSyntax},
		{"empty", "", metrology.ErrSyntax},
		{"blank", "   ", metrology.ErrSyntax},
		{"a bare number is not a measurement", "2.5", metrology.ErrSyntax},
		{"two decimal points", "1.2.3 m", metrology.ErrSyntax},
		{"an unknown symbol", "2.5 zzz", parse.ErrUnknownUnit},
		{"an unknown symbol inside an expression", "2.5 N/zzz", parse.ErrUnknownUnit},
		{"a prefix on a symbol that takes none", "2.5 mbar", parse.ErrUnknownUnit},
		{"an unclosed bracket", "1 N/(m", metrology.ErrSyntax},
		{"an unopened bracket", "1 N/m)", metrology.ErrSyntax},
		{"an operator without a right operand", "1 N·", metrology.ErrSyntax},
		{"an operator without a left operand", "1 ·N", metrology.ErrSyntax},
		{"a lone superscript minus", "1 m⁻", metrology.ErrSyntax},
		{"an ASCII exponent without digits", "1 m^", metrology.ErrSyntax},
		{"an ASCII exponent that is only a sign", "1 m^-", metrology.ErrSyntax},
		{"an exponent beyond a dimension", "1 m^999", metrology.ErrRange},
		{"an exponent longer than any number", "1 m^99999999999999999999", metrology.ErrSyntax},
		{"a point on a scale in a product", "1 °C·m", metrology.ErrKind},
		{"a point on a scale in a quotient", "1 °C/s", metrology.ErrKind},
		{"a point on a scale raised to a power", "1 °C²", metrology.ErrKind},
		// The range a magnitude may have belongs to the core: apd holds a
		// decimal exponent up to ±100000 and reports anything beyond it.
		{"a magnitude beyond the exponent range", "1e200000 m", metrology.ErrSyntax},
		{"a magnitude below it", "1e-200000 m", metrology.ErrSyntax},
		{"an empty bracket", "1 ()", metrology.ErrSyntax},
		// Found by the fuzzer: a broken byte used to walk the lexer off the
		// end of its own input, because the replacement rune is three bytes
		// long and the byte it stands for is one.
		{"invalid UTF-8 in the symbol", "0\xe7", parse.ErrUnknownUnit},
		{"invalid UTF-8 after a symbol", "1 m\xff", parse.ErrUnknownUnit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := parse.Measurement(tc.text)
			if err == nil {
				t.Fatalf("parse %q = %q, want an error", tc.text, m)
			}
			if !errors.Is(err, tc.target) {
				t.Errorf("parse %q: error = %v, want one matching %v", tc.text, err, tc.target)
			}
		})
	}
}

// The unknown-unit error names the symbol, because that is what the reader has
// to go and add — and it is not a syntax error, because the text is fine.
func TestUnknownUnitError(t *testing.T) {
	_, err := parse.Measurement("2.5 zzz")
	var ue *parse.UnknownUnitError
	if !errors.As(err, &ue) {
		t.Fatalf("error = %v, want an UnknownUnitError", err)
	}
	if ue.Symbol != "zzz" {
		t.Errorf("Symbol = %q, want %q", ue.Symbol, "zzz")
	}
	if errors.Is(err, metrology.ErrSyntax) {
		t.Error("an unknown unit matches ErrSyntax, and should not")
	}
	if got, want := err.Error(), `metrology: parse: "zzz": "zzz" is not a unit this parser knows`; got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
}

func TestUnitErrors(t *testing.T) {
	for _, text := range []string{"", "  ", "zzz", "N/(m"} {
		if u, err := parse.Unit(text); err == nil {
			t.Errorf("parse.Unit(%q) = %s, want an error", text, u)
		}
	}
}

// The zero Parser knows nothing, which is the honest answer for a parser nobody
// gave any units to.
func TestZeroParser(t *testing.T) {
	var p parse.Parser
	if _, err := p.Measurement("2.5 bar"); !errors.Is(err, parse.ErrUnknownUnit) {
		t.Errorf("error = %v, want ErrUnknownUnit", err)
	}
}

// A program with its own units parses them with the same code as the shipped
// catalogue, which is the reason a parser is a value and not a registry (D7).
func TestCustomUnits(t *testing.T) {
	widget := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.One, Symbol: symbol.SI("wdg"),
	})
	p := parse.New([]metrology.Unit{widget})

	m, err := p.Measurement("2.5 kwdg")
	if err != nil {
		t.Fatal(err)
	}
	converted, err := m.To(widget)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := converted.String(), "2500 wdg"; got != want {
		t.Errorf("2.5 kwdg = %q, want %q", got, want)
	}
	// The shipped catalogue is not in this parser, and says so.
	if _, err := p.Measurement("2.5 bar"); !errors.Is(err, parse.ErrUnknownUnit) {
		t.Errorf("error = %v, want ErrUnknownUnit", err)
	}
}

// A prefix on an affine scale moves the offset the other way, or 5 m°C would
// come out 273 kelvin too low. No unit in the catalogue is affine and
// prefixable at once — but nothing stops a caller's from being.
func TestPrefixOnAnAffineScale(t *testing.T) {
	kelvin := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.Θ, Symbol: symbol.SI("K"),
	})
	celsius := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.Θ, Kind: metrology.Absolute, Symbol: symbol.SI("°C"),
		Offset: "273.15", Interval: &kelvin,
	})
	kelvinPoint := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.Θ, Kind: metrology.Absolute, Symbol: symbol.SI("K"),
		Interval: &kelvin,
	})
	p := parse.New([]metrology.Unit{kelvin, celsius, kelvinPoint}).Prefer(metrology.Absolute)

	m, err := p.Measurement("5 m°C")
	if err != nil {
		t.Fatal(err)
	}
	converted, err := m.To(kelvinPoint)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := converted.String(), "273.155 K"; got != want {
		t.Errorf("5 m°C = %q, want %q", got, want)
	}
	// The interval scale travels with the unit: a difference of two points is
	// a span, and the span is read in kelvin (D6).
	other, err := p.Measurement("1005 m°C")
	if err != nil {
		t.Fatal(err)
	}
	span, err := other.Sub(m)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := span.String(), "1 K"; got != want {
		t.Errorf("1005 m°C − 5 m°C = %q, want %q", got, want)
	}
}

// A parser that prefers points on a scale still reads every unit that has only
// the one reading: preferring absolute does not make the bar a temperature.
func TestPreferFallsBackToTheOtherReading(t *testing.T) {
	m, err := parse.Default().Prefer(metrology.Absolute).Measurement("2.5 bar")
	if err != nil {
		t.Fatal(err)
	}
	if !m.Unit().Equal(pressure.Bar) {
		t.Errorf("read %s, want the bar", m.Unit())
	}
	if got, want := m.Kind(), metrology.Interval; got != want {
		t.Errorf("kind = %s, want %s", got, want)
	}
}

// A power of a power is computed only once its size is known to be one a
// dimension can hold: "(Qm^127)^127" is a factor of half a million digits and
// one bracket more is sixty million, all written in fourteen characters. Found
// by the fuzzer, which stopped making progress on exactly this.
func TestNestedPowersAreBounded(t *testing.T) {
	for _, text := range []string{
		"1 (Qm^127)^127", "1 ((m^9)^9)^9", "1 (m²)^127",
		// A single power beyond the bound is refused as it is read, before
		// it is counted in halves (D22).
		"1 m¹²⁸", "1 m^-128",
	} {
		start := time.Now()
		_, err := parse.Measurement(text)
		if !errors.Is(err, metrology.ErrRange) {
			t.Errorf("parse %q: error = %v, want ErrRange", text, err)
		}
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Errorf("parse %q took %v, which means it computed the factor first", text, elapsed)
		}
	}
	// What stays inside the range is still read, brackets and all.
	u, err := parse.Unit("((m²)³)⁴")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := u.Dimension(), dimension.L.Pow(24); got != want {
		t.Errorf("dimension = %s, want %s", got, want)
	}
}

// An expression that spells a unit the parser knows is that unit, whitespace or
// no whitespace — otherwise a stray blank would decide whether a magnitude
// carries the quantity tag of D6.
func TestExpressionResolvesToTheNamedUnit(t *testing.T) {
	spaced, err := parse.Measurement("5 m²/ s")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := parse.Measurement("5 m²/s")
	if err != nil {
		t.Fatal(err)
	}
	if !spaced.Unit().Equal(plain.Unit()) {
		t.Errorf("%q read as %s, %q as %s", "5 m²/ s", spaced.Unit(), "5 m²/s", plain.Unit())
	}
	if got, want := spaced.Quantity(), metrology.Quantity("kinematic viscosity"); got != want {
		t.Errorf("quantity = %q, want %q", got, want)
	}
	// A caller's own unit that merely spells itself like a computed one is not
	// substituted for it: the scales have to agree, not just the symbols.
	odd := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.New(dimension.Exponents{Length: 1, Time: -1}),
		Symbol:    symbol.Static("m/s"), Numerator: "5",
	})
	metre := metrology.MustUnit(metrology.UnitDef{Dimension: dimension.L, Symbol: symbol.SI("m")})
	second := metrology.MustUnit(metrology.UnitDef{Dimension: dimension.T, Symbol: symbol.SI("s")})
	p := parse.New([]metrology.Unit{odd, metre, second})

	u, err := p.Unit("m/ s")
	if err != nil {
		t.Fatal(err)
	}
	if u.Equal(odd) {
		t.Error("a unit with the same symbol and a different factor was substituted")
	}
}

// The same guard on the other two ways a symbol can lie about its scale: a unit
// that spells itself like a computed one but measures something else, and one
// that measures a point on a scale rather than a span along it.
func TestExpressionIsNotSubstitutedAcrossScales(t *testing.T) {
	metre := metrology.MustUnit(metrology.UnitDef{Dimension: dimension.L, Symbol: symbol.SI("m")})
	second := metrology.MustUnit(metrology.UnitDef{Dimension: dimension.T, Symbol: symbol.SI("s")})
	for _, tc := range []struct {
		name string
		odd  metrology.Unit
	}{
		{"a different dimension", metrology.MustUnit(metrology.UnitDef{
			Dimension: dimension.L, Symbol: symbol.Static("m/s"),
		})},
		{"a point on a scale", metrology.MustUnit(metrology.UnitDef{
			Dimension: dimension.New(dimension.Exponents{Length: 1, Time: -1}),
			Kind:      metrology.Absolute, Symbol: symbol.Static("m/s"),
		})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := parse.New([]metrology.Unit{tc.odd, metre, second})
			u, err := p.Unit("m/ s")
			if err != nil {
				t.Fatal(err)
			}
			if u.Equal(tc.odd) {
				t.Errorf("%s was substituted for the computed m/s", tc.odd)
			}
			want := dimension.New(dimension.Exponents{Length: 1, Time: -1})
			if got := u.Dimension(); got != want {
				t.Errorf("dimension = %s, want %s", got, want)
			}
		})
	}
}

// An expression that spells a unit this parser knows is that unit — but only
// where the two are the same scale, and a power of π is part of a scale (D20).
// A caller's catalogue may spell something "A/m" that is not an ampere per
// metre, and substituting it would change the factor rather than name it.
func TestExpressionDoesNotAdoptAUnitWithAnotherPiExponent(t *testing.T) {
	ampere := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.New(dimension.Exponents{ElectricCurrent: 1}),
		Symbol:    symbol.SI("A"),
	})
	metre := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.L, Symbol: symbol.SI("m"),
	})
	// Spelled like the quotient, and not the quotient: π/1 amperes per metre.
	odd := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.New(dimension.Exponents{Length: -1, ElectricCurrent: 1}),
		Symbol:    symbol.Quotient(symbol.SI("A"), symbol.SI("m")),
		Pi:        1,
	})

	p := parse.New([]metrology.Unit{ampere, metre, odd})

	// The blank keeps the whole text from resolving, so this goes through the
	// expression path and meets the unit spelled the same way.
	got, err := p.Unit("A / m")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pi := got.Factor().Pi; pi != 0 {
		t.Errorf("the expression came back with π^%d, want the expression's own π^0", pi)
	}

	// Spelled in full it is the catalogue's unit, π and all.
	named, err := p.Unit("A/m")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pi := named.Factor().Pi; pi != 1 {
		t.Errorf("the named unit came back with π^%d, want π^1", pi)
	}
}

// Four code points are another character by Unicode's own word, and a data
// sheet run through PDF text extraction writes them: the Greek mu for the micro
// sign, and the ohm, kelvin and ångström signs for the letters. They read as the
// unit the catalogue spells, and what comes back prints the catalogue's
// spelling, so the text the library writes is unchanged (issue #21).
func TestFoldedCodePoints(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"5 μA", "5 µA"},     // GREEK SMALL LETTER MU
		{"5 µA", "5 µA"},     // MICRO SIGN, as before
		{"2 μs", "2 µs"},     // a prefix on a static-free SI symbol
		{"3 μm/s", "3 µm/s"}, // inside a catalogue quotient
		{"4.7 kΩ", "4.7 kΩ"}, // OHM SIGN, prefixed
		{"10 Ω", "10 Ω"},     // OHM SIGN, alone
		{"1 μV/Ω", "1 µV/Ω"}, // both, in an expression
		{"300 K", "300 K"},   // KELVIN SIGN
		{"1.5 Å", "1.5 Å"},   // ANGSTROM SIGN
		{"2 μL", "2 µL"},     // the litre's own prefix table
	} {
		m, err := parse.Measurement(tc.in)
		if err != nil {
			t.Errorf("%q: %v", tc.in, err)
			continue
		}
		if got := m.String(); got != tc.want {
			t.Errorf("%q = %q, want %q", tc.in, got, tc.want)
		}
	}
	// The folded spelling is the same unit, not merely the same scale.
	greek, err := parse.Unit("kΩ")
	if err != nil {
		t.Fatal(err)
	}
	catalogue, err := parse.Unit("kΩ")
	if err != nil {
		t.Fatal(err)
	}
	if !greek.Equal(catalogue) {
		t.Errorf("k\\u2126 = %v, want %v", greek, catalogue)
	}
}

// The ASCII "u" is not an SI symbol: it reads as micro only on a parser that
// asks for it, and only where the µ spelling is one the parser knows.
func TestASCIIMicro(t *testing.T) {
	if _, err := parse.Measurement("5 uA"); !errors.Is(err, parse.ErrUnknownUnit) {
		t.Errorf("default parser read \"5 uA\": err = %v, want ErrUnknownUnit", err)
	}
	p := parse.Default().ASCIIMicro()
	for _, tc := range []struct{ in, want string }{
		{"5 uA", "5 µA"},
		{"2 us", "2 µs"},
		{"3 um/s", "3 µm/s"},
		{"1 uV/Hz", "1 µV/Hz"},
		{"7 mA", "7 mA"}, // nothing else changes
	} {
		m, err := p.Measurement(tc.in)
		if err != nil {
			t.Errorf("%q: %v", tc.in, err)
			continue
		}
		if got := m.String(); got != tc.want {
			t.Errorf("%q = %q, want %q", tc.in, got, tc.want)
		}
	}
	// A "u" that is not followed by a spelling the parser knows stays unknown.
	for _, in := range []string{"1 u", "1 ubar", "1 uX"} {
		if _, err := p.Measurement(in); !errors.Is(err, parse.ErrUnknownUnit) {
			t.Errorf("%q: err = %v, want ErrUnknownUnit", in, err)
		}
	}
	// A unit spelled with a leading u keeps its spelling.
	unit := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.One, Symbol: symbol.Static("us"),
	})
	mine := parse.New(append([]metrology.Unit{unit}, duration.Second)).ASCIIMicro()
	got, err := mine.Unit("us")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(unit) {
		t.Errorf("us = %v, want the caller's own unit", got)
	}
	if got, err := mine.Unit("ums"); err == nil {
		t.Errorf("ums = %v, want an error: \"µms\" is not a spelling", got)
	}
}

// A data rate reads in both spellings a data sheet uses, prefixed on the bit
// and on the abbreviation, and prints as it was read (issue #22).
func TestDataRate(t *testing.T) {
	for _, tc := range []struct{ in, want, inBase string }{
		{"9600 bit/s", "9600 bit/s", "9600 bit/s"},
		{"100 kbit/s", "100 kbit/s", "100000 bit/s"},
		{"1.5 Mbit/s", "1.5 Mbit/s", "1500000 bit/s"},
		{"10 Gbit/s", "10 Gbit/s", "10000000000 bit/s"},
		{"115200 bps", "115200 bps", "115200 bit/s"},
		{"56 kbps", "56 kbps", "56000 bit/s"},
		{"100 Mbps", "100 Mbps", "100000000 bit/s"},
		{"2.5 Gbps", "2.5 Gbps", "2500000000 bit/s"},
	} {
		m, err := parse.Measurement(tc.in)
		if err != nil {
			t.Errorf("%q: %v", tc.in, err)
			continue
		}
		if got := m.String(); got != tc.want {
			t.Errorf("%q = %q, want %q", tc.in, got, tc.want)
		}
		if m.Quantity() != datarate.Quantity {
			t.Errorf("%q carries the tag %q, want %q", tc.in, m.Quantity(), datarate.Quantity)
		}
		base, err := m.To(datarate.BitPerSecond)
		if err != nil {
			t.Errorf("%q: %v", tc.in, err)
			continue
		}
		if got := base.String(); got != tc.inBase {
			t.Errorf("%q = %q, want %q", tc.in, got, tc.inBase)
		}
	}
	// One megabit per second is not one megahertz.
	m, err := parse.Measurement("1 Mbit/s")
	if err != nil {
		t.Fatal(err)
	}
	//unitvet:ignore the assertion is that this conversion fails
	if _, err := m.To(frequency.Hertz); !errors.Is(err, metrology.ErrQuantity) {
		t.Errorf("1 Mbit/s converted to hertz: %v", err)
	}
}

// The noise density of an amplifier data sheet, read by a parser that asks for
// roots, in every spelling the data sheets use (D22, issue #22).
func TestRoots(t *testing.T) {
	p := parse.Default().Roots()
	for _, tc := range []struct{ in, want, dim string }{
		{"4.2 nV/√Hz", "4.2 nV/√Hz", "L²M¹T⁻⁵ᐟ²I⁻¹"},
		{"10 pA/√Hz", "10 pA/√Hz", "T¹ᐟ²I¹"},
		{"0.5 fA/√Hz", "0.5 fA/√Hz", "T¹ᐟ²I¹"},
		{"4.2 nV/Hz^0.5", "4.2 nV/√Hz", "L²M¹T⁻⁵ᐟ²I⁻¹"},
		{"4.2 nV/Hz^(1/2)", "4.2 nV/√Hz", "L²M¹T⁻⁵ᐟ²I⁻¹"},
		{"4.2 nV/rtHz", "4.2 nV/√Hz", "L²M¹T⁻⁵ᐟ²I⁻¹"},
		{"4.2 nV·Hz^-0.5", "4.2 nV·√(Hz⁻¹)", "L²M¹T⁻⁵ᐟ²I⁻¹"},
		{"4.2 nV·Hz^(-1/2)", "4.2 nV·√(Hz⁻¹)", "L²M¹T⁻⁵ᐟ²I⁻¹"},
		{"1 √MHz", "1 √MHz", "T⁻¹ᐟ²"},
		{"1 m^1.5", "1 √(m³)", "L³ᐟ²"},
		{"1 √(m/s)", "1 √(m/s)", "L¹ᐟ²T⁻¹ᐟ²"},
		{"1 V/√(m/s)", "1 V/√(m/s)", "L³ᐟ²M¹T⁻⁵ᐟ²I⁻¹"},
		{"2 (√Hz)²", "2 (√Hz)²", "T⁻¹"},
		{"2 Hz^(2/1)", "2 Hz²", "T⁻²"},
	} {
		m, err := p.Measurement(tc.in)
		if err != nil {
			t.Errorf("%q: %v", tc.in, err)
			continue
		}
		if got := m.String(); got != tc.want {
			t.Errorf("%q = %q, want %q", tc.in, got, tc.want)
		}
		if got := m.Unit().Dimension().String(); got != tc.dim {
			t.Errorf("%q has the dimension %s, want %s", tc.in, got, tc.dim)
		}
		// What the library writes, the parser that read it reads back as the
		// same unit (D12).
		back, err := p.Measurement(m.String())
		if err != nil {
			t.Errorf("%q: %v", m.String(), err)
			continue
		}
		if !back.Unit().Equal(m.Unit()) {
			t.Errorf("%q reads back as %v", m.String(), back.Unit())
		}
	}

	// Every spelling is one unit, so the densities convert exactly into one
	// another: a microvolt per root megahertz is a nanovolt per root hertz.
	nano, err := p.Measurement("1 µV/√MHz")
	if err != nil {
		t.Fatal(err)
	}
	perRootHertz, err := p.Unit("nV/√Hz")
	if err != nil {
		t.Fatal(err)
	}
	got, err := nano.To(perRootHertz)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "1 nV/√Hz" {
		t.Errorf("1 µV/√MHz = %s, want 1 nV/√Hz", got)
	}
}

// A root is exact or an error, and never a guess.
func TestRootErrors(t *testing.T) {
	p := parse.Default().Roots()
	for _, tc := range []struct {
		in   string
		want error
	}{
		// √1000 is not a fraction (D4).
		{"1 nV/√kHz", metrology.ErrIrrational},
		{"1 kHz^0.5", metrology.ErrIrrational},
		{"1 nV/rtkHz", metrology.ErrIrrational},
		// A point on a scale has no root (D6).
		{"1 √°C", metrology.ErrKind},
		// A quarter is not a dimension.
		{"1 √(√Hz)", metrology.ErrRange},
		{"1 (√Hz)^0.5", metrology.ErrRange},
		// Ambiguous, and so refused.
		{"1 √Hz²", metrology.ErrSyntax},
		{"1 √Hz^2", metrology.ErrSyntax},
		// Only halves.
		{"1 Hz^(1/3)", metrology.ErrSyntax},
		{"1 Hz^(1", metrology.ErrSyntax},
		{"1 Hz^(x/2)", metrology.ErrSyntax},
		{"1 Hz^999999999999999999999", metrology.ErrSyntax},
		{"1 Hz^4611686018427387904", metrology.ErrRange},
		{"1 Hz^(4611686018427387904/2)", metrology.ErrRange},
		{"1 √", metrology.ErrSyntax},
		// "rt" is a root only in front of a spelling the parser knows.
		{"1 rtfoo", parse.ErrUnknownUnit},
	} {
		if _, err := p.Measurement(tc.in); !errors.Is(err, tc.want) {
			t.Errorf("%q: error = %v, want %v", tc.in, err, tc.want)
		}
	}
}

// Roots are opt-in: the default parser reads none of them, and says which
// option would.
func TestRootsAreOptIn(t *testing.T) {
	for _, in := range []string{"4.2 nV/√Hz", "4.2 nV/Hz^0.5", "4.2 nV/Hz^(1/2)", "1 √MHz"} {
		_, err := parse.Measurement(in)
		if !errors.Is(err, metrology.ErrSyntax) {
			t.Errorf("%q: error = %v, want ErrSyntax", in, err)
			continue
		}
		if !strings.Contains(err.Error(), "Parser.Roots") {
			t.Errorf("%q: the error does not name the option: %v", in, err)
		}
	}
	if _, err := parse.Measurement("4.2 nV/rtHz"); !errors.Is(err, parse.ErrUnknownUnit) {
		t.Errorf("\"4.2 nV/rtHz\": error = %v, want ErrUnknownUnit", err)
	}
	// A whole power in the bracketed spelling is not a root and needs no option.
	if m, err := parse.Measurement("2 m^(2)"); err != nil || m.String() != "2 m²" {
		t.Errorf("\"2 m^(2)\" = %v, %v", m, err)
	}
	// A caller's unit spelled with a leading "rt" keeps its spelling.
	unit := metrology.MustUnit(metrology.UnitDef{
		Dimension: dimension.One, Symbol: symbol.Static("rts"),
	})
	mine := parse.New([]metrology.Unit{unit, duration.Second}).Roots()
	got, err := mine.Unit("rts")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(unit) {
		t.Errorf("rts = %v, want the caller's own unit", got)
	}
}
