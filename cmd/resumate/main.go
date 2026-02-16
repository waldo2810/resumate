package main

import (
	"fmt"
	"os"
	"resumate/cli"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("expected subcommand: run | web")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "run":
		cli.Run(os.Args[2:])
	case "web":
		fmt.Println("Web server")
		// web.Run(os.Args[2:])
	default:
		fmt.Println("unknown subcommand:", os.Args[1])
		os.Exit(1)
	}
}
