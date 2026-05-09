package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	model := flag.String("model", "", "LLM model name")
	interactive := flag.Bool("i", true, "interactive mode")
	flag.Parse()

	if os.Getenv("LLM_API_KEY") == "" {
		fmt.Println("Set LLM_API_KEY to your API key (DeepSeek, OpenAI, etc.)")
		fmt.Println("export LLM_API_KEY=sk-your-key-here")
		fmt.Println()
		fmt.Println("For local models via Ollama:")
		fmt.Println("export LLM_BASE_URL=http://localhost:11434/v1/chat/completions")
		fmt.Println("export LLM_MODEL=gemma3:4b")
		os.Exit(1)
	}

	if *interactive {
		runAgent(*model)
	} else {
		args := flag.Args()
		if len(args) > 0 {
			response, err := askLLM(SYSTEM_PROMPT, args[0], *model)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				os.Exit(1)
			}
			processResponse(response)
		}
	}
}
