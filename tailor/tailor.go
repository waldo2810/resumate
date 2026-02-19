package tailor

import (
	"os"
	"resumate/tailor/internal/ollama"
)

// Tailors the given resume
func Resume(r *os.File, model string) string {
	result := ollama.Generate(model, "1+1")
	return result.Response
}
