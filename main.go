package main

import (
	"fmt"

	"github.com/nothariharan/xr-go6-lib/kit"
	"github.com/nothariharan/xr-go6-lib/pad"
)

func f1AlphaThenBeta(s string) string { return kit.Beta(kit.Alpha(s)) }

func f2BetaThenAlpha(s string) string {
	x := kit.Beta(s)
	return kit.Alpha(x)
}

func f3GammaOnly(s string) string { return kit.Gamma(s) }

func f4TypeThenAlpha(t kit.T, s string) string { return kit.Alpha(s) + fmt.Sprint(t.N) }

func f5KitThenPad(s string) string {
	x := kit.Gamma(s)
	return pad.Wrap(x)
}

func f6ThreeCalls(s string) string {
	a := kit.Alpha(s)
	b := kit.Beta(a)
	return kit.Gamma(b)
}

func main() {
	fmt.Println(f1AlphaThenBeta("x"), f2BetaThenAlpha("x"), f3GammaOnly("x"), f4TypeThenAlpha(kit.T{}, "x"), f5KitThenPad("x"), f6ThreeCalls("x"))
}
