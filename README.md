# PDF-OCR 工具

將掃描版 PDF 書籍透過 Mistral OCR 轉換為 Markdown 文字檔，同時提取書中圖片。

## 安裝

需要 Go 1.21+。

```bash
make build
```

其他 Make 指令：

```bash
make test    # 執行測試
make clean   # 清除編譯產物
```

## 設定

在專案根目錄建立 `.env` 檔案：

```
MISTRAL_API_KEY=你的API金鑰
```

API 金鑰從 [Mistral AI 控制台](https://console.mistral.ai/) 取得。

## 使用方式

### 基本用法

```bash
./pdf-ocr -input "書名.pdf"
```

輸出檔案預設為 `書名.md`，圖片存放在 `書名_images/` 目錄。

### 指定輸出檔案

```bash
./pdf-ocr -input "書名.pdf" -output "輸出.md"
```

圖片會存放在 `輸出_images/` 目錄。

## 參數說明

| 參數 | 預設值 | 說明 |
|------|--------|------|
| `-input` | （必填） | PDF 檔案路徑 |
| `-output` | `<輸入檔名>.md` | 輸出 Markdown 檔案路徑 |
| `-model` | `mistral-ocr-latest` | Mistral OCR 模型 |

## 輸出結構

```
書名.md                # Markdown 文字，圖片以相對路徑引用
書名_images/           # 從 PDF 提取的圖片
├── img-0.jpeg
├── img-1.jpeg
└── ...
```

## 轉換為 EPUB

輸出的 Markdown + 圖片可直接用 pandoc 轉為 EPUB：

```bash
pandoc 書名.md -o 書名.epub --resource-path=.
```

## 注意事項

- 程式會自動將超過 100 頁的 PDF 分割成多個區塊處理
- 處理過程中每完成一個區塊會自動存檔，中斷不會遺失進度
- 遇到 API 錯誤的頁面會自動跳過並標記 `<!-- SKIPPED -->`
