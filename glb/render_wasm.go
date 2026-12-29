//go:build js && wasm

package glb

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"reflect"
	"strings"

	"github.com/qmuntal/gltf"
	"github.com/z46-dev/wasmdraw/shaders"
	"github.com/z46-dev/wasmdraw/webgl"
)

type gpuPrimitive struct {
	positions       []float32
	normals         []float32
	tangents        []float32
	colors          []float32
	texcoords       []float32
	texcoordData    map[int][]float32
	jointIDs        [][4]uint16
	weights         [][4]float32
	morphs          []morphTarget
	indices16       []uint16
	indices32       []uint32
	position        *webgl.Buffer
	normal          *webgl.Buffer
	tangent         *webgl.Buffer
	color           *webgl.Buffer
	texcoord        *webgl.Buffer
	texcoordBuffers map[int]*webgl.Buffer
	indices         *webgl.Buffer
	count           int
	mode            webgl.Enum
	material        int
}

type morphTarget struct {
	positions []float32
	normals   []float32
}

// Renderer draws a glTF scene with the WebGL 1 API, which is also available on WebGL 2 contexts.
type Renderer struct {
	context           *webgl.Context
	model             *Model
	program           *webgl.Program
	viewProjection    *webgl.UniformLocation
	modelMatrix       *webgl.UniformLocation
	baseColor         *webgl.UniformLocation
	baseTexture       *webgl.UniformLocation
	metalRoughTexture *webgl.UniformLocation
	normalTexture     *webgl.UniformLocation
	occlusionTexture  *webgl.UniformLocation
	emissiveTexture   *webgl.UniformLocation
	useTexture        *webgl.UniformLocation
	useMetalRough     *webgl.UniformLocation
	useNormal         *webgl.UniformLocation
	useOcclusion      *webgl.UniformLocation
	useEmissive       *webgl.UniformLocation
	metallic          *webgl.UniformLocation
	roughness         *webgl.UniformLocation
	normalScale       *webgl.UniformLocation
	occlusionStrength *webgl.UniformLocation
	emissive          *webgl.UniformLocation
	alphaMode         *webgl.UniformLocation
	alphaCutoff       *webgl.UniformLocation
	doubleSided       *webgl.UniformLocation
	uvOffsetScale     *webgl.UniformLocation
	uvRotation        *webgl.UniformLocation
	texture           []*webgl.Texture
	primitives        map[int]*gpuPrimitive
	transforms        []Transform
	worldMatrices     [][16]float32
	animation         int
}

// NewRenderer builds GPU resources for a model using a WebGL context.
func NewRenderer(context *webgl.Context, model *Model) (renderer *Renderer, err error) {
	if context == nil || model == nil {
		err = fmt.Errorf("glb: renderer requires a WebGL context and a loaded model")
		return
	}

	renderer = &Renderer{context: context, model: model, primitives: make(map[int]*gpuPrimitive), animation: -1}
	if context.Version() == 1 {
		for _, mesh := range model.document.Meshes {
			for _, primitive := range mesh.Primitives {
				if primitive.Indices == nil {
					continue
				}

				if *primitive.Indices < 0 || *primitive.Indices >= len(model.document.Accessors) {
					err = fmt.Errorf("glb: primitive index accessor %d is out of range", *primitive.Indices)
					return
				}

				if model.document.Accessors[*primitive.Indices].ComponentType == gltf.ComponentUint {
					if _, ok := context.GetExtension("OES_element_index_uint"); !ok {
						err = fmt.Errorf("glb: 32-bit indices require OES_element_index_uint on WebGL 1")
						return
					}
				}
			}
		}
	}

	var vertexShader, fragmentShader *webgl.Shader
	if vertexShader, err = context.CompileShader(webgl.VertexShader, shaders.GLBVertex); err != nil {
		return
	}

	if fragmentShader, err = context.CompileShader(webgl.FragmentShader, shaders.GLBFragment); err != nil {
		return
	}

	if renderer.program, err = context.LinkProgram(vertexShader, fragmentShader); err != nil {
		return
	}

	context.DeleteShader(vertexShader)
	context.DeleteShader(fragmentShader)
	renderer.viewProjection = context.GetUniformLocation(renderer.program, "u_viewProjection")
	renderer.modelMatrix = context.GetUniformLocation(renderer.program, "u_model")
	renderer.baseColor = context.GetUniformLocation(renderer.program, "u_baseColor")
	renderer.baseTexture = context.GetUniformLocation(renderer.program, "u_baseTexture")
	renderer.metalRoughTexture = context.GetUniformLocation(renderer.program, "u_metalRoughTexture")
	renderer.normalTexture = context.GetUniformLocation(renderer.program, "u_normalTexture")
	renderer.occlusionTexture = context.GetUniformLocation(renderer.program, "u_occlusionTexture")
	renderer.emissiveTexture = context.GetUniformLocation(renderer.program, "u_emissiveTexture")
	renderer.useTexture = context.GetUniformLocation(renderer.program, "u_useTexture")
	renderer.useMetalRough = context.GetUniformLocation(renderer.program, "u_useMetalRough")
	renderer.useNormal = context.GetUniformLocation(renderer.program, "u_useNormal")
	renderer.useOcclusion = context.GetUniformLocation(renderer.program, "u_useOcclusion")
	renderer.useEmissive = context.GetUniformLocation(renderer.program, "u_useEmissive")
	renderer.metallic = context.GetUniformLocation(renderer.program, "u_metallic")
	renderer.roughness = context.GetUniformLocation(renderer.program, "u_roughness")
	renderer.normalScale = context.GetUniformLocation(renderer.program, "u_normalScale")
	renderer.occlusionStrength = context.GetUniformLocation(renderer.program, "u_occlusionStrength")
	renderer.emissive = context.GetUniformLocation(renderer.program, "u_emissive")
	renderer.alphaMode = context.GetUniformLocation(renderer.program, "u_alphaMode")
	renderer.alphaCutoff = context.GetUniformLocation(renderer.program, "u_alphaCutoff")
	renderer.doubleSided = context.GetUniformLocation(renderer.program, "u_doubleSided")
	renderer.uvOffsetScale = context.GetUniformLocation(renderer.program, "u_uvOffsetScale")
	renderer.uvRotation = context.GetUniformLocation(renderer.program, "u_uvRotation")
	renderer.transforms = defaultTransforms(model.document)
	return
}

