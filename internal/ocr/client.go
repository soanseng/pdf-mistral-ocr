package ocr

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const mistralEndpoint = "https://api.mistral.ai/v1/ocr"

// Client calls the Mistral OCR API.
type Client struct {
	apiKey string
	model  string
	http   *http.Client
}

// NewClient creates a Mistral OCR client.
func NewClient(apiKey, model string) *Client {
	return &Client{
		apiKey: apiKey,
		model:  model,
		http: &http.Client{
			Timeout: 10 * time.Minute,
		},
	}
}

// Image represents an extracted image from the PDF.
type Image struct {
	ID     string // e.g. "img-0.jpeg"
	Base64 string // raw base64 data (no prefix)
}

// Result holds the OCR output for a chunk.
type Result struct {
	Markdown string
	Images   []Image
}

// ocrRequest is the Mistral OCR API request body.
type ocrRequest struct {
	Model              string      `json:"model"`
	Document           ocrDocument `json:"document"`
	IncludeImageBase64 bool        `json:"include_image_base64"`
}

type ocrDocument struct {
	Type        string `json:"type"`
	DocumentURL string `json:"document_url,omitempty"`
}

// ocrResponse is the Mistral OCR API response.
type ocrResponse struct {
	Pages []ocrPage `json:"pages"`
	Model string    `json:"model"`
	Usage *struct {
		PagesProcessed int `json:"pages_processed"`
	} `json:"usage_info"`
}

type ocrPage struct {
	Index    int        `json:"index"`
	Markdown string     `json:"markdown"`
	Images   []ocrImage `json:"images"`
}

type ocrImage struct {
	ID          string `json:"id"`
	ImageBase64 string `json:"image_base64"`
}

// ParsePDF sends a PDF file to Mistral OCR and returns extracted text and images.
func (c *Client) ParsePDF(ctx context.Context, pdfPath string) (*Result, error) {
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("read pdf %s: %w", pdfPath, err)
	}

	encoded := base64.StdEncoding.EncodeToString(data)

	reqBody := ocrRequest{
		Model: c.model,
		Document: ocrDocument{
			Type:        "document_url",
			DocumentURL: "data:application/pdf;base64," + encoded,
		},
		IncludeImageBase64: true,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, mistralEndpoint, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api returned status %d: %s", resp.StatusCode, string(body))
	}

	var ocrResp ocrResponse
	if err := json.Unmarshal(body, &ocrResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(ocrResp.Pages) == 0 {
		return nil, fmt.Errorf("api returned no pages, raw: %s", string(body))
	}

	var md strings.Builder
	var images []Image

	for _, page := range ocrResp.Pages {
		md.WriteString(page.Markdown)
		md.WriteString("\n\n")

		for _, img := range page.Images {
			if img.ImageBase64 != "" {
				images = append(images, Image{
					ID:     img.ID,
					Base64: stripDataURIPrefix(img.ImageBase64),
				})
			}
		}
	}

	return &Result{
		Markdown: md.String(),
		Images:   images,
	}, nil
}

// stripDataURIPrefix removes a "data:...;base64," prefix if present.
func stripDataURIPrefix(s string) string {
	if idx := strings.Index(s, ";base64,"); idx != -1 {
		return s[idx+len(";base64,"):]
	}
	return s
}
