#version 300 es
precision highp float;
uniform float time;
uniform int mode;
out vec3 color;

float hash(float value) {
	return fract(sin(value * 127.1) * 43758.5453);
}

void main() {
	float id = float(mode == 0 ? gl_InstanceID : gl_VertexID);
	float angle = hash(id + 1.0) * 6.28318;
	float radius = sqrt(hash(id + 2.0));

	if (mode == 0) {
		vec2 corner = vec2(gl_VertexID == 0 ? - 0.012 : (gl_VertexID == 1 ? 0.012 : 0.0), gl_VertexID == 2 ? 0.022 : -0.012);
		vec2 center = vec2(cos(angle), sin(angle)) * radius * 0.92 + vec2(sin(time + id * 0.013), cos(time * 0.7 + id * 0.021)) * 0.03;
		gl_Position = vec4(center + corner, 0.0, 1.0);
		color = 0.5 + 0.5 * cos(angle + time * 0.2 + vec3(0.0, 2.1, 4.2));
	} else {
		float depth = fract(hash(id + 3.0) + time * 0.13);
		vec2 point = (vec2(hash(id + 4.0), hash(id + 5.0)) * 2.0 - 1.0) / max(depth, 0.04);
		gl_Position = vec4(point, 0.0, 1.0);
		gl_PointSize = 1.0 + 3.0 * (1.0 - depth);
		color = vec3(0.45, 0.7, 1.0) * (1.0 - depth);
	}
}
