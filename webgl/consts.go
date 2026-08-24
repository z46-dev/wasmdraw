//go:build js && wasm

package webgl

const (
	DepthBufferBit   Bitfield = 0x00000100
	StencilBufferBit Bitfield = 0x00000400
	ColorBufferBit   Bitfield = 0x00004000
)

const (
	Points                Enum = 0x0000
	Lines                 Enum = 0x0001
	LineLoop              Enum = 0x0002
	LineStrip             Enum = 0x0003
	Triangles             Enum = 0x0004
	TriangleStrip         Enum = 0x0005
	TriangleFan           Enum = 0x0006
	Zero                  Enum = 0
	One                   Enum = 1
	SrcColor              Enum = 0x0300
	OneMinusSrcColor      Enum = 0x0301
	SrcAlpha              Enum = 0x0302
	OneMinusSrcAlpha      Enum = 0x0303
	DstAlpha              Enum = 0x0304
	OneMinusDstAlpha      Enum = 0x0305
	DstColor              Enum = 0x0306
	OneMinusDstColor      Enum = 0x0307
	SrcAlphaSaturate      Enum = 0x0308
	FuncAdd               Enum = 0x8006
	FuncSubtract          Enum = 0x800A
	FuncReverseSubtract   Enum = 0x800B
	ConstantColor         Enum = 0x8001
	OneMinusConstantColor Enum = 0x8002
	ConstantAlpha         Enum = 0x8003
	OneMinusConstantAlpha Enum = 0x8004
)

const (
	ArrayBuffer               Enum = 0x8892
	ElementArrayBuffer        Enum = 0x8893
	ArrayBufferBinding        Enum = 0x8894
	ElementArrayBufferBinding Enum = 0x8895
	StreamDraw                Enum = 0x88E0
	StaticDraw                Enum = 0x88E4
	DynamicDraw               Enum = 0x88E8
	BufferSize                Enum = 0x8764
	BufferUsage               Enum = 0x8765
)

const (
	Front                 Enum = 0x0404
	Back                  Enum = 0x0405
	FrontAndBack          Enum = 0x0408
	CullFace              Enum = 0x0B44
	Blend                 Enum = 0x0BE2
	Dither                Enum = 0x0BD0
	StencilTest           Enum = 0x0B90
	DepthTest             Enum = 0x0B71
	ScissorTest           Enum = 0x0C11
	PolygonOffsetFill     Enum = 0x8037
	SampleAlphaToCoverage Enum = 0x809E
	SampleCoverage        Enum = 0x80A0
	CW                    Enum = 0x0900
	CCW                   Enum = 0x0901
)

const (
	Never    Enum = 0x0200
	Less     Enum = 0x0201
	Equal    Enum = 0x0202
	LEqual   Enum = 0x0203
	Greater  Enum = 0x0204
	NotEqual Enum = 0x0205
	GEqual   Enum = 0x0206
	Always   Enum = 0x0207
	Keep     Enum = 0x1E00
	Replace  Enum = 0x1E01
	Incr     Enum = 0x1E02
	Decr     Enum = 0x1E03
	Invert   Enum = 0x150A
	IncrWrap Enum = 0x8507
	DecrWrap Enum = 0x8508
)

const (
	Byte          Enum = 0x1400
	UnsignedByte  Enum = 0x1401
	Short         Enum = 0x1402
	UnsignedShort Enum = 0x1403
	Int           Enum = 0x1404
	UnsignedInt   Enum = 0x1405
	Float         Enum = 0x1406
)

const (
	FragmentShader   Enum = 0x8B30
	VertexShader     Enum = 0x8B31
	CompileStatus    Enum = 0x8B81
	DeleteStatus     Enum = 0x8B80
	LinkStatus       Enum = 0x8B82
	ValidateStatus   Enum = 0x8B83
	AttachedShaders  Enum = 0x8B85
	ActiveUniforms   Enum = 0x8B86
	ActiveAttributes Enum = 0x8B89
)

