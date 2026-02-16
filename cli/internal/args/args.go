package args

import (
	"flag"
)

type Args struct {
	Resume    string
	Job       string
	Model     string
	ModelMode string
}

func Parse(argv []string) Args {
	fs := flag.NewFlagSet("cli", flag.ExitOnError)

	var a Args

	fs.StringVar(&a.Resume, "resume", "", "path to resume")
	fs.StringVar(&a.Job, "job", "", "job description")
	fs.StringVar(&a.Model, "model", "gpt-oss:20b", "model name")
	fs.StringVar(&a.ModelMode, "model-mode", "cloud", "model source")

	fs.Parse(argv)

	return a
}
