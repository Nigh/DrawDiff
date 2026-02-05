# DrawDiff 🎨

[English](#english) | [中文](#中文)

![showcase](showcase.jpg)

---

## English

DrawDiff is a simple yet powerful tool that generates 9 different style variations of an input image using AI and automatically splits them into individual files. It is perfect for artists and designers who want to quickly explore various artistic directions for a single draft.

### Key Features
- **AI-Powered Variations**: Uses OpenAI-compatible image generation APIs (like DALL-E 3) to generate a 3x3 grid of variations.
- **Precision Grid Splitting**: Implements a robust 2D intersection point detection algorithm to accurately split the generated grid, even with complex textures or irregular boundaries.
- **Flexible Padding**: Supports positive padding (cropping) and negative padding (adding borders) to fine-tune the final output.
- **Smart Background Detection**: Automatically detects the average brightness of the image to choose between black or white borders when using negative padding.

### Installation
1. Ensure you have [Go](https://golang.org/) installed.
2. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/DrawDiff.git
   cd DrawDiff
   ```
3. Copy the example configuration:
   ```bash
   cp config.yaml.example config.yaml
   ```

### Configuration
Edit `config.yaml` to set up your API credentials and preferences:
- `api_token`: Your API key.
- `base_url`: API base URL (OpenAI compatible).
- `model`: The model to use (e.g., `dall-e-3`).
- `padding`: "10" for 10px crop, "-20" for 20px border, "0" for no change.

### Usage
Run the program with an input image:
```bash
go run main.go --input input.jpg
```
The result will be saved in `grid_output.png` and individual tiles in the `output/` directory.

---

## 中文

DrawDiff 是一个简单而强大的工具，它利用 AI 将一张输入图片生成 9 种不同风格的变化，并自动将其切割成独立的图片文件。非常适合需要快速为草图探索多种艺术方向的艺术家和设计师。

### 主要功能
- **AI 风格生成**：调用兼容 OpenAI 标准的图像生成 API（如 DALL-E 3）生成 3x3 的风格九宫格。
- **精准宫格切割**：采用稳健的 **2D 交叉点检测算法**。该算法通过定位九宫格的物理十字路口，能够有效识别复杂的背景纹理，确保切割位置分毫不差。
- **灵活的边距处理**：支持正向 Padding（缩进裁剪）和负向 Padding（外扩补边），满足不同的构图需求。
- **智能背景检测**：在使用负向 Padding 时，程序会自动检测图片平均亮度，智能选择黑边或白边。

### 安装步骤
1. 确保已安装 [Go](https://golang.org/) 环境。
2. 克隆仓库：
   ```bash
   git clone https://github.com/yourusername/DrawDiff.git
   cd DrawDiff
   ```
3. 复制配置模板：
   ```bash
   cp config.yaml.example config.yaml
   ```

### 配置说明
编辑 `config.yaml` 文件：
- `api_token`: 您的 API 密钥。
- `base_url`: API 地址。
- `model`: 模型名称（如 `dall-e-3`）。
- `padding`: 设置边距。"10" 表示缩进 10px，"-20" 表示补边 20px。

### 使用方法
直接运行并传入源图片路径：
```bash
go run main.go --input input.jpg
```
生成的九宫格将保存为 `grid_output.png`，切割后的单图将存放在 `output/` 目录中。
