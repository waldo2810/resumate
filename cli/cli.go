package cli

import (
	"fmt"
	"log"
	"resumate/cli/internal/args"
	"resumate/cli/internal/validator/files"
	"resumate/tailor"
)

func Run(argv []string) {
	var VALID_FILE_TYPES = []string{"pdf", "docx"}
	options := args.Parse(argv)
	valid := files.TypeIsInList(options.Resume, VALID_FILE_TYPES)
	if !valid {
		log.Fatalf("File is not valid. Valid files: %s", VALID_FILE_TYPES)
		return
	}
	// file, err := os.Open(options.Resume)
	// if err != nil {
	// 	log.Fatalf("Error opening file: %s\n", err)
	// 	return
	// }
	res := tailor.Resume(options.Resume, "pdf", options.Model)
	fmt.Printf("Generated: %+v\n", res)
}
