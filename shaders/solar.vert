#version 300 es
precision highp float;
layout(location = 0) in vec3 position;
layout(location = 1) in vec3 normal;
layout(location = 2) in vec4 orbit;
layout(location = 3) in vec4 bodyColor;
layout(location = 4) in vec4 parentOrbit;
uniform mat4 viewProjection;
uniform float time;
out vec3 color;
out vec3 surfaceNormal;
out vec3 surfacePosition;
flat out float emissive;

vec3 orbitPosition(vec4 parameters) {
	float angle = parameters.z + time * parameters.y;
	return vec3(
		cos(angle) * parameters.x,
		sin(angle) * parameters.x * sin(parameters.w),
		sin(angle) * parameters.x * cos(parameters.w)
	);
}

void main() {
	vec3 center = orbitPosition(parentOrbit) + orbitPosition(orbit);
	surfacePosition = center + position * bodyColor.w;
	gl_Position = viewProjection * vec4(surfacePosition, 1.0);
	color = bodyColor.rgb;
	surfaceNormal = normal;
	emissive = step(length(center), 0.01);
}
