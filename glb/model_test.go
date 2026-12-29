package glb

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpenFetchesRelativeResources(t *testing.T) {
	var server *httptest.Server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/models/model.gltf":
			writer.Header().Set("Content-Type", "model/gltf+json")
			if _, err := writer.Write([]byte(`{"asset":{"version":"2.0"},"buffers":[{"uri":"mesh.bin","byteLength":4}],"images":[{"uri":"texture.png"}]}`)); err != nil {
				t.Errorf("write document: %v", err)
			}
		case "/models/mesh.bin":
			if _, err := writer.Write([]byte{1, 2, 3, 4}); err != nil {
				t.Errorf("write buffer: %v", err)
			}
		case "/models/texture.png":
			if _, err := writer.Write([]byte("texture")); err != nil {
				t.Errorf("write image: %v", err)
			}
		default:
			http.NotFound(writer, request)
		}
	}))

	defer server.Close()

	var (
		model *Model
		err   error
	)

	if model, err = Open(server.URL + "/models/model.gltf"); err != nil {
		t.Fatal(err)
	}

	if len(model.document.Buffers) != 1 || len(model.document.Buffers[0].Data) != 4 {
		t.Fatal("external buffer was not fetched")
	}

	if len(model.images) != 1 || string(model.images[0]) != "texture" {
		t.Fatal("external image was not fetched")
	}
}
