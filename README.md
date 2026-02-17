# pdf-mistral-ocr

[繁體中文說明](README_zh_TW.md)

Convert scanned PDF books to Markdown text with embedded images using [Mistral OCR](https://docs.mistral.ai/capabilities/document_ai/basic_ocr).

Built for digitizing Chinese-language scanned books, but works with any language Mistral OCR supports.

將掃描版 PDF 書籍透過 Mistral OCR 轉換為 Markdown 文字檔，同時提取書中圖片。專為中文掃描書籍設計，亦支援 Mistral OCR 所支援的任何語言。

## Features

- **Automatic PDF chunking** — splits large PDFs into ≤100-page chunks (Mistral API limit), processes them sequentially
- **Incremental saving** — output is written after each chunk, so interrupted runs don't lose progress
- **Image extraction** — extracts embedded images from the PDF and saves them alongside the Markdown
- **Graceful error handling** — failed chunks are marked with `<!-- SKIPPED -->` instead of aborting the entire job

## Requirements

- Go 1.21+
- A [Mistral AI](https://console.mistral.ai/) API key with OCR access

## Installation

```bash
git clone https://github.com/soanseng/pdf-mistral-ocr.git
cd pdf-mistral-ocr
make build
```

This produces a `pdf-ocr` binary in the project root.

## Configuration

Create a `.env` file in the project root (see `.env.example`):

```
MISTRAL_API_KEY=your-api-key-here
```

Get your API key from the [Mistral AI Console](https://console.mistral.ai/).

You can also export it directly:

```bash
export MISTRAL_API_KEY=your-api-key-here
```

## Usage

### Basic

```bash
./pdf-ocr -input "book.pdf"
```

Output defaults to `book.md` with images in `book_images/`.

### Specify output path

```bash
./pdf-ocr -input "book.pdf" -output "output/book.md"
```

Images are saved to `output/book_images/`.

### Use a different model

```bash
./pdf-ocr -input "book.pdf" -model "mistral-ocr-latest"
```

### CLI flags

| Flag | Default | Description |
|------|---------|-------------|
| `-input` | (required) | Path to the input PDF file |
| `-output` | `<input-name>.md` | Path to the output Markdown file |
| `-model` | `mistral-ocr-latest` | Mistral OCR model name |

### Output structure

```
book.md                 # Markdown with page markers and relative image paths
book_images/            # Extracted images
├── img-0.jpeg
├── img-1.jpeg
└── ...
```

Each chunk is wrapped with HTML comments indicating the page range:

```markdown
<!-- Pages 1-100 -->

(OCR content here)

<!-- Pages 101-200 -->

(OCR content here)
```

### Convert to EPUB

The output Markdown + images can be converted to EPUB using pandoc:

```bash
pandoc book.md -o book.epub --resource-path=.
```

## How it works

1. **Split** — Large PDFs are split into ≤100-page chunks using [pdfcpu](https://github.com/pdfcpu/pdfcpu)
2. **Encode** — Each chunk is base64-encoded and sent to the Mistral OCR API
3. **Extract** — The API returns Markdown text and base64-encoded images per page
4. **Save** — Images are decoded and saved to disk; Markdown image references are rewritten to relative paths
5. **Concatenate** — All chunks are merged into a single Markdown file with page markers

## Development

```bash
make build    # Build the binary
make test     # Run tests with race detection
make clean    # Remove the binary
```

## License

MIT

---

將掃描版 PDF 書籍透過 Mistral OCR 轉換為 Markdown 文字檔。自動分割大型 PDF、提取圖片、斷點續傳。
