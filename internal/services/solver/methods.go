package solver

import "math"

func Bisection(f func(float64) float64, a, b, tol float64, maxIter int) (float64, int, bool, []float64, string) {
	fa, fb := f(a), f(b)
	if math.IsNaN(fa) || math.IsNaN(fb) { return 0,0,false,nil,"domain error" }
	if fa*fb > 0 { return 0,0,false,nil,"f(a) and f(b) must have opposite signs" }
	trace := []float64{}
	var c float64
	for i:=1;i<=maxIter;i++{
		c = 0.5*(a+b); trace = append(trace,c)
		fc := f(c); if math.IsNaN(fc){ return c,i,false,trace,"NaN in f(c)" }
		if math.Abs(b-a)/2 < tol || math.Abs(fc) < tol { return c,i,true,trace,"" }
		if fa*fc < 0 { b=c; fb=fc } else { a=c; fa=fc }
	}
	return c,maxIter,false,trace,""
}

//? Iteration method
func FixedPoint(g func(float64) float64, x0, tol float64, maxIter int, relax float64) (float64,int,bool,[]float64){
	if relax<=0 || relax>1 { relax=1 }
	x:=x0; trace:=[]float64{x}
	for i:=1;i<=maxIter;i++{
		x1 := (1-relax)*x + relax*g(x)
		trace = append(trace,x1)
		if math.Abs(x1-x) < tol { return x1,i,true,trace }
		x = x1
	}
	return x,maxIter,false,trace
}

func Secant(f func(float64) float64, x0, x1, tol float64, maxIter int) (float64,int,bool,[]float64){
	trace := []float64{x0,x1}
	for i:=2;i<=maxIter;i++{
		f0,f1 := f(x0), f(x1)
		den := f1 - f0; if den==0 { return x1,i,false,trace }
		x2 := x1 - f1*(x1-x0)/den
		trace = append(trace,x2)
		if math.Abs(x2-x1) < tol { return x2,i,true,trace }
		x0,x1 = x1,x2
	}
	return x1,maxIter,false,trace
}

	func Newton(f, df func(float64) float64, useNum bool, x0, tol float64, maxIter int) (float64,int,bool,[]float64){
		x:=x0; trace:=[]float64{x}
		for i:=1;i<=maxIter;i++{
			d:=df(x); if useNum { d = NumDeriv(f,x) }
			if d==0 || math.IsNaN(d) { return x,i,false,trace }
			x1 := x - f(x)/d
			trace = append(trace,x1)
			if math.Abs(x1-x) < tol { return x1,i,true,trace }
			x = x1
		}
		return x,maxIter,false,trace
	}
