package corner

// KageShapeField is the shared Kage fragment-shader implementation of Apple's
// continuous-corner (squircle) signed distance field and outward unit normal.
// Shaders concatenate this snippet after their uniform declarations so every
// glass material and edge-light effect uses identical corner geometry.
//
// Provided symbols:
//   - const squircle = 0.8125
//   - const halfPi = 1.5707963
//   - func transition(s, psi float) vec2
//   - func shapeField(rel, h vec2, radii vec4, smoothing, bezel float) vec3
//     returning vec3(normal.x, normal.y, signedDistance).
const KageShapeField = `
const squircle = 0.8125
const halfPi = 1.5707963

func transition(s, psi float) vec2 {
	pa := halfPi - 0.7853982*s
	span := halfPi + atan(s) - pa
	if s < 0.001 || psi <= pa {
		return vec2(1, 0)
	}
	u := clamp((psi-pa)/span, 0, 1)
	root := sqrt(1 + s*s)
	m1 := s * root * span
	s2 := s * s
	k1 := s2 * (-0.76417 + s*(0.00658+s*(1.63745-0.77474*s)))
	k2 := s2 * (0.29963 + s*(-0.15395+s*(0.60184+0.57503*s)))
	u2 := u * u
	v := 1 - u
	hermite := (2*u2*u - 3*u2 + 1) + (3*u2-2*u2*u)*root + (u2*u-u2)*m1
	dHermite := (6*u2 - 6*u) + (6*u-6*u2)*root + (3*u2-2*u)*m1
	bump := u2 * v * v
	dBump := 2*u*v*v - 2*u2*v
	value := hermite + k1*bump + k2*bump*u
	slope := dHermite + k1*dBump + k2*(dBump*u+bump)
	return vec2(value, slope/span)
}

func shapeField(rel, h vec2, radii vec4, smoothing, bezel float) vec3 {
	// A pair of square corners splits at the centre so both edges
	// retain their outward normals even when the radius sum is zero.
	splitLeft := h.y * ((radii.x-radii.w)/max(radii.x+radii.w, 0.001))
	splitRight := h.y * ((radii.y-radii.z)/max(radii.y+radii.z, 0.001))
	splitY := splitRight
	if rel.x < 0 {
		splitY = splitLeft
	}
	top := rel.y < splitY

	splitTop := h.x * ((radii.x-radii.y)/max(radii.x+radii.y, 0.001))
	splitBottom := h.x * ((radii.w-radii.z)/max(radii.w+radii.z, 0.001))
	splitX := splitBottom
	if top {
		splitX = splitTop
	}
	left := rel.x < splitX

	r := radii.z
	if left {
		if top {
			r = radii.x
		} else {
			r = radii.w
		}
	} else if top {
		r = radii.y
	}

	shareY := h.y - splitRight
	if left {
		if top {
			shareY = splitLeft + h.y
		} else {
			shareY = h.y - splitLeft
		}
	} else if top {
		shareY = splitRight + h.y
	}

	shareX := h.x - splitBottom
	if top {
		if left {
			shareX = splitTop + h.x
		} else {
			shareX = h.x - splitTop
		}
	} else if left {
		shareX = splitBottom + h.x
	}

	r = min(r, min(shareX, shareY))
	most := squircle * clamp(smoothing, 0, 1)
	sTop := float(0)
	sSide := float(0)
	if r > 0.001 {
		sTop = clamp(shareX/r-1, 0, most)
		sSide = clamp(shareY/r-1, 0, most)
	}

	side := vec2(1, 1)
	if left {
		side.x = -1
	}
	if top {
		side.y = -1
	}
	q := rel*side - (h - vec2(r))
	edge := max(q.x, q.y) - r
	span := length(q)
	phi := atan2(q.y, q.x)
	if r > 0.001 && span > 0.0001 && phi >= -atan(sSide) && phi <= halfPi+atan(sTop) {
		u := q / span
		var shape vec2
		if phi > 0.7853982 {
			shape = transition(sTop, phi)
		} else {
			shape = transition(sSide, halfPi-phi) * vec2(1, -1)
		}
		rho := r * shape.x
		slope := shape.y / shape.x
		stretch := sqrt(1 + slope*slope)
		n := (u - slope*vec2(-u.y, u.x)) / stretch * side
		return vec3(n.x, n.y, max((span-rho)/stretch, edge))
	}
	var n vec2
	if max(q.x, q.y) > 0 {
		if q.x > q.y {
			n = vec2(1, 0) * side
		} else {
			n = vec2(0, 1) * side
		}
	} else {
		w := exp((q - vec2(max(q.x, q.y))) / max(bezel*0.35, 1))
		n = normalize(w * side)
	}
	return vec3(n.x, n.y, edge)
}
`
