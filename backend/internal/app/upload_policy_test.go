package app

import (
	"strings"
	"testing"
)

func TestUploadPolicyClassifiesKnownFormats(t *testing.T) {
	cases := []struct {
		name string
		mime string
		want UploadCategory
	}{
		{"cover.jpg", "image/jpeg", UploadCategoryImage},
		{"scene.webp", "image/webp", UploadCategoryImage},
		{"shot05a-daily.webm", "video/webm", UploadCategoryVideo},
		{"clip.mp4", "video/mp4", UploadCategoryVideo},
		{"voice.mp3", "audio/mpeg", UploadCategoryAudio},
		{"voice.wav", "audio/wav", UploadCategoryAudio},
		{"讲义.pdf", "application/pdf", UploadCategoryDocument},
		{"脚本.md", "text/markdown", UploadCategoryDocument},
		{"notes.txt", "text/plain", UploadCategoryDocument},
		{"大纲.docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", UploadCategoryDocument},
		{"数据.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", UploadCategoryDocument},
		{"helper.mjs", "text/javascript", UploadCategoryCode},
		{"script.py", "text/x-python", UploadCategoryCode},
		{"index.js", "text/javascript", UploadCategoryCode},
		{"bundle.zip", "application/zip", UploadCategoryZip},
	}
	for _, tc := range cases {
		got, ok := UploadCategoryForFile(tc.name, tc.mime)
		if !ok || got != tc.want {
			t.Fatalf("UploadCategoryForFile(%q, %q) = (%q, %v), want (%q, true)", tc.name, tc.mime, got, ok, tc.want)
		}
	}
}

func TestUploadPolicyFallsBackToMimeWithoutExtension(t *testing.T) {
	if got, ok := UploadCategoryForFile("blob", "image/png"); !ok || got != UploadCategoryImage {
		t.Fatalf("MIME fallback image = (%q, %v)", got, ok)
	}
	if got, ok := UploadCategoryForFile("blob", "application/pdf"); !ok || got != UploadCategoryDocument {
		t.Fatalf("MIME fallback pdf = (%q, %v)", got, ok)
	}
}

func TestUploadPolicyRejectsUnsupportedFormats(t *testing.T) {
	for _, name := range []string{"tool.exe", "run.bat", "lib.dll", "noext", "archive.rar"} {
		if _, ok := UploadCategoryForFile(name, "application/octet-stream"); ok {
			t.Fatalf("UploadCategoryForFile(%q) should be rejected", name)
		}
		if err := validateUploadFileType(name, "application/octet-stream"); err == nil || !strings.Contains(err.Error(), "不支持的文件格式") {
			t.Fatalf("validateUploadFileType(%q) error = %v", name, err)
		}
	}
}

func TestUploadPolicyAllowsWhitelistedFileAndRejectsEmpty(t *testing.T) {
	if err := validateUploadFile("script.py", "text/x-python", 1024, 50); err != nil {
		t.Fatalf("valid upload rejected: %v", err)
	}
	if err := validateUploadFile("script.py", "text/x-python", 0, 50); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("empty file error = %v", err)
	}
	if err := validateUploadFile("script.py", "text/x-python", megabytes(50), 50); err == nil || !strings.Contains(err.Error(), "小于 50MB") {
		t.Fatalf("oversize error = %v", err)
	}
}

func TestUploadPolicyAllowedExtensionsSortedAndUnique(t *testing.T) {
	extensions := UploadAllowedExtensions()
	if len(extensions) < 20 {
		t.Fatalf("allowed extensions too few: %d", len(extensions))
	}
	seen := make(map[string]bool, len(extensions))
	for i, ext := range extensions {
		if !strings.HasPrefix(ext, ".") {
			t.Fatalf("extension %q missing leading dot", ext)
		}
		if seen[ext] {
			t.Fatalf("duplicate extension %q", ext)
		}
		seen[ext] = true
		if i > 0 && extensions[i-1] >= ext {
			t.Fatalf("extensions not sorted at %q", ext)
		}
	}
	for _, required := range []string{".webm", ".md", ".pdf", ".mjs", ".py", ".js", ".zip"} {
		if !seen[required] {
			t.Fatalf("required extension %q missing", required)
		}
	}
}
