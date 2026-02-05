# DrawDiff 🎨

[English](#english) | [中文](#中文)

---

<a name="english"></a>
## English

DrawDiff is an AI-powered style variation generator that automates the process of generating and splitting 9-grid image variations.

### Key Features
- **9-Grid Generation**: Automatically generates a 3x3 grid of image variations based on an input image and a prompt.
- **Auto-Splitting**: Intelligently cuts the generated grid into 9 individual image files.
- **Smart Padding**: Supports customizable padding (pixels or percentage) to ensure precise cutting.
- **Flexible Configuration**: Configure via `config.yaml` or override using CLI flags.
- **Wide Support**: Compatible with OpenAI-style vision APIs that return images (Base64 or URL).

### Installation
```bash
git clone https://github.com/yourusername/DrawDiff.git
cd DrawDiff
go build -o drawdiff
```

### Configuration
Copy the example configuration and fill in your API details:
```bash
cp config.yaml.example config.yaml
```

**`config.yaml` Parameters:**
- `api.base_url`: The API endpoint (e.g., `https://api.openai.com/v1`).
- `api.token`: Your API key.
- `api.model`: The model name (e.g., `gpt-4o`).
- `generation.prompt`: The instruction for generating variations.
- `processing.padding`: Padding between images in the grid (e.g., `10px` or `5%`).
- `processing.output_dir`: Where individual images will be saved.

### Usage
```bash
./drawdiff --input path/to/your/image.png
```

**CLI Flags:**
- `--input`: Path to the input image (Required).
- `--config`: Path to config file (Default: `config.yaml`).
- `--prompt`: Override the prompt.
- `--padding`: Override padding (e.g., `20`, `10px`, `2%`).
- `--output-dir`: Override output directory.

---

<a name="中文"></a>
## 中文

DrawDiff 是一款基于 AI 的风格变换生成器，能够自动完成 9 宫格变体图的生成与切割。

### 核心功能
- **九宫格生成**：根据输入的图片和提示词（Prompt），自动通过 AI 生成一张 3x3 的变体九宫格图。
- **自动切割**：智能地将生成的九宫格图切割成 9 张独立的图片。
- **智能边距**：支持自定义边距（像素或百分比），确保切割精准。
- **灵活配置**：支持通过 `config.yaml` 进行配置，或使用命令行参数进行实时覆盖。
- **广泛兼容**：兼容支持返回图片（Base64 或 URL）的 OpenAI 风格 Vision API。

### 安装
```bash
git clone https://github.com/yourusername/DrawDiff.git
cd DrawDiff
go build -o drawdiff
```

### 配置
复制示例配置文件并填入您的 API 信息：
```bash
cp config.yaml.example config.yaml
```

**`config.yaml` 参数说明：**
- `api.base_url`: API 终端地址 (例如 `https://api.openai.com/v1`)。
- `api.token`: 您的 API 密钥。
- `api.model`: 模型名称 (例如 `gpt-4o`)。
- `generation.prompt`: 生成变体的提示词。
- `processing.padding`: 宫格图的边距 (例如 `10px` 或 `5%`)。
- `processing.output_dir`: 切割后的图片保存目录。

### 使用方法
```bash
./drawdiff --input path/to/your/image.png
```

**命令行参数：**
- `--input`: 输入图片路径（必填）。
- `--config`: 配置文件路径（默认：`config.yaml`）。
- `--prompt`: 覆盖提示词。
- `--padding`: 覆盖边距（例如 `20`, `10px`, `2%`）。
- `--output-dir`: 覆盖输出目录。
