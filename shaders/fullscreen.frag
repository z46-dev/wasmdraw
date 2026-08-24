precision mediump float;
varying vec2 uv;
uniform int example;
uniform vec2 resolution;
uniform vec4 textureRect;
uniform sampler2D image;

vec3 rainbow(float value) {
	return 0.5 + 0.5 * cos(6.28318 * value + vec3(0.0, 4.18879, 2.09439));
}

void main() {
	if (example == 0) {
		vec2 point = (gl_FragCoord.xy - resolution * 0.5) / min(resolution.x, resolution.y);
		vec2 a = vec2(0.0, 0.38), b = vec2(-0.32909, -0.19), c = vec2(0.32909, -0.19);
		float denominator = (b.y - c.y) * (a.x - c.x) + (c.x - b.x) * (a.y - c.y);
		float red = ((b.y - c.y) * (point.x - c.x) + (c.x - b.x) * (point.y - c.y)) / denominator;
		float green = ((c.y - a.y) * (point.x - c.x) + (a.x - c.x) * (point.y - c.y)) / denominator;
		float blue = 1.0 - red - green;
		if (min(red, min(green, blue)) < 0.0) discard;
		gl_FragColor = vec4(red, green, blue, 1.0);
		return;
	}

	if (example == 1) {
		vec2 point = (gl_FragCoord.xy - resolution * 0.5) / min(resolution.x, resolution.y);
		vec2 textUV = point / vec2(0.8, 0.2) * 0.5 + 0.5;
		vec3 background = mix(vec3(0.015, 0.02, 0.06), vec3(0.08, 0.015, 0.12), uv.y);
		if (min(textUV.x, textUV.y) < 0.0 || max(textUV.x, textUV.y) > 1.0) {
			gl_FragColor = vec4(background, 1.0);
			return;
		}

		vec4 text = texture2D(image, vec2(textUV.x, 1.0 - textUV.y));
		gl_FragColor = vec4(mix(background, text.rgb, text.a), 1.0);
		return;
	}

	if (example == 2) {
		vec2 chip = floor(gl_FragCoord.xy / 48.0);
		float checker = mod(chip.x + chip.y, 2.0);
		float diagonal = (gl_FragCoord.x + gl_FragCoord.y) / (resolution.x + resolution.y);
		float radial = length(gl_FragCoord.xy - resolution * 0.5) / (length(resolution) * 0.5);
		gl_FragColor = vec4(mix(rainbow(diagonal), vec3(clamp(radial, 0.0, 1.0)), checker), 1.0);
		return;
	}

	vec2 pixel = gl_FragCoord.xy - textureRect.xy;
	if (min(pixel.x, pixel.y) < 0.0 || pixel.x >= textureRect.z || pixel.y >= textureRect.w) discard;
	vec4 text = texture2D(image, vec2(pixel.x / textureRect.z, 1.0 - pixel.y / textureRect.w));
	gl_FragColor = text;
}
