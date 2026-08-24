package command

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExecutorProtocolOpcodes(t *testing.T) {
	assert.EqualValues(t, ClearRect, 1)
	assert.EqualValues(t, StrokePath, 34)
	assert.EqualValues(t, SelectTarget, 35)
	assert.EqualValues(t, DrawImage, 36)
	assert.EqualValues(t, Reset, 61)
	assert.EqualValues(t, FillPathRule, 63)
	assert.EqualValues(t, PutImageData, 66)
}
