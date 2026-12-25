package motion

import "math"

// Preview deduplicates hover preview targets by comparable key while keeping a
// separate Valid flag so key zero-values (such as index 0) are never confused
// with "no hit".
type Preview[K comparable] struct {
	Key   K
	Valid bool
}

// Move updates the active preview target and reports whether it changed.
func (p *Preview[K]) Move(key K, valid bool) bool {
	if p.Valid == valid && (!valid || p.Key == key) {
		return false
	}
	if !valid {
		var zero K
		key = zero
	}
	p.Key, p.Valid = key, valid
	return true
}

// ShortTurn returns the angle equivalent to to (in radians) that lies on the
// shortest rotational arc from from (e.g. 359° -> 1° targets 361°).
func ShortTurn(from, to float64) float64 {
	return from + math.Remainder(to-from, 2*math.Pi)
}
