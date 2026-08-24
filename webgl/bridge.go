//go:build js && wasm

package webgl

import "syscall/js"

// Bridge exposes shared low-level context machinery to renderer packages.
// It is not a rendering API; WebGL and WebGL2 keep their public methods on
// their respective Context types.
type Bridge struct {
	context *Context
}

// NewBridge creates a low-level bridge over an existing context.
func NewBridge(context *Context) (bridge *Bridge) {
	bridge = &Bridge{context: context}
	return
}

// Call submits queued commands and invokes a context method directly.
func (b *Bridge) Call(method string, arguments ...any) (result js.Value) {
	result = b.context.call(method, arguments...)
	return
}

// Direct invokes a context method without submitting the command buffer.
func (b *Bridge) Direct(method string, arguments ...any) (result js.Value) {
	result = b.context.value.Call(method, arguments...)
	return
}

// RecordU32 appends a fixed-width command while a frame is recording.
func (b *Bridge) RecordU32(operation byte, values ...uint32) (recorded bool) {
	recorded = b.context.recordU32(operation, values...)
	return
}

// RegisterResource assigns an executor ID to a browser-owned object.
func (b *Bridge) RegisterResource(value js.Value) (id uint32) {
	id = b.context.registerResource(value)
	return
}

// DeleteResource removes a browser-owned object from the executor registry.
func (b *Bridge) DeleteResource(id uint32) {
	b.context.executor.Call("deleteResource", id)
}

// Bytes creates a Uint8Array view for a Go byte slice.
func (b *Bridge) Bytes(values []byte) (result js.Value) {
	result = jsBytes(values)
	return
}

// Float32Array creates a Float32Array view for a Go slice.
func (b *Bridge) Float32Array(values []float32) (result js.Value) {
	result = float32Array(values)
	return
}

// Int32Array creates an Int32Array view for a Go slice.
func (b *Bridge) Int32Array(values []int32) (result js.Value) {
	result = int32Array(values)
	return
}

// Uint32Array creates a Uint32Array view for a Go slice.
func (b *Bridge) Uint32Array(values []uint32) (result js.Value) {
	result = uint32Array(values)
	return
}

// Value exposes the browser object wrapped by a shared WebGL resource.
func (b *Buffer) Value() (value js.Value)          { value = b.value; return }
func (f *Framebuffer) Value() (value js.Value)     { value = f.value; return }
func (p *Program) Value() (value js.Value)         { value = p.value; return }
func (r *Renderbuffer) Value() (value js.Value)    { value = r.value; return }
func (s *Shader) Value() (value js.Value)          { value = s.value; return }
func (t *Texture) Value() (value js.Value)         { value = t.value; return }
func (u *UniformLocation) Value() (value js.Value) { value = u.value; return }
