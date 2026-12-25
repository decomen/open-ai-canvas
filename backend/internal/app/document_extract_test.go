package app

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func buildTestZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func buildTestPDF(t *testing.T, text string) []byte {
	t.Helper()
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 200] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\nBT /F1 24 Tf 20 100 Td (%s) Tj ET\nendstream", len("BT /F1 24 Tf 20 100 Td ("+text+") Tj ET"), text),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var buffer bytes.Buffer
	buffer.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for index, body := range objects {
		offsets[index] = buffer.Len()
		fmt.Fprintf(&buffer, "%d 0 obj\n%s\nendobj\n", index+1, body)
	}
	xrefOffset := buffer.Len()
	fmt.Fprintf(&buffer, "xref\n0 %d\n", len(objects)+1)
	buffer.WriteString("0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&buffer, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buffer, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xrefOffset)
	return buffer.Bytes()
}

func TestDocumentExtractPlainTextAndCode(t *testing.T) {
	extracted, err := ExtractDocumentText("讲义.txt", []byte("\xef\xbb\xbf文化学习与传统文化生活参考"))
	if err != nil {
		t.Fatal(err)
	}
	if extracted.Text != "文化学习与传统文化生活参考" || extracted.Format != "text" || extracted.Truncated {
		t.Fatalf("plain text = %#v", extracted)
	}
	extracted, err = ExtractDocumentText("helper.mjs", []byte("export const shots = 19;"))
	if err != nil || extracted.Format != "code" || !strings.Contains(extracted.Text, "shots = 19") {
		t.Fatalf("code extract = %#v, err %v", extracted, err)
	}
}

func TestDocumentExtractDocx(t *testing.T) {
	data := buildTestZip(t, map[string]string{
		"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>第一段：国学</w:t></w:r></w:p><w:p><w:r><w:t>第二段：科普</w:t></w:r></w:p></w:body></w:document>`,
	})
	extracted, err := ExtractDocumentText("大纲.docx", data)
	if err != nil {
		t.Fatal(err)
	}
	if extracted.Format != "docx" || !strings.Contains(extracted.Text, "第一段：国学") || !strings.Contains(extracted.Text, "第二段：科普") {
		t.Fatalf("docx extract = %#v", extracted)
	}
}

func TestDocumentExtractXlsx(t *testing.T) {
	data := buildTestZip(t, map[string]string{
		"xl/sharedStrings.xml":     `<?xml version="1.0" encoding="UTF-8"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><si><t>镜号</t></si><si><t>口播</t></si></sst>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row><row r="2"><c r="A2"><v>1</v></c><c r="B2" t="inlineStr"><is><t>文化学习</t></is></c></row></sheetData></worksheet>`,
	})
	extracted, err := ExtractDocumentText("数据.xlsx", data)
	if err != nil {
		t.Fatal(err)
	}
	if extracted.Format != "xlsx" || !strings.Contains(extracted.Text, "镜号\t口播") || !strings.Contains(extracted.Text, "文化学习") {
		t.Fatalf("xlsx extract = %#v", extracted)
	}
}

func TestDocumentExtractPDF(t *testing.T) {
	extracted, err := ExtractDocumentText("script.pdf", buildTestPDF(t, "Knowledge Video 19 shots"))
	if err != nil {
		t.Fatal(err)
	}
	if extracted.Format != "pdf" || !strings.Contains(extracted.Text, "Knowledge Video") {
		t.Fatalf("pdf extract = %#v", extracted)
	}
}

func TestDocumentExtractRejectsCorruptedAndUnsupported(t *testing.T) {
	if _, err := ExtractDocumentText("broken.pdf", []byte("not a pdf")); err == nil || !strings.Contains(err.Error(), "PDF") {
		t.Fatalf("broken pdf error = %v", err)
	}
	if _, err := ExtractDocumentText("broken.docx", []byte("not a zip")); err == nil || !strings.Contains(err.Error(), "文档文件无法解析") {
		t.Fatalf("broken docx error = %v", err)
	}
	if _, err := ExtractDocumentText("empty.txt", nil); err == nil || !strings.Contains(err.Error(), "内容为空") {
		t.Fatalf("empty text error = %v", err)
	}
	if _, err := ExtractDocumentText("tool.exe", []byte("MZ")); err == nil || !strings.Contains(err.Error(), "暂不支持文本提取") {
		t.Fatalf("unsupported error = %v", err)
	}
}

func TestDocumentExtractTruncatesOversizeText(t *testing.T) {
	long := strings.Repeat("国学文化科普内容", 400000)
	extracted, err := ExtractDocumentText("long.md", []byte(long))
	if err != nil {
		t.Fatal(err)
	}
	if !extracted.Truncated || !strings.Contains(extracted.Text, "已截断") || len(extracted.Text) > maxExtractedDocumentBytes+128 {
		t.Fatalf("truncated = %v, length %d", extracted.Truncated, len(extracted.Text))
	}
}
