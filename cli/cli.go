package cli

import (
	"fmt"
	"resumate/cli/internal/args"
	"resumate/generate"
)

func Run(argv []string) {
	options := args.Parse(argv)

	fmt.Printf("Generating tailoring with options: %+v\n", options)

	res := generate.Tailor(options.Model)

	fmt.Printf("Generated: %+v\n", res)
}
