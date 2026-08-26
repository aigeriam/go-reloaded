package main

import (
	"fmt"
	"os"

	"go-refresh/internal/ai"
	"go-refresh/internal/pipeline"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	var positional []string
	lang := false
	keywords := false

	for _, a := range args {
		switch a {
		case "--lang":
			lang = true
		case "--keywords":
			keywords = true
		default:
			positional = append(positional, a)
		}
	}

	if len(positional) != 2 {
		return fmt.Errorf("usage: go run . <input file> <output file> [--lang] [--keywords]")
	}
	inputPath, outputPath := positional[0], positional[1]

	raw, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("reading input file: %w", err)
	}

	processed := pipeline.Process(string(raw))

	if err := os.WriteFile(outputPath, []byte(processed), 0644); err != nil {
		return fmt.Errorf("writing output file: %w", err)
	}

	if lang {
		eng, fr := ai.CountSignals(processed)
		fmt.Println(ai.DetectLanguage(eng, fr))
	}
	if keywords {
		fmt.Println(ai.FormatKeywords(ai.TopKeywords(processed)))
	}

	return nil
}
