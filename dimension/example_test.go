package dimension_test

import (
	"fmt"

	"github.com/timzifer/metrology/dimension"
)

func ExampleNew() {
	pressure := dimension.New(dimension.Exponents{Length: -1, Mass: 1, Time: -2})
	fmt.Println(pressure)
	// Output: L⁻¹M¹T⁻²
}

func ExampleQuotient() {
	force := dimension.New(dimension.Exponents{Length: 1, Mass: 1, Time: -2})
	area := dimension.L.Pow(2)
	fmt.Println(dimension.Quotient(force, area))
	// Output: L⁻¹M¹T⁻²
}

func ExampleProduct() {
	force := dimension.New(dimension.Exponents{Length: 1, Mass: 1, Time: -2})
	fmt.Println(dimension.Product(force, dimension.L))
	// Output: L²M¹T⁻²
}

func ExampleDimension_Reciprocal() {
	frequency := dimension.T.Reciprocal()
	fmt.Println(frequency, dimension.Product(frequency, dimension.T))
	// Output: T⁻¹ 1
}

func ExampleDimension_Sqrt() {
	perSecond := dimension.T.Reciprocal()
	root, ok := perSecond.Sqrt()
	fmt.Println(root, ok)

	// A half is not visible through the integer accessors: ask first.
	fmt.Println(root.IsIntegral(), root.Time(), root.Halves().Time)

	// A quarter is not a dimension.
	_, ok = root.Sqrt()
	fmt.Println(ok)
	// Output:
	// T⁻¹ᐟ² true
	// false -1 1
	// false
}
