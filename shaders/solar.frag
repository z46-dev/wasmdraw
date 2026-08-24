#version 300 es
precision highp float;
in vec3 color;
in vec3 surfaceNormal;
in vec3 surfacePosition;
flat in float emissive;
out vec4 outputColor;

void main() {
	float light = mix(0.16 + 0.84 * max(dot(normalize(surfaceNormal), normalize(-surfacePosition)), 0.0), 1.0, emissive);
	outputColor = vec4(color * light, 1.0);
}
