attribute vec3 a_position;
attribute vec3 a_normal;
attribute vec4 a_tangent;
attribute vec4 a_color;
attribute vec2 a_texcoord;

uniform mat4 u_viewProjection;
uniform mat4 u_model;

varying vec3 v_normal;
varying vec4 v_tangent;
varying vec4 v_color;
varying vec2 v_texcoord;

void main() {
	gl_Position = u_viewProjection * u_model * vec4(a_position, 1.0);
	v_normal = mat3(u_model) * a_normal;
	v_tangent = vec4(mat3(u_model) * a_tangent.xyz, a_tangent.w);
	v_color = a_color;
	v_texcoord = a_texcoord;
}