// SetAnimation selects a clip; pass -1 to disable animation playback.
func (r *Renderer) SetAnimation(index int) (renderer *Renderer, err error) {
	if index < -1 || index >= len(r.model.document.Animations) {
		err = fmt.Errorf("glb: animation index %d is out of range", index)
		return
	}

	r.animation = index
	if index == -1 {
		r.transforms = defaultTransforms(r.model.document)
	}

	renderer = r
	return
}

// AnimationCount returns the number of clips available for playback.
func (r *Renderer) AnimationCount() (count int) {
	count = r.model.AnimationCount()
	return
}

// AnimationDuration returns the selected clip's duration in seconds.
func (r *Renderer) AnimationDuration(index int) (duration float32, err error) {
	duration, err = r.model.AnimationDuration(index)
	return
}

// Update samples the selected animation at seconds.
func (r *Renderer) Update(seconds float32) (err error) {
	if r.animation >= 0 {
		if r.transforms, err = r.model.SampleAnimation(r.animation, seconds); err != nil {
			return
		}
	}

	return
}

// Draw renders the default glTF scene using a column-major view-projection matrix.
func (r *Renderer) Draw(viewProjection [16]float32) {
	var (
		c     *webgl.Context = r.context
		roots []int          = r.sceneRoots()
	)

	if len(roots) == 0 {
		return
	}

	var (
		cullFaceEnabled   bool = c.IsEnabled(webgl.CullFace)
		blendEnabled      bool = c.IsEnabled(webgl.Blend)
		depthTestEnabled  bool = c.IsEnabled(webgl.DepthTest)
		depthWriteEnabled bool = c.GetBool(webgl.DepthWriteMask)
	)

	c.UseProgram(r.program)
	c.Enable(webgl.DepthTest)
	c.Enable(webgl.CullFace)
	c.UniformMatrix4fv(r.viewProjection, false, viewProjection[:])

	if len(r.texture) == 0 {
		r.loadTextures()
	}

	var identity [16]float32 = identityMatrix()
	r.worldMatrices = make([][16]float32, len(r.model.document.Nodes))
	for _, nodeIndex := range roots {
		r.updateWorld(nodeIndex, identity)
	}

	for _, nodeIndex := range roots {
		r.drawNode(nodeIndex)
	}

	if cullFaceEnabled {
		c.Enable(webgl.CullFace)
	} else {
		c.Disable(webgl.CullFace)
	}

	if blendEnabled {
		c.Enable(webgl.Blend)
	} else {
		c.Disable(webgl.Blend)
	}

	if depthTestEnabled {
		c.Enable(webgl.DepthTest)
	} else {
		c.Disable(webgl.DepthTest)
	}

	c.DepthMask(depthWriteEnabled).ActiveTexture(webgl.Texture0)
}

func (r *Renderer) sceneRoots() (roots []int) {
	if len(r.model.document.Scenes) > 0 {
		var sceneIndex int
		if r.model.document.Scene != nil {
			sceneIndex = *r.model.document.Scene
		}

		if sceneIndex >= 0 && sceneIndex < len(r.model.document.Scenes) {
			roots = append(roots, r.model.document.Scenes[sceneIndex].Nodes...)
		}

		return
	}

	var childNodes map[int]bool = make(map[int]bool)
	for _, node := range r.model.document.Nodes {
		for _, child := range node.Children {
			childNodes[child] = true
		}
	}

	for nodeIndex := range r.model.document.Nodes {
		if !childNodes[nodeIndex] {
			roots = append(roots, nodeIndex)
		}
	}

	return
}

// Dispose releases GPU objects owned by this renderer.
func (r *Renderer) Dispose() {
	for _, primitive := range r.primitives {
		r.context.DeleteBuffer(primitive.position)
		r.context.DeleteBuffer(primitive.normal)
		r.context.DeleteBuffer(primitive.tangent)
		r.context.DeleteBuffer(primitive.color)
		for _, buffer := range primitive.texcoordBuffers {
			r.context.DeleteBuffer(buffer)
		}

		if primitive.indices != nil {
			r.context.DeleteBuffer(primitive.indices)
		}
	}

	for _, texture := range r.texture {
		r.context.DeleteTexture(texture)
	}

	r.context.DeleteProgram(r.program)
}

