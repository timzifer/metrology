<img src="docs/gopher.png" alt="The Go gopher holding a sign that reads 20 °C + 5 K = 25 °C" width="180" align="right">

# metrology

[![CI](https://github.com/timzifer/metrology/actions/workflows/ci.yml/badge.svg)](https://github.com/timzifer/metrology/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Ftimzifer%2Fmetrology%2Fbadges%2Fcoverage.json)](https://github.com/timzifer/metrology/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/timzifer/metrology.svg)](https://pkg.go.dev/github.com/timzifer/metrology)
[![Release](https://img.shields.io/github/v/release/timzifer/metrology?sort=semver)](https://github.com/timzifer/metrology/releases)
[![Go version](https://img.shields.io/github/go-mod/go-version/timzifer/metrology)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A Go library for physical quantities: exact decimal arithmetic, runtime
dimensional analysis, and one package per quantity so that autocompletion doubles
as a catalogue.

```go
p := pressure.Bar.Of(2.5)

pa, err := p.In[float64](pressure.Pascal)   // 250000
t, err  := temperature.Celsius.Of(20).
           Add(interval.Kelvin.Of(5))       // 25 °C

_, err = temperature.Celsius.Of(20).
         Add(temperature.Celsius.Of(5))     // error: adding two absolute values
```

```sh
go get github.com/timzifer/metrology
```

<br clear="right">

## What makes it different

**Exact conversions.** Magnitudes are decimals, not floats, and conversion
factors are stored as exact fractions — Fahrenheit as 5/9, Torr as 101325/760.
A conversion rounds once, by a documented rule, instead of inheriting the error
of a pre-rounded constant. `760 torr` is exactly `101325 Pa`.

**Absolute and relative quantities are distinguished.** 20 °C + 5 K is 25 °C.
25 °C − 20 °C is 5 K, an interval, not a temperature. 20 °C + 5 °C is an error,
because it is meaningless. The rules are explicit rather than special-cased for
temperature.

**Quantities that share a dimension stay apart.** The hertz and the becquerel are
both `T⁻¹`, the gray and the sievert both `L²T⁻²`, a plane angle and a bare ratio
are both dimensionless. Each carries the quantity it measures, so 50 Hz asked for
in becquerel is an error rather than 50 Bq. A computed magnitude carries no such
tag — a quotient of a force by an area knows only the exponents — so it can still
be named as whatever the caller means it to be.

**Dimensional errors say what went wrong.** Go cannot express dimensional
analysis in its type system — there are no integer type parameters, so a
`Q[Length, Time]` is not constructible. Rather than pretending otherwise, this
library checks at runtime and makes the error message carry its weight, naming
both dimensions.

**A `go vet` pass catches what is statically provable.** `unitvet` reads your
code and reports arithmetic and conversions across incompatible dimensions
without running it. It reports only what it can prove and stays silent
otherwise, so it composes with existing CI instead of producing noise. See
[below](#dimensions-are-checked-before-the-code-runs).

## The catalogue is data

Units are not written in Go. [`catalog/catalog.yaml`](catalog/catalog.yaml) is
the source of truth, and `go generate ./...` turns it into the quantity packages
and the catalogue index:

```yaml
- id: torr
  go: Torr
  doc: one 760th of the standard atmosphere
  symbol: {form: static, text: Torr}
  factor: {num: "101325", den: "760"}
  source: NIST SP 811 (2008), Appendix B.8
```

It holds **93 units across 46 quantity packages**: all seven SI base units, all
twenty-two named derived units, the CGS and legacy units that still appear in
data sheets, and the non-SI units of NIST SP 811 that process engineering uses.
A second file adds **14 customary units** in `units/customary` — the inch, foot,
yard and mile, the pound and ounce, the pound-force and psi, every one exact by
the international yard and pound agreement of 1959. Where the two customary
systems disagree, so does the package: `customary/us` and `customary/imperial`
hold the gallon, the fluid ounce and the ton, and the bare spelling `gal` names
neither of them.

Every entry carries a source, because a conversion factor is a claim about the
world and a claim without a citation cannot be checked. The generator refuses a
catalogue with a missing source, a duplicate symbol, two units claiming the same
dimension and quantity, or a factor that is not a number — at generation time, so
a defective catalogue is a failed build rather than a panic in production.

Every factor is **exact**, and a factor that is not rational carries its
irrational part symbolically rather than rounded: the degree of arc is stored as
π/180 and not as `0.017453292519943295` (D20). The exponents of π subtract on
conversion, so a degree is exactly 3600 arcseconds at any precision, and only a
conversion that crosses out of the π units — a degree into a radian — puts digits
in place of π. A golden test checks the whole catalogue against the factors
printed in NIST SP 811.

For the cases where the unit is not known at compile time — a symbol read from a
configuration file, or a computed dimension that needs a unit to be expressed
in — the `catalog` package indexes the same data:

```go
q, _ := force.Newton.Of(100).Div(area.SquareMetre.Of(2))            // 50 N/m²
unit, _ := catalog.Canonical(q.Dimension(), q.Kind(), q.Quantity()) // Pa
named, _ := q.To(unit)                                              // 50 Pa
```

## Text is the exchange format

A measurement writes itself as `"2.5 bar"` — the magnitude with every digit it
carries, and the unit it is held in. That is the whole serialisation format:
`MarshalText`, `MarshalJSON` and `driver.Valuer` on the measurement itself.

Reading it back needs a catalogue, because `bar` is a unit only because
something says so — and the library has no global registry to keep one in. A
parser is therefore a value holding the units it knows:

```go
m, _ := parse.Measurement("250 kPa")     // prefixes are read off the symbol
p, _ := parse.Measurement("50 N/m²")     // and expressions out of the operators
u, _ := parse.Unit("J/(kg·K)")

mine := parse.New(myUnits)               // your own units, same code
m2, _ := mine.Measurement("2.5 wdg")
```

Go's decoding interfaces — `encoding.TextUnmarshaler`, `json.Unmarshaler`,
`sql.Scanner` — are handed no context to resolve a symbol with, so the
destination carries the parser instead:

```go
var config struct {
    Setpoint   parse.Text `json:"setpoint"`   // "20 °C"
    Hysteresis parse.Text `json:"hysteresis"` // "2 K"
}
_ = json.Unmarshal(data, &config)
upper, _ := config.Setpoint.Add(config.Hysteresis.Measurement) // 22 °C

column := parse.Text{}.In(pressure.Bar)   // a NUMERIC column, unit in the schema
_ = row.Scan(&column)
```

Everything the library prints, it reads back — as the same unit, the same kind
and the same digits, across the whole catalogue. The parser is fuzzed against
that property.

## A value that is known only within bounds

A measurement from an instrument is not a point, it is a range — and checking a
published number against a specification means asking whether two ranges
overlap. `uncertainty.Range` is a unit and two bounds:

```go
measured, _ := uncertainty.Parse("2.55 ± 0.05 bar")   // [2.50, 2.60] bar; the
                                                      // bracket and 2.55(5)
                                                      // forms read too
specified, _ := uncertainty.Parse("[254, 258] kPa")

agree, _ := measured.Overlaps(specified)              // true
width, _ := measured.Width()                          // 0.10 bar
```

The kind rules come for free — both bounds share one scale, so `20 ± 0.5 °C` is
a range of points, its width is `1 K`, and two ranges of points still have no
sum. What does not come for free is the rounding. **A bound rounds outward**:
the lower one toward −∞, the upper one toward +∞. Round a bound the way a point
is rounded and it moves *into* the interval, and a narrowed interval can turn an
overlap into a disjoint pair — a disagreement the conversion invented, which is
the exact failure this library exists to prevent:

```go
r, _ := uncertainty.Parse("[2.5, 2.6] bar")
t, _ := r.To(pressure.Torr)   // [1875.154206760424377, 1950.1603750308413521] Torr
b, _ := t.To(pressure.Bar)    // [2.4999999999999999999, 2.6000000000000000001] bar
```

The round trip comes back wider than it went in, never narrower, and that
property is asserted across the whole catalogue.

This is interval arithmetic and not an uncertainty budget. It has the dependency
problem — `x − x` is not zero, `x / x` is not one, and a formula naming a
variable twice over-widens. For checking a number that is conservative and safe;
as a GUM-style uncertainty budget it is wrong, and the package says so on its
first line. The budget is the next section, and it is a different package on
purpose.

## An uncertainty budget, the way the GUM does one

`gum.Value` carries an estimate and the decomposition that produced its
uncertainty: one contribution per independent input, each tagged with the input
it came from. Combining two values applies the law of propagation of uncertainty
to first order (JCGM 100 §5), and correlation is not a matrix on the side — two
values are correlated exactly where their contributions name the same input:

```go
l, _ := gum.Standard(length.Metre.Of(100), length.Metre.Of(0.1))
w, _ := gum.Standard(length.Metre.Of(50), length.Metre.Of(0.05))

area, _ := l.Mul(w)          // 5000 m² ± 7.0710678118654752441 m²
zero, _ := l.Sub(l)          // 0 m ± 0 m
```

`x − x` is exactly zero here and `x / x` exactly one, which is the whole reason
this is a second package rather than a second type in the first one: the two
models disagree about the same subtraction on purpose, and each is right in its
own. A budget also reports itself — `Contributions` is the table, `Sample` is a
Type A evaluation, `Rectangular` and its neighbours are the Type B divisors,
`EffectiveFreedom` is Welch-Satterthwaite, and `Expanded(k)` hands the result
back as an `uncertainty.Range` so the interval layer can write it.

What is deliberately not there: Monte Carlo evaluation, automatic
differentiation — `Apply` takes the partial derivatives from the caller, who can
cite them — and the t-table that turns effective degrees of freedom into a
coverage factor, because a page of quantiles with nothing to check it against is
what this library refuses everywhere else.

## Dimensions are checked before the code runs

Go cannot express dimensional analysis in its type system, so this library
checks at run time — and ships a `go vet` pass that recovers the part of it a
compiler could have caught:

```sh
go install github.com/timzifer/metrology/cmd/unitvet@latest
go vet -vettool=$(go env GOPATH)/bin/unitvet ./...
```

```
app/app.go:12:33: Add on incompatible dimensions: L⁻¹M¹T⁻² and Θ¹
app/app.go:19:14: Add on incompatible kinds: absolute and absolute; the sum of two points on a scale is not a point on it
app/app.go:26:21: To on incompatible quantities: frequency and radioactivity
```

It resolves a unit through local variables, through the arithmetic that composes
units, and across package boundaries — a function that always returns the same
scale says so in a fact its callers read. Where it cannot resolve one, it says
nothing at all: a unit chosen in an `if`, one arriving as a parameter, one read
out of a map, or one from a catalogue of your own it has never seen. A dimension
checker with false positives is a dimension checker that gets switched off, and
then it catches nothing.

For the test that asserts an operation fails, a comment silences the report:

```go
//unitvet:ignore the assertion is that this conversion fails
_, err := frequency.Hertz.Of(50).To(activity.Becquerel)
```

It checks ranges too. The dimension, the kind and the quantity of an
`uncertainty.Range` are those of its bounds, so every rule above applies to it
unchanged — adding a range of pressures to a range of temperatures is reported
where adding the measurements would be. That is not a convenience: the interval
layer moved a second arithmetic surface out of the core, and a checker that went
blind exactly where the arithmetic went would be worse than none, because nobody
would notice.

The table of units the pass resolves against is generated from the same
`catalog.yaml` as the library, so the checker and the run time cannot drift
apart.

## What exact arithmetic costs

A magnitude is an `apd.Decimal`, and a conversion is an exact multiplication
followed by one rounded division (D4). That costs a few hundred nanoseconds and
at least one allocation, where the same arithmetic in `float64` costs a fraction
of one nanosecond and none. Three orders of magnitude, and no amount of tuning
closes the gap — it is what exactness is made of.

So the question is not whether to pay it but where. Put the boundary in one
place and cross it twice:

```
float64 · string · SQL column · sensor word
        │
        │  Unit.Of, Unit.OfString, parse.Measurement, parse.Text
        ▼
   Measurement — exact decimal, dimension, kind, quantity
        │
        │  conversion · arithmetic · comparison · unit algebra
        ▼
   Measurement
        │
        │  Measurement.In[float64], String, Prefixed, MarshalJSON, Value
        ▼
float64 · text · SQL value · report
```

Everything between the two crossings is exact and checked. Everything outside is
as fast as it ever was. The library is built for the values where that trade is
obviously right: setpoints, limits, calibration factors, what a report prints and
what a database stores — values that cross the boundary once and are then
converted, compared and written a handful of times.

**Stay in `float64` where the answer is a float anyway.** A filter over a million
samples a second, an FFT, a PID loop, a plot: convert the scaling *once* into a
`Measurement`, take `In[float64]` *once*, and run the loop on the result. Sensor
readings that no one will audit individually do not each need an exact decimal —
what needs one is the limit they are compared against.

Measured, over a window of 64 readings multiplied and summed
(`BenchmarkKernel`):

| A loop of 64 readings | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| every intermediate a `Measurement` | 58 900 | 54 304 | 769 |
| the units left at the boundary, loop in `float64` | 849 | 163 | 6 |

Seventy times, and the factor grows with the window rather than levelling off,
because the boundary is crossed twice however long the loop is. The second row
converts and compares exactly where it matters — at the ends — and nowhere else.

**What is cheap enough to ignore.** `Unit` values are immutable and free to
share. A derived unit built with `Times`, `Per` or `Pow` is built once, not per
value. `parse.Default()` is a parser built once for the whole catalogue — calling
`parse.New` per message re-indexes every spelling and costs more than a dozen
parses before it has parsed anything, which is the one performance mistake this
API makes easy to make.

### The measurements

Medians of five or more runs of `bench_test.go` and `parse/bench_test.go` on one machine —
`linux/amd64`, Intel Xeon at 2.10 GHz, a shared cloud VM, Go 1.27:

```sh
go test -run '^$' -bench . -benchmem -benchtime 300ms -count 5 ./...
```

**Converting and computing.** `bar → torr` is the shape D9 measures: one offset,
one exact multiplication, one rounded division.

| | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| Conversion, 20 digits (default) | 372 | 32 | 1 |
| Conversion, 34 digits (decimal128) | 504 | 224 | 5 |
| Conversion, 50 digits | 685 | 416 | 9 |
| Conversion, `float64` for reference | 0.6 | 0 | 0 |
| Conversion, affine (°F → °C) | 454 | 32 | 1 |
| Conversion into the same unit | 110 | 32 | 1 |
| `Add` | 284 | 256 | 4 |
| `Add`, absolute + interval | 819 | 288 | 5 |
| `Sub` | 302 | 256 | 4 |
| `Mul` | 516 | 592 | 8 |
| `Div` | 638 | 592 | 8 |
| `Cmp` | 75 | 32 | 1 |
| `Times`, `Per` (unit algebra, once per derived unit) | 229–235 | 208 | 4 |
| `Pow` | 371 | 288 | 9 |

Addition and subtraction of two decimals are exact and never round (D9), which is
why they cost visibly less than a product or a quotient. The affine addition
costs more than the plain one because it converts the interval operand onto the
absolute scale before it may add anything (D6).

The three cheapest of these — `Cmp`, `Add` and a conversion into the unit a value
already holds — are cheap because both operands usually name the *same* unit, and
a unit compared with itself is recognised by identity instead of by comparing its
factor. Two units built separately from the same numbers still compare equal;
they just pay for it. Nothing in the API distinguishes the two cases.

**Crossing the boundary.**

| | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| `Unit.Of(2.5)` — from `float64` | 184 | 38 | 3 |
| `Unit.Of(int64(2))` | 73 | 32 | 1 |
| `Unit.OfString("2.5")` — the exact one | 130 | 34 | 2 |
| `Measurement.In[float64]` — convert and leave | 748 | 64 | 2 |
| `Measurement.Decimal()` — copy out (D3) | 23 | 32 | 1 |

**Writing and reading text (D12).**

| | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| `String` | 46 | 8 | 1 |
| `Prefixed` — picks the prefix by exact arithmetic (D10) | 147 | 48 | 3 |
| `MarshalText` | 62 | 16 | 2 |
| `MarshalJSON` | 221 | 56 | 4 |
| `Parser.Measurement("2.5 bar")` | 239 | 34 | 2 |
| `Parser.Measurement("250 kPa")` — prefixed | 785 | 336 | 10 |
| `Parser.Measurement("9.81 m/s²")` — composite symbol, looked up whole | 311 | 35 | 2 |
| `Parser.Measurement("1250 kg·m²/s³")` — the expression grammar | 2365 | 1040 | 32 |
| `Parser.Unit("kg/m³")` | 88 | 0 | 0 |
| `json.Unmarshal` into `parse.Text` | 793 | 240 | 5 |
| `Text.Scan` — SQL | 294 | 48 | 3 |
| `parse.Default()` — the shared parser | 3.3 | 0 | 0 |
| `parse.New(units)` — building one per message | 4213 | 5176 | 50 |

The last two lines are the point of the section: a parser built once is free to
use, and one built per message costs seventeen parses before it has parsed
anything. The expression grammar is likewise an order of magnitude above a
lookup — `m/s²` is a catalogue entry and never reaches it, `kg·m²/s³` does.

**Read the absolute figures as one machine's, and the ratios as the library's.**
A shared cloud runner is not a measuring instrument; that is why the benchmarks
are in the tree rather than only their output, and why CI runs them without
recording a time. [D9](docs/decisions/D09-precision-belongs-to-the-computation-not-the-value.md)
has the cost per precision and why the default is 20 digits rather than
decimal128.

## Requirements

Go 1.27 or newer. The library uses generic methods, which are only available from
that release.

## Stability

The library is complete for the scope described above and CI is green: build,
`go vet`, the race detector, the dimension checker over its own source, and a
coverage gate at 100 % of hand-written statements.

`uncertainty.Range` and `gum.Value` are **inside** the `v1.0.0` surface, and so
are the two additions they needed from the core, `Engine.Rounding` and
`Unit.OfDecimal`. Both layers are frozen as they are built: `Mid` and `Width`
keep their error, `PlusMinus` keeps `(string, bool)`, `uncertainty.Engine` stays
a type of its own because withholding the rounding mode is what it is for, and
`gum` keeps `Input` beside `Standard`, `Apply` with the caller's own
derivatives, and `EffectiveFreedom` without a t-table. Methods may still be
added to either — an addition costs a caller nothing — but no signature there
changes before a `v2`.

The deliberate review of the exported surface that stood between `v0.x` and
`v1.0.0` is complete: the composition methods `Times`, `Per`, `Pow`,
`Prefixed`, `DecimalIn` and the `Engine` methods are all frozen, the error
types keep their names and fields, and `parse.Text` stays the shape of the
decoding boundary. The reasoning for each is recorded in [the state page of the
documentation](docs/status.md). From `v1.0.0` on, a
signature change anywhere in the module is a `v2`; additions remain free.

## Documentation

- [pkg.go.dev](https://pkg.go.dev/github.com/timzifer/metrology) — the API, with
  runnable examples for everything a caller touches.
- [docs/](docs/README.md) — architecture, the twenty-one design decisions and
  the reasoning behind them, one page each, what is deliberately deferred, and a
  verification log with reproduction steps for every measured claim.
- [CLAUDE.md](CLAUDE.md) — invariants and conventions for anyone (human or agent)
  changing this code.

## Development

```sh
go build ./...
go vet ./...
go test -race ./...

go test -covermode=atomic -coverpkg=./... -coverprofile=coverage.out ./...
go run ./tools/covercheck -profile coverage.out

go build -o /tmp/unitvet ./cmd/unitvet
go vet -vettool=/tmp/unitvet ./...

go test -run '^$' -bench . -benchmem ./...
```

Adding a unit means editing `catalog/catalog.yaml` and running `go generate ./...`
— never editing a `*_gen.go` file.

The project targets 100 % statement coverage of hand-written code, enforced in
CI. Generated catalogue files are excluded; see D14 for what the target does and
does not claim.

The coverage badge above is written by the same run that enforces the gate:
`covercheck -badge` emits a [shields.io endpoint](https://shields.io/badges/endpoint-badge)
document, which CI publishes to the `badges` branch. The badge therefore shows
the number the gate measured, and no third-party service is involved.

## Licence

MIT. See [LICENSE](LICENSE).

The gopher is derived from the Go gopher by Renée French, licensed
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
