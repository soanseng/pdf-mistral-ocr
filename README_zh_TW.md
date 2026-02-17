# pdf-mistral-ocr

將掃描版 PDF 書籍透過 [Mistral OCR](https://docs.mistral.ai/capabilities/document_ai/basic_ocr) 轉換為 Markdown 文字檔，同時提取書中圖片。

專為中文掃描書籍設計，亦支援 Mistral OCR 所支援的任何語言。

## 功能特色

- **自動分割大型 PDF** — 超過 100 頁的 PDF 會自動分割成多個區塊依序處理（Mistral API 限制）
- **斷點續傳** — 每完成一個區塊即寫入輸出檔案，中斷不會遺失已完成的進度
- **圖片提取** — 從 PDF 中提取嵌入圖片，儲存於 Markdown 旁的資料夾
- **容錯處理** — 失敗的區塊以 `<!-- SKIPPED -->` 標記，不會中斷整個任務

## 系統需求

- Go 1.21+
- [Mistral AI](https://console.mistral.ai/) API 金鑰（需有 OCR 權限）

## 安裝

```bash
git clone https://github.com/soanseng/pdf-mistral-ocr.git
cd pdf-mistral-ocr
make build
```

編譯完成後會在專案根目錄產生 `pdf-ocr` 執行檔。

## 設定

在專案根目錄建立 `.env` 檔案（參考 `.env.example`）：

```
MISTRAL_API_KEY=你的API金鑰
```

API 金鑰從 [Mistral AI 控制台](https://console.mistral.ai/) 取得。

也可以直接設定環境變數：

```bash
export MISTRAL_API_KEY=你的API金鑰
```

## 使用方式

### 基本用法

```bash
./pdf-ocr -input "書名.pdf"
```

輸出檔案預設為 `書名.md`，圖片存放在 `書名_images/` 目錄。

### 指定輸出路徑

```bash
./pdf-ocr -input "書名.pdf" -output "output/書名.md"
```

圖片會存放在 `output/書名_images/` 目錄。

### 使用其他模型

```bash
./pdf-ocr -input "書名.pdf" -model "mistral-ocr-latest"
```

### 命令列參數

| 參數 | 預設值 | 說明 |
|------|--------|------|
| `-input` | （必填） | PDF 檔案路徑 |
| `-output` | `<輸入檔名>.md` | 輸出 Markdown 檔案路徑 |
| `-model` | `mistral-ocr-latest` | Mistral OCR 模型名稱 |

### 輸出結構

```
書名.md                 # Markdown 文字，圖片以相對路徑引用
書名_images/            # 從 PDF 提取的圖片
├── img-0.jpeg
├── img-1.jpeg
└── ...
```

每個區塊會以 HTML 註解標記頁碼範圍：

```markdown
<!-- Pages 1-100 -->

（OCR 內容）

<!-- Pages 101-200 -->

（OCR 內容）
```

### 轉換為 EPUB

輸出的 Markdown + 圖片可直接用 pandoc 轉為 EPUB：

```bash
pandoc 書名.md -o 書名.epub --resource-path=.
```

## 運作原理

1. **分割** — 使用 [pdfcpu](https://github.com/pdfcpu/pdfcpu) 將大型 PDF 分割為 ≤100 頁的區塊
2. **編碼** — 將每個區塊以 base64 編碼後傳送至 Mistral OCR API
3. **提取** — API 回傳每頁的 Markdown 文字及 base64 編碼的圖片
4. **儲存** — 解碼圖片並存檔，Markdown 中的圖片路徑改寫為相對路徑
5. **合併** — 所有區塊合併為單一 Markdown 檔案，附有頁碼標記

## 開發

```bash
make build    # 編譯執行檔
make test     # 執行測試（含 race detection）
make clean    # 移除執行檔
```

## 授權

MIT
