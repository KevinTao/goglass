// Package morph resolves the iOS toolbar-to-menu transition in the local
// axes of a trigger and its expanded panel.
package morph

// Dimensionless samples from the calendar recording. Time is the fraction
// of the respective transition (420 ms out, 560 ms back). Cross tracks
// center displacement perpendicular to opening. Dip displaces the near edge
// in units of depth gained. Span contracts to a drop, then grows to the
// destination independently of depth. Tail is a fraction of current span.
type sample struct {
	at, cross, dip, contract, grow, depth, round, tail, source, content float32
}

func sampleAt(t float32, returning bool) sample {
	track := opening
	if returning {
		track = closing
	}
	for i := 1; i < len(track); i++ {
		a, b := track[i-1], track[i]
		if t <= b.at {
			prev, next := track[max(0, i-2)], track[min(len(track)-1, i+1)]
			at := interpolator(t, prev.at, a.at, b.at, next.at)
			return sample{t,
				at(prev.cross, a.cross, b.cross, next.cross), at(prev.dip, a.dip, b.dip, next.dip),
				at(prev.contract, a.contract, b.contract, next.contract), at(prev.grow, a.grow, b.grow, next.grow),
				at(prev.depth, a.depth, b.depth, next.depth), at(prev.round, a.round, b.round, next.round),
				at(prev.tail, a.tail, b.tail, next.tail), at(prev.source, a.source, b.source, next.source),
				at(prev.content, a.content, b.content, next.content)}
		}
	}
	return track[len(track)-1]
}

// Interpolate nonuniform recording samples with a cubic Hermite segment.
// A shared harmonic-mean velocity joins consecutive segments without adding
// overshoot. Repeated endpoint times and changes of direction come to rest.
func interpolator(t, prev, a, b, next float32) func(float32, float32, float32, float32) float32 {
	h := b - a
	u := min(1, max(0, (t-a)/h))
	ease := u * u * (3 - 2*u)
	tangent := func(d, other, dt float32) float32 {
		if dt <= 0 || d*other <= 0 {
			return 0
		}
		return 2 * d * other / (other + d*dt/h)
	}
	return func(p, x, y, q float32) float32 {
		d := y - x
		m0, m1 := tangent(d, x-p, a-prev), tangent(d, q-y, next-b)
		return (1-ease)*x + ease*y + u*(1-u)*((1-u)*m0-u*m1)
	}
}

func mix(a, b, t float32) float32 { return a + (b-a)*t }

var opening = []sample{
	{0, 0, 0, 0, 0, 0, 0, 0, 1, 0},
	{0.0286, 0, -0.0098, -0.1333, 0, 0.0196, 0.3, 0, 1, 0},
	{0.0571, 0.0988, 0.0196, 0.3333, 0, 0, 1, 0, 0.74, 0},
	{0.0952, 0.4321, 0.0686, 0.7833, 0, 0.1569, 1, 0.4188, 0.46, 0},
	{0.1286, 0.963, 0.1078, 1, 0, 0.3529, 1, 0.1442, 0.21, 0},
	{0.1714, 1.1852, 0.1373, 1, 0.0544, 0.5098, 1, 0, 0.1, 0.05},
	{0.2119, 1.1728, 0.1667, 1, 0.2517, 0.6765, 1, 0, 0, 0.15},
	{0.2714, 1.0864, 0.1961, 1, 0.585, 0.8725, 1, 0, 0, 0.37},
	{0.3548, 1.037, 0.1667, 1, 0.7891, 0.9608, 1, 0, 0, 0.55},
	{0.4143, 1.0123, 0.1373, 1, 0.8707, 0.9902, 1, 0, 0, 0.68},
	{0.4643, 0.9877, 0.0882, 1, 0.9796, 1.0098, 0.8861, 0, 0, 0.8},
	{0.4976, 0.9877, 0.0588, 1, 1.0068, 1.0196, 0.725, 0, 0, 0.88},
	{0.5405, 0.9877, 0.0392, 1, 1.034, 1.0196, 0.525, 0, 0, 0.94},
	{0.6119, 0.9877, 0.0098, 1, 1.0476, 1.0196, 0.275, 0, 0, 1},
	{0.7238, 0.9877, -0.0098, 1, 1.034, 1.0196, 0.1, 0, 0, 1},
	{0.9048, 0.9877, -0.0098, 1, 1.0068, 1.0098, 0.0253, 0, 0, 1},
	{1, 1, 0, 1, 1, 1, 0, 0, 0, 1},
}
var closing = []sample{
	{0, 1, 0, 1, 1, 1, 0, 0, 0, 1},
	{0.0464, 1, 0.0196, 1, 0.9864, 1.0098, 0.0759, 0, 0, 0.94},
	{0.0732, 1.0123, 0.1275, 1, 0.9252, 0.9902, 0.3377, 0, 0, 0.73},
	{0.1036, 1.037, 0.2157, 1, 0.8163, 0.9608, 0.5405, 0, 0, 0.46},
	{0.1429, 1.0617, 0.2353, 1, 0.6803, 0.9216, 0.8286, 0, 0, 0.25},
	{0.1714, 1.0864, 0.2157, 1, 0.5442, 0.8725, 0.9231, 0, 0.04, 0.12},
	{0.2232, 1.1728, 0.1373, 1, 0.2517, 0.7157, 0.9796, 0, 0.11, 0},
	{0.2679, 1.1975, 0.0784, 1, 0.1156, 0.6275, 1, 0, 0.24, 0},
	{0.3, 1.0988, 0.0196, 1, 0.0612, 0.5588, 1, 0.0796, 0.36, 0},
	{0.3304, 0.8642, -0.0196, 0.7667, 0, 0.4608, 1, 0.2458, 0.49, 0},
	{0.3589, 0.642, -0.0392, 0.6667, 0, 0.3529, 1, 0.3952, 0.61, 0},
	{0.3857, 0.4568, -0.0588, 0.5833, 0, 0.2941, 1, 0.4961, 0.7, 0},
	{0.4161, 0.2963, -0.0588, 0.5333, 0, 0.2059, 1, 0.5833, 0.8, 0},
	{0.4464, 0.1728, -0.049, 0.4667, 0, 0.1275, 1, 0.6471, 0.9, 0},
	{0.4839, 0.0864, -0.0392, 0.25, 0, 0.0392, 1, 0.6644, 0.98, 0},
	{0.5286, 0.0494, -0.0294, 0.1667, 0, -0.0294, 0.3, 0, 1, 0},
	{0.6482, 0, -0.0098, 0, 0, 0, 0, 0, 1, 0},
	{0.7679, 0, -0.0098, -0.0333, 0, 0.0196, 0, 0, 1, 0},
	{1, 0, 0, 0, 0, 0, 0, 0, 1, 0},
}
