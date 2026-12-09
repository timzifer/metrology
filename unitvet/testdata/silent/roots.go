package silent

import (
	"github.com/timzifer/metrology/units/duration"
	"github.com/timzifer/metrology/units/frequency"
	"github.com/timzifer/metrology/units/voltage"
)

// D22 on the silent side: a root squared is the dimension it came from, and a
// density converts into a density.
func rootsThatAgree() {
	rootHertz, _ := frequency.Hertz.Sqrt()
	density, _ := voltage.Volt.Per(rootHertz)
	_, _ = density.Of(4.2).Add(density.Of(1))
	square, _ := rootHertz.Pow(2)
	_, _ = square.Of(1).To(frequency.Hertz)
	_, _ = rootHertz.Of(1).Mul(rootHertz.Of(1))
}

// The minute has a factor of sixty, whose root is no fraction: the run time
// refuses √min as irrational. The factor is not in the table, so the checker
// does not know it and says nothing — the dimension of the root is still right.
func anIrrationalRootIsTheRunTimes() {
	root, _ := duration.Minute.Sqrt()
	_, _ = root.Of(1).Add(root.Of(1))
}
