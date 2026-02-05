package main

import (
	"drawdiff/api"
	"drawdiff/config"
	"drawdiff/processor"
	"fmt"
	"log"
	"os"
)

func main() {
	cfg, input, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("🎨 DrawDiff - AI Style Variation Generator")
	fmt.Printf("Input: %s\nModel: %s\nPadding: %s\n\n", input, cfg.API.Model, cfg.Processing.Padding)

	client := api.NewClient(cfg.API.BaseURL, cfg.API.Token, cfg.API.Model)

	fmt.Println("⏳ Generating 9-grid image...")
	data, err := client.GenerateGridImage(input, cfg.Generation.Prompt)
	if err != nil {
		log.Fatal(err)
	}

	os.WriteFile("grid_output.png", data, 0644)
	fmt.Println("✓ grid_output.png saved")

	fmt.Println("\n✂️  Cutting into 9 images...")
	if err := processor.CutGrid(data, cfg.Processing.Padding, cfg.Processing.OutputDir); err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n✅ All done! Check output directory.")
}