func (r *Renderer) updateWorld(index int, parent [16]float32) {
	if index < 0 || index >= len(r.model.document.Nodes) {
		return
	}

	var (
		node  *gltf.Node  = r.model.document.Nodes[index]
		local [16]float32 = nodeMatrix(node, r.transforms[index])
		world [16]float32 = multiply(parent, local)
	)

	r.worldMatrices[index] = world
	for _, child := range node.Children {
		r.updateWorld(child, world)
	}
}

func (r *Renderer) drawNode(index int) {
	if index < 0 || index >= len(r.model.document.Nodes) {
		return
	}

	var (
		node  *gltf.Node  = r.model.document.Nodes[index]
		world [16]float32 = r.worldMatrices[index]
	)

	if node.Mesh != nil && *node.Mesh >= 0 && *node.Mesh < len(r.model.document.Meshes) {
		for primitiveIndex, primitive := range r.model.document.Meshes[*node.Mesh].Primitives {
			var gpu *gpuPrimitive = r.primitives[*node.Mesh*10000+primitiveIndex]
			if gpu == nil {
				gpu = r.createPrimitive(primitive)
				r.primitives[*node.Mesh*10000+primitiveIndex] = gpu
			}

			r.drawPrimitive(gpu, world, index)
		}
	}

	for _, child := range node.Children {
		r.drawNode(child)
	}
}

func (r *Renderer) createPrimitive(primitive *gltf.Primitive) (gpu *gpuPrimitive) {
	gpu = &gpuPrimitive{material: -1, mode: webgl.Triangles}
	if primitive.Material != nil {
		gpu.material = *primitive.Material
	}

	switch primitive.Mode {
	case 0:
		gpu.mode = webgl.Triangles
	case 1:
		gpu.mode = webgl.Points
	case 2:
		gpu.mode = webgl.Lines
	case 3:
		gpu.mode = webgl.LineLoop
	case 4:
		gpu.mode = webgl.LineStrip
	case 5:
		gpu.mode = webgl.TriangleStrip
	case 6:
		gpu.mode = webgl.TriangleFan
	}

	var (
		values []float32
		err    error
	)

	if values, err = r.readAttribute(attributeIndex(primitive.Attributes, "POSITION")); err == nil {
		gpu.positions = values
	}

	if values, err = r.readAttribute(attributeIndex(primitive.Attributes, "NORMAL")); err == nil {
		gpu.normals = values
	}

	if values, err = r.readAttribute(attributeIndex(primitive.Attributes, "TANGENT")); err == nil {
		gpu.tangents = values
	}

	if values, err = r.readAttribute(attributeIndex(primitive.Attributes, "COLOR_0")); err == nil {
		gpu.colors = values
	}

	gpu.texcoordData = make(map[int][]float32)
	gpu.texcoordBuffers = make(map[int]*webgl.Buffer)
	for semantic, accessor := range primitive.Attributes {
		if !strings.HasPrefix(semantic, "TEXCOORD_") {
			continue
		}

		var set int
		if _, err = fmt.Sscanf(semantic, "TEXCOORD_%d", &set); err != nil {
			continue
		}

		if values, err = r.readAttribute(accessor); err == nil {
			gpu.texcoordData[set] = values
		}
	}

	gpu.texcoords = gpu.texcoordData[0]
	gpu.count = len(gpu.positions) / 3

	if len(gpu.normals) == 0 {
		gpu.normals = make([]float32, gpu.count*3)
		for vertex := range gpu.count {
			gpu.normals[vertex*3+2] = 1
		}
	}

	if len(gpu.tangents) == 0 {
		gpu.tangents = make([]float32, gpu.count*4)
		for vertex := range gpu.count {
			gpu.tangents[vertex*4], gpu.tangents[vertex*4+3] = 1, 1
		}
	}

	if len(gpu.colors) == gpu.count*3 {
		var colors []float32 = make([]float32, gpu.count*4)
		for vertex := range gpu.count {
			copy(colors[vertex*4:vertex*4+3], gpu.colors[vertex*3:vertex*3+3])
			colors[vertex*4+3] = 1
		}

		gpu.colors = colors
	}

	if len(gpu.colors) == 0 {
		gpu.colors = make([]float32, gpu.count*4)
		for vertex := range gpu.count {
			gpu.colors[vertex*4], gpu.colors[vertex*4+1], gpu.colors[vertex*4+2], gpu.colors[vertex*4+3] = 1, 1, 1, 1
		}
	}

	if len(gpu.texcoords) == 0 {
		gpu.texcoords = make([]float32, gpu.count*2)
		gpu.texcoordData[0] = gpu.texcoords
	}

	var values416 [][4]uint16
	if values416, err = r.readJointIDs(attributeIndex(primitive.Attributes, "JOINTS_0")); err == nil {
		gpu.jointIDs = values416
	}

	var values432 [][4]float32
	if values432, err = r.readWeights(attributeIndex(primitive.Attributes, "WEIGHTS_0")); err == nil {
		gpu.weights = values432
	}

	for _, target := range primitive.Targets {
		var morph morphTarget
		if values, err = r.readAttribute(attributeIndex(target, "POSITION")); err == nil {
			morph.positions = values
		}

		if values, err = r.readAttribute(attributeIndex(target, "NORMAL")); err == nil {
			morph.normals = values
		}

		gpu.morphs = append(gpu.morphs, morph)
	}

	var c *webgl.Context = r.context
	gpu.position = c.CreateBuffer()
	c.BindBuffer(webgl.ArrayBuffer, gpu.position).BufferDataFloat32(webgl.ArrayBuffer, gpu.positions, webgl.StaticDraw)
	if len(gpu.normals) > 0 {
		gpu.normal = c.CreateBuffer()
		c.BindBuffer(webgl.ArrayBuffer, gpu.normal).BufferDataFloat32(webgl.ArrayBuffer, gpu.normals, webgl.StaticDraw)
	}

	gpu.tangent = c.CreateBuffer()
	c.BindBuffer(webgl.ArrayBuffer, gpu.tangent).BufferDataFloat32(webgl.ArrayBuffer, gpu.tangents, webgl.StaticDraw)
	gpu.color = c.CreateBuffer()
	c.BindBuffer(webgl.ArrayBuffer, gpu.color).BufferDataFloat32(webgl.ArrayBuffer, gpu.colors, webgl.StaticDraw)
	for set, values := range gpu.texcoordData {
		gpu.texcoordBuffers[set] = c.CreateBuffer()
		c.BindBuffer(webgl.ArrayBuffer, gpu.texcoordBuffers[set]).BufferDataFloat32(webgl.ArrayBuffer, values, webgl.StaticDraw)
	}

	if primitive.Indices != nil {
		var (
			value any
			err   error
		)

		if value, err = r.model.accessor(*primitive.Indices); err == nil {
			switch indices := value.(type) {
			case []uint8:
				gpu.indices16 = make([]uint16, len(indices))
				for index, value := range indices {
					gpu.indices16[index] = uint16(value)
				}
			case []uint16:
				gpu.indices16 = indices
			case []uint32:
				gpu.indices32 = indices
			}

			gpu.count = len(gpu.indices16) + len(gpu.indices32)
			gpu.indices = c.CreateBuffer()
			c.BindBuffer(webgl.ElementArrayBuffer, gpu.indices)
			if len(gpu.indices32) > 0 {
				c.BufferDataUint32(webgl.ElementArrayBuffer, gpu.indices32, webgl.StaticDraw)
			} else {
				c.BufferDataUint16(webgl.ElementArrayBuffer, gpu.indices16, webgl.StaticDraw)
			}
		}
	}

	return
}

