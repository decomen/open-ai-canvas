package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// 统一上传策略：知识视频场景下用户上传文件的类别白名单与校验。
// Resource.Kind 仍保持 image/video/audio/file 四类，document/code/zip 在资源层归为 file，
// 素材层（画布用户素材）再按扩展名映射为 document/code。
type UploadCategory string

const (
	UploadCategoryImage    UploadCategory = "image"
	UploadCategoryVideo    UploadCategory = "video"
	UploadCategoryAudio    UploadCategory = "audio"
	UploadCategoryDocument UploadCategory = "document"
	UploadCategoryCode     UploadCategory = "code"
	UploadCategoryZip      UploadCategory = "zip"
)

var uploadCategoryLabels = map[UploadCategory]string{
	UploadCategoryImage:    "图片",
	UploadCategoryVideo:    "视频",
	UploadCategoryAudio:    "音频",
	UploadCategoryDocument: "文档",
	UploadCategoryCode:     "代码文本",
	UploadCategoryZip:      "ZIP 压缩包",
}

// uploadExtensionCategories 是服务端唯一的上传扩展名白名单；
// 前端 web/src/lib/upload-policy.ts 维护同一份清单，由测试核对一致。
var uploadExtensionCategories = map[string]UploadCategory{
	// 图片
	".jpg": UploadCategoryImage, ".jpeg": UploadCategoryImage, ".png": UploadCategoryImage,
	".gif": UploadCategoryImage, ".webp": UploadCategoryImage, ".bmp": UploadCategoryImage,
	".tif": UploadCategoryImage, ".tiff": UploadCategoryImage, ".avif": UploadCategoryImage,
	".heic": UploadCategoryImage, ".heif": UploadCategoryImage, ".svg": UploadCategoryImage,
	".ico": UploadCategoryImage,
	// 视频
	".mp4": UploadCategoryVideo, ".mov": UploadCategoryVideo, ".webm": UploadCategoryVideo,
	".mkv": UploadCategoryVideo, ".avi": UploadCategoryVideo, ".m4v": UploadCategoryVideo,
	".mpg": UploadCategoryVideo, ".mpeg": UploadCategoryVideo, ".flv": UploadCategoryVideo,
	".3gp": UploadCategoryVideo, ".wmv": UploadCategoryVideo,
	// 音频
	".mp3": UploadCategoryAudio, ".wav": UploadCategoryAudio, ".ogg": UploadCategoryAudio,
	".oga": UploadCategoryAudio, ".m4a": UploadCategoryAudio, ".aac": UploadCategoryAudio,
	".flac": UploadCategoryAudio, ".opus": UploadCategoryAudio, ".wma": UploadCategoryAudio,
	".amr": UploadCategoryAudio,
	// 文档
	".pdf": UploadCategoryDocument, ".doc": UploadCategoryDocument, ".docx": UploadCategoryDocument,
	".xls": UploadCategoryDocument, ".xlsx": UploadCategoryDocument, ".ppt": UploadCategoryDocument,
	".pptx": UploadCategoryDocument, ".txt": UploadCategoryDocument, ".md": UploadCategoryDocument,
	".markdown": UploadCategoryDocument, ".csv": UploadCategoryDocument, ".tsv": UploadCategoryDocument,
	".rtf": UploadCategoryDocument, ".odt": UploadCategoryDocument, ".ods": UploadCategoryDocument,
	".odp": UploadCategoryDocument, ".json": UploadCategoryDocument, ".xml": UploadCategoryDocument,
	".html": UploadCategoryDocument, ".htm": UploadCategoryDocument, ".epub": UploadCategoryDocument,
	// 代码与纯文本
	".js": UploadCategoryCode, ".mjs": UploadCategoryCode, ".cjs": UploadCategoryCode,
	".jsx": UploadCategoryCode, ".ts": UploadCategoryCode, ".tsx": UploadCategoryCode,
	".py": UploadCategoryCode, ".rb": UploadCategoryCode, ".go": UploadCategoryCode,
	".rs": UploadCategoryCode, ".java": UploadCategoryCode, ".c": UploadCategoryCode,
	".h": UploadCategoryCode, ".cpp": UploadCategoryCode, ".hpp": UploadCategoryCode,
	".cs": UploadCategoryCode, ".php": UploadCategoryCode, ".sh": UploadCategoryCode,
	".bash": UploadCategoryCode, ".zsh": UploadCategoryCode, ".sql": UploadCategoryCode,
	".yaml": UploadCategoryCode, ".yml": UploadCategoryCode, ".toml": UploadCategoryCode,
	".ini": UploadCategoryCode, ".css": UploadCategoryCode, ".scss": UploadCategoryCode,
	".less": UploadCategoryCode, ".vue": UploadCategoryCode, ".svelte": UploadCategoryCode,
	".swift": UploadCategoryCode, ".kt": UploadCategoryCode, ".kts": UploadCategoryCode,
	".lua": UploadCategoryCode, ".pl": UploadCategoryCode, ".r": UploadCategoryCode,
	".dart": UploadCategoryCode,
	// 压缩包（项目 ZIP 导入）
	".zip": UploadCategoryZip,
}

// UploadCategoryForFile 按扩展名优先、MIME 兜底判定上传类别；不在白名单内返回 false。
func UploadCategoryForFile(fileName string, mimeType string) (UploadCategory, bool) {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(fileName)))
	if category, ok := uploadExtensionCategories[ext]; ok {
		return category, true
	}
	mediaType := strings.ToLower(strings.TrimSpace(strings.SplitN(mimeType, ";", 2)[0]))
	switch {
	case strings.HasPrefix(mediaType, "image/"):
		return UploadCategoryImage, true
	case strings.HasPrefix(mediaType, "video/"):
		return UploadCategoryVideo, true
	case strings.HasPrefix(mediaType, "audio/"):
		return UploadCategoryAudio, true
	case mediaType == "application/pdf":
		return UploadCategoryDocument, true
	case mediaType == "application/zip" || mediaType == "application/x-zip-compressed":
		return UploadCategoryZip, true
	}
	return "", false
}

// UploadAllowedExtensions 返回排序后的白名单扩展名清单（含点号），供测试与提示使用。
func UploadAllowedExtensions() []string {
	extensions := make([]string, 0, len(uploadExtensionCategories))
	for ext := range uploadExtensionCategories {
		extensions = append(extensions, ext)
	}
	sort.Strings(extensions)
	return extensions
}

// validateUploadFileType 校验用户上传文件的类型是否在白名单内，返回中文错误。
func validateUploadFileType(fileName string, mimeType string) error {
	if _, ok := UploadCategoryForFile(fileName, mimeType); ok {
		return nil
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(fileName)))
	if ext == "" {
		return BadAuthRequest("不支持的文件格式：文件缺少扩展名，仅支持图片、视频、音频、文档、代码和 ZIP 压缩包")
	}
	return BadAuthRequest(fmt.Sprintf("不支持的文件格式 %s：仅支持图片、视频、音频、文档、代码和 ZIP 压缩包", ext))
}

// validateUploadFile 在类型校验之外补充空文件与单文件上限校验；limitMB <= 0 表示不检查上限。
func validateUploadFile(fileName string, mimeType string, size int64, limitMB int64) error {
	if size <= 0 {
		return BadAuthRequest("上传文件不能为空")
	}
	if limitMB > 0 && size >= megabytes(limitMB) {
		return BadAuthRequest(fmt.Sprintf("单个上传文件必须小于 %dMB", limitMB))
	}
	return validateUploadFileType(fileName, mimeType)
}
