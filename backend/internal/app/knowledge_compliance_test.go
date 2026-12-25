package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func TestKnowledgeComplianceSeedsLoad(t *testing.T) {
	svc, _ := newDramaTestService(t)
	rules, err := svc.KnowledgeComplianceRules("usr-drama")
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) < 3 {
		t.Fatalf("seeded rules = %d", len(rules))
	}
	byID := map[string]KnowledgeComplianceRuleView{}
	for _, rule := range rules {
		byID[rule.ID] = rule
	}
	promise := byID["comp-promise-words"]
	if promise.Level != model.ComplianceLevelBlock || !strings.Contains(promise.Pattern, "改运") || !promise.Builtin || !promise.Enabled {
		t.Fatalf("promise rule = %+v", promise)
	}
	if template := svc.ComplianceTailTemplate(); !strings.Contains(template, "仅供文化学习") {
		t.Fatalf("tail template = %q", template)
	}
}

func TestKnowledgeComplianceRuleValidationAndCRUD(t *testing.T) {
	svc, _ := newDramaTestService(t)
	if _, err := svc.KnowledgeComplianceRules("usr-drama"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateKnowledgeComplianceRule("usr-drama", KnowledgeComplianceRuleInput{Name: "空规则", MatchType: "keyword", Pattern: " ", Level: "warn"}); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("empty pattern error = %v", err)
	}
	if _, err := svc.CreateKnowledgeComplianceRule("usr-drama", KnowledgeComplianceRuleInput{Name: "坏正则", MatchType: "regex", Pattern: "([a-z", Level: "warn"}); err == nil || !strings.Contains(err.Error(), "正则") {
		t.Fatalf("bad regex error = %v", err)
	}
	if _, err := svc.CreateKnowledgeComplianceRule("usr-drama", KnowledgeComplianceRuleInput{Name: "坏级别", MatchType: "keyword", Pattern: "测试", Level: "info"}); err == nil || !strings.Contains(err.Error(), "级别") {
		t.Fatalf("bad level error = %v", err)
	}
	created, err := svc.CreateKnowledgeComplianceRule("usr-drama", KnowledgeComplianceRuleInput{Name: "自定义禁词", MatchType: "keyword", Pattern: "保证发财|稳赚不赔", Level: "block", Suggestion: "改为文化学习口径", Scope: "all"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Builtin || !created.Enabled {
		t.Fatalf("created = %+v", created)
	}
	disabled := false
	updated, err := svc.UpdateKnowledgeComplianceRule("usr-drama", created.ID, KnowledgeComplianceRuleInput{Name: "自定义禁词", MatchType: "keyword", Pattern: "保证发财", Level: "warn", Scope: "narration", Enabled: &disabled})
	if err != nil || updated.Enabled || updated.Level != "warn" || updated.Scope != "narration" {
		t.Fatalf("updated = %+v err %v", updated, err)
	}
	if err := svc.DeleteKnowledgeComplianceRule("usr-drama", "comp-promise-words"); err == nil || !strings.Contains(err.Error(), "内置") {
		t.Fatalf("delete builtin error = %v", err)
	}
	if err := svc.DeleteKnowledgeComplianceRule("usr-drama", created.ID); err != nil {
		t.Fatal(err)
	}
}

func TestKnowledgeComplianceCheckMatchesBlockWarnAndPass(t *testing.T) {
	svc, _ := newDramaTestService(t)
	blocked, err := svc.checkComplianceText("usr-drama", "这个产品能帮你改运，必准。", "script")
	if err != nil {
		t.Fatal(err)
	}
	if blocked.Status != model.ComplianceStatusBlocked || len(blocked.Hits) < 2 || blocked.Hits[0].RuleID != "comp-promise-words" || blocked.Hits[0].Matched != "改运" {
		t.Fatalf("blocked = %+v", blocked)
	}
	warned, err := svc.checkComplianceText("usr-drama", "史上最强的传统文化课程", "script")
	if err != nil {
		t.Fatal(err)
	}
	if warned.Status != model.ComplianceStatusWarn || len(warned.Hits) != 1 || warned.Hits[0].Level != model.ComplianceLevelWarn {
		t.Fatalf("warned = %+v", warned)
	}
	regexHit, err := svc.checkComplianceText("usr-drama", "命中注定会发财", "script")
	if err != nil || regexHit.Status != model.ComplianceStatusWarn || len(regexHit.Hits) == 0 {
		t.Fatalf("regex hit = %+v err %v", regexHit, err)
	}
	passed, err := svc.checkComplianceText("usr-drama", "本内容仅供文化学习与传统文化生活参考，不构成现实决策依据。", "script")
	if err != nil || passed.Status != model.ComplianceStatusPassed || len(passed.Hits) != 0 {
		t.Fatalf("passed = %+v err %v", passed, err)
	}
}

func TestEpisodeComplianceCheckAndStatus(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	empty, err := svc.EpisodeCompliance("usr-drama", project, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Status != "unchecked" || len(empty.Hits) != 0 || empty.TailTemplate == "" {
		t.Fatalf("unchecked view = %+v", empty)
	}
	script := strings.Join([]string{
		"## 2. 分镜脚本总表",
		"",
		"| 镜 | 时间 | 板块 | 画面 | 字幕 | 口播 |",
		"|----|------|------|------|------|------|",
		"| 1 | 0-3s | 钩子 | 清晨手机亮起 | 每天一句话 | 这个产品能帮你改运。 |",
		"| 2 | 3-6s | 正文 | 文化学习场景 | 传统文化生活参考 | 本内容仅供文化学习与传统文化生活参考。 |",
	}, "\n")
	if _, err := svc.ImportKnowledgeScript("usr-drama", project, ImportKnowledgeScriptRequest{Content: script, Confirm: true, EpisodeID: episodeID}); err != nil {
		t.Fatal(err)
	}
	result, err := svc.CheckEpisodeCompliance("usr-drama", project, episodeID, "all")
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != model.ComplianceStatusBlocked || len(result.Hits) == 0 || result.Hits[0].Matched != "改运" || result.EpisodeID != episodeID {
		t.Fatalf("check result = %+v", result)
	}
	view, err := svc.EpisodeCompliance("usr-drama", project, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if view.Status != model.ComplianceStatusBlocked || view.CheckedAt == nil || len(view.History) != 1 || len(view.Hits) == 0 {
		t.Fatalf("view = %+v", view)
	}
	// 仅检查字幕：字幕没有禁用词，应通过。
	subtitleResult, err := svc.CheckEpisodeCompliance("usr-drama", project, episodeID, "subtitle")
	if err != nil || subtitleResult.Status != model.ComplianceStatusPassed {
		t.Fatalf("subtitle result = %+v err %v", subtitleResult, err)
	}
}

func TestEpisodeComplianceAfterWriteRecordsAndBlocks(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	script := strings.Join([]string{
		"## 2. 分镜脚本总表",
		"",
		"| 镜 | 时间 | 板块 | 画面 | 字幕 | 口播 |",
		"|----|------|------|------|------|------|",
		"| 1 | 0-3s | 钩子 | 画面 | 字幕 | 帮你转运的秘诀。 |",
	}, "\n")
	if _, err := svc.ImportKnowledgeScript("usr-drama", project, ImportKnowledgeScriptRequest{Content: script, Confirm: true, EpisodeID: episodeID}); err != nil {
		t.Fatal(err)
	}
	projectRow, _, err := svc.dramaForUser("usr-drama", project)
	if err != nil {
		t.Fatal(err)
	}
	svc.applyEpisodeComplianceAfterWrite(projectRow, episodeID)
	view, err := svc.EpisodeCompliance("usr-drama", project, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if view.Status != model.ComplianceStatusBlocked || len(view.History) != 1 {
		t.Fatalf("after write view = %+v", view)
	}
	episode, err := svc.repo.DramaEpisode(project, episodeID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(episode.Warning, "合规检查未通过") || episode.Stage != model.DramaEpisodeReview {
		t.Fatalf("episode after block = %+v", episode)
	}
}
