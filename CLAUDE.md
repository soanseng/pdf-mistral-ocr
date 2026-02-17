# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

PDF-to-text conversion pipeline for Chinese-language books about the 江南案 (Henry Liu assassination case). Uses **Mistral OCR** to extract text from scanned PDFs, with output as a single Markdown file per book.

## Mistral OCR API

- **Endpoint**: `POST https://api.mistral.ai/v1/ocr`
- **Auth**: Bearer token via `Authorization: Bearer $MISTRAL_API_KEY`
- **Model**: `mistral-ocr-latest`
- **Input**: PDF via base64 data URI (`data:application/pdf;base64,...`)
- **Output**: JSON with `pages[].markdown` — one markdown string per page
- **Docs**: https://docs.mistral.ai/capabilities/document_ai/basic_ocr

## Architecture

```
cmd/pdf-ocr/main.go       # CLI: flag parsing, orchestration, output writing
internal/pdf/split.go      # PDF splitting into ≤100-page chunks via pdfcpu
internal/ocr/client.go     # Mistral OCR API client (base64 encoding, HTTP calls)
```

Workflow: split PDF → base64-encode each chunk → POST to Mistral OCR → concatenate page markdown → write single .md file with page markers.

## Build & Run

```bash
go build ./...
go vet ./...
go test -race ./...

# Run OCR on a PDF
go run ./cmd/pdf-ocr -input "file.pdf" -output "file.md"
```

## Configuration

API key in `.env` at project root (loaded via godotenv):

```
MISTRAL_API_KEY=your-api-key-here
```

## Test Data

- Test file: 龍之火上集 (337 pages → splits into 4 chunks of 100/100/100/37)
- Source PDFs and EPUBs are gitignored
