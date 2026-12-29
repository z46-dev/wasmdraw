precision mediump float;

uniform vec4 u_baseColor;
uniform sampler2D u_baseTexture;
uniform sampler2D u_metalRoughTexture;
uniform sampler2D u_normalTexture;
uniform sampler2D u_occlusionTexture;
uniform sampler2D u_emissiveTexture;

uniform bool u_useTexture;
uniform bool u_useMetalRough;
uniform bool u_useNormal;
uniform bool u_useOcclusion;
uniform bool u_useEmissive;
uniform bool u_doubleSided;

uniform float u_metallic;
uniform float u_roughness;
uniform float u_normalScale;
uniform float u_occlusionStrength;
uniform vec3 u_emissive;
uniform int u_alphaMode;
uniform float u_alphaCutoff;
uniform vec4 u_uvOffsetScale;
uniform vec2 u_uvRotation;

varying vec3 v_normal;
varying vec4 v_tangent;
varying vec4 v_color;
varying vec2 v_texcoord;

vec3 srgbToLinear(vec3 value) {
	return pow(value, vec3(2.2));
}

vec3 linearToSrgb(vec3 value) {
	return pow(max(value, vec3(0.0)), vec3(1.0 / 2.2));
}

void main() {
	vec4 color = u_baseColor * v_color;
	vec2 uv = v_texcoord * u_uvOffsetScale.zw;
	uv = vec2(uv.x * u_uvRotation.y - uv.y * u_uvRotation.x, uv.x * u_uvRotation.x + uv.y * u_uvRotation.y);
	uv += u_uvOffsetScale.xy;

	if (u_useTexture) {
		vec4 baseSample = texture2D(u_baseTexture, uv);
		color.rgb *= srgbToLinear(baseSample.rgb);
		color.a *= baseSample.a;
	}

	if (u_alphaMode == 1 && color.a < u_alphaCutoff) {
		discard;
	}

	vec3 normal = normalize(v_normal);
	if (u_useNormal) {
		vec3 tangent = normalize(v_tangent.xyz);
		vec3 bitangent = normalize(cross(normal, tangent)) * v_tangent.w;
		vec3 mapped = texture2D(u_normalTexture, uv).xyz * 2.0 - 1.0;
		mapped.xy *= u_normalScale;
		normal = normalize(mat3(tangent, bitangent, normal) * mapped);
	}

	if (u_doubleSided && !gl_FrontFacing) {
		normal = -normal;
	}

	vec3 lightDirection = normalize(vec3(-0.4, 0.8, 0.5));
	float roughness = u_roughness;
	float metallic = u_metallic;
	if (u_useMetalRough) {
		vec4 materialSample = texture2D(u_metalRoughTexture, uv);
		roughness *= materialSample.g;
		metallic *= materialSample.b;
	}

	float diffuse = max(dot(normal, lightDirection), 0.0);
	float specular = pow(max(dot(normal, normalize(lightDirection + vec3(0.0, 0.0, 1.0))), 0.0), mix(128.0, 2.0, roughness));
	vec3 f0 = mix(vec3(0.04), color.rgb, metallic);

	float occlusion = 1.0;
	if (u_useOcclusion) {
		occlusion = mix(1.0, texture2D(u_occlusionTexture, uv).r, u_occlusionStrength);
	}

	vec3 emissive = u_emissive;
	if (u_useEmissive) {
		emissive *= srgbToLinear(texture2D(u_emissiveTexture, uv).rgb);
	}

	vec3 lit = (color.rgb * (0.42 + diffuse * (0.58 - 0.42 * metallic)) + f0 * specular) * occlusion + emissive;
	gl_FragColor = vec4(linearToSrgb(lit), color.a);
}
