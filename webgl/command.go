//go:build js && wasm

package webgl

import command "github.com/z46-dev/wasmdraw/internal/command"

const (
	opActiveTexture command.Op = iota + 1
	opBindBuffer
	opBindTexture
	opUseProgram
	opClear
	opClearColor
	opClearDepth
	opClearStencil
	opColorMask
	opEnable
	opDisable
	opViewport
	opScissor
	opDrawArrays
	opDrawElements
	opUniform1f
	opUniform2f
	opUniform3f
	opUniform4f
	opUniform1i
	opUniform2i
	opUniform3i
	opUniform4i
	opUniformMatrix2fv
	opUniformMatrix3fv
	opUniformMatrix4fv
	opBlendColor
	opBlendEquation
	opBlendEquationSeparate
	opBlendFunc
	opBlendFuncSeparate
	opCullFace
	opDepthFunc
	opDepthMask
	opDepthRange
	opFrontFace
	opHint
	opLineWidth
	opPixelStorei
	opPolygonOffset
	opSampleCoverage
	opStencilFunc
	opStencilFuncSeparate
	opStencilMask
	opStencilMaskSeparate
	opStencilOp
	opStencilOpSeparate
	opEnableVertexAttribArray
	opDisableVertexAttribArray
	opVertexAttribPointer
	opVertexAttrib1f
	opVertexAttrib2f
	opVertexAttrib3f
	opVertexAttrib4f
	opTexParameteri
	opTexParameterf
	opGenerateMipmap
	opBindFramebuffer
	opBindRenderbuffer
	opFramebufferRenderbuffer
	opFramebufferTexture2D
	opRenderbufferStorage
	opUniform1fv
	opUniform2fv
	opUniform3fv
	opUniform4fv
	opUniform1iv
	opUniform2iv
	opUniform3iv
	opUniform4iv
)

func resourceID(id uint32) uint32 {
	return id
}