const (
	Texture2D               Enum = 0x0DE1
	TextureCubeMap          Enum = 0x8513
	TextureCubeMapPositiveX Enum = 0x8515
	TextureCubeMapNegativeX Enum = 0x8516
	TextureCubeMapPositiveY Enum = 0x8517
	TextureCubeMapNegativeY Enum = 0x8518
	TextureCubeMapPositiveZ Enum = 0x8519
	TextureCubeMapNegativeZ Enum = 0x851A
	TextureMagFilter        Enum = 0x2800
	TextureMinFilter        Enum = 0x2801
	TextureWrapS            Enum = 0x2802
	TextureWrapT            Enum = 0x2803
	Nearest                 Enum = 0x2600
	Linear                  Enum = 0x2601
	NearestMipmapNearest    Enum = 0x2700
	LinearMipmapNearest     Enum = 0x2701
	NearestMipmapLinear     Enum = 0x2702
	LinearMipmapLinear      Enum = 0x2703
	Repeat                  Enum = 0x2901
	ClampToEdge             Enum = 0x812F
	MirroredRepeat          Enum = 0x8370
	RGBA                    Enum = 0x1908
	RGB                     Enum = 0x1907
	Alpha                   Enum = 0x1906
	Luminance               Enum = 0x1909
	LuminanceAlpha          Enum = 0x190A
	Texture0                Enum = 0x84C0
)

func TextureUnit(index int) (unit Enum) {
	unit = Texture0 + index
	return
}

const (
	FramebufferTarget      Enum = 0x8D40
	RenderbufferTarget     Enum = 0x8D41
	ColorAttachment0       Enum = 0x8CE0
	DepthAttachment        Enum = 0x8D00
	StencilAttachment      Enum = 0x8D20
	DepthStencilAttachment Enum = 0x821A
	FramebufferComplete    Enum = 0x8CD5
	RGBA4                  Enum = 0x8056
	RGB5A1                 Enum = 0x8057
	RGB565                 Enum = 0x8D62
	DepthComponent16       Enum = 0x81A5
	StencilIndex8          Enum = 0x8D48
	DepthStencil           Enum = 0x84F9
)

const (
	NoError                Enum = 0
	InvalidEnum            Enum = 0x0500
	InvalidValue           Enum = 0x0501
	InvalidOperation       Enum = 0x0502
	OutOfMemory            Enum = 0x0505
	ContextLostWebGL       Enum = 0x9242
	Vendor                 Enum = 0x1F00
	Renderer               Enum = 0x1F01
	Version                Enum = 0x1F02
	ShadingLanguageVersion Enum = 0x8B8C
)

const (
	BlendEquationRGB              Enum = 0x8009
	BlendEquationAlpha            Enum = 0x883D
	BlendDstRGB                   Enum = 0x80C8
	BlendSrcRGB                   Enum = 0x80C9
	BlendDstAlpha                 Enum = 0x80CA
	BlendSrcAlpha                 Enum = 0x80CB
	LineWidthValue                Enum = 0x0B21
	AliasedPointSizeRange         Enum = 0x846D
	AliasedLineWidthRange         Enum = 0x846E
	CullFaceMode                  Enum = 0x0B45
	FrontFaceMode                 Enum = 0x0B46
	DepthRangeValue               Enum = 0x0B70
	DepthWriteMask                Enum = 0x0B72
	DepthClearValue               Enum = 0x0B73
	DepthFuncValue                Enum = 0x0B74
	StencilClearValue             Enum = 0x0B91
	StencilFuncValue              Enum = 0x0B92
	StencilFail                   Enum = 0x0B94
	StencilPassDepthFail          Enum = 0x0B95
	StencilPassDepthPass          Enum = 0x0B96
	StencilRef                    Enum = 0x0B97
	StencilValueMask              Enum = 0x0B93
	StencilWriteMask              Enum = 0x0B98
	StencilBackFunc               Enum = 0x8800
	StencilBackFail               Enum = 0x8801
	StencilBackPassDepthFail      Enum = 0x8802
	StencilBackPassDepthPass      Enum = 0x8803
	StencilBackRef                Enum = 0x8CA3
	StencilBackValueMask          Enum = 0x8CA4
	StencilBackWriteMask          Enum = 0x8CA5
	ViewportValue                 Enum = 0x0BA2
	ScissorBox                    Enum = 0x0C10
	ColorClearValue               Enum = 0x0C22
	ColorWriteMask                Enum = 0x0C23
	UnpackAlignment               Enum = 0x0CF5
	PackAlignment                 Enum = 0x0D05
	MaxTextureSize                Enum = 0x0D33
	MaxViewportDims               Enum = 0x0D3A
	SubpixelBits                  Enum = 0x0D50
	RedBits                       Enum = 0x0D52
	GreenBits                     Enum = 0x0D53
	BlueBits                      Enum = 0x0D54
	AlphaBits                     Enum = 0x0D55
	DepthBits                     Enum = 0x0D56
	StencilBits                   Enum = 0x0D57
	PolygonOffsetUnits            Enum = 0x2A00
	PolygonOffsetFactor           Enum = 0x8038
	SampleBuffers                 Enum = 0x80A8
	Samples                       Enum = 0x80A9
	SampleCoverageValue           Enum = 0x80AA
	SampleCoverageInvert          Enum = 0x80AB
	CompressedTextureFormats      Enum = 0x86A3
	ImplementationColorReadType   Enum = 0x8B9A
	ImplementationColorReadFormat Enum = 0x8B9B
)

