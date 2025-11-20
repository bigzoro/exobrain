package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"exobrain/backend/internal/config"
)

// VisionAnalysisResult 视觉分析结果
type VisionAnalysisResult struct {
	Text        string            `json:"text"`         // OCR提取的文字
	Description string            `json:"description"`  // 图片内容描述
	Objects     []string          `json:"objects"`     // 识别的物体
	Scene       string            `json:"scene"`       // 场景描述
	Entities    map[string]string `json:"entities"`   // 提取的实体（人物、地点、时间等）
	Summary     string            `json:"summary"`     // 关键信息摘要
	Confidence  float64           `json:"confidence"` // 置信度
}

// AnalyzeImageWithVision 使用视觉模型分析图片
func AnalyzeImageWithVision(ctx context.Context, cfg *config.Config, imagePath string) (*VisionAnalysisResult, error) {
	// 检查是否启用LLM
	if !cfg.LLMEnabled || cfg.LLMBaseURL == "" || cfg.LLMAPIKey == "" {
		// 回退到基础OCR
		return analyzeImageBasic(ctx, cfg, imagePath)
	}

	// 读取图片文件
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		return nil, fmt.Errorf("read image file failed: %w", err)
	}

	// 转换为base64
	imageBase64 := base64.StdEncoding.EncodeToString(imageData)

	// 调用视觉模型API（OpenAI Vision API 或兼容接口）
	prof := config.ResolveLLMProfile(cfg, "", "")
	if prof.APIKey == "" {
		return analyzeImageBasic(ctx, cfg, imagePath)
	}

	baseURL := prof.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	// 构建请求
	reqBody := map[string]interface{}{
		"model": prof.Model,
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": `请分析这张图片，提取以下信息：
1. 图片中的文字内容（OCR）
2. 图片内容描述（场景、物体、人物等）
3. 识别的物体列表
4. 场景描述
5. 提取的实体（人物、地点、时间、事件等）
6. 关键信息摘要

请以JSON格式返回：
{
  "text": "提取的文字",
  "description": "图片内容描述",
  "objects": ["物体1", "物体2"],
  "scene": "场景描述",
  "entities": {"person": "人物", "location": "地点", "time": "时间"},
  "summary": "关键信息摘要",
  "confidence": 0.95
}`,
					},
					{
						"type": "image_url",
						"image_url": map[string]string{
							"url": fmt.Sprintf("data:image/jpeg;base64,%s", imageBase64),
						},
					},
				},
			},
		},
		"max_tokens": 1000,
		"temperature": 0.2,
	}

	reqJSON, _ := json.Marshal(reqBody)
	req, _ := http.NewRequestWithContext(ctx, "POST", baseURL+"/chat/completions", bytes.NewReader(reqJSON))
	req.Header.Set("Authorization", "Bearer "+prof.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		// 回退到基础OCR
		return analyzeImageBasic(ctx, cfg, imagePath)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// 回退到基础OCR
		return analyzeImageBasic(ctx, cfg, imagePath)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return analyzeImageBasic(ctx, cfg, imagePath)
	}

	if len(result.Choices) == 0 {
		return analyzeImageBasic(ctx, cfg, imagePath)
	}

	content := result.Choices[0].Message.Content

	// 尝试解析JSON
	var visionResult VisionAnalysisResult
	if err := json.Unmarshal([]byte(content), &visionResult); err != nil {
		// 如果不是JSON，尝试提取JSON部分
		jsonStart := strings.Index(content, "{")
		jsonEnd := strings.LastIndex(content, "}")
		if jsonStart >= 0 && jsonEnd > jsonStart {
			jsonStr := content[jsonStart : jsonEnd+1]
			if err := json.Unmarshal([]byte(jsonStr), &visionResult); err != nil {
				// 解析失败，使用基础OCR
				return analyzeImageBasic(ctx, cfg, imagePath)
			}
		} else {
			// 没有JSON，使用基础OCR
			return analyzeImageBasic(ctx, cfg, imagePath)
		}
	}

	// 如果文本为空，使用OCR补充
	if visionResult.Text == "" {
		ocrResult, err := analyzeImageBasic(ctx, cfg, imagePath)
		if err == nil && ocrResult != nil {
			visionResult.Text = ocrResult.Text
		}
	}

	return &visionResult, nil
}

// analyzeImageBasic 基础图片分析（仅OCR）
func analyzeImageBasic(ctx context.Context, cfg *config.Config, imagePath string) (*VisionAnalysisResult, error) {
	// 调用OCR
	text, confidence, err := callOCR(ctx, cfg, imagePath)
	if err != nil {
		return &VisionAnalysisResult{
			Text:       "",
			Summary:    "",
			Confidence: 0,
		}, err
	}

	return &VisionAnalysisResult{
		Text:       text,
		Summary:    text,
		Confidence: confidence,
	}, nil
}

// OCRText 调用OCR服务
// 注意：这里需要导入api包或实现OCR逻辑
// 为了避免循环依赖，我们通过函数参数传递OCR函数
var ocrFunc func(context.Context, *config.Config, string) (string, float64, error)

// SetOCRFunction 设置OCR函数（在api包中调用）
func SetOCRFunction(fn func(context.Context, *config.Config, string) (string, float64, error)) {
	ocrFunc = fn
}

func callOCR(ctx context.Context, cfg *config.Config, imagePath string) (string, float64, error) {
	if ocrFunc != nil {
		return ocrFunc(ctx, cfg, imagePath)
	}
	return "", 0, errors.New("OCR function not set")
}

// ParseDocument 解析文档（PDF、Word、Excel等）
func ParseDocument(ctx context.Context, cfg *config.Config, filePath string, fileType string) (*DocumentParseResult, error) {
	switch strings.ToLower(fileType) {
	case "pdf":
		return parsePDF(ctx, cfg, filePath)
	case "doc", "docx":
		return parseWord(ctx, cfg, filePath)
	case "xls", "xlsx":
		return parseExcel(ctx, cfg, filePath)
	default:
		return nil, fmt.Errorf("unsupported document type: %s", fileType)
	}
}

// DocumentParseResult 文档解析结果
type DocumentParseResult struct {
	Title      string            `json:"title"`       // 文档标题
	Content    string            `json:"content"`     // 文档内容
	Structure  DocumentStructure `json:"structure"`  // 文档结构
	Summary    string            `json:"summary"`     // 文档摘要
	Keywords   []string          `json:"keywords"`   // 关键词
	Entities   map[string]string `json:"entities"`    // 实体
	Metadata   map[string]string `json:"metadata"`   // 元数据
	Confidence float64           `json:"confidence"` // 置信度
}

// DocumentStructure 文档结构
type DocumentStructure struct {
	Sections []Section `json:"sections"` // 章节
	Tables   []Table   `json:"tables"`   // 表格
	Images   []string  `json:"images"`   // 图片路径
}

// Section 章节
type Section struct {
	Level   int    `json:"level"`   // 标题级别
	Title   string `json:"title"`   // 标题
	Content string `json:"content"` // 内容
}

// Table 表格
type Table struct {
	Headers []string   `json:"headers"` // 表头
	Rows    [][]string `json:"rows"`    // 行数据
}

// parsePDF 解析PDF文档
func parsePDF(ctx context.Context, cfg *config.Config, filePath string) (*DocumentParseResult, error) {
	// 使用LLM分析PDF内容（需要先转换为文本或图片）
	// 这里简化实现，实际应该使用PDF解析库
	
	// 如果启用LLM，使用视觉模型分析PDF页面
	if cfg.LLMEnabled {
		// 可以将PDF转换为图片后使用视觉模型分析
		// 这里简化处理
	}

	// 基础实现：返回文件信息
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// 尝试提取文本（需要PDF解析库）
	text := string(content[:min(1000, len(content))]) // 简化：只读取前1000字节

	return &DocumentParseResult{
		Title:    filepath.Base(filePath),
		Content:  text,
		Summary:  "PDF文档解析需要专门的库支持",
		Keywords: []string{},
		Metadata: map[string]string{
			"type": "pdf",
			"size": fmt.Sprintf("%d", len(content)),
		},
		Confidence: 0.5,
	}, nil
}

// parseWord 解析Word文档
func parseWord(ctx context.Context, cfg *config.Config, filePath string) (*DocumentParseResult, error) {
	// Word文档解析需要专门的库（如github.com/unidoc/unioffice）
	// 这里简化实现
	
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return &DocumentParseResult{
		Title:    filepath.Base(filePath),
		Content:  string(content[:min(1000, len(content))]),
		Summary:  "Word文档解析需要专门的库支持",
		Keywords: []string{},
		Metadata: map[string]string{
			"type": "word",
			"size": fmt.Sprintf("%d", len(content)),
		},
		Confidence: 0.5,
	}, nil
}

// parseExcel 解析Excel文档
func parseExcel(ctx context.Context, cfg *config.Config, filePath string) (*DocumentParseResult, error) {
	// Excel文档解析需要专门的库（如github.com/xuri/excelize）
	// 这里简化实现
	
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return &DocumentParseResult{
		Title:    filepath.Base(filePath),
		Content:  string(content[:min(1000, len(content))]),
		Summary:  "Excel文档解析需要专门的库支持",
		Keywords: []string{},
		Metadata: map[string]string{
			"type": "excel",
			"size": fmt.Sprintf("%d", len(content)),
		},
		Confidence: 0.5,
	}, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

