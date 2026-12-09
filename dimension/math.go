package dimension

// Product multiplies dimensions by adding their exponents axis by axis.
//
// Product(nothing) is [One], the identity the empty product should have. All
// seven axes are summed, and nothing else travels with a dimension that could
// be lost here (D5).
//
// Exponents wrap at the int8 boundary. Reaching it takes 128 multiplications of
// the same axis; no physical quantity comes near, and the alternative — an
// error return on every product — would push a case that cannot occur into
// every caller of D6 arithmetic.
//
// Halves add like everything else (D22): counted in halves the sum is an
// integer sum, and √Hz·√Hz is T⁻¹ with no half left over.
func Product(ds ...Dimension) Dimension {
	integral := true
	for _, d := range ds {
		integral = integral && d.IsIntegral()
	}
	if integral {
		// Every dimension the catalogue holds takes this path, and it is the
		// arithmetic of D5 unchanged: the halves cost nothing where there are
		// none.
		var e Exponents
		for _, d := range ds {
			e.Time += d.Time()
			e.Length += d.Length()
			e.Mass += d.Mass()
			e.ElectricCurrent += d.ElectricCurrent()
			e.Temperature += d.Temperature()
			e.AmountOfSubstance += d.AmountOfSubstance()
			e.LuminousIntensity += d.LuminousIntensity()
		}
		return New(e)
	}
	var sum doubled
	for _, d := range ds {
		h := d.double()
		for axis := range sum {
			sum[axis] += h[axis]
		}
	}
	return sum.pack()
}

// Quotient divides numerator by denominator.
func Quotient(numerator, denominator Dimension) Dimension {
	return Product(numerator, denominator.Reciprocal())
}

// Reciprocal negates every exponent, so that Product(d, d.Reciprocal()) is
// [One] for every d whose exponents lie in [-127, 127] — that is, for every d
// that [New] can produce from realistic input. Only the single value -128
// negates to itself, by the same int8 wrap Product documents.
func (d Dimension) Reciprocal() Dimension { return d.Pow(-1) }

// Pow raises d to the n-th power by scaling every exponent. A half exponent
// scales in halves (D22): (T⁻¹ᐟ²)² is T⁻¹.
func (d Dimension) Pow(n Exponent) Dimension {
	if d.IsIntegral() {
		e := d.Exponents()
		return New(Exponents{
			Time:              e.Time * n,
			Length:            e.Length * n,
			Mass:              e.Mass * n,
			ElectricCurrent:   e.ElectricCurrent * n,
			Temperature:       e.Temperature * n,
			AmountOfSubstance: e.AmountOfSubstance * n,
			LuminousIntensity: e.LuminousIntensity * n,
		})
	}
	h := d.double()
	for axis := range h {
		h[axis] *= int(n)
	}
	return h.pack()
}
