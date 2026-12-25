package app

import (
	"archive/zip"
	"bytes"
	"os"
	"strings"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/production"
)

// 真实样片端到端验收：用《易和太微》19 镜脚本与本机 .local/promo-rec 录屏素材，
// 跑通「创建作品（国学题材 + 国潮科技风格）→ 脚本导入 → ZIP 导入素材 → 素材匹配 → 题材/锁风格提示词 → 合规 → 字幕」。
func TestKnowledgeVideoAcceptanceWithRealScriptAndRecordings(t *testing.T) {
	scriptPath := "../../../../../tw-ai-workspace/docs/商业设计/易和太微App宣传视频_分镜脚本_竖屏40s.md"
	scriptBytes, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Skipf("真实脚本样本不存在：%v", err)
	}
	videoDir := "../../../../../tw-ai-workspace/.local/promo-rec/videos"
	daily, err := os.ReadFile(videoDir + "/shot05a-daily.webm")
	if err != nil {
		t.Skipf("本机录屏素材不存在：%v", err)
	}
	bazi, err := os.ReadFile(videoDir + "/shot03-bazi.webm")
	if err != nil {
		t.Skipf("本机录屏素材不存在：%v", err)
	}

	svc, _ := newDramaTestService(t)
	svc.dataDir = t.TempDir()
	settings := DramaSettings{
		Settings: production.Settings{
			GenreID:     model.KnowledgeGenreBuiltinGuoxue,
			StyleName:   "国潮科技·易和太微",
			StylePrompt: "表现形式：国潮科技知识视频质感，宣纸米白底配中国红（#C94A44 / #C62828）与鎏金点缀。色彩光影：中国红主色、宣纸米白留白、鎏金线条点缀",
			Mode:        production.ProductionModeKnowledge,
		},
		Models:    fakeDramaModels,
		MediaMode: DramaMediaManual,
	}
	summary, err := svc.CreateDrama("usr-drama", CreateDramaRequest{Name: "易和太微宣传视频", Settings: settings, Chapters: []DramaChapterInput{{Title: "分镜脚本", Text: string(scriptBytes)}}})
	if err != nil {
		t.Fatal(err)
	}
	projectID := summary.Project.ID

	// 1) 整份脚本导入（确认落库）：19 镜 + 尾板 = 20 行，总时长 120s + 2s。
	imported, err := svc.ImportKnowledgeScript("usr-drama", projectID, ImportKnowledgeScriptRequest{Content: string(scriptBytes), FileName: "易和太微.md", Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	if imported.Mode != "imported" || imported.EpisodeID == "" || imported.ShotCount != 20 || imported.DurationMs != 122000 {
		t.Fatalf("imported = %+v", imported)
	}
	if imported.Narration == "" || len(imported.ComplianceCandidates) == 0 {
		t.Fatalf("narration=%d candidates=%d", len(imported.Narration), len(imported.ComplianceCandidates))
	}
	episodeID := imported.EpisodeID
	episode, err := svc.repo.DramaEpisode(projectID, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if episode.ShotCount != 20 || episode.DurationMs != 122000 {
		t.Fatalf("episode = %+v", episode)
	}

	// 2) ZIP 导入本机录屏素材到分集（保留目录结构，Name = 路径）。
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range map[string][]byte{"videos/shot05a-daily.webm": daily, "videos/shot03-bazi.webm": bazi} {
		entry, createErr := writer.Create(name)
		if createErr != nil {
			t.Fatal(createErr)
		}
		if _, writeErr := entry.Write(content); writeErr != nil {
			t.Fatal(writeErr)
		}
	}
	if closeErr := writer.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	zipResult, err := svc.ImportProjectZip("usr-drama", projectID, "episode:"+episodeID, model.EpisodeAssetRoleFootage, buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if zipResult.Imported != 2 || zipResult.Failed != 0 {
		t.Fatalf("zip = %+v", zipResult)
	}

	// 3) 再次导入脚本：素材对照自动匹配（shot05a-daily → 镜2/3/4；shot03-bazi → 镜14/17）。
	matchedResult, err := svc.ImportKnowledgeScript("usr-drama", projectID, ImportKnowledgeScriptRequest{Content: string(scriptBytes), Confirm: true, EpisodeID: episodeID})
	if err != nil {
		t.Fatal(err)
	}
	matched := map[string]KnowledgeScriptAssetMatch{}
	for _, match := range matchedResult.AssetMatches {
		matched[match.Asset] = match
	}
	if matched["videos/shot05a-daily.webm"].Status != "matched" || matched["videos/shot03-bazi.webm"].Status != "matched" {
		t.Fatalf("matches = %+v", matchedResult.AssetMatches)
	}
	if len(matchedResult.PendingAssets) == 0 {
		t.Fatal("expected pending assets for un-uploaded recordings")
	}

	// 4) 题材与锁风格：分集参考图注入段提示词。
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")
	refResource, err := svc.UploadResourceFile("usr-drama", "国风参考.png", int64(len(png)), "image", 512, 512, 0, bytes.NewReader(png), "acceptance-ref")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateEpisodeAsset("usr-drama", projectID, episodeID, CreateEpisodeAssetRequest{ResourceID: refResource.ID, Role: model.EpisodeAssetRoleReference, Name: "国风参考图"}); err != nil {
		t.Fatal(err)
	}
	shots, err := svc.repo.DramaShots(episodeID)
	if err != nil {
		t.Fatal(err)
	}
	_, productionRow, err := svc.dramaForUser("usr-drama", projectID)
	if err != nil {
		t.Fatal(err)
	}
	parsed := parseDramaSettings(productionRow.SettingsJSON)
	drafts := svc.buildDramaSegmentDrafts(parsed, parseDramaBibleMeta(""), shots, nil, nil)
	if len(drafts) == 0 {
		t.Fatal("no segment drafts")
	}
	prompt := production.SegmentVideoPrompt(drafts[0].input)
	if !strings.Contains(prompt, "【题材规则") || !strings.Contains(prompt, "【锁风格】") {
		t.Fatalf("segment prompt missing genre/style lock: %s", prompt)
	}

	// 5) 合规：原始脚本口播应通过；写入含禁用词的口播稿应阻断。
	passed, err := svc.CheckEpisodeCompliance("usr-drama", projectID, episodeID, "all")
	if err != nil {
		t.Fatal(err)
	}
	if passed.Status != model.ComplianceStatusPassed {
		t.Fatalf("original script compliance = %+v", passed)
	}
	if _, err := svc.SaveEpisodeNarration("usr-drama", projectID, episodeID, "这个产品能帮你改运。"); err != nil {
		t.Fatal(err)
	}
	blocked, err := svc.CheckEpisodeCompliance("usr-drama", projectID, episodeID, "narration")
	if err != nil {
		t.Fatal(err)
	}
	if blocked.Status != model.ComplianceStatusBlocked || len(blocked.Hits) == 0 {
		t.Fatalf("blocked = %+v", blocked)
	}

	// 6) 恢复原始口播稿并生成字幕。
	if _, err := svc.SaveEpisodeNarration("usr-drama", projectID, episodeID, imported.Narration); err != nil {
		t.Fatal(err)
	}
	subtitles, err := svc.GenerateEpisodeSubtitles("usr-drama", projectID, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if subtitles.Source != "narration" || subtitles.Segments == 0 || !strings.Contains(subtitles.SRT, "每天打开手机") {
		t.Fatalf("subtitles = %+v", subtitles)
	}

	// 7) 分集素材与资源引用保护。
	assets, err := svc.EpisodeAssets("usr-drama", projectID, episodeID)
	if err != nil || len(assets) < 3 {
		t.Fatalf("assets = %+v err %v", assets, err)
	}
	references, err := svc.repo.DramaResourceReferences("usr-drama", []string{refResource.ID})
	if err != nil || len(references) == 0 {
		t.Fatalf("resource reference protection missing: %+v err %v", references, err)
	}
}