const (
	CurrentProgram                 Enum = 0x8B8D
	ShaderType                     Enum = 0x8B4F
	ShaderCompiler                 Enum = 0x8DFA
	LowFloat                       Enum = 0x8DF0
	MediumFloat                    Enum = 0x8DF1
	HighFloat                      Enum = 0x8DF2
	LowInt                         Enum = 0x8DF3
	MediumInt                      Enum = 0x8DF4
	HighInt                        Enum = 0x8DF5
	MaxVertexAttribs               Enum = 0x8869
	MaxVertexUniformVectors        Enum = 0x8DFB
	MaxVaryingVectors              Enum = 0x8DFC
	MaxCombinedTextureImageUnits   Enum = 0x8B4D
	MaxVertexTextureImageUnits     Enum = 0x8B4C
	MaxTextureImageUnits           Enum = 0x8872
	MaxFragmentUniformVectors      Enum = 0x8DFD
	VertexAttribArrayEnabled       Enum = 0x8622
	VertexAttribArraySize          Enum = 0x8623
	VertexAttribArrayStride        Enum = 0x8624
	VertexAttribArrayType          Enum = 0x8625
	CurrentVertexAttrib            Enum = 0x8626
	VertexAttribArrayNormalized    Enum = 0x886A
	VertexAttribArrayPointer       Enum = 0x8645
	VertexAttribArrayBufferBinding Enum = 0x889F
)

const (
	TextureBinding2D                Enum = 0x8069
	TextureBindingCubeMap           Enum = 0x8514
	ActiveTextureValue              Enum = 0x84E0
	MaxCubeMapTextureSize           Enum = 0x851C
	UnpackFlipYWebGL                Enum = 0x9240
	UnpackPremultiplyAlphaWebGL     Enum = 0x9241
	UnpackColorspaceConversionWebGL Enum = 0x9243
	BrowserDefaultWebGL             Enum = 0x9244
	DontCare                        Enum = 0x1100
	Fastest                         Enum = 0x1101
	Nicest                          Enum = 0x1102
	GenerateMipmapHint              Enum = 0x8192
)

const (
	FramebufferBinding                      Enum = 0x8CA6
	RenderbufferBinding                     Enum = 0x8CA7
	FramebufferIncompleteAttachment         Enum = 0x8CD6
	FramebufferIncompleteMissingAttachment  Enum = 0x8CD7
	FramebufferIncompleteDimensions         Enum = 0x8CD9
	FramebufferUnsupported                  Enum = 0x8CDD
	FramebufferAttachmentObjectType         Enum = 0x8CD0
	FramebufferAttachmentObjectName         Enum = 0x8CD1
	FramebufferAttachmentTextureLevel       Enum = 0x8CD2
	FramebufferAttachmentTextureCubeMapFace Enum = 0x8CD3
	RenderbufferWidth                       Enum = 0x8D42
	RenderbufferHeight                      Enum = 0x8D43
	RenderbufferInternalFormat              Enum = 0x8D44
	RenderbufferRedSize                     Enum = 0x8D50
	RenderbufferGreenSize                   Enum = 0x8D51
	RenderbufferBlueSize                    Enum = 0x8D52
	RenderbufferAlphaSize                   Enum = 0x8D53
	RenderbufferDepthSize                   Enum = 0x8D54
	RenderbufferStencilSize                 Enum = 0x8D55
)
