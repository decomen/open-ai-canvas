package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/production"
)

func TestKnowledgeGenreBuiltinSeedsLoad(t *testing.T) {
	svc, _ := newDramaTestService(t)
	genres, err := svc.KnowledgeGenres("usr-drama")
	if err != nil {
		t.Fatal(err)
	}
	if len(genres) < 3 {
		t.Fatalf("builtin genres = %d, want >= 3", len(genres))
	}
	byID := map[string]KnowledgeGenreView{}
	for _, genre := range genres {
		byID[genre.ID] = genre
	}
	for _, id := range []string{model.KnowledgeGenreBuiltinGuoxue, model.KnowledgeGenreBuiltinTraditional, model.KnowledgeGenreBuiltinScience} {
		genre, ok := byID[id]
		if !ok {
			t.Fatalf("missing builtin genre %s", id)
		}
		if genre.Name == "" || genre.PlanRules == "" || genre.WriteRules == "" || genre.NarrationTemplate == "" || genre.DefaultStyleID == "" || len(genre.Keywords) == 0 || len(genre.ComplianceProfile) == 0 {
			t.Fatalf("incomplete genre %s: %+v", id, genre)
		}
		if !genre.Builtin || !genre.Editable {
			t.Fatalf("builtin flags = %+v", genre)
		}
	}
}

func TestKnowledgeGenreCustomCRUDAndValidation(t *testing.T) {
	svc, _ := newDramaTestService(t)
	if _, err := svc.KnowledgeGenres("usr-drama"); err != nil {
		t.Fatal(err)
	}
	created, err := svc.CreateKnowledgeGenre("usr-drama", KnowledgeGenreInput{
		Name: "节气科普", WriteRules: "按节气讲清来历与习俗", PlanRules: "每集一个节气", DefaultStyleID: "knowledge-guochao-keji", Keywords: []string{"节气", "科普"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Builtin || !created.Editable || created.UserID != "usr-drama" || created.Name != "节气科普" {
		t.Fatalf("created = %+v", created)
	}
	if _, err := svc.CreateKnowledgeGenre("usr-drama", KnowledgeGenreInput{Name: " "}); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("empty name error = %v", err)
	}
	if _, err := svc.CreateKnowledgeGenre("usr-drama", KnowledgeGenreInput{Name: "节气科普"}); err == nil || !strings.Contains(err.Error(), "同名") {
		t.Fatalf("duplicate name error = %v", err)
	}
	if _, err := svc.CreateKnowledgeGenre("usr-drama", KnowledgeGenreInput{Name: strings.Repeat("长", 81)}); err == nil || !strings.Contains(err.Error(), "80") {
		t.Fatalf("long name error = %v", err)
	}
	if _, err := svc.CreateKnowledgeGenre("usr-drama", KnowledgeGenreInput{Name: "超长规则", WriteRules: strings.Repeat("规", 4001)}); err == nil || !strings.Contains(err.Error(), "4000") {
		t.Fatalf("long rules error = %v", err)
	}
	updated, err := svc.UpdateKnowledgeGenre("usr-drama", created.ID, KnowledgeGenreInput{Name: "节气科普", WriteRules: "更新后的写作规则"})
	if err != nil || updated.WriteRules != "更新后的写作规则" {
		t.Fatalf("updated = %+v err %v", updated, err)
	}
	if err := svc.DeleteKnowledgeGenre("usr-drama", model.KnowledgeGenreBuiltinGuoxue); err == nil || !strings.Contains(err.Error(), "内置题材不能删除") {
		t.Fatalf("delete builtin error = %v", err)
	}
	if err := svc.DeleteKnowledgeGenre("usr-drama", created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.KnowledgeGenre("usr-drama", created.ID); err == nil {
		t.Fatal("deleted genre should not be found")
	}
}

func TestDramaGenreSnapshotAndPromptInjection(t *testing.T) {
	svc, _ := newDramaTestService(t)
	settings := DramaSettings{
		Settings:  production.Settings{GenreID: model.KnowledgeGenreBuiltinGuoxue},
		Models:    fakeDramaModels,
		MediaMode: DramaMediaManual,
	}
	summary, err := svc.CreateDrama("usr-drama", CreateDramaRequest{Name: "国学样片", Settings: settings, Chapters: []DramaChapterInput{{Title: "第一章", Text: "国学正文"}}})
	if err != nil {
		t.Fatal(err)
	}
	_, productionRow, err := svc.dramaForUser("usr-drama", summary.Project.ID)
	if err != nil {
		t.Fatal(err)
	}
	saved := parseDramaSettings(productionRow.SettingsJSON)
	if saved.GenreID != model.KnowledgeGenreBuiltinGuoxue || saved.GenreName != "国学" || !strings.Contains(saved.GenrePrompt, "写作规则") {
		t.Fatalf("genre snapshot = %+v", saved)
	}
	prompt := production.BiblePrompt("国学样片", saved.Settings, []production.Chapter{{Title: "第一章", Text: "国学正文"}}, 2000, nil)
	if !strings.Contains(prompt, "【题材规则 · 国学】") || !strings.Contains(prompt, "写作规则") {
		t.Fatalf("bible prompt missing genre rules: %s", prompt)
	}
	legacy := production.Settings{}
	if strings.Contains(production.BiblePrompt("旧作品", legacy, []production.Chapter{{Title: "第一章", Text: "正文"}}, 1000, nil), "题材规则") {
		t.Fatal("legacy prompt should not contain genre rules")
	}
	// 题材缺失时回退默认，不阻断创建。
	fallback, err := svc.CreateDrama("usr-drama", CreateDramaRequest{Name: "缺失题材", Settings: DramaSettings{Settings: production.Settings{GenreID: "missing-genre"}, Models: fakeDramaModels, MediaMode: DramaMediaManual}, Chapters: []DramaChapterInput{{Title: "第一章", Text: "正文"}}})
	if err != nil {
		t.Fatalf("missing genre should fallback: %v", err)
	}
	_, fallbackRow, err := svc.dramaForUser("usr-drama", fallback.Project.ID)
	if err != nil {
		t.Fatal(err)
	}
	if parseDramaSettings(fallbackRow.SettingsJSON).GenreID != "" {
		t.Fatal("missing genre should be cleared to default")
	}
}

func TestDramaGenreDefaultStyleNotOverridden(t *testing.T) {
	svc, _ := newDramaTestService(t)
	settings := DramaSettings{
		Settings:  production.Settings{GenreID: model.KnowledgeGenreBuiltinScience, StylePrompt: "用户自定义风格", StyleName: "自定义"},
		Models:    fakeDramaModels,
		MediaMode: DramaMediaManual,
	}
	summary, err := svc.CreateDrama("usr-drama", CreateDramaRequest{Name: "科普样片", Settings: settings, Chapters: []DramaChapterInput{{Title: "第一章", Text: "正文"}}})
	if err != nil {
		t.Fatal(err)
	}
	_, row, err := svc.dramaForUser("usr-drama", summary.Project.ID)
	if err != nil {
		t.Fatal(err)
	}
	saved := parseDramaSettings(row.SettingsJSON)
	if saved.StylePrompt != "用户自定义风格" || saved.GenreName != "科普" {
		t.Fatalf("style should be preserved: %+v", saved)
	}
}
