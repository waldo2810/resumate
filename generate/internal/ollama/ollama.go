package ollama

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

const (
	OLLAMA_GENERATE_API_URL = "https://ollama.com/api/generate"
)

type OllamaGenerationResult struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

func Generate(model string, prompt string) OllamaGenerationResult {
	fmt.Printf("Looking for model: %s\n", model)
	data := makeAPIData(model, prompt)
	k := getAPIKey()
	b := callAPI(data, k)
	r := mapToResult(b)
	return r
}

func makeAPIData(model string, prompt string) []byte {
	return fmt.Appendf(nil, `{"model":"%s", "prompt": "%s", "think": false, "stream": false}`, model, prompt)
}

func getAPIKey() string {
	key := os.Getenv("OLLAMA_API_KEY")
	if key == "" {
		log.Fatal("OLLAMA_API_KEY not set")
	}
	return key
}

func callAPI(data []byte, apiKey string) []byte {
	req, err := http.NewRequest("POST", OLLAMA_GENERATE_API_URL, bytes.NewBuffer(data))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Add("Authorization", "Bearer "+apiKey)
	req.Header.Add("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}

	b, err := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", response.StatusCode, b)
	}

	if err != nil {
		log.Fatal(err)
	}
	return b
}

func mapToResult(b []byte) OllamaGenerationResult {
	var d OllamaGenerationResult

	err := json.Unmarshal(b, &d)
	if err != nil {
		log.Fatalf("Could not map json []byte to OllamaGenerationResult %s\n", err)
	}

	return d
}
