package app

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func buildProjectZipBytes(t *testing.T, files map[string]string) []byte {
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

func newZipImportTestService(t *testing.T) (*Service, string, string) {
	t.Helper()
	svc, fake := newDramaTestService(t)
	svc.dataDir = t.TempDir()
	project := newDramaMaterialProject(t, svc, "知识视频ZIP")
	episode := model.DramaEpisode{ID: "ep-1", ProjectID: project, Number: 1, Title: "第 1 集", Stage: model.DramaEpisodeScript}
	if err := fake.db.Create(&episode).Error; err != nil {
		t.Fatal(err)
	}
	return svc, project, episode.ID
}

func TestProjectZipImportExtractsFilesAndSkipsUnsupported(t *testing.T) {
	svc, project, _ := newZipImportTestService(t)
	data := buildProjectZipBytes(t, map[string]string{
		"videos/shot05a-daily.webm": "fake-webm-bytes",
		"docs/讲义.md":                "# 国学讲义\n文化学习",
		"code/helper.mjs":           "export const shots = 19;",
		"tool.exe":                  "MZ",
		"__MACOSX/._junk":           "junk",
	})
	result, err := svc.ImportProjectZip("usr-drama", project, "project", "", data)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 3 || result.Skipped != 1 || result.Failed != 0 {
		t.Fatalf("result = %+v", result)
	}
	imported := map[string]ProjectZipImportItem{}
	for _, item := range result.Items {
		imported[item.Path] = item
	}
	webm := imported["videos/shot05a-daily.webm"]
	if webm.ResourceID == "" || webm.Category != "video" {
		t.Fatalf("webm item = %+v", webm)
	}
	doc := imported["docs/讲义.md"]
	if doc.ResourceID == "" || doc.Category != "document" {
		t.Fatalf("doc item = %+v", doc)
	}
	if _, err := svc.ResourceDocumentText("usr-drama", doc.ResourceID); err != nil {
		t.Fatalf("extracted document text missing: %v", err)
	}
	if imported["tool.exe"].Status != "skipped" {
		t.Fatalf("exe should be skipped: %+v", imported["tool.exe"])
	}
	if _, exists := imported["__MACOSX/._junk"]; exists {
		t.Fatal("__MACOSX entries should be ignored")
	}
}

func TestLibraryZipImportUploadsResourcesWithoutProject(t *testing.T) {
	svc, _ := newDramaTestService(t)
	svc.dataDir = t.TempDir()
	data := buildProjectZipBytes(t, map[string]string{
		"素材/图片/测试图.png": "\x89PNG\r\n\x1a\nfake",
		"docs/讲义.md":    "# 国学讲义",
		"tool.exe":        "MZ",
	})
	result, err := svc.ImportLibraryZip("usr-drama", data)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 2 || result.Skipped != 1 || result.Failed != 0 {
		t.Fatalf("result = %+v", result)
	}
	byPath := map[string]ProjectZipImportItem{}
	for _, item := range result.Items {
		byPath[item.Path] = item
	}
	doc := byPath["docs/讲义.md"]
	if doc.ResourceID == "" || doc.Category != "document" || doc.Bytes == 0 || doc.MimeType == "" {
		t.Fatalf("doc item = %+v", doc)
	}
	if byPath["tool.exe"].Status != "skipped" {
		t.Fatalf("exe should be skipped: %+v", byPath["tool.exe"])
	}
	// 同一 ZIP 重复导入复用同一资源，不重复扣配额。
	again, err := svc.ImportLibraryZip("usr-drama", data)
	if err != nil {
		t.Fatal(err)
	}
	if again.Imported != 2 || again.Failed != 0 {
		t.Fatalf("repeat import = %+v", again)
	}
	for _, item := range again.Items {
		if item.ResourceID != byPath[item.Path].ResourceID && item.Status == "imported" {
			t.Fatalf("repeat import should reuse resource: %+v", item)
		}
	}
}

func TestProjectZipImportRejectsPathTraversal(t *testing.T) {
	svc, project, _ := newZipImportTestService(t)
	data := buildProjectZipBytes(t, map[string]string{
		"../evil.txt":  "evil",
		"docs/正常文件.md": "正常",
	})
	if _, err := svc.ImportProjectZip("usr-drama", project, "project", "", data); err == nil || !strings.Contains(err.Error(), "路径穿越") {
		t.Fatalf("path traversal error = %v", err)
	}
}

func TestProjectZipImportRejectsTooManyFiles(t *testing.T) {
	svc, project, _ := newZipImportTestService(t)
	files := make(map[string]string, projectZipMaxFiles+1)
	for index := 0; index <= projectZipMaxFiles; index++ {
		files[fmt.Sprintf("files/note-%d.txt", index)] = "x"
	}
	if _, err := svc.ImportProjectZip("usr-drama", project, "project", "", buildProjectZipBytes(t, files)); err == nil || !strings.Contains(err.Error(), "文件数量") {
		t.Fatalf("too many files error = %v", err)
	}
}

func TestProjectZipImportBindsEpisodeAssets(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	data := buildProjectZipBytes(t, map[string]string{
		"videos/shot05a-daily.webm": "fake-webm-bytes",
		"videos/shot06a-zeri.webm":  "fake-webm-bytes-2",
	})
	result, err := svc.ImportProjectZip("usr-drama", project, "episode:"+episodeID, model.EpisodeAssetRoleFootage, data)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 2 {
		t.Fatalf("result = %+v", result)
	}
	assets, err := svc.EpisodeAssets("usr-drama", project, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if len(assets) != 2 || assets[0].Role != model.EpisodeAssetRoleFootage || assets[0].FolderPath != "" {
		t.Fatalf("episode assets = %+v", assets)
	}
	// 重复导入同一 ZIP：资源幂等复用，分集绑定已存在时记 skipped。
	again, err := svc.ImportProjectZip("usr-drama", project, "episode:"+episodeID, model.EpisodeAssetRoleFootage, data)
	if err != nil {
		t.Fatal(err)
	}
	if again.Skipped != 2 || again.Imported != 0 {
		t.Fatalf("repeat import = %+v", again)
	}
}

func TestProjectZipImportRejectsUnknownEpisode(t *testing.T) {
	svc, project, _ := newZipImportTestService(t)
	data := buildProjectZipBytes(t, map[string]string{"docs/note.md": "x"})
	if _, err := svc.ImportProjectZip("usr-drama", project, "episode:missing", "", data); err == nil || !strings.Contains(err.Error(), "分集") {
		t.Fatalf("unknown episode error = %v", err)
	}
}

func TestEpisodeAssetCRUDAndRoleValidation(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	resource, err := svc.UploadResourceFile("usr-drama", "讲义.md", int64(len("文化学习")), "file", 0, 0, 0, bytes.NewReader([]byte("文化学习")), "episode-asset-test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateEpisodeAsset("usr-drama", project, episodeID, CreateEpisodeAssetRequest{ResourceID: resource.ID, Role: "invalid"}); err == nil {
		t.Fatal("invalid role should be rejected")
	}
	created, err := svc.CreateEpisodeAsset("usr-drama", project, episodeID, CreateEpisodeAssetRequest{ResourceID: resource.ID, Role: model.EpisodeAssetRoleContext, TimeRanges: []EpisodeAssetTimeRange{{StartMs: 0, EndMs: 3000}}})
	if err != nil {
		t.Fatal(err)
	}
	if created.Name == "" || len(created.TimeRanges) != 1 || created.Missing {
		t.Fatalf("created = %+v", created)
	}
	if _, err := svc.CreateEpisodeAsset("usr-drama", project, episodeID, CreateEpisodeAssetRequest{ResourceID: resource.ID, Role: model.EpisodeAssetRoleContext}); err == nil || !strings.Contains(err.Error(), "已绑定") {
		t.Fatalf("duplicate bind error = %v", err)
	}
	if _, err := svc.CreateEpisodeAsset("usr-drama", project, episodeID, CreateEpisodeAssetRequest{ResourceID: resource.ID, Role: model.EpisodeAssetRoleFootage, TimeRanges: []EpisodeAssetTimeRange{{StartMs: 3000, EndMs: 1000}}}); err == nil || !strings.Contains(err.Error(), "时间片段") {
		t.Fatalf("invalid time range error = %v", err)
	}
	updated, err := svc.UpdateEpisodeAsset("usr-drama", project, episodeID, created.ID, UpdateEpisodeAssetRequest{Role: ptrString(model.EpisodeAssetRoleFootage), Name: ptrString("成片素材")})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Role != model.EpisodeAssetRoleFootage || updated.Name != "成片素材" {
		t.Fatalf("updated = %+v", updated)
	}
	if err := svc.DeleteEpisodeAsset("usr-drama", project, episodeID, created.ID); err != nil {
		t.Fatal(err)
	}
	assets, err := svc.EpisodeAssets("usr-drama", project, episodeID)
	if err != nil || len(assets) != 0 {
		t.Fatalf("after delete assets = %+v err %v", assets, err)
	}
}

func ptrString(value string) *string { return &value }
