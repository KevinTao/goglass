package values

import (
	"math"
	"strconv"
	"strings"
)

// Precision returns the number of fractional digits of the shortest decimal
// representation. It includes leading zeros for subunit steps.
func Precision(v float64) int {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}

// RoundDecimal removes arithmetic noise without overflowing a scaled integer.
func RoundDecimal(v float64, places int) float64 {
	if places < 0 || places > 324 {
		return v
	}
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(v, 'f', places, 64), 64)
	if err != nil {
		return v
	}
	return rounded
}

// SnapStep keeps values on the grid anchored at lo. Round before comparing
// against hi so a tiny overshoot at the last tick never removes a whole step.
func SnapStep(v, lo, hi, step float64) float64 {
	if !(step > 0) || math.IsInf(step, 0) {
		return v
	}
	v = max(lo, min(hi, v))
	n := math.Round((v - lo) / step)
	if math.IsInf(n, 0) {
		return v
	}
	places := max(Precision(lo), Precision(step))
	snapped := RoundDecimal(lo+n*step, places)
	if snapped > math.Nextafter(hi, math.Inf(1)) {
		snapped = RoundDecimal(lo+(n-1)*step, places)
	}
	return max(lo, min(hi, snapped))
}
