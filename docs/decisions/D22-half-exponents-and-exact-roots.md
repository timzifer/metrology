# D22 — Half exponents and exact roots, additive inside `v1`

**Status:** built. It answers the first half of issue #22 — the noise spectral
density of an amplifier data sheet, `nV/√Hz`, `pA/√Hz` — and the entry
*Fractional exponents* of [section 8](../deferred.md), which had waited on the eight
reserved bits of D5 since the first draft.

A noise density is a voltage per square root of a bandwidth: V·Hz⁻¹ᐟ², which is
L²M¹T⁻⁵ᐟ²I⁻¹. Nothing before this decision could hold it. A dimension was seven
integers (D5), a factor was a fraction (D4) with one π exponent beside it
(D20), and D20 said in as many words that no unit needed a root. Electronics
data sheets disagree: the issue that asked for this names the density as one of
the two unit families it met often enough to matter.

## What it is

**A half beside each exponent, in the bits D5 reserved for it.** Bits 56–62 of
the dimension word hold one flag per axis: set, the axis carries an additional
½. T⁻⁵ᐟ² is stored as −3 and a half, so the integer part is the floor and the
flag is always a positive half — one representation per exponent, which is what
keeps `==` and the map key of D5 meaning equality. Bit 63 stays reserved.

**Halves and not rationals.** The deferred entry asked for rationals, and a
rational in a byte would have bought thirds and quarters nobody measures in. The
fractional exponents that occur are halves: the density of any noise (a power
per bandwidth, under a root) and the correlations of the form `m·s⁻¹ᐟ²` the
entry itself named. One bit per axis holds every one
of them, and it holds them exactly where an integer was before. A root of a
half — a quarter — is refused as a `RangeError`, not rounded.

**Counted in halves, the arithmetic is the integer arithmetic.** Product, power
and reciprocal unpack each axis as twice the integer plus the flag, compute in
integers, and pack the floor and the remainder. The group laws therefore hold
for half dimensions exactly as for integral ones, and a property test asserts
them — associativity, commutativity, `a·a⁻¹ = 1`, `(√d)² = d` — over random
dimensions. An integral dimension never enters that path: it takes the
arithmetic of D5 unchanged, and `BenchmarkArithmetic` and `BenchmarkCompose`
measure no difference beyond their own noise.

**A root of a unit is exact or an error.** `Unit.Sqrt` takes the root of the
dimension, of the factor and of the π exponent:

- The factor's root is a fraction exactly when num·den is a square: √(num/den) =
  √(num·den)/den. Where num and den are squares on their own the simpler form is
  kept. √MHz is exactly a thousand √Hz; √kHz is √1000, which no fraction holds,
  and is an `IrrationalError` — the one thing D4 refuses is a rounded factor,
  and a root rounded to the engine's precision would be one.
- The root is computed in integers — `big.Int.Sqrt` and a check that the square
  comes back — and never by `apd.Context.Sqrt`, which ignores its rounding mode
  (measured in D21). There is no rounding in it at all.
- A π exponent halves only when it is even (D20): π^½ is not a π exponent, and an
  odd one is an `IrrationalError` too.
- A point on a scale has no root (D6), the result drops kind and quantity as
  `Pow` does, and the symbol is `√Hz`.

That covers every density a data sheet writes, because the prefix of a density
is on the numerator — `nV/√Hz` — and the root is of the hertz.

## Why it is additive

Nothing exported changes its signature, and every value that existed before
means what it meant:

- An integral dimension is the same word it was. The flags are zero for every
  dimension `New` builds, a test asserts it over random dimensions, and the
  catalogue, the generated table of `unitvet` and every stored dimension are
  bit for bit what they were.
- `Dimension.Sqrt`, `IsIntegral`, `Halves`, `Unit.Sqrt`, `symbol.Sqrt`,
  `ErrIrrational`, `IrrationalError` and `Parser.Roots` are new names. Adding a
  name is free inside `v1` ([section 7](../status.md)).
- The parser reads nothing it did not read before unless it is asked to.