func attributeIndex(attributes gltf.PrimitiveAttributes, semantic string) (index int) {
	index = -1
	if value, ok := attributes[semantic]; ok {
		index = value
	}

	return
}

func (r *Renderer) drawPrimitive(primitive *gpuPrimitive, modelMatrix [16]float32, nodeIndex int) {
	var c *webgl.Context = r.context
	c.UniformMatrix4fv(r.modelMatrix, false, modelMatrix[:])

	var positions, normals []float32
	if len(primitive.jointIDs) > 0 || len(primitive.morphs) > 0 {
		positions, normals = r.deform(primitive, nodeIndex)
		c.BindBuffer(webgl.ArrayBuffer, primitive.position).BufferDataFloat32(webgl.ArrayBuffer, positions, webgl.DynamicDraw)
		if primitive.normal != nil {
			c.BindBuffer(webgl.ArrayBuffer, primitive.normal).BufferDataFloat32(webgl.ArrayBuffer, normals, webgl.DynamicDraw)
		}
	}

	var position int = c.GetAttribLocation(r.program, "a_position")
	c.BindBuffer(webgl.ArrayBuffer, primitive.position).EnableVertexAttribArray(uint32(position)).VertexAttribPointer(uint32(position), 3, webgl.Float, false, 0, 0)

	var normal int = c.GetAttribLocation(r.program, "a_normal")
	if primitive.normal != nil {
		c.BindBuffer(webgl.ArrayBuffer, primitive.normal).EnableVertexAttribArray(uint32(normal)).VertexAttribPointer(uint32(normal), 3, webgl.Float, false, 0, 0)
	}

	var (
		texcoord                                         int = c.GetAttribLocation(r.program, "a_texcoord")
		texcoordSet                                      int
		color                                            [4]float32 = [4]float32{1, 1, 1, 1}
		textureIndex                                     int        = -1
		metallicRoughnessTexture                         int        = -1
		normalTexture, occlusionTexture, emissiveTexture int        = -1, -1, -1
		metallicFactor, roughnessFactor                  float32    = 1, 1
		emissiveFactor                                   [3]float32
		normalScale, occlusionStrength                   float32 = 1, 1
		alpha                                            int
		alphaCutoff                                      float32 = 0.5
		doubleSided                                      bool
		uvOffsetScale                                    [4]float32 = [4]float32{0, 0, 1, 1}
		uvRotation                                       [2]float32 = [2]float32{0, 1}
	)

	if primitive.material >= 0 && primitive.material < len(r.model.document.Materials) {
		var (
			material *gltf.Material             = r.model.document.Materials[primitive.material]
			pbr      *gltf.PBRMetallicRoughness = material.PBRMetallicRoughness
		)

		if pbr != nil {
			var factor [4]float64 = pbr.BaseColorFactorOrDefault()
			for index := range color {
				color[index] = float32(factor[index])
			}

			if pbr.BaseColorTexture != nil {
				textureIndex = pbr.BaseColorTexture.Index
				texcoordSet = pbr.BaseColorTexture.TexCoord
				readTextureTransform(pbr.BaseColorTexture, &uvOffsetScale, &uvRotation, &texcoordSet)
			}

			metallicFactor = float32(pbr.MetallicFactorOrDefault())
			roughnessFactor = float32(pbr.RoughnessFactorOrDefault())
			if pbr.MetallicRoughnessTexture != nil {
				metallicRoughnessTexture = pbr.MetallicRoughnessTexture.Index
			}
		}

		if material.NormalTexture != nil && material.NormalTexture.Index != nil {
			normalTexture = *material.NormalTexture.Index
			normalScale = float32(material.NormalTexture.ScaleOrDefault())
		}

		if material.OcclusionTexture != nil && material.OcclusionTexture.Index != nil {
			occlusionTexture = *material.OcclusionTexture.Index
			occlusionStrength = float32(material.OcclusionTexture.StrengthOrDefault())
		}

		if material.EmissiveTexture != nil {
			emissiveTexture = material.EmissiveTexture.Index
		}

		for index, component := range material.EmissiveFactor {
			emissiveFactor[index] = float32(component)
		}

		switch material.AlphaMode {
		case gltf.AlphaMask:
			alpha = 1
			alphaCutoff = float32(material.AlphaCutoffOrDefault())
		case gltf.AlphaBlend:
			alpha = 2
		}

		doubleSided = material.DoubleSided
	}

	var buffer *webgl.Buffer
	if buffer = primitive.texcoordBuffers[texcoordSet]; buffer != nil {
		c.BindBuffer(webgl.ArrayBuffer, buffer).EnableVertexAttribArray(uint32(texcoord)).VertexAttribPointer(uint32(texcoord), 2, webgl.Float, false, 0, 0)
	}

	var tangent int = c.GetAttribLocation(r.program, "a_tangent")
	c.BindBuffer(webgl.ArrayBuffer, primitive.tangent).EnableVertexAttribArray(uint32(tangent)).VertexAttribPointer(uint32(tangent), 4, webgl.Float, false, 0, 0)

	var colorLocation int = c.GetAttribLocation(r.program, "a_color")
	c.BindBuffer(webgl.ArrayBuffer, primitive.color).EnableVertexAttribArray(uint32(colorLocation)).VertexAttribPointer(uint32(colorLocation), 4, webgl.Float, false, 0, 0)

	if doubleSided {
		c.Disable(webgl.CullFace)
	} else {
		c.Enable(webgl.CullFace)
	}

	if alpha == 2 {
		c.Enable(webgl.Blend).BlendFunc(webgl.SrcAlpha, webgl.OneMinusSrcAlpha).DepthMask(false)
	} else {
		c.Disable(webgl.Blend).DepthMask(true)
	}

	c.Uniform4fv(r.baseColor, color[:])
	c.Uniform1f(r.metallic, float64(metallicFactor))
	c.Uniform1f(r.roughness, float64(roughnessFactor))
	c.Uniform1f(r.normalScale, float64(normalScale))
	c.Uniform1f(r.occlusionStrength, float64(occlusionStrength))
	c.Uniform3fv(r.emissive, emissiveFactor[:])
	c.Uniform1i(r.alphaMode, alpha)
	c.Uniform1f(r.alphaCutoff, float64(alphaCutoff))

	if doubleSided {
		c.Uniform1i(r.doubleSided, 1)
	} else {
		c.Uniform1i(r.doubleSided, 0)
	}

	c.Uniform4fv(r.uvOffsetScale, uvOffsetScale[:])
	c.Uniform2fv(r.uvRotation, uvRotation[:])

	if textureIndex >= 0 && textureIndex < len(r.texture) && r.texture[textureIndex] != nil {
		c.ActiveTexture(webgl.Texture0).BindTexture(webgl.Texture2D, r.texture[textureIndex])
		c.Uniform1i(r.baseTexture, 0).Uniform1i(r.useTexture, 1)
	} else {
		c.Uniform1i(r.useTexture, 0)
	}

	if metallicRoughnessTexture >= 0 && metallicRoughnessTexture < len(r.texture) && r.texture[metallicRoughnessTexture] != nil {
		c.ActiveTexture(webgl.TextureUnit(1)).BindTexture(webgl.Texture2D, r.texture[metallicRoughnessTexture])
		c.Uniform1i(r.metalRoughTexture, 1).Uniform1i(r.useMetalRough, 1)
	} else {
		c.Uniform1i(r.useMetalRough, 0)
	}

	bindMaterialTexture(c, r.texture, normalTexture, webgl.TextureUnit(2), r.normalTexture, r.useNormal)
	bindMaterialTexture(c, r.texture, occlusionTexture, webgl.TextureUnit(3), r.occlusionTexture, r.useOcclusion)
	bindMaterialTexture(c, r.texture, emissiveTexture, webgl.TextureUnit(4), r.emissiveTexture, r.useEmissive)

	if primitive.indices != nil {
		c.BindBuffer(webgl.ElementArrayBuffer, primitive.indices)
		if len(primitive.indices32) > 0 {
			c.DrawElements(primitive.mode, primitive.count, webgl.UnsignedInt, 0)
		} else {
			c.DrawElements(primitive.mode, primitive.count, webgl.UnsignedShort, 0)
		}
	} else {
		c.DrawArrays(primitive.mode, 0, primitive.count)
	}

	c.DepthMask(true)
}

