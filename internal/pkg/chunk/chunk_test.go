package chunk

import (
	"os"
	"testing"
)

func TestCreatePageChunks(t *testing.T) {
	file, _ := os.ReadFile("example.text")
	chunks := chunkString(string(file), 10)
	for _, c := range chunks {
		t.Log(c)
	}
}
