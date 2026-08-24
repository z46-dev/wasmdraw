//go:build js && wasm

package webgl

import (
	_ "embed"
	"syscall/js"
)

//go:embed executor.js
var executorSource string

// newExecutor creates a command interpreter scoped to one WebGL context.
func newExecutor(context js.Value) (executor js.Value) {
	executor = js.Global().Get("Function").New("context", executorSource).Invoke(context)
	return
}
