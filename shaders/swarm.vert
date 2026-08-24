attribute vec2 origin;
attribute vec2 velocity;
attribute vec2 behavior;
attribute vec3 color;
uniform vec2 mouse;
uniform vec2 resolution;
uniform float time;
varying vec3 particleColor;

void main() {
	float frequency = sqrt(behavior.x);
	float phase = time * frequency;
	vec2 offset = origin - mouse;
	vec2 position = mouse + offset * cos(phase) + velocity / frequency * sin(phase);
	float rotation = behavior.y * time;
	vec2 delta = position - mouse;
	position = mouse + mat2(cos(rotation), -sin(rotation), sin(rotation), cos(rotation)) * delta;
	gl_Position = vec4(position * 2.0 - 1.0, 0.0, 1.0);
	gl_PointSize = 1.0;
	particleColor = color;
}
