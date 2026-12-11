// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

struct VertOut {
	@builtin(position) pos: vec4f,
	@location(0) uv: vec2f,
};

@vertex
fn vert_main(@builtin(vertex_index) i: u32) -> VertOut {
	let uv = vec2f(f32((i << 1u) & 2u), f32(i & 2u));

	var out: VertOut;
	out.pos = vec4f(uv * 2. - 1., 0., 1.);
	out.uv = uv;

	return out;
}

// Output must be premultiplied, as that's what the UI expects of textures.

@fragment
fn frag_main(vert: VertOut) -> @location(0) vec4f {
	let bottom = mix(vec3f(1., 0., 0.), vec3f(0., 1., 0.), vert.uv.x);
	let top = mix(vec3f(0., 0., 1.), vec3f(1., 1., 0.), vert.uv.x);
	let colour = vec4f(mix(bottom, top, vert.uv.y), .5);

	return vec4f(colour.rgb * colour.a, colour.a);
}