func bindMaterialTexture(context *webgl.Context, textures []*webgl.Texture, index int, unit webgl.Enum, sampler, enabled *webgl.UniformLocation) {
	if index >= 0 && index < len(textures) && textures[index] != nil {
		context.ActiveTexture(unit).BindTexture(webgl.Texture2D, textures[index])
		context.Uniform1i(sampler, int(unit-webgl.Texture0)).Uniform1i(enabled, 1)
	} else {
		context.Uniform1i(enabled, 0)
	}
}

func (r *Renderer) deform(primitive *gpuPrimitive, nodeIndex int) (positions, normals []float32) {
	positions = append([]float32(nil), primitive.positions...)
	normals = append([]float32(nil), primitive.normals...)

	var (
		node    *gltf.Node = r.model.document.Nodes[nodeIndex]
		weights []float32  = r.transforms[nodeIndex].Weights
	)

	if len(weights) == 0 && node.Mesh != nil && *node.Mesh >= 0 && *node.Mesh < len(r.model.document.Meshes) {
		weights = float32s(r.model.document.Meshes[*node.Mesh].Weights)
	}

	for targetIndex, morph := range primitive.morphs {
		if targetIndex >= len(weights) {
			break
		}

		for component, delta := range morph.positions {
			positions[component] += delta * weights[targetIndex]
		}

		for component, delta := range morph.normals {
			if component < len(normals) {
				normals[component] += delta * weights[targetIndex]
			}
		}
	}

	if node.Skin == nil || len(primitive.jointIDs) == 0 || *node.Skin < 0 || *node.Skin >= len(r.model.document.Skins) {
		return
	}

	var (
		skin        *gltf.Skin = r.model.document.Skins[*node.Skin]
		inverseMesh [16]float32
	)

	if !invert(r.worldMatrices[nodeIndex], &inverseMesh) {
		return
	}

	var inverseBind [][16]float32
	if skin.InverseBindMatrices != nil {
		if values, err := r.readMatrices(*skin.InverseBindMatrices); err == nil {
			inverseBind = values
		}
	}

	var jointMatrices [][16]float32 = make([][16]float32, len(skin.Joints))
	for jointIndex, jointNode := range skin.Joints {
		if jointNode < 0 || jointNode >= len(r.worldMatrices) {
			continue
		}

		var bind [16]float32 = identityMatrix()
		if jointIndex < len(inverseBind) {
			bind = inverseBind[jointIndex]
		}

		jointMatrices[jointIndex] = multiply(multiply(inverseMesh, r.worldMatrices[jointNode]), bind)
	}

	for vertex, ids := range primitive.jointIDs {
		var (
			source       [3]float32 = [3]float32{positions[vertex*3], positions[vertex*3+1], positions[vertex*3+2]}
			sourceNormal [3]float32
		)

		if len(normals) >= vertex*3+3 {
			sourceNormal = [3]float32{normals[vertex*3], normals[vertex*3+1], normals[vertex*3+2]}
		}

		var result, resultNormal [3]float32
		for influence, joint := range ids {
			if int(joint) >= len(jointMatrices) {
				continue
			}

			var weight float32
			if vertex < len(primitive.weights) {
				weight = primitive.weights[vertex][influence]
			}

			var matrix [16]float32 = jointMatrices[joint]
			for axis := range 3 {
				result[axis] += (matrix[axis]*source[0] + matrix[4+axis]*source[1] + matrix[8+axis]*source[2] + matrix[12+axis]) * weight
				resultNormal[axis] += (matrix[axis]*sourceNormal[0] + matrix[4+axis]*sourceNormal[1] + matrix[8+axis]*sourceNormal[2]) * weight
			}
		}

		copy(positions[vertex*3:vertex*3+3], result[:])
		if len(normals) >= vertex*3+3 {
			normalize(&resultNormal)
			copy(normals[vertex*3:vertex*3+3], resultNormal[:])
		}
	}

	return
}

