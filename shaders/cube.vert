attribute vec3 position;
attribute vec3 color;
uniform mat4 transform;
varying vec3 vertexColor;

void main() {
	gl_Position = transform * vec4(position, 1.0);
	vertexColor = color;
}
