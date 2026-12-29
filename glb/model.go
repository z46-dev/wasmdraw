package glb

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sync"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

// Model holds a decoded glTF 2.0 document and its embedded or resolved buffers.
type Model struct {
	document   *gltf.Document
	images     [][]byte
	cacheOnce  sync.Once
	animations []cachedAnimation
	cacheError error
}

type cachedAnimation struct {
	channels []cachedChannel
	duration float32
}

type cachedChannel struct {
	node          int
	path          gltf.TRSProperty
	times         []float32
	values        [][]float32
	interpolation gltf.Interpolation
}

// Transform is the animated TRS state for one glTF node.
type Transform struct {
	Translation [3]float32
	Rotation    [4]float32
	Scale       [3]float32
	Weights     []float32
}

// Load decodes a binary GLB or JSON glTF document from bytes.
func Load(data []byte) (model *Model, err error) {
	var document gltf.Document
	if err = gltf.NewDecoder(bytes.NewReader(data)).Decode(&document); err != nil {
		return
	}

	model = &Model{document: &document, images: collectImages(&document)}
	return
}

// Open fetches a glTF or GLB from a URL, including its external resources.
func Open(resourceURL string) (model *Model, err error) {
	var baseURL *url.URL
	if baseURL, err = url.Parse(resourceURL); err != nil {
		return
	}

	var data []byte
	if data, err = fetch(resourceURL); err != nil {
		return
	}

	var document gltf.Document
	if err = gltf.NewDecoder(bytes.NewReader(data)).Decode(&document); err != nil {
		return
	}

	for _, buffer := range document.Buffers {
		if buffer.URI == "" || buffer.IsEmbeddedResource() || len(buffer.Data) > 0 {
			continue
		}

		var reference *url.URL
		if reference, err = url.Parse(buffer.URI); err != nil {
			return
		}

		if buffer.Data, err = fetch(baseURL.ResolveReference(reference).String()); err != nil {
			return
		}
	}

	model = &Model{document: &document, images: collectImages(&document)}
	for index, source := range document.Images {
		if len(model.images[index]) > 0 || source.URI == "" || source.IsEmbeddedResource() {
			continue
		}

		var reference *url.URL
		if reference, err = url.Parse(source.URI); err != nil {
			return
		}

		if model.images[index], err = fetch(baseURL.ResolveReference(reference).String()); err != nil {
			return
		}
	}

	return
}

// fetch reads one URL and reports HTTP and response-body errors.
func fetch(resourceURL string) (data []byte, err error) {
	var request *http.Request
	if request, err = http.NewRequest(http.MethodGet, resourceURL, nil); err != nil {
		return
	}

	var response *http.Response
	if response, err = http.DefaultClient.Do(request); err != nil {
		return
	}

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		err = fmt.Errorf("glb: GET %q returned %s", resourceURL, response.Status)
		if closeErr := response.Body.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}

		return
	}

	if data, err = io.ReadAll(response.Body); err != nil {
		if closeErr := response.Body.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}

		return
	}

	if err = response.Body.Close(); err != nil {
		return
	}

	return
}

// Decode reads a glTF or GLB document from a stream.
func Decode(reader io.Reader) (model *Model, err error) {
	var document gltf.Document
	if err = gltf.NewDecoder(reader).Decode(&document); err != nil {
		return
	}

	model = &Model{document: &document, images: collectImages(&document)}
	return
}

func collectImages(document *gltf.Document) (images [][]byte) {
	images = make([][]byte, len(document.Images))
	for index, source := range document.Images {
		if source.IsEmbeddedResource() {
			images[index], _ = source.MarshalData()
		} else if source.BufferView != nil {
			if *source.BufferView < 0 || *source.BufferView >= len(document.BufferViews) {
				continue
			}

			var view *gltf.BufferView = document.BufferViews[*source.BufferView]
			if view.Buffer < 0 || view.Buffer >= len(document.Buffers) || view.ByteOffset < 0 || view.ByteLength < 0 || view.ByteOffset+view.ByteLength > len(document.Buffers[view.Buffer].Data) {
				continue
			}

			var data []byte = document.Buffers[view.Buffer].Data
			images[index] = data[view.ByteOffset : view.ByteOffset+view.ByteLength]
		}
	}

	return
}

// Document returns the decoded glTF document for inspection and custom processing.
func (m *Model) Document() (document *gltf.Document) {
	document = m.document
	return
}

// AnimationNames returns animation names in document order.
func (m *Model) AnimationNames() (names []string) {
	for index, animation := range m.document.Animations {
		if animation.Name == "" {
			names = append(names, fmt.Sprintf("Animation %d", index))
		} else {
			names = append(names, animation.Name)
		}
	}

	return
}

// AnimationCount returns the number of animation clips in the document.
func (m *Model) AnimationCount() (count int) {
	count = len(m.document.Animations)
	return
}

