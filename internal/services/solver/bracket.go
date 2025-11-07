package solver

import "iterapp/internal/pkg/types"

func ScanBrackets(f func(float64) float64, a,b float64, steps int) []types.Interval {
	out := []types.Interval{}
	if steps<1 { steps=100 }
	h := (b-a)/float64(steps)
	prevX, prevF := a, f(a)
	for i:=1;i<=steps;i++{
		x := a + float64(i)*h
		curF := f(x)
		if !isNaN(prevF) && !isNaN(curF) && prevF*curF <= 0 {
			out = append(out, types.Interval{A: prevX, B: x})
		}
		prevX, prevF = x, curF
	}
	return out
}
func isNaN(v float64) bool { return v!=v }
