package app

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
	"yingce/backend/internal/model"
)

// 项目 ZIP 导入：上传压缩包后按白名单逐个文件入库（保留目录结构存进文件名/路径），
// 可绑定到项目素材库或指定分集；路径穿越、软链接、超限等致命错误在落库前整体拒绝。
const (
	projectZipMaxFiles      = 500
	projectZipMaxFileBytes  = 200 << 20
	projectZipMaxTotalBytes = 2 << 30
)

type ProjectZipImportItem struct {
	Path       string `json:"path"`
	Status     string `json:"status"`
	ResourceID string `json:"resourceId,omitempty"`
	Category   string `json:"category,omitempty"`
	Role       string `json:"role,omitempty"`
	Error      string `json:"error,omitempty"`
	// 资源元数据：素材库直接导入 ZIP 时前端据此创建素材记录（项目导入不填）。
	MimeType   string `json:"mimeType,omitempty"`
	Bytes      int64  `json:"bytes,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	DurationMs int64  `json:"durationMs,omitempty"`
}

type ProjectZipImportResult struct {
	Imported int                    `json:"imported"`
	Skipped  int                    `json:"skipped"`
	Failed   int                    `json:"failed"`
	Items    []ProjectZipImportItem `json:"items"`
}

type projectZipEntry struct {
	path     string
	category UploadCategory
	content  []byte
}

func (s *Service) ImportProjectZip(userID, projectID, target, role string, data []byte) (ProjectZipImportResult, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return ProjectZipImportResult{}, err
	}
	target = strings.TrimSpace(target)
	episodeID := ""
	if target != "" && target != "project" {
		if !strings.HasPrefix(target, "episode:") {
			return ProjectZipImportResult{}, BadAuthRequest("导入目标无效：仅支持 project 或 episode:<分集ID>")
		}
		episodeID = strings.TrimSpace(strings.TrimPrefix(target, "episode:"))
		if episodeID == "" {
			return ProjectZipImportResult{}, BadAuthRequest("导入目标缺少分集 ID")
		}
		if _, episodeErr := s.repo.DramaEpisode(project.ID, episodeID); episodeErr != nil {
			return ProjectZipImportResult{}, BadAuthRequest("分集不存在或不属于当前作品")
		}
	}
	role = strings.TrimSpace(role)
	if role == "" {
		role = model.EpisodeAssetRoleFootage
	}
	if !model.ValidEpisodeAssetRole(role) {
		return ProjectZipImportResult{}, BadAuthRequest("素材用途无效，仅支持 reference / footage / context / audio")
	}
	entries, skipped, err := readProjectZipEntries(data)
	if err != nil {
		return ProjectZipImportResult{}, err
	}
	result := ProjectZipImportResult{Items: make([]ProjectZipImportItem, 0, len(entries)+len(skipped))}
	result.Items = append(result.Items, skipped...)
	result.Skipped = len(skipped)
	for _, entry := range entries {
		digest := sha256.Sum256(entry.content)
		identity := fmt.Sprintf("zip:%s:%s:%s", project.ID, entry.path, hex.EncodeToString(digest[:]))
		resource, uploadErr := s.UploadResourceFile(userID, entry.path, int64(len(entry.content)), "file", 0, 0, 0, bytes.NewReader(entry.content), identity)
		if uploadErr != nil {
			result.Failed++
			result.Items = append(result.Items, ProjectZipImportItem{Path: entry.path, Status: "failed", Category: string(entry.category), Error: uploadErr.Error()})
			continue
		}
		item := ProjectZipImportItem{Path: entry.path, Status: "imported", ResourceID: resource.ID, Category: string(entry.category), Role: role}
		if episodeID != "" {
			_, bindErr := s.CreateEpisodeAsset(userID, project.ID, episodeID, CreateEpisodeAssetRequest{ResourceID: resource.ID, Role: role, Name: entry.path})
			if bindErr != nil {
				item.Status = "skipped"
				item.Error = bindErr.Error()
				result.Skipped++
				result.Items = append(result.Items, item)
				continue
			}
		}
		result.Imported++
		result.Items = append(result.Items, item)
	}
	return result, nil
}

// ImportLibraryZip 把 ZIP 解压后的文件直接上传到用户资源库，不绑定作品；
// 素材库页面的“直接导入素材库”走这里，解压校验与项目 ZIP 导入共用同一套规则。
func (s *Service) ImportLibraryZip(userID string, data []byte) (ProjectZipImportResult, error) {
	entries, skipped, err := readProjectZipEntries(data)
	if err != nil {
		return ProjectZipImportResult{}, err
	}
	result := ProjectZipImportResult{Items: make([]ProjectZipImportItem, 0, len(entries)+len(skipped))}
	result.Items = append(result.Items, skipped...)
	result.Skipped = len(skipped)
	for _, entry := range entries {
		// 图片素材入库要求真实宽高（素材记录校验 width/height > 0），这里先探测再上传。
		width, height := 0, 0
		if entry.category == UploadCategoryImage {
			width, height = imageDimensions(entry.content)
		}
		digest := sha256.Sum256(entry.content)
		identity := fmt.Sprintf("zip:library:%s:%s:%s", userID, entry.path, hex.EncodeToString(digest[:]))
		resource, uploadErr := s.UploadResourceFile(userID, entry.path, int64(len(entry.content)), "file", width, height, 0, bytes.NewReader(entry.content), identity)
		if uploadErr != nil {
			result.Failed++
			result.Items = append(result.Items, ProjectZipImportItem{Path: entry.path, Status: "failed", Category: string(entry.category), Error: uploadErr.Error()})
			continue
		}
		result.Imported++
		result.Items = append(result.Items, ProjectZipImportItem{
			Path: entry.path, Status: "imported", ResourceID: resource.ID, Category: string(entry.category),
			MimeType: resource.MimeType, Bytes: resource.Size, Width: width, Height: height, DurationMs: resource.DurationMs,
		})
	}
	return result, nil
}

func readProjectZipEntries(data []byte) ([]projectZipEntry, []ProjectZipImportItem, error) {
	if len(data) == 0 {
		return nil, nil, BadAuthRequest("ZIP 文件为空")
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, BadAuthRequest("ZIP 文件无法解析")
	}
	if len(reader.File) > projectZipMaxFiles {
		return nil, nil, BadAuthRequest(fmt.Sprintf("ZIP 文件数量不能超过 %d 个", projectZipMaxFiles))
	}
	entries := make([]projectZipEntry, 0, len(reader.File))
	skipped := make([]ProjectZipImportItem, 0)
	seen := make(map[string]bool, len(reader.File))
	var totalBytes int64
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		if file.Mode()&os.ModeSymlink != 0 || !file.Mode().IsRegular() {
			return nil, nil, BadAuthRequest("ZIP 不能包含软链接或特殊文件")
		}
		normalized, pathErr := normalizeProjectZipPath(decodeProjectZipName(file))
		if pathErr != nil {
			return nil, nil, pathErr
		}
		if strings.HasPrefix(normalized, "__MACOSX/") || path.Base(normalized) == ".DS_Store" {
			continue
		}
		if seen[normalized] {
			return nil, nil, BadAuthRequest("ZIP 包含重复文件路径：" + normalized)
		}
		seen[normalized] = true
		category, ok := UploadCategoryForFile(normalized, "")
		if !ok {
			skipped = append(skipped, ProjectZipImportItem{Path: normalized, Status: "skipped", Error: "不支持的文件格式"})
			continue
		}
		if category == UploadCategoryZip {
			skipped = append(skipped, ProjectZipImportItem{Path: normalized, Status: "skipped", Error: "ZIP 内不支持嵌套压缩包"})
			continue
		}
		if file.UncompressedSize64 > projectZipMaxFileBytes {
			return nil, nil, BadAuthRequest("ZIP 中单个文件不能超过 200MB")
		}
		stream, openErr := file.Open()
		if openErr != nil {
			return nil, nil, BadAuthRequest("ZIP 文件无法读取：" + normalized)
		}
		content, readErr := io.ReadAll(io.LimitReader(stream, projectZipMaxFileBytes+1))
		closeErr := stream.Close()
		if readErr != nil || closeErr != nil {
			return nil, nil, BadAuthRequest("ZIP 文件无法读取：" + normalized)
		}
		if int64(len(content)) > projectZipMaxFileBytes {
			return nil, nil, BadAuthRequest("ZIP 中单个文件不能超过 200MB")
		}
		totalBytes += int64(len(content))
		if totalBytes > projectZipMaxTotalBytes {
			return nil, nil, BadAuthRequest("ZIP 解压后不能超过 2GB")
		}
		entries = append(entries, projectZipEntry{path: normalized, category: category, content: content})
	}
	if len(entries) == 0 && len(skipped) == 0 {
		return nil, nil, BadAuthRequest("ZIP 为空或没有可导入的文件")
	}
	return entries, skipped, nil
}

func decodeProjectZipName(file *zip.File) string {
	name := file.Name
	if utf8.ValidString(name) && !file.NonUTF8 {
		return name
	}
	decoded, err := io.ReadAll(transform.NewReader(strings.NewReader(name), simplifiedchinese.GBK.NewDecoder()))
	if err == nil && len(decoded) > 0 && utf8.Valid(decoded) {
		return string(decoded)
	}
	return name
}

func normalizeProjectZipPath(name string) (string, error) {
	normalized := strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")
	normalized = strings.TrimPrefix(normalized, "./")
	if normalized == "" || strings.HasPrefix(normalized, "/") || strings.Contains(normalized, ":") {
		return "", BadAuthRequest("ZIP 包含非法文件路径：" + name)
	}
	cleaned := path.Clean(normalized)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.Contains(cleaned, "/../") {
		return "", BadAuthRequest("ZIP 包含非法文件路径（路径穿越）：" + name)
	}
	return cleaned, nil
}