func (r *Renderer) readJointIDs(index int) (values [][4]uint16, err error) {
	if index < 0 {
		return
	}

	var value any
	if value, err = r.model.accessor(index); err != nil {
		return
	}

	var data reflect.Value = reflect.ValueOf(value)
	if data.Kind() != reflect.Slice {
		err = fmt.Errorf("glb: expected joint index vectors, got %T", value)
		return
	}

	values = make([][4]uint16, data.Len())
	for vertex := 0; vertex < data.Len(); vertex++ {
		var vector reflect.Value = data.Index(vertex)
		if vector.Kind() != reflect.Array && vector.Kind() != reflect.Slice {
			err = fmt.Errorf("glb: expected four joint indices per vertex")
			return
		}

		for component := 0; component < min(4, vector.Len()); component++ {
			values[vertex][component] = uint16(componentValue(vector.Index(component), &gltf.Accessor{}))
		}
	}

	return
}

func (r *Renderer) readWeights(index int) (values [][4]float32, err error) {
	if index < 0 {
		return
	}

	var data []float32
	if data, err = r.readAttribute(index); err != nil {
		return
	}

	if len(data)%4 != 0 {
		err = fmt.Errorf("glb: expected four joint weights per vertex")
		return
	}

	values = make([][4]float32, len(data)/4)
	for vertex := range values {
		copy(values[vertex][:], data[vertex*4:vertex*4+4])
	}

	return
}

func (r *Renderer) readMatrices(index int) (matrices [][16]float32, err error) {
	var value any
	if value, err = r.model.accessor(index); err != nil {
		return
	}

	if data, ok := value.([][4][4]float32); ok {
		matrices = make([][16]float32, len(data))
		for matrixIndex, matrix := range data {
			for row := 0; row < 4; row++ {
				for column := 0; column < 4; column++ {
					matrices[matrixIndex][column*4+row] = matrix[row][column]
				}
			}
		}
	}

	return
}