// AnimationDuration returns the maximum input time in an animation.
func (m *Model) AnimationDuration(index int) (duration float32, err error) {
	if index < 0 || index >= len(m.document.Animations) {
		err = fmt.Errorf("glb: animation index %d is out of range", index)
		return
	}

	if err = m.prepareAnimations(); err != nil {
		return
	}

	duration = m.animations[index].duration
	return
}

func (m *Model) prepareAnimations() (err error) {
	m.cacheOnce.Do(func() {
		m.animations = make([]cachedAnimation, len(m.document.Animations))
		for animationIndex, animation := range m.document.Animations {
			for _, channel := range animation.Channels {
				if channel.Target.Node == nil || channel.Sampler < 0 || channel.Sampler >= len(animation.Samplers) {
					continue
				}

				var (
					sampler                 *gltf.AnimationSampler = animation.Samplers[channel.Sampler]
					timesValue, outputValue any
				)

				if timesValue, m.cacheError = m.accessor(sampler.Input); m.cacheError != nil {
					return
				}

				if outputValue, m.cacheError = m.accessor(sampler.Output); m.cacheError != nil {
					return
				}

				var item cachedChannel
				item.node, item.path, item.interpolation = *channel.Target.Node, channel.Target.Path, sampler.Interpolation
				if item.times, m.cacheError = floatScalars(timesValue); m.cacheError != nil {
					return
				}

				if item.values, m.cacheError = floatVectors(outputValue); m.cacheError != nil {
					return
				}

				if item.path == gltf.TRSWeights {
					var width int
					if item.node >= 0 && item.node < len(m.document.Nodes) {
						var node *gltf.Node = m.document.Nodes[item.node]
						width = len(node.Weights)
						if width == 0 && node.Mesh != nil && *node.Mesh >= 0 && *node.Mesh < len(m.document.Meshes) {
							width = len(m.document.Meshes[*node.Mesh].Weights)
						}
					}

					if width == 0 && len(item.times) > 0 {
						width = len(item.values) / len(item.times)
						if item.interpolation == gltf.InterpolationCubicSpline {
							width /= 3
						}
					}

					item.values = groupScalars(item.values, width)
				}

				if len(item.times) > 0 && item.times[len(item.times)-1] > m.animations[animationIndex].duration {
					m.animations[animationIndex].duration = item.times[len(item.times)-1]
				}

				m.animations[animationIndex].channels = append(m.animations[animationIndex].channels, item)
			}
		}
	})

	err = m.cacheError
	return
}

// SampleAnimation evaluates STEP, LINEAR, and CUBICSPLINE channels at seconds.
func (m *Model) SampleAnimation(index int, seconds float32) (transforms []Transform, err error) {
	if index < 0 || index >= len(m.document.Animations) {
		err = fmt.Errorf("glb: animation index %d is out of range", index)
		return
	}

	if err = m.prepareAnimations(); err != nil {
		return
	}

	transforms = make([]Transform, len(m.document.Nodes))
	for nodeIndex, node := range m.document.Nodes {
		var weights []float32 = float32s(node.Weights)
		if len(weights) == 0 && node.Mesh != nil && *node.Mesh >= 0 && *node.Mesh < len(m.document.Meshes) {
			weights = float32s(m.document.Meshes[*node.Mesh].Weights)
		}

		transforms[nodeIndex] = Transform{
			Translation: [3]float32{float32(node.Translation[0]), float32(node.Translation[1]), float32(node.Translation[2])},
			Rotation:    [4]float32{float32(node.Rotation[0]), float32(node.Rotation[1]), float32(node.Rotation[2]), float32(node.Rotation[3])},
			Scale:       [3]float32{float32(node.Scale[0]), float32(node.Scale[1]), float32(node.Scale[2])},
			Weights:     weights,
		}
	}

	for _, channel := range m.animations[index].channels {
		if channel.node < 0 || channel.node >= len(transforms) {
			continue
		}

		var sampled []float32
		if sampled, err = sample(channel.times, channel.values, seconds, channel.interpolation, channel.path == gltf.TRSRotation); err != nil {
			return
		}

		var target *Transform = &transforms[channel.node]
		switch channel.path {
		case gltf.TRSTranslation:
			copy(target.Translation[:], sampled)
		case gltf.TRSRotation:
			copy(target.Rotation[:], sampled)
		case gltf.TRSScale:
			copy(target.Scale[:], sampled)
		case gltf.TRSWeights:
			target.Weights = append(target.Weights[:0], sampled...)
		}
	}

	return
}

func (m *Model) accessor(index int) (value any, err error) {
	if index < 0 || index >= len(m.document.Accessors) {
		err = fmt.Errorf("glb: accessor index %d is out of range", index)
		return
	}

	value, err = modeler.ReadAccessor(m.document, m.document.Accessors[index], nil)
	return
}

