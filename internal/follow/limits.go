package follow

// CardLimits configures pointer follow for Card containers: uses positive Max
// so internal drags inside wide cards follow gently from the press origin
// instead of waiting for the pointer to cross the card's outer edge.
func CardLimits(dragFollow, pressGrow bool) Options {
	return Options{Max: 1.8, NoFollow: !dragFollow, NoGrow: !pressGrow}
}

// RouteNodeLimits configures pointer follow for Route diagram nodes so drags
// within wide nodes still lean toward the pointer.
func RouteNodeLimits() Options {
	return Options{Max: 1.2}
}