func normalize(vector *[3]float32) {
	var length float32 = float32(math.Sqrt(float64(vector[0]*vector[0] + vector[1]*vector[1] + vector[2]*vector[2])))
	if length > 0 {
		vector[0], vector[1], vector[2] = vector[0]/length, vector[1]/length, vector[2]/length
	}
}

func invert(matrix [16]float32, inverse *[16]float32) (valid bool) {
	var augmented [4][8]float64
	for row := range 4 {
		for column := range 4 {
			augmented[row][column] = float64(matrix[column*4+row])
		}

		augmented[row][row+4] = 1
	}

	for pivot := range 4 {
		var best int = pivot
		for row := pivot + 1; row < 4; row++ {
			if math.Abs(augmented[row][pivot]) > math.Abs(augmented[best][pivot]) {
				best = row
			}
		}

		if math.Abs(augmented[best][pivot]) < 1e-12 {
			return
		}

		augmented[pivot], augmented[best] = augmented[best], augmented[pivot]

		var divisor float64 = augmented[pivot][pivot]
		for column := range 8 {
			augmented[pivot][column] /= divisor
		}

		for row := range 4 {
			if row == pivot {
				continue
			}

			var factor float64 = augmented[row][pivot]
			for column := range 8 {
				augmented[row][column] -= factor * augmented[pivot][column]
			}
		}
	}

	for row := range 4 {
		for column := range 4 {
			inverse[column*4+row] = float32(augmented[row][column+4])
		}
	}

	valid = true
	return
}

func readTextureTransform(info *gltf.TextureInfo, offsetScale *[4]float32, rotation *[2]float32, texcoord *int) {
	var raw json.RawMessage
	if value, ok := info.Extensions["KHR_texture_transform"]; ok {
		raw, _ = json.Marshal(value)
	}

	if len(raw) == 0 {
		return
	}

	var transform struct {
		Offset   [2]float32 `json:"offset"`
		Scale    [2]float32 `json:"scale"`
		Rotation float32    `json:"rotation"`
		TexCoord *int       `json:"texCoord"`
	}

	transform.Scale = [2]float32{1, 1}
	if json.Unmarshal(raw, &transform) != nil {
		return
	}

	*offsetScale = [4]float32{transform.Offset[0], transform.Offset[1], transform.Scale[0], transform.Scale[1]}
	*rotation = [2]float32{float32Sin(transform.Rotation), float32Cos(transform.Rotation)}
	if transform.TexCoord != nil {
		*texcoord = *transform.TexCoord
	}
}

func float32Sin(value float32) (result float32) {
	result = float32(math.Sin(float64(value)))
	return
}

func float32Cos(value float32) (result float32) {
	result = float32(math.Cos(float64(value)))
	return
}

func (r *Renderer) readAttribute(index int) (values []float32, err error) {
	if index < 0 || index >= len(r.model.document.Accessors) {
		return
	}

	var (
		accessor *gltf.Accessor = r.model.document.Accessors[index]
		decoded  any
	)

	if decoded, err = r.model.accessor(index); err != nil {
		return
	}

	var data reflect.Value = reflect.ValueOf(decoded)
	if data.Kind() != reflect.Slice {
		err = fmt.Errorf("glb: unsupported vertex attribute type %T", decoded)
		return
	}

	for row := range data.Len() {
		var item reflect.Value = data.Index(row)
		if item.Kind() == reflect.Array || item.Kind() == reflect.Slice {
			for component := 0; component < item.Len(); component++ {
				values = append(values, componentValue(item.Index(component), accessor))
			}
		} else {
			values = append(values, componentValue(item, accessor))
		}
	}

	return
}

func componentValue(value reflect.Value, accessor *gltf.Accessor) (result float32) {
	switch value.Kind() {
	case reflect.Float32, reflect.Float64:
		result = float32(value.Float())
	case reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Int:
		result = float32(value.Int())
	case reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uint:
		result = float32(value.Uint())
	}

	if !accessor.Normalized {
		return
	}

	switch accessor.ComponentType {
	case gltf.ComponentByte:
		result = max(-1, result/127)
	case gltf.ComponentUbyte:
		result /= 255
	case gltf.ComponentShort:
		result = max(-1, result/32767)
	case gltf.ComponentUshort:
		result /= 65535
	}

	return
}

