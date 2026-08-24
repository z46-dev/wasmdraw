//go:build js && wasm

package webgl2

import "github.com/z46-dev/wasmdraw/webgl"

const (
	ArrayBuffer        = webgl.ArrayBuffer
	ElementArrayBuffer = webgl.ElementArrayBuffer
	StaticDraw         = webgl.StaticDraw
	DynamicDraw        = webgl.DynamicDraw
	StreamDraw         = webgl.StreamDraw
	Float              = webgl.Float
	UnsignedByte       = webgl.UnsignedByte
	UnsignedShort      = webgl.UnsignedShort
	UnsignedInt        = webgl.UnsignedInt
	Triangles          = webgl.Triangles
	TriangleStrip      = webgl.TriangleStrip
	Points             = webgl.Points
	ColorBufferBit     = webgl.ColorBufferBit
	DepthBufferBit     = webgl.DepthBufferBit
	DepthTest          = webgl.DepthTest
	Blend              = webgl.Blend
	SrcAlpha           = webgl.SrcAlpha
	OneMinusSrcAlpha   = webgl.OneMinusSrcAlpha
	VertexShader       = webgl.VertexShader
	FragmentShader     = webgl.FragmentShader
)

const (
	ReadBufferTarget             Enum = 0x8CA8
	DrawBufferTarget             Enum = 0x8CA9
	CopyReadBuffer               Enum = 0x8F36
	CopyWriteBuffer              Enum = 0x8F37
	PixelPackBuffer              Enum = 0x88EB
	PixelUnpackBuffer            Enum = 0x88EC
	TransformFeedbackBuffer      Enum = 0x8C8E
	UniformBuffer                Enum = 0x8A11
	VertexArrayBinding           Enum = 0x85B5
	TransformFeedbackTarget      Enum = 0x8E22
	TransformFeedbackBinding     Enum = 0x8E25
	TransformFeedbackActive      Enum = 0x8E24
	TransformFeedbackPaused      Enum = 0x8E23
	RasterizerDiscard            Enum = 0x8C89
	InterleavedAttribs           Enum = 0x8C8C
	SeparateAttribs              Enum = 0x8C8D
	MaxTransformFeedbackBuffers  Enum = 0x8E70
	MaxUniformBufferBindings     Enum = 0x8A2F
	UniformBufferOffsetAlignment Enum = 0x8A34
)

const (
	Texture3D             Enum = 0x806F
	Texture2DArray        Enum = 0x8C1A
	TextureBinding3D      Enum = 0x806A
	TextureBinding2DArray Enum = 0x8C1D
	Max3DTextureSize      Enum = 0x8073
	MaxArrayTextureLayers Enum = 0x88FF
	HalfFloat             Enum = 0x140B
	Red                   Enum = 0x1903
	RG                    Enum = 0x8227
	RedInteger            Enum = 0x8D94
	RGInteger             Enum = 0x8228
	RGBInteger            Enum = 0x8D98
	RGBAInteger           Enum = 0x8D99
	R8                    Enum = 0x8229
	RG8                   Enum = 0x822B
	RGB8                  Enum = 0x8051
	RGBA8                 Enum = 0x8058
	R16F                  Enum = 0x822D
	RG16F                 Enum = 0x822F
	RGBA16F               Enum = 0x881A
	R32F                  Enum = 0x822E
	RG32F                 Enum = 0x8230
	RGBA32F               Enum = 0x8814
)

const (
	ColorAttachment1             Enum = 0x8CE1
	ColorAttachment2             Enum = 0x8CE2
	ColorAttachment3             Enum = 0x8CE3
	ReadFramebuffer              Enum = 0x8CA8
	DrawFramebuffer              Enum = 0x8CA9
	MaxColorAttachments          Enum = 0x8CDF
	MaxDrawBuffers               Enum = 0x8824
	AnySamplesPassed             Enum = 0x8C2F
	AnySamplesPassedConservative Enum = 0x8D6A
	QueryResult                  Enum = 0x8866
	QueryResultAvailable         Enum = 0x8867
)

const (
	SyncGPUCommandsComplete Enum     = 0x9117
	AlreadySignaled         Enum     = 0x911A
	TimeoutExpired          Enum     = 0x911B
	ConditionSatisfied      Enum     = 0x911C
	WaitFailed              Enum     = 0x911D
	SyncFlushCommandsBit    Bitfield = 0x00000001
	InvalidIndex            uint32   = 0xFFFFFFFF
)
