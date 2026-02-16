package cli

import (
	"fmt"
	"log"
	"resumate/cli/internal/args"
	"resumate/cli/internal/validator/files"
	"resumate/generate"
)

func Run(argv []string) {
	var VALID_FILE_TYPES = []string{"pdf", "docx"}
	options := args.Parse(argv)
	valid := files.TypeIsInList(options.Resume, VALID_FILE_TYPES)
	if !valid {
		log.Fatalf("File is not valid. Valid files: %s", VALID_FILE_TYPES)
		return
	}
	exists, err := files.Exists(options.Resume)
	if !exists {
		log.Fatalf("Error opening file: %s\n", err)
		return
	}
	fmt.Printf("Generating tailoring with options: %+v\n", options)
	res := generate.Tailor(options.Model)
	fmt.Printf("Generated: %+v\n", res)
}
