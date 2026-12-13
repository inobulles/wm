// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

// TODO Should all be passed as a uniform buffer.

const SIZE = 96.;        // Size of the cursor texture in pixels (CURSOR_SIZE).
const LEN = 30.;         // Distance from the tip to the wing tips along the pointer's axis.
const HALF_ANGLE = .42;  // Half the angle of the tip, in radians.
const NOTCH = 7.;        // How far the concave back end reaches in towards the tip.
const WING_R = 3.5;      // Radius the wing tips are rounded by.
const COLOUR = vec3f(1.);

// Single triangle covering whole screen.

@vertex
fn vert_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {
	let uv = vec2f(f32((i << 1u) & 2u), f32(i & 2u));
	return vec4f(uv * 2. - 1., 0., 1.);
}

// Intersection of two SDFs, with the corner between them rounded by r (hg_sdf's fOpIntersectionRound).

fn round_intersect(a: f32, b: f32, r: f32) -> f32 {
	let u = max(vec2f(r + a, r + b), vec2f(0.));
	return min(-r, max(a, b)) + length(u);
}

fn sdf_pointer(p: vec2f) -> f32 {
	let c = cos(HALF_ANGLE);
	let s = sin(HALF_ANGLE);

	let left = dot(p, vec2f(-c, -s));
	let right = dot(p, vec2f(c, -s));

	let w = LEN * tan(HALF_ANGLE);
	let k = (w * w - NOTCH * NOTCH) / (2. * NOTCH);
	let notch = k + NOTCH - length(p - vec2f(0., LEN + k));

	let back = p.y - LEN;

	return max(max(round_intersect(left, notch, WING_R), round_intersect(right, notch, WING_R)), back);
}

// Output must be premultiplied, as that's what the UI expects of textures.

@fragment
fn frag_main(@builtin(position) pos: vec4f) -> @location(0) vec4f {
	// Rotate so the pointer's left edge is vertical.

	let p = pos.xy - SIZE / 2.;

	let c = cos(HALF_ANGLE);
	let s = sin(HALF_ANGLE);
	let q = vec2f(c * p.x - s * p.y, s * p.x + c * p.y);

	let alpha = clamp(.5 - sdf_pointer(q), 0., 1.);
	return vec4f(COLOUR * alpha, alpha);
}
