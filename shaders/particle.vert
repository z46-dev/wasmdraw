attribute vec2 position;
attribute float radius;
attribute vec3 color;
uniform vec2 resolution;
varying vec3 particleColor;

void main() {
	vec2 clip = vec2(position.x / resolution.x * 2.0 - 1.0, 1.0 - position.y / resolution.y * 2.0);
	gl_Position = vec4(clip, 0.0, 1.0);
	gl_PointSize = max(1.0, radius * 2.0);
	particleColor = color;
}
