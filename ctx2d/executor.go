//go:build js && wasm

package ctx2d

import (
	_ "embed"
	"syscall/js"
)

//go:embed executor.js
var executorSource string

var sharedExecutor js.Value

// getExecutor builds one shared JavaScript registry and command interpreter.
func getExecutor() (executor js.Value) {
	if sharedExecutor.IsUndefined() {
		sharedExecutor = js.Global().Get("Function").New(executorSource).Invoke()
	}

	executor = sharedExecutor
	return
}