func floatScalars(value any) (result []float32, err error) {
	switch values := value.(type) {
	case []float32:
		result = values
	case []float64:
		result = float32s(values)
	default:
		err = fmt.Errorf("glb: expected scalar float accessor, got %T", value)
	}

	return
}

func floatVectors(value any) (result [][]float32, err error) {
	switch values := value.(type) {
	case []float32:
		result = make([][]float32, len(values))
		for index, component := range values {
			result[index] = []float32{component}
		}
	case [][2]float32:
		for _, vector := range values {
			result = append(result, []float32{vector[0], vector[1]})
		}
	case [][3]float32:
		for _, vector := range values {
			result = append(result, []float32{vector[0], vector[1], vector[2]})
		}
	case [][4]float32:
		for _, vector := range values {
			result = append(result, []float32{vector[0], vector[1], vector[2], vector[3]})
		}
	case [][4]float64:
		for _, vector := range values {
			result = append(result, []float32{float32(vector[0]), float32(vector[1]), float32(vector[2]), float32(vector[3])})
		}
	default:
		err = fmt.Errorf("glb: unsupported animation output accessor %T", value)
	}

	return
}

func groupScalars(values [][]float32, width int) (result [][]float32) {
	if width <= 0 {
		result = values
		return
	}

	for offset := 0; offset+width <= len(values); offset += width {
		var vector []float32 = make([]float32, width)
		for component := range width {
			vector[component] = values[offset+component][0]
		}

		result = append(result, vector)
	}

	return
}

func sample(times []float32, values [][]float32, seconds float32, interpolation gltf.Interpolation, quaternion bool) (result []float32, err error) {
	if len(times) == 0 || len(values) == 0 {
		err = fmt.Errorf("glb: animation sampler has no keyframes")
		return
	}

	if seconds <= times[0] {
		var key int
		if interpolation == gltf.InterpolationCubicSpline {
			key = 1
		}

		result = append(result, values[key]...)
		return
	}

	var left int
	for left+1 < len(times) && times[left+1] <= seconds {
		left++
	}

	if left == len(times)-1 || interpolation == gltf.InterpolationStep {
		var key int = left
		if interpolation == gltf.InterpolationCubicSpline {
			key = left*3 + 1
		}

		result = append(result, values[key]...)
		return
	}

	var (
		right  int     = left + 1
		span   float32 = times[right] - times[left]
		amount float32
	)

	if span > 0 {
		amount = (seconds - times[left]) / span
	}

	if interpolation == gltf.InterpolationCubicSpline {
		var (
			size           int       = len(values[left+1])
			p0, m0, m1, p1 []float32 = values[left*3+1], values[left*3+2], values[right*3], values[right*3+1]
			t2, t3         float32   = amount * amount, amount * amount * amount
		)

		result = make([]float32, size)
		for component := range size {
			result[component] = (2*t3-3*t2+1)*p0[component] + (t3-2*t2+amount)*span*m0[component] + (-2*t3+3*t2)*p1[component] + (t3-t2)*span*m1[component]
		}

		if quaternion && len(result) == 4 {
			normalizeQuaternion(result)
		}

		return
	}

	result = make([]float32, len(values[left]))
	if quaternion && len(result) == 4 {
		return slerp(values[left], values[right], amount), nil
	}

	for component := range result {
		result[component] = values[left][component] + (values[right][component]-values[left][component])*amount
	}

	return
}

func slerp(first, second []float32, amount float32) (result []float32) {
	var dot float32
	for component := range 4 {
		dot += first[component] * second[component]
	}

	var end []float32 = second
	if dot < 0 {
		dot = -dot
		end = []float32{-second[0], -second[1], -second[2], -second[3]}
	}

	if dot > 0.9995 {
		result = make([]float32, 4)
		for component := range 4 {
			result[component] = first[component] + amount*(end[component]-first[component])
		}

		normalizeQuaternion(result)
		return
	}

	var (
		theta float64 = math.Acos(float64(dot))
		sine  float64 = math.Sin(theta)
		left  float32 = float32(math.Sin((1-float64(amount))*theta) / sine)
		right float32 = float32(math.Sin(float64(amount)*theta) / sine)
	)

	result = make([]float32, 4)
	for component := range 4 {
		result[component] = left*first[component] + right*end[component]
	}

	return
}

func normalizeQuaternion(value []float32) {
	var length float32
	for _, component := range value {
		length += component * component
	}

	length = float32(math.Sqrt(float64(length)))
	if length > 0 {
		for index := range value {
			value[index] /= length
		}
	}
}

func float32s(values []float64) (result []float32) {
	result = make([]float32, len(values))
	for index, value := range values {
		result[index] = float32(value)
	}

	return
}
