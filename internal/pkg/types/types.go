package types

type RootMethod string

const (
	MethodBisection RootMethod = "bisection"
	MethodFixed     RootMethod = "fixed"
	MethodSecant    RootMethod = "secant"
	MethodNewton    RootMethod = "newton"
)

type RootReq struct {
	Method     RootMethod `json:"method"`
	F          string     `json:"f"`
	G          string     `json:"g"`
	X0         float64    `json:"x0"`
	X1         float64    `json:"x1"`
	Tol        float64    `json:"tol"`
	MaxIter    int        `json:"maxIter"`
	UseNumDer  bool       `json:"useNumDer"`
	Relax      float64    `json:"relax"`
}
type RootResp struct {
	Root       float64   `json:"root"`
	Converged  bool      `json:"converged"`
	Iterations int       `json:"iterations"`
	Trace      []float64 `json:"trace"`
	ResidualF  float64   `json:"residualF"`
	Delta      float64   `json:"delta"`
	Message    string    `json:"message,omitempty"`
}

type BracketReq struct {
	F     string  `json:"f"`
	A     float64 `json:"a"`
	B     float64 `json:"b"`
	Steps int     `json:"steps"`
}
type Interval struct{ A  float64 `json:"a"`
    B  float64 `json:"b"`
    Fa float64 `json:"fa"`
    Fb float64 `json:"fb"` }
type BracketResp struct{ Intervals []Interval `json:"intervals"` }

type FixedCheckReq struct {
	G       string  `json:"g"`
	A       float64 `json:"a"`
	B       float64 `json:"b"`
	Samples int     `json:"samples"`
}
type FixedCheckResp struct {
	MaxAbsGPrime float64 `json:"maxAbsGPrime"`
	Contractive  bool    `json:"contractive"`
}

type SweepTolReq struct {
	Method    RootMethod `json:"method"`
	F         string     `json:"f"`
	G         string     `json:"g"`
	X0, X1    float64    `json:"x0","x1"`
	Tols      []float64  `json:"tols"`
	MaxIter   int        `json:"maxIter"`
	UseNumDer bool       `json:"useNumDer"`
	Relax     float64    `json:"relax"`
}
type SweepTolItem struct {
	Tol       float64 `json:"tol"`
	Iters     int     `json:"iters"`
	Converged bool    `json:"converged"`
}

type CompareReq struct {
	Methods []RootMethod `json:"methods"`
	F       string       `json:"f"`
	G       string       `json:"g"`
	X0      float64      `json:"x0"`
	X1      float64      `json:"x1"`
	Tol     float64      `json:"tol"`
	MaxIter int          `json:"maxIter"`
}
type CompareItem struct {
	Method    RootMethod `json:"method"`
	Iters     int        `json:"iters"`
	Converged bool       `json:"converged"`
	Root      float64    `json:"root"`
}
