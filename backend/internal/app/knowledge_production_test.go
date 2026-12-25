package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func TestEpisodeNarrationSaveAndRead(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	empty, err := svc.EpisodeNarration("usr-drama", project, episodeID)
	if err != nil || empty.Text != "" || empty.WordCount != 0 {
		t.Fatalf("empty narration = %+v err %v", empty, err)
	}
	saved, err := svc.SaveEpisodeNarration("usr-drama", project, episodeID, "每天打开手机，有一句话，只说给你听。")
	if err != nil || saved.WordCount == 0 || saved.UpdatedAt == nil {
		t.Fatalf("saved narration = %+v err %v", saved, err)
	}
	read, err := svc.EpisodeNarration("usr-drama", project, episodeID)
	if err != nil || read.Text != saved.Text {
		t.Fatalf("read narration = %+v err %v", read, err)
	}
	if _, err := svc.SaveEpisodeNarration("other-user", project, episodeID, "越权"); err == nil {
		t.Fatal("foreign user must not save narration")
	}
	if _, err := svc.SaveEpisodeNarration("usr-drama", project, "missing", "内容"); err == nil || !strings.Contains(err.Error(), "分集") {
		t.Fatalf("missing episode error = %v", err)
	}
}

func TestGenerateEpisodeSubtitlesFromNarrationAndShots(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	script := strings.Join([]string{
		"## 2. 分镜脚本总表",
		"",
		"| 镜 | 时间 | 板块 | 画面 | 字幕 | 口播 |",
		"|----|------|------|------|------|------|",
		"| 1 | 0-3s | 钩子 | 画面一 | 每天一句话 | 每天打开手机，有一句话，只说给你听。 |",
		"| 2 | 3-6s | 正文 | 画面二 | 传统文化生活参考 | 这是每日谶语，你个人的命理智能体。 |",
	}, "\n")
	if _, err := svc.ImportKnowledgeScript("usr-drama", project, ImportKnowledgeScriptRequest{Content: script, Confirm: true, EpisodeID: episodeID}); err != nil {
		t.Fatal(err)
	}
	// 没有口播稿时按镜头字幕生成。
	byShots, err := svc.GenerateEpisodeSubtitles("usr-drama", project, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if byShots.Source != "shots" || byShots.Segments != 2 || !strings.Contains(byShots.SRT, "每天一句话") || !strings.Contains(byShots.SRT, "00:00:03,000 --> 00:00:06,000") {
		t.Fatalf("shot srt = %+v", byShots)
	}
	// 保存口播稿后按口播稿生成并覆盖。
	if _, err := svc.SaveEpisodeNarration("usr-drama", project, episodeID, "每天打开手机，有一句话，只说给你听。这是每日谶语，你个人的命理智能体。"); err != nil {
		t.Fatal(err)
	}
	byNarration, err := svc.GenerateEpisodeSubtitles("usr-drama", project, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if byNarration.Source != "narration" || byNarration.Segments != 2 || !strings.Contains(byNarration.SRT, "每天打开手机") {
		t.Fatalf("narration srt = %+v", byNarration)
	}
	stored, err := svc.EpisodeSubtitles("usr-drama", project, episodeID)
	if err != nil || stored.SRT != byNarration.SRT || stored.Segments != 2 {
		t.Fatalf("stored subtitles = %+v err %v", stored, err)
	}
	// 口播稿过长时裁剪并给出提示。
	if _, err := svc.SaveEpisodeNarration("usr-drama", project, episodeID, strings.Repeat("很长的口播内容。", 200)); err != nil {
		t.Fatal(err)
	}
	clipped, err := svc.GenerateEpisodeSubtitles("usr-drama", project, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if clipped.Warning == "" || clipped.Segments == 0 {
		t.Fatalf("clipped subtitles = %+v", clipped)
	}
}

func TestGenerateEpisodeSubtitlesRejectsEmptyContent(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	if _, err := svc.GenerateEpisodeSubtitles("usr-drama", project, episodeID); err == nil || !strings.Contains(err.Error(), "无法生成字幕") {
		t.Fatalf("empty subtitles error = %v", err)
	}
}

func TestGenerateEpisodeNarrationCreatesTextTask(t *testing.T) {
	svc, fake := newDramaTestService(t)
	if err := fake.db.Create(&model.CreditAccount{ID: "credit-usr-drama", Kind: "personal", UserID: "usr-drama", AvailableMicrocredits: 100_000_000}).Error; err != nil {
		t.Fatal(err)
	}
	project := newDramaMaterialProject(t, svc, "口播稿生成")
	if err := fake.db.Create(&model.ModelChannel{ID: "ch", Name: "测试渠道", Scope: model.ChannelScopeSystem, Enabled: true, APIFormat: "legacy", BaseURL: "https://example.invalid", APIKey: "test"}).Error; err != nil {
		t.Fatal(err)
	}
	textCapability := `{"version":1,"text":{"contextWindowTokens":128000,"maxOutputTokens":8192,"references":{"promptMaxChars":20000,"maxImages":4,"maxImageBytes":10485760}}}`
	if err := fake.db.Create(&model.ChannelModel{ID: "drama-text", ChannelID: "ch", ModelKey: "text", ProviderModelKey: "text", Capability: "text", Protocol: model.ChannelInterfaceChatCompletion, CapabilityConfigJSON: textCapability, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}
	priceTier := newSelectionPriceTier("drama-text-tier", "{}", "text", "fixed_request")
	priceTier.ChannelModelID = "drama-text"
	if err := fake.db.Create(&priceTier).Error; err != nil {
		t.Fatal(err)
	}
	episode := model.DramaEpisode{ID: "ep-narr", ProjectID: project, Number: 1, Title: "第 1 集", Stage: model.DramaEpisodeScript, DurationMs: 120000}
	if err := fake.db.Create(&episode).Error; err != nil {
		t.Fatal(err)
	}
	view, err := svc.GenerateEpisodeNarration("usr-drama", project, episode.ID)
	if err != nil {
		t.Fatalf("GenerateEpisodeNarration() error = %v", err)
	}
	if view.TaskID == "" || !strings.Contains(view.Prompt, "只输出口播稿正文") || !strings.Contains(view.Prompt, "约 120 秒") {
		t.Fatalf("view = %+v", view)
	}
	var task model.Task
	if err := fake.db.First(&task, "id = ?", view.TaskID).Error; err != nil {
		t.Fatal(err)
	}
	if task.Type != "canvas_text" || task.UserID != "usr-drama" {
		t.Fatalf("task = %+v", task)
	}
}
