package app

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
	"yingce/backend/internal/model"
)

// 文档文本提取：把上传的 txt/md/代码/pdf/docx/xlsx 提取为可引用的纯文本，
// 供写作上下文、Agent 对话与分集上下文复用。不做 OCR，扫描件与旧版 Office 二进制明确报错。
const (
	maxExtractedDocumentBytes = 2 << 20  // 提取文本上限 2MB
	maxDocumentInputBytes     = 32 << 20 // 参与解析的原始文件上限 32MB
)

type ExtractedDocument struct {
	Text      string `json:"text"`
	Format    string `json:"format"`
	Truncated bool   `json:"truncated"`
}

// documentExtractFormats 映射扩展名到提取格式；未列出的扩展名不支持文本提取。
var documentExtractFormats = map[string]string{
	".txt": "text", ".md": "markdown", ".markdown": "markdown", ".csv": "text", ".tsv": "text",
	".json": "text", ".xml": "text", ".html": "html", ".htm": "html",
	".yaml": "text", ".yml": "text", ".toml": "text", ".ini": "text", ".sql": "text",
	".pdf": "pdf", ".docx": "docx", ".xlsx": "xlsx",
	".js": "code", ".mjs": "code", ".cjs": "code", ".jsx": "code", ".ts": "code", ".tsx": "code",
	".py": "code", ".rb": "code", ".go": "code", ".rs": "code", ".java": "code", ".c": "code",
	".h": "code", ".cpp": "code", ".hpp": "code", ".cs": "code", ".php": "code", ".sh": "code",
	".bash": "code", ".zsh": "code", ".css": "code", ".scss": "code", ".less": "code",
	".vue": "code", ".svelte": "code", ".swift": "code", ".kt": "code", ".kts": "code",
	".lua": "code", ".pl": "code", ".r": "code", ".dart": "code",
}

func documentExtractFormat(fileName string) (string, bool) {
	format, ok := documentExtractFormats[strings.ToLower(filepath.Ext(strings.TrimSpace(fileName)))]
	return format, ok
}

// isExtractableDocument 判断上传文件是否可提取文本。
func isExtractableDocument(fileName string) bool {
	_, ok := documentExtractFormat(fileName)
	return ok
}

// ExtractDocumentText 提取文档正文；文本超长时截断并标注 Truncated。
func ExtractDocumentText(fileName string, data []byte) (ExtractedDocument, error) {
	format, ok := documentExtractFormat(fileName)
	if !ok {
		return ExtractedDocument{}, BadAuthRequest("该文件格式暂不支持文本提取")
	}
	if len(data) == 0 {
		return ExtractedDocument{}, BadAuthRequest("文件内容为空，无法提取文本")
	}
	var (
		text string
		err  error
	)
	switch format {
	case "pdf":
		text, err = extractPDFText(data)
	case "docx":
		text, err = extractDocxText(data)
	case "xlsx":
		text, err = extractXlsxText(data)
	default:
		text = decodePlainText(data)
	}
	if err != nil {
		return ExtractedDocument{}, err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return ExtractedDocument{}, BadAuthRequest("文件没有可提取的文本内容")
	}
	return clampExtractedDocument(text, format), nil
}

func decodePlainText(data []byte) string {
	text := strings.TrimPrefix(string(data), "\xef\xbb\xbf")
	return strings.ToValidUTF8(text, "")
}

func clampExtractedDocument(text string, format string) ExtractedDocument {
	if len(text) <= maxExtractedDocumentBytes {
		return ExtractedDocument{Text: text, Format: format}
	}
	cut := maxExtractedDocumentBytes
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return ExtractedDocument{
		Text:      text[:cut] + "\n\n[内容过长，已截断，仅保留前 2MB]",
		Format:    format,
		Truncated: true,
	}
}

