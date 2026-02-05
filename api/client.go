package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
)

type Client struct {
	BaseURL, Token, Model string
}

func NewClient(baseURL, token, model string) *Client {
	return &Client{
		BaseURL: strings.TrimSuffix(baseURL, "/"),
		Token:   token,
		Model:   model,
	}
}

func (c *Client) GenerateGridImage(imgPath, prompt string) ([]byte, error) {
	fmt.Printf("🚀 Requesting via /chat/completions with model: %s\n", c.Model)

	fileData, err := os.ReadFile(imgPath)
	if err != nil {
		return nil, fmt.Errorf("read image error: %v", err)
	}
	b64Img := base64.StdEncoding.EncodeToString(fileData)

	// 构建 Chat Completion 请求体
	payload := map[string]interface{}{
		"model": c.Model,
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": prompt,
					},
					{
						"type": "image_url",
						"image_url": map[string]string{
							"url": "data:image/png;base64," + b64Img,
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", c.BaseURL+"/chat/completions", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(respBody))
	}

	// 解析响应
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("decode error: %v", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	content := result.Choices[0].Message.Content

	// 1. 优先尝试从 Content 中提取 Base64 数据 (如 data:image/png;base64,...)
	reBase64 := regexp.MustCompile(`data:image/[^;]+;base64,([A-Za-z0-9+/=]+)`)
	if m := reBase64.FindStringSubmatch(content); len(m) > 1 {
		fmt.Println("📦 Found Base64 image data in response")
		return base64.StdEncoding.DecodeString(m[1])
	}

	// 2. 尝试从 Content 中提取 <img> 标签的 src 或 Markdown 图片链接或直接 URL
	reURL := regexp.MustCompile(`https?://[^\s"'>\)\!]+`)
	if match := reURL.FindString(content); match != "" {
		fmt.Printf("🔗 Found image URL: %s\n", match)
		return c.download(match)
	}

	return nil, fmt.Errorf("could not find image data or URL in response (length: %d)", len(content))
}

func (c *Client) download(urlStr string) ([]byte, error) {
	resp, err := http.Get(urlStr)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("download failed: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}
