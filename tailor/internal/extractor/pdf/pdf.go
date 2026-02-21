// Copyright 2026 github.com/waldo2810/resumate
//
// This package allows the extraction of content from a PDF file
package pdf

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"resumate/tailor/internal/extractor"

	"github.com/ledongthuc/pdf"
	"github.com/otiai10/gosseract/v2"
)

func ExtractFromPath(p string) []extractor.FileText {
	f, r, err := pdf.Open(p)
	if err != nil {
		log.Fatalf("Error opening PDF file %s", err)
	}
	defer f.Close()
	var buf bytes.Buffer
	b, err := r.GetPlainText()
	if err != nil {
		panic(err)
	}
	n, _ := buf.ReadFrom(b)
	fmt.Println("bytes read:", n)
	fmt.Printf("content length: %d\n", len(buf.String()))
	var text []extractor.FileText
	return text
}

func OCRFromPath(p string) (string, error) {
	tmpDir, err := os.MkdirTemp("", "pdf-images")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	// Convert PDF → PNG
	cmd := exec.Command("pdftoppm", "-png", p, filepath.Join(tmpDir, "page"))
	if err := cmd.Run(); err != nil {
		return "", err
	}

	client := gosseract.NewClient()
	defer client.Close()

	var result string

	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.png"))
	for _, img := range files {
		client.SetImage(img)
		text, err := client.Text()
		if err != nil {
			return "", err
		}
		result += text + "\n"
	}

	return result, nil
}
