package solver

import (
	"errors"
	"math"
	"strings"

	"iterapp/internal/pkg/types"
)

type Service interface {
	Solve(types.RootReq) (types.RootResp, error)
	Bracket(types.BracketReq) ([]types.Interval, error)
	FixedCheck(types.FixedCheckReq) (types.FixedCheckResp, error)
	SweepTol(types.SweepTolReq) ([]types.SweepTolItem, error)
	Compare(types.CompareReq) ([]types.CompareItem, error)
}

type service struct{}

func NewService() Service { return &service{} }

// ---- реализация интерфейса ----

func normalizeEquation(expr string) string {
    s := strings.TrimSpace(expr)
    if i := strings.Index(s, "="); i >= 0 {
        left := strings.TrimSpace(s[:i])
        right := strings.TrimSpace(s[i+1:])
        if left != "" && right != "" {
            return "(" + left + ")-(" + right + ")"
        }
    }
    return s
}

func (s *service) Solve(req types.RootReq) (types.RootResp, error) {
	if req.Tol == 0 { req.Tol = 1e-8 }
	if req.MaxIter == 0 { req.MaxIter = 200 }

	fExpr := normalizeEquation(req.F)
   f, err := CompileExpr(fExpr)
   if err != nil { return types.RootResp{}, err }
	var root float64; var iters int; var ok bool; var trace []float64; var msg string

	switch req.Method {
	case types.MethodBisection:
		root, iters, ok, trace, msg = Bisection(f, req.X0, req.X1, req.Tol, req.MaxIter)
	case types.MethodSecant:
		root, iters, ok, trace = Secant(f, req.X0, req.X1, req.Tol, req.MaxIter)
	case types.MethodNewton:
		df := func(x float64) float64 { return NumDeriv(f, x) }
		root, iters, ok, trace = Newton(f, df, req.UseNumDer, req.X0, req.Tol, req.MaxIter)
	case types.MethodFixed:
		if stringsTrim(req.G) == "" { return types.RootResp{}, errors.New("g(x) is required for fixed-point") }
		g, err := CompileExpr(req.G); if err != nil { return types.RootResp{}, err }
		root, iters, ok, trace = FixedPoint(g, req.X0, req.Tol, req.MaxIter, req.Relax)
		// для оценки точности считаем невязку |g(root)-root|
		f = func(x float64) float64 { return g(x) - x }
	default:
		return types.RootResp{}, errors.New("unknown method")
	}

	resF := math.Abs(f(root))
	delta := 0.0
	if len(trace) >= 2 {
		delta = math.Abs(trace[len(trace)-1] - trace[len(trace)-2])
	}
	return types.RootResp{
		Root: root, Converged: ok, Iterations: iters, Trace: trace,
		ResidualF: resF, Delta: delta, Message: msg,
	}, nil
}

func (s *service) Bracket(req types.BracketReq) ([]types.Interval, error) {
    if req.Steps <= 0 {
        req.Steps = 200
    }

    a, b := req.A, req.B
    if a == 0 && b == 0 && (req.A != 0 || req.B != 0) {
        a, b = req.A, req.B
    }
    if b < a {
        a, b = b, a
    }

    fexpr := normalizeEquation(req.F)
    f, err := CompileExpr(fexpr)
    if err != nil {
        return nil, err
    }

    ints := ScanBrackets(f, a, b, req.Steps)

    // добавляем значения функции в каждой точке
    out := make([]types.Interval, len(ints))
    for i, iv := range ints {
        out[i] = types.Interval{
            A:  iv.A,
            B:  iv.B,
            Fa: f(iv.A),
            Fb: f(iv.B),
        }
    }

    return out, nil
}


func (s *service) FixedCheck(req types.FixedCheckReq) (types.FixedCheckResp, error) {
	if req.Samples <= 0 { req.Samples = 200 }
	g, err := CompileExpr(req.G)
	if err != nil { return types.FixedCheckResp{}, err }
	maxAbs := 0.0
	for i := 0; i <= req.Samples; i++ {
		x := req.A + (req.B-req.A)*float64(i)/float64(req.Samples)
		d := NumDeriv(g, x)
		if math.IsNaN(d) { continue }
		if math.Abs(d) > maxAbs { maxAbs = math.Abs(d) }
	}
	return types.FixedCheckResp{MaxAbsGPrime: maxAbs, Contractive: maxAbs < 1}, nil
}

func (s *service) SweepTol(req types.SweepTolReq) ([]types.SweepTolItem, error) {
	f, err := CompileExpr(req.F)
	if err != nil { return nil, err }
	var gfun func(float64) float64
	if req.Method == types.MethodFixed && stringsTrim(req.G) != "" {
		gExpr := normalizeEquation(req.G)
        gfun, err := CompileExpr(gExpr)
		if err != nil { return nil, err }
		_ = gfun
	}
	if req.MaxIter == 0 { req.MaxIter = 1000 }

	out := make([]types.SweepTolItem, 0, len(req.Tols))
	for _, tol := range req.Tols {
		var it int; var ok bool
		switch req.Method {
		case types.MethodBisection:
			_, it, ok, _, _ = Bisection(f, req.X0, req.X1, tol, req.MaxIter)
		case types.MethodSecant:
			_, it, ok, _ = Secant(f, req.X0, req.X1, tol, req.MaxIter)
		case types.MethodNewton:
			df := func(x float64) float64 { return NumDeriv(f, x) }
			_, it, ok, _ = Newton(f, df, true, req.X0, tol, req.MaxIter)
		case types.MethodFixed:
			if gfun == nil { return nil, errors.New("g(x) required for fixed-point") }
			_, it, ok, _ = FixedPoint(gfun, req.X0, tol, req.MaxIter, req.Relax)
		}
		out = append(out, types.SweepTolItem{Tol: tol, Iters: it, Converged: ok})
	}
	return out, nil
}

func (s *service) Compare(req types.CompareReq) ([]types.CompareItem, error) {
	f, err := CompileExpr(req.F)
	if err != nil { return nil, err }
	g, _ := CompileExpr(req.G)
	if req.MaxIter == 0 { req.MaxIter = 1000 }

	var out []types.CompareItem
	for _, m := range req.Methods {
		var root float64; var it int; var ok bool
		switch m {
		case types.MethodBisection:
			root, it, ok, _, _ = Bisection(f, req.X0, req.X1, req.Tol, req.MaxIter)
		case types.MethodSecant:
			root, it, ok, _ = Secant(f, req.X0, req.X1, req.Tol, req.MaxIter)
		case types.MethodNewton:
			df := func(x float64) float64 { return NumDeriv(f, x) }
			root, it, ok, _ = Newton(f, df, true, req.X0, req.Tol, req.MaxIter)
		case types.MethodFixed:
			root, it, ok, _ = FixedPoint(g, req.X0, req.Tol, req.MaxIter, 1)
		}
		out = append(out, types.CompareItem{Method: m, Iters: it, Converged: ok, Root: root})
	}
	return out, nil
}

// tiny helper (без тянущих зависимостей)
func stringsTrim(s string) string {
	i, j := 0, len(s)-1
	for i <= j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') { i++ }
	for j >= i && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n') { j-- }
	return s[i : j+1]
}
