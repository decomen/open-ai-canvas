package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func knowledgeScriptImportSample() string {
	return strings.Join([]string{
		"# 易和太微 App 宣传视频 · 分镜脚本（竖屏 9:16 · 约 2 分钟）",
		"",
		"## 2. 分镜脚本总表",
		"",
		"| 镜 | 时间 | 板块 | 画面（详见 §3） | 字幕 | 口播 |",
		"|----|------|------|----------------|------|------|",
		"| 1 | 0-3s | 钩子 | 清晨手机亮起 | 每天一句话，只说给你听 | 每天打开手机，有一句话，只说给你听。 |",
		"| 2 | 3-8s | 一·谶语 | 真实录屏 daily | 每日谶语 · 你的专属命理智能体 | 这是每日谶语，你个人的命理智能体。 |",
		"| 3 | 8-16s | 一·谶语 | 真实录屏：谶语正文 | 不是星座运势 | 不是星座运势——结合你的生辰与当天干支。 |",
		"| 4 | 16-22s | 转场 | 光粒汇成命盘星轨 | 它为什么懂你？ | 它为什么懂你？ |",
		"| 尾 | +2s | 合规 | 米白底小字渐显 | 内容仅供文化学习与传统文化生活参考 | — |",
		"",
		"## 3. 逐镜画面提示词与执行说明",
		"",
		"### 镜1 · 开场钩子（0-3s）｜AI 文生视频",
		"> 竖屏实拍感画面：清晨柔和窗光，年轻人拿起手机。",
		"",
		"- 音效：清晨鸟鸣",
		"",
		"## 4. 口播稿全文",
		"",
		"```text",
		"每天打开手机，有一句话，只说给你听。",
		"```",
		"",
		"## 5. 素材对照表",
		"",
		"### 5.1 已备素材映射",
		"",
		"| 已备素材 | 服务新镜号 | 说明 |",
		"|---------|-----------|------|",
		"| `videos/shot05a-daily.webm` | 镜2、镜3 | 每日谶语板块现有录屏 |",
		"| `videos/shot03-bazi.webm` | 镜4 | 四柱盘面 |",
		"",
		"## 6. 合规红线",
		"",
		"- **不得出现**：改运 / 转运 / 必准。",
	}, "\n")
}

func TestImportKnowledgeScriptPreviewDoesNotPersist(t *testing.T) {
	svc, project, _ := newZipImportTestService(t)
	before, err := svc.repo.DramaEpisodes(project)
	if err != nil {
		t.Fatal(err)
	}
	result, err := svc.ImportKnowledgeScript("usr-drama", project, ImportKnowledgeScriptRequest{Content: knowledgeScriptImportSample()})
	if err != nil {
		t.Fatal(err)
	}
	if result.Mode != "preview" || result.ShotCount != 5 || result.DurationMs != 22000+2000 {
		t.Fatalf("preview = %+v", result)
	}
	if len(result.Shots) != 5 || result.Shots[0].Subtitle != "每天一句话，只说给你听" || result.Shots[0].Dialogue != "每天打开手机，有一句话，只说给你听。" {
		t.Fatalf("preview shots = %+v", result.Shots)
	}
	if len(result.ShotPrompts) != 1 || !strings.Contains(result.ShotPrompts[0].Prompt, "清晨柔和窗光") {
		t.Fatalf("preview prompts = %+v", result.ShotPrompts)
	}
	if len(result.ComplianceCandidates) != 1 || !strings.Contains(result.ComplianceCandidates[0], "改运") {
		t.Fatalf("compliance candidates = %+v", result.ComplianceCandidates)
	}
	after, err := svc.repo.DramaEpisodes(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("preview must not create episodes: before %d after %d", len(before), len(after))
	}
}

