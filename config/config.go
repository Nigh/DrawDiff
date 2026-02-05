package config

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	API struct {
		BaseURL string `yaml:"base_url"`
		Token   string `yaml:"token"`
		Model   string `yaml:"model"`
	} `yaml:"api"`
	Generation struct {
		Prompt string `yaml:"prompt"`
	} `yaml:"generation"`
	Processing struct {
		Padding   string `yaml:"padding"`
		OutputDir string `yaml:"output_dir"`
	} `yaml:"processing"`
}

func LoadConfig() (*Config, string, error) {
	configFile := flag.String("config", "config.yaml", "Config file")
	input := flag.String("input", "", "Input image (required)")
	baseURL := flag.String("base-url", "", "API base URL")
	token := flag.String("token", "", "API token")
	model := flag.String("model", "", "Model name")
	prompt := flag.String("prompt", "", "Prompt")
	padding := flag.String("padding", "", "Padding (10, 10px, 5%)")
	outputDir := flag.String("output-dir", "", "Output directory")

	flag.Parse()

	if *input == "" {
		return nil, "", fmt.Errorf("--input required")
	}

	cfg := &Config{}
	if data, err := os.ReadFile(*configFile); err == nil {
		yaml.Unmarshal(data, cfg)
	}

	// CLI overrides config file
	if *baseURL != "" {
		cfg.API.BaseURL = *baseURL
	}
	if *token != "" {
		cfg.API.Token = *token
	}
	if *model != "" {
		cfg.API.Model = *model
	}
	if *prompt != "" {
		cfg.Generation.Prompt = *prompt
	}
	if *padding != "" {
		cfg.Processing.Padding = *padding
	}
	if *outputDir != "" {
		cfg.Processing.OutputDir = *outputDir
	}

	if cfg.API.BaseURL == "" {
		return nil, "", fmt.Errorf("base_url required")
	}
	if cfg.API.Token == "" {
		return nil, "", fmt.Errorf("token required")
	}
	if cfg.API.Model == "" {
		return nil, "", fmt.Errorf("model required")
	}
	if cfg.Processing.OutputDir == "" {
		cfg.Processing.OutputDir = "./output"
	}

	return cfg, *input, nil
}

func ParsePadding(paddingStr string, imageSize int) (int, error) {
	if paddingStr == "" {
		return 0, nil
	}

	rePercent := regexp.MustCompile(`^(-?\d+(?:\.\d+)?)%$`)
	rePixel := regexp.MustCompile(`^(-?\d+)(?:px)?$`)

	if m := rePercent.FindStringSubmatch(paddingStr); len(m) > 1 {
		pct, _ := strconv.ParseFloat(m[1], 64)
		return int(float64(imageSize) * pct / 100.0), nil
	}
	if m := rePixel.FindStringSubmatch(paddingStr); len(m) > 1 {
		px, _ := strconv.Atoi(m[1])
		return px, nil
	}
	return 0, fmt.Errorf("invalid padding: %s", paddingStr)
}
