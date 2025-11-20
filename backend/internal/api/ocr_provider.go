package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"time"

	"exobrain/backend/internal/config"
)

// 兼容你的 server.py 返回值
type ocrHTTPResp struct {
	Text    string  `json:"text"`
	AvgConf float64 `json:"avg_conf"`
	Error   string  `json:"error"`
}

// 统一入口：优先 HTTP OCR（通过环境变量配置），失败或低置信回退 Tesseract
// 环境变量：
//
//	OCR_HTTP     = http://127.0.0.1:8808/ocr
//	OCR_MIN_CONF = 0.75   （可选）
func OCRText(ctx context.Context, cfg *config.Config, imgPath string) (string, float64, error) {
	//endpoint := os.Getenv("OCR_HTTP")
	//minConf := 0.0
	//if s := os.Getenv("OCR_MIN_CONF"); s != "" {
	//	if v, err := strconv.ParseFloat(s, 64); err == nil {
	//		minConf = v
	//	}
	//}
	endpoint := "http://127.0.0.1:8808/ocr"
	minConf := 0.75
	if endpoint != "" {
		if t, c, err := callHTTPOCR(ctx, endpoint, imgPath); err == nil && t != "" && (minConf == 0 || c >= minConf) {
			return t, c, nil
		}
	}

	// fallback：本地 Tesseract
	t, err := runTesseract(cfg.TesseractCmd, imgPath, cfg.OCRLangs, cfg.TessdataDir)
	return t, 0, err
}

func callHTTPOCR(ctx context.Context, endpoint, imgPath string) (string, float64, error) {
	f, err := os.Open(imgPath)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", imgPath)
	if err != nil {
		return "", 0, err
	}
	if _, err := io.Copy(part, f); err != nil {
		return "", 0, err
	}
	_ = w.Close()

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())

	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return "", 0, errors.New("ocr http status: " + resp.Status)
	}

	var out ocrHTTPResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", 0, err
	}
	if out.Error != "" {
		return "", 0, errors.New(out.Error)
	}
	return out.Text, out.AvgConf, nil
}
