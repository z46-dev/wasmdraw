package command

import "testing"

func TestExecutorProtocolOpcodes(t *testing.T) {
	if ClearRect != 1 || StrokePath != 34 || SelectTarget != 35 || DrawImage != 36 || Reset != 61 || FillPathRule != 63 || PutImageData != 66 {
		t.Fatalf("opcode values changed; update ctx2d/executor.js with the binary protocol")
	}
}