func extractPDFText(data []byte) (string, error) {
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", BadAuthRequest("PDF 文件无法解析，请确认文件未损坏或未加密")
	}
	var builder strings.Builder
	for pageIndex := 1; pageIndex <= reader.NumPage(); pageIndex++ {
		page := reader.Page(pageIndex)
		if page.V.IsNull() {
			continue
		}
		pageText, readErr := page.GetPlainText(nil)
		if readErr != nil {
			continue
		}
		if strings.TrimSpace(pageText) == "" {
			continue
		}
		if builder.Len() > 0 {
			builder.WriteString("\n")
		}
		builder.WriteString(pageText)
	}
	if strings.TrimSpace(builder.String()) == "" {
		return "", BadAuthRequest("PDF 中没有可提取的文本（可能是扫描件，请另存为可复制文本的 PDF）")
	}
	return builder.String(), nil
}

func openDocumentZip(data []byte) (*zip.Reader, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, BadAuthRequest("文档文件无法解析，请确认文件未损坏")
	}
	return reader, nil
}

func readZipEntry(reader *zip.Reader, name string) ([]byte, error) {
	for _, entry := range reader.File {
		if entry.Name != name {
			continue
		}
		file, err := entry.Open()
		if err != nil {
			return nil, err
		}
		content, readErr := io.ReadAll(io.LimitReader(file, maxDocumentInputBytes+1))
		closeErr := file.Close()
		if readErr != nil {
			return nil, readErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		if len(content) > maxDocumentInputBytes {
			return nil, BadAuthRequest("文档内容过大，无法提取文本")
		}
		return content, nil
	}
	return nil, os.ErrNotExist
}

func extractDocxText(data []byte) (string, error) {
	reader, err := openDocumentZip(data)
	if err != nil {
		return "", err
	}
	content, err := readZipEntry(reader, "word/document.xml")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", BadAuthRequest("DOCX 缺少正文内容，无法提取文本")
		}
		return "", err
	}
	decoder := xml.NewDecoder(bytes.NewReader(content))
	var builder strings.Builder
	inText := false
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			return "", BadAuthRequest("DOCX 正文解析失败")
		}
		switch value := token.(type) {
		case xml.StartElement:
			switch value.Name.Local {
			case "t":
				inText = true
			case "p":
				if builder.Len() > 0 {
					builder.WriteString("\n")
				}
			case "tab":
				builder.WriteString("\t")
			case "br":
				builder.WriteString("\n")
			}
		case xml.EndElement:
			if value.Name.Local == "t" {
				inText = false
			}
		case xml.CharData:
			if inText {
				builder.Write(value)
			}
		}
	}
	return builder.String(), nil
}

func extractXlsxText(data []byte) (string, error) {
	reader, err := openDocumentZip(data)
	if err != nil {
		return "", err
	}
	sharedStrings, err := readXlsxSharedStrings(reader)
	if err != nil {
		return "", err
	}
	var builder strings.Builder
	sheetIndex := 0
	for _, entry := range reader.File {
		if !strings.HasPrefix(entry.Name, "xl/worksheets/sheet") || !strings.HasSuffix(entry.Name, ".xml") {
			continue
		}
		content, readErr := readZipEntry(reader, entry.Name)
		if readErr != nil {
			return "", readErr
		}
		sheetText, parseErr := parseXlsxSheet(content, sharedStrings)
		if parseErr != nil {
			return "", parseErr
		}
		if strings.TrimSpace(sheetText) == "" {
			continue
		}
		sheetIndex++
		if builder.Len() > 0 {
			builder.WriteString("\n")
		}
		fmt.Fprintf(&builder, "[工作表 %d]\n%s", sheetIndex, sheetText)
	}
	if builder.Len() == 0 {
		return "", BadAuthRequest("XLSX 没有可提取的文本内容")
	}
	return builder.String(), nil
}

func readXlsxSharedStrings(reader *zip.Reader) ([]string, error) {
	content, err := readZipEntry(reader, "xl/sharedStrings.xml")
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	decoder := xml.NewDecoder(bytes.NewReader(content))
	var (
		result  []string
		current strings.Builder
		inText  bool
	)
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			return nil, BadAuthRequest("XLSX 共享字符串解析失败")
		}
		switch value := token.(type) {
		case xml.StartElement:
			switch value.Name.Local {
			case "si":
				current.Reset()
			case "t":
				inText = true
			}
		case xml.EndElement:
			switch value.Name.Local {
			case "t":
				inText = false
			case "si":
				result = append(result, current.String())
			}
		case xml.CharData:
			if inText {
				current.Write(value)
			}
		}
	}
	return result, nil
}

