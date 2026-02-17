package main

import (
	"context"
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"github.com/scipio/pdf-ocr/internal/ocr"
	"github.com/scipio/pdf-ocr/internal/pdf"
)

func main() {
	input := flag.String("input", "", "path to input PDF file")
	output := flag.String("output", "", "path to output markdown file (default: input name with .md extension)")
	model := flag.String("model", "mistral-ocr-latest", "Mistral OCR model to use")
	flag.Parse()

	if *input == "" {
		flag.Usage()
		os.Exit(1)
	}

	if *output == "" {
		base := strings.TrimSuffix(filepath.Base(*input), filepath.Ext(*input))
		*output = base + ".md"
	}

	_ = godotenv.Load()

	apiKey := os.Getenv("MISTRAL_API_KEY")
	if apiKey == "" {
		log.Fatal("MISTRAL_API_KEY not set. Add it to .env or export it.")
	}

	totalPages, err := pdf.PageCount(*input)
	if err != nil {
		log.Fatalf("Failed to read PDF: %v", err)
	}
	log.Printf("PDF has %d pages, model: %s", totalPages, *model)

	// Image output directory: same name as output file without extension
	imgDir := strings.TrimSuffix(*output, filepath.Ext(*output)) + "_images"

	tmpDir, err := os.MkdirTemp("", "pdf-ocr-*")
	if err != nil {
		log.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	client := ocr.NewClient(apiKey, *model)
	ctx := context.Background()

	chunks, err := pdf.Split(*input, tmpDir)
	if err != nil {
		log.Fatalf("Failed to split PDF: %v", err)
	}
	log.Printf("Split into %d chunk(s)", len(chunks))

	var result strings.Builder
	imgCount := 0

	for i, chunk := range chunks {
		log.Printf("Processing chunk %d/%d (pages %d-%d)...", i+1, len(chunks), chunk.StartPage, chunk.EndPage)

		ocrResult, err := client.ParsePDF(ctx, chunk.Path)
		if err != nil {
			log.Printf("WARNING: chunk %d (pages %d-%d) failed: %v — skipping", i+1, chunk.StartPage, chunk.EndPage, err)
			result.WriteString(fmt.Sprintf("<!-- Pages %d-%d: SKIPPED (API error) -->\n\n", chunk.StartPage, chunk.EndPage))
		} else {
			// Save images and rewrite markdown references
			md := ocrResult.Markdown
			for _, img := range ocrResult.Images {
				saved, err := saveImage(imgDir, img)
				if err != nil {
					log.Printf("WARNING: failed to save image %s: %v", img.ID, err)
					continue
				}
				imgCount++
				// Rewrite reference: ![img-0.jpeg](img-0.jpeg) → ![img-0.jpeg](images/img-0.jpeg)
				relPath := filepath.Join(filepath.Base(imgDir), saved)
				md = strings.ReplaceAll(md, "]("+img.ID+")", "]("+relPath+")")
			}

			result.WriteString(fmt.Sprintf("<!-- Pages %d-%d -->\n\n", chunk.StartPage, chunk.EndPage))
			result.WriteString(md)
			result.WriteString("\n\n")
			log.Printf("Chunk %d/%d done (%d bytes, %d images)", i+1, len(chunks), len(ocrResult.Markdown), len(ocrResult.Images))
		}

		if err := os.WriteFile(*output, []byte(result.String()), 0644); err != nil {
			log.Fatalf("Failed to write output: %v", err)
		}
	}

	log.Printf("Done! Output: %s (%d images saved to %s)", *output, imgCount, imgDir)
}

// saveImage decodes a base64 image and writes it to the image directory.
// Returns the filename used.
func saveImage(imgDir string, img ocr.Image) (string, error) {
	if err := os.MkdirAll(imgDir, 0755); err != nil {
		return "", fmt.Errorf("create image dir: %w", err)
	}

	// Try standard encoding first, fall back to URL-safe encoding.
	raw := img.Base64
	// Ensure proper padding.
	if mod := len(raw) % 4; mod != 0 {
		raw += strings.Repeat("=", 4-mod)
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		data, err = base64.URLEncoding.DecodeString(raw)
		if err != nil {
			return "", fmt.Errorf("decode base64: %w", err)
		}
	}

	filename := img.ID
	outPath := filepath.Join(imgDir, filename)

	if err := os.WriteFile(outPath, data, 0644); err != nil {
		return "", fmt.Errorf("write image: %w", err)
	}

	return filename, nil
}