func TestImportKnowledgeScriptConfirmPersistsEpisodeAndShots(t *testing.T) {
	svc, project, _ := newZipImportTestService(t)
	result, err := svc.ImportKnowledgeScript("usr-drama", project, ImportKnowledgeScriptRequest{Content: knowledgeScriptImportSample(), Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Mode != "imported" || result.EpisodeID == "" {
		t.Fatalf("imported = %+v", result)
	}
	episode, err := svc.repo.DramaEpisode(project, result.EpisodeID)
	if err != nil {
		t.Fatal(err)
	}
	if episode.ShotCount != 5 || episode.DurationMs != 24000 || episode.Stage != model.DramaEpisodeReview || !episode.Passthrough {
		t.Fatalf("episode = %+v", episode)
	}
	shots, err := svc.repo.DramaShots(result.EpisodeID)
	if err != nil {
		t.Fatal(err)
	}
	if len(shots) != 5 {
		t.Fatalf("shots = %d", len(shots))
	}
	first := shots[0]
	if first.SourceNumber != "1" || first.DurationMs != 3000 || first.Subtitle != "每天一句话，只说给你听" || first.Dialogue != "每天打开手机，有一句话，只说给你听。" || first.Speaker != "旁白" {
		t.Fatalf("first shot = %+v", first)
	}
	if first.SegmentTitle != "钩子" || first.SegmentIndex != 0 || shots[2].SegmentTitle != "一·谶语" || shots[2].SegmentIndex != 1 || shots[4].SegmentTitle != "合规" {
		t.Fatalf("segments = %+v %+v %+v", first, shots[2], shots[4])
	}
	content, err := svc.repo.KnowledgeEpisodeContent(result.EpisodeID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content.NarrationText, "每天打开手机") {
		t.Fatalf("narration content = %+v", content)
	}
}

func TestImportKnowledgeScriptMatchesUploadedAssets(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	zipData := buildProjectZipBytes(t, map[string]string{
		"videos/shot05a-daily.webm": "fake-webm-bytes",
	})
	if _, err := svc.ImportProjectZip("usr-drama", project, "episode:"+episodeID, model.EpisodeAssetRoleFootage, zipData); err != nil {
		t.Fatal(err)
	}
	result, err := svc.ImportKnowledgeScript("usr-drama", project, ImportKnowledgeScriptRequest{Content: knowledgeScriptImportSample(), Confirm: true, EpisodeID: episodeID})
	if err != nil {
		t.Fatal(err)
	}
	matched := map[string]KnowledgeScriptAssetMatch{}
	for _, match := range result.AssetMatches {
		matched[match.Asset] = match
	}
	daily := matched["videos/shot05a-daily.webm"]
	if daily.Status != "matched" || daily.ResourceID == "" || daily.EpisodeAssetID == "" {
		t.Fatalf("daily match = %+v", daily)
	}
	bazi := matched["videos/shot03-bazi.webm"]
	if bazi.Status != "pending" {
		t.Fatalf("bazi match = %+v", bazi)
	}
	pendingText := ""
	for _, item := range result.PendingAssets {
		pendingText += item.Content + " "
	}
	if !strings.Contains(pendingText, "shot03-bazi.webm") {
		t.Fatalf("pending assets should mention missing file: %+v", result.PendingAssets)
	}
	assets, err := svc.EpisodeAssets("usr-drama", project, episodeID)
	if err != nil || len(assets) != 1 || assets[0].Name != "videos/shot05a-daily.webm" {
		t.Fatalf("episode assets = %+v err %v", assets, err)
	}
}

func TestImportKnowledgeScriptRejectsInvalidContent(t *testing.T) {
	svc, project, _ := newZipImportTestService(t)
	if _, err := svc.ImportKnowledgeScript("usr-drama", project, ImportKnowledgeScriptRequest{Content: "没有分镜表"}); err == nil || !strings.Contains(err.Error(), "分镜表") {
		t.Fatalf("invalid content error = %v", err)
	}
	bad := "## 2. 分镜\n\n| 镜 | 时间 | 画面 | 口播 |\n|---|---|---|---|\n| 1 | abc | 画面 | 口播 |\n"
	if _, err := svc.ImportKnowledgeScript("usr-drama", project, ImportKnowledgeScriptRequest{Content: bad}); err == nil || !strings.Contains(err.Error(), "时间码") {
		t.Fatalf("bad duration error = %v", err)
	}
	if _, err := svc.ImportKnowledgeScript("usr-drama", project, ImportKnowledgeScriptRequest{Content: knowledgeScriptImportSample(), Confirm: true, EpisodeID: "missing"}); err == nil || !strings.Contains(err.Error(), "分集") {
		t.Fatalf("missing episode error = %v", err)
	}
}