**The one thing a half changes is what the integer accessors can say.**
`Dimension.Time` and its siblings return an `Exponent`, an integer, and no
integer is −5/2. They return the floor, `Exponents` returns the floors, and
`New(d.Exponents())` is not `d` for a half dimension. The signature is kept —
changing it is a `v2` — and the contract is stated instead: the accessors
describe an integral dimension, `IsIntegral` says whether a dimension is one,
and `Halves` holds what the floors leave out. Comparison, `String`, the
arithmetic and every error message see the whole word and need no such care.

## Why the parser reads roots only when asked

This is the decision inside the decision, and it is made for the reason the
library exists. A program written against `v1` before this decision may take a
dimension apart through the accessors — to map it onto units of its own, to
print it its own way — and that program would read the floor of a half as if it
were the exponent: a wrong number with no error, which is the one failure this
library promises not to produce. Such a program can meet a half dimension only
through `Unit.Sqrt`, which it does not call, or through text — and the default
parser is what it reads text with.

So the default parser reads `√`, a half power and `rtHz` as an error naming the
option, exactly as it always rejected them, and `Parser.Roots` returns one that
reads them. A program that asks for roots is a program that knows halves exist.
The cost is one method call for the programs that want densities, and it buys
the guarantee that no existing program changes its behaviour on any input.

What `Parser.Roots` reads, all of it through `Unit.Sqrt` and therefore exact or
an error:

| Text | Read as |
|---|---|
| `√Hz`, `nV/√Hz`, `√(m/s)` | the root of the atom after `√` |
| `Hz^0.5`, `Hz^-0.5`, `m^1.5` | the whole power, then the root: `√(Hz⁻¹)`, `√(m³)` |
| `Hz^(1/2)`, `Hz^(-1/2)` | the same, as a fraction; a denominator other than 1 or 2 is refused |
| `nV/rtHz` | `rt` as a root, only in front of a spelling the parser knows and where the whole is not one — the rule `ASCIIMicro` applies to the `u` (D12) |

**`√Hz²` is refused as ambiguous.** It is the root of a square to one reader and
the square of a root to the next, and the two are different dimensions unless
the radicand is a square. The library writes `√(Hz²)` or `(√Hz)²` and so reads
neither shorthand — guessing here is a wrong dimension half the time.

**What is written reads back.** A root renders `√` and its radicand, bracketed
where the radicand joins units or carries an exponent (`√(m/s)`, `√(m³)`), and
is bracketed itself before it is raised (`(√Hz)²`). It takes no prefix inside or
out — √kHz is not k√Hz, the two are a square apart — so the prefix of a density
lands on its numerator: 4.2·10⁻⁹ V/√Hz prints `4.2 nV/√Hz`. Roots are not
gathered by `Symbol.Product`, for the reason statics are not (D12): a root
carries its power in its text. The fuzzer of D12 runs every input through both
the default parser and a `Roots` parser, and requires each to read back what it
printed.

## The checker

`unitvet` resolves `Unit.Sqrt` through `Dimension.Sqrt`, so a density converted
into a voltage is reported with both dimensions, and it reports the two roots
the run time refuses on the dimension alone: of a point on a scale and of a
half. It does not report `√kHz`: the factor is not in the generated table, and
a rule that guessed it would be the false positive D13 forbids. The dimension of
such a root is still right, so what follows it is still checked.

## What it does not do

- **No thirds, no general rationals.** Nothing measured needs them; the bit
  that is left, 63, stays reserved.
- **No square root of a magnitude.** `Unit.Sqrt` is a root of a *scale*, exact
  by construction. A root of a measured value rounds, which makes it a question
  of D9's single rounding policy; `gum` computes the one root it needs for
  itself and says why (D21). A power density converts into a density by
  carrying the square — (4.2 nV/√Hz)² is a magnitude on V²/Hz and converts
  exactly.
- **No catalogue entry for a density.** `nV/√Hz` is an expression over units
  the catalogue holds, and an expression carries no quantity tag (D6). Nothing
  on T⁻¹ᐟ² shares a dimension with something else to be kept apart from.
- **No logarithmic units.** `dB`, `dBm`, `dBc/Hz` are still the non-linear
  scales of [section 8](../deferred.md).
