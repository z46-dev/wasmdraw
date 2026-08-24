precision mediump float;
varying vec3 particleColor;

void main() {
	vec2 point = gl_PointCoord * 2.0 - 1.0;
	if (dot(point, point) > 1.0) {
		discard;
	}

	gl_FragColor = vec4(particleColor, 1.0);
}