func parseXlsxSheet(content []byte, sharedStrings []string) (string, error) {
	decoder := xml.NewDecoder(bytes.NewReader(content))
	var (
		builder   strings.Builder
		rowCells  []string
		cellType  string
		cellValue strings.Builder
		inValue   bool
		inText    bool
		inCell    bool
	)
	flushRow := func() {
		if len(rowCells) == 0 {
			return
		}
		builder.WriteString(strings.Join(rowCells, "\t"))
		builder.WriteString("\n")
		rowCells = rowCells[:0]
	}
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			return "", BadAuthRequest("XLSX 工作表解析失败")
		}
		switch value := token.(type) {
		case xml.StartElement:
			switch value.Name.Local {
			case "row":
				rowCells = rowCells[:0]
			case "c":
				inCell = true
				cellType = ""
				cellValue.Reset()
				for _, attr := range value.Attr {
					if attr.Name.Local == "t" {
						cellType = attr.Value
					}
				}
			case "v":
				inValue = true
			case "t":
				inText = true
			}
		case xml.EndElement:
			switch value.Name.Local {
			case "v":
				inValue = false
			case "t":
				inText = false
			case "c":
				if inCell {
					text := cellValue.String()
					if cellType == "s" {
						if index, convErr := parsePositiveIndex(text); convErr == nil && index < len(sharedStrings) {
							text = sharedStrings[index]
						}
					}
					rowCells = append(rowCells, strings.TrimSpace(text))
				}
				inCell = false
			case "row":
				flushRow()
			}
		case xml.CharData:
			if inValue || inText {
				cellValue.Write(value)
			}
		}
	}
	flushRow()
	return builder.String(), nil
}

func parsePositiveIndex(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New("empty")
	}
	index := 0
	for _, char := range value {
		if char < '0' || char > '9' {
			return 0, errors.New("not number")
		}
		index = index*10 + int(char-'0')
		if index > 1<<20 {
			return 0, errors.New("too large")
		}
	}
	return index, nil
}

// limitedBuffer 在写对象存储的同时旁路收集有限字节，用于上传后提取文档文本。
type limitedBuffer struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (w *limitedBuffer) Write(p []byte) (int, error) {
	if w.overflow {
		return len(p), nil
	}
	remaining := w.limit - w.buf.Len()
	if remaining <= 0 {
		w.overflow = true
		return len(p), nil
	}
	if len(p) > remaining {
		w.buf.Write(p[:remaining])
		w.overflow = true
		return len(p), nil
	}
	w.buf.Write(p)
	return len(p), nil
}

// saveExtractedDocumentText 把提取结果写入数据目录 documents/<resourceID>.txt；
// 提取失败只记录日志，不阻断上传。
func (s *Service) saveExtractedDocumentText(resource *model.Resource, fileName string, data []byte) {
	if resource == nil || len(data) == 0 || !isExtractableDocument(fileName) {
		return
	}
	extracted, err := ExtractDocumentText(fileName, data)
	if err != nil {
		log.Printf("extract document text skipped: resource=%s file=%s error=%v", resource.ID, fileName, err)
		return
	}
	path := s.documentTextPath(resource.ID)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		log.Printf("create document text dir failed: resource=%s error=%v", resource.ID, err)
		return
	}
	if err := os.WriteFile(path, []byte(extracted.Text), 0o640); err != nil {
		log.Printf("write document text failed: resource=%s error=%v", resource.ID, err)
	}
}

func (s *Service) documentTextPath(resourceID string) string {
	return filepath.Join(s.dataDir, "documents", resourceID+".txt")
}

// ResourceDocumentText 返回已上传资源提取出的文本；未提取或不可提取时返回明确错误。
func (s *Service) ResourceDocumentText(userID string, resourceID string) (string, error) {
	resource, err := s.repo.ResourceForUser(userID, strings.TrimSpace(resourceID))
	if err != nil {
		return "", err
	}
	content, err := os.ReadFile(s.documentTextPath(resource.ID))
	if errors.Is(err, os.ErrNotExist) {
		return "", BadAuthRequest("该资源没有可用的提取文本")
	}
	if err != nil {
		return "", err
	}
	return string(content), nil
}