func (r *Renderer) loadTextures() {
	r.texture = make([]*webgl.Texture, len(r.model.document.Textures))
	for textureIndex, texture := range r.model.document.Textures {
		if texture.Source == nil || *texture.Source < 0 || *texture.Source >= len(r.model.document.Images) {
			continue
		}

		var (
			data    []byte = r.model.images[*texture.Source]
			decoded image.Image
			err     error
		)

		if decoded, _, err = image.Decode(bytes.NewReader(data)); err != nil {
			continue
		}

		var (
			bounds image.Rectangle = decoded.Bounds()
			pixels []byte          = make([]byte, bounds.Dx()*bounds.Dy()*4)
		)

		for y := range bounds.Dy() {
			for x := range bounds.Dx() {
				var (
					pixel  color.NRGBA = color.NRGBAModel.Convert(decoded.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA)
					offset int         = (y*bounds.Dx() + x) * 4
				)

				pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3] = pixel.R, pixel.G, pixel.B, pixel.A
			}
		}

		var c *webgl.Context = r.context
		r.texture[textureIndex] = c.CreateTexture()
		c.ActiveTexture(webgl.Texture0).BindTexture(webgl.Texture2D, r.texture[textureIndex])
		c.TexImage2D(webgl.Texture2D, 0, webgl.RGBA, bounds.Dx(), bounds.Dy(), 0, webgl.RGBA, webgl.UnsignedByte, pixels)

		var (
			minFilter    webgl.Enum = webgl.LinearMipmapLinear
			magFilter    webgl.Enum = webgl.Linear
			wrapS, wrapT webgl.Enum = webgl.Repeat, webgl.Repeat
		)

		if texture.Sampler != nil && *texture.Sampler < len(r.model.document.Samplers) {
			var sampler *gltf.Sampler = r.model.document.Samplers[*texture.Sampler]
			minFilter = mapMinFilter(sampler.MinFilter)
			magFilter = mapMagFilter(sampler.MagFilter)
			wrapS = mapWrapMode(sampler.WrapS)
			wrapT = mapWrapMode(sampler.WrapT)
		}

		c.TexParameteri(webgl.Texture2D, webgl.TextureMinFilter, int(minFilter))
		c.TexParameteri(webgl.Texture2D, webgl.TextureMagFilter, int(magFilter))
		c.TexParameteri(webgl.Texture2D, webgl.TextureWrapS, int(wrapS))
		c.TexParameteri(webgl.Texture2D, webgl.TextureWrapT, int(wrapT))
		if minFilter == webgl.NearestMipmapNearest || minFilter == webgl.LinearMipmapNearest || minFilter == webgl.NearestMipmapLinear || minFilter == webgl.LinearMipmapLinear {
			c.GenerateMipmap(webgl.Texture2D)
		}
	}
}

func mapMinFilter(filter gltf.MinFilter) (mapped webgl.Enum) {
	mapped = webgl.LinearMipmapLinear
	switch filter {
	case gltf.MinLinear:
		mapped = webgl.Linear
	case gltf.MinNearestMipMapLinear:
		mapped = webgl.NearestMipmapLinear
	case gltf.MinNearest:
		mapped = webgl.Nearest
	case gltf.MinNearestMipMapNearest:
		mapped = webgl.NearestMipmapNearest
	case gltf.MinLinearMipMapNearest:
		mapped = webgl.LinearMipmapNearest
	case gltf.MinLinearMipMapLinear:
		mapped = webgl.LinearMipmapLinear
	}

	return
}

func mapMagFilter(filter gltf.MagFilter) (mapped webgl.Enum) {
	mapped = webgl.Linear
	if filter == gltf.MagNearest {
		mapped = webgl.Nearest
	}

	return
}

func mapWrapMode(mode gltf.WrappingMode) (mapped webgl.Enum) {
	mapped = webgl.Repeat
	switch mode {
	case gltf.WrapClampToEdge:
		mapped = webgl.ClampToEdge
	case gltf.WrapMirroredRepeat:
		mapped = webgl.MirroredRepeat
	}

	return
}

func defaultTransforms(document *gltf.Document) (transforms []Transform) {
	transforms = make([]Transform, len(document.Nodes))
	for index, node := range document.Nodes {
		var weights []float32 = float32s(node.Weights)
		if len(weights) == 0 && node.Mesh != nil && *node.Mesh >= 0 && *node.Mesh < len(document.Meshes) {
			weights = float32s(document.Meshes[*node.Mesh].Weights)
		}

		transforms[index] = Transform{
			Translation: [3]float32{float32(node.Translation[0]), float32(node.Translation[1]), float32(node.Translation[2])},
			Rotation:    [4]float32{float32(node.Rotation[0]), float32(node.Rotation[1]), float32(node.Rotation[2]), float32(node.Rotation[3])},
			Scale:       [3]float32{float32(node.Scale[0]), float32(node.Scale[1]), float32(node.Scale[2])},
			Weights:     weights,
		}
	}

	return
}

func nodeMatrix(node *gltf.Node, transform Transform) (matrix [16]float32) {
	var identity [16]float64 = [16]float64{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	if node.Matrix != identity {
		for index, value := range node.Matrix {
			matrix[index] = float32(value)
		}

		return
	}

	var (
		x, y, z, w float32 = transform.Rotation[0], transform.Rotation[1], transform.Rotation[2], transform.Rotation[3]
		sx, sy, sz float32 = transform.Scale[0], transform.Scale[1], transform.Scale[2]
	)

	matrix = [16]float32{
		(1 - 2*y*y - 2*z*z) * sx, (2*x*y + 2*w*z) * sx, (2*x*z - 2*w*y) * sx, 0,
		(2*x*y - 2*w*z) * sy, (1 - 2*x*x - 2*z*z) * sy, (2*y*z + 2*w*x) * sy, 0,
		(2*x*z + 2*w*y) * sz, (2*y*z - 2*w*x) * sz, (1 - 2*x*x - 2*y*y) * sz, 0,
		transform.Translation[0], transform.Translation[1], transform.Translation[2], 1,
	}

	return
}

func identityMatrix() (matrix [16]float32) {
	matrix[0], matrix[5], matrix[10], matrix[15] = 1, 1, 1, 1
	return
}

func multiply(a, b [16]float32) (result [16]float32) {
	for column := range 4 {
		for row := range 4 {
			for inner := range 4 {
				result[column*4+row] += a[inner*4+row] * b[column*4+inner]
			}
		}
	}

	return
}
