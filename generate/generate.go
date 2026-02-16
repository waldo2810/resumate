package generate

import (
	"resumate/generate/internal/ollama"
)

func Tailor(model string) string {
	result := ollama.Generate(model, "1+1")
	return result.Response
}
