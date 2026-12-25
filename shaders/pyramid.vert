attribute vec3 position;
attribute vec2 textureCoordinate;
uniform mat4 transform;
varying vec2 uv;

void main() {
    gl_Position = transform * vec4(position, 1.0);
    uv = textureCoordinate;
}
