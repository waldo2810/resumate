package tailor

import (
	"fmt"
	"log"
	// "resumate/tailor/internal/extractor"
	"resumate/tailor/internal/extractor/pdf"
	// "resumate/tailor/internal/ollama"
)

// Tailors the given resume
func Resume(filePath string, fileType string, model string) string {
	var res string
	if fileType == "pdf" {
		res, _ = pdf.OCRFromPath(filePath)
	}
	if fileType == "docx" {
		log.Fatal("Whoops. Not implemented")
	}
	fmt.Println(res)
	return ""
	// result := ollama.Generate(model, "1+1")
	// return result.Response
}
