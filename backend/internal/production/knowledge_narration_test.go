package production

import (
	"strings"
	"testing"
)

func TestNarrationPromptIncludesGenreShotsDocsAndBudget(t *testing.T) {
	prompt := NarrationPrompt(NarrationPromptInput{
		Title: "易和太微", EpisodeNumber: 1, EpisodeTitle: "第 1 集", DurationMs: 120000,
		GenreName: "国学", GenrePrompt: "拆集规则：每集一个概念\n写作规则：文化学习口径",
		NarrationTemplate: "【开场】抛出问题；【收尾】提示文化学习",
		ExistingNarration: "每天打开手机，有一句话。",
		ContextDocs:       "《讲义》\n传统文化生活参考",
		Shots: []NarrationShot{
			{Index: 1, Segment: "钩子", Subtitle: "每天一句话", Dialogue: "每天打开手机，有一句话，只说给你听。", DurationMs: 3000},
			{Index: 2, Segment: "一·谶语", Action: "真实录屏 daily", DurationMs: 5000},
		},
	})
	for _, want := range []string{
		"作品：易和太微", "第 1 集《第 1 集》", "约 120 秒", "384–540 字",
		"【题材规则 · 国学】", "写作规则：文化学习口径", "【口播稿模板】",
		"【分镜口播与字幕】", "1. [钩子] 字幕：每天一句话｜口播：每天打开手机",
		"2. [一·谶语] 画面：真实录屏 daily",
		"【参考文档】", "传统文化生活参考", "【现有口播稿", "只输出口播稿正文",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("narration prompt missing %q:\n%s", want, prompt)
		}
	}
}

func TestNarrationPromptOmitsOptionalSections(t *testing.T) {
	prompt := NarrationPrompt(NarrationPromptInput{Title: "旧作品", EpisodeNumber: 1})
	if strings.Contains(prompt, "【题材规则") || strings.Contains(prompt, "【参考文档】") || strings.Contains(prompt, "目标时长") {
		t.Fatalf("optional sections should be omitted: %s", prompt)
	}
	if !strings.Contains(prompt, "只输出口播稿正文") {
		t.Fatalf("system requirement missing: %s", prompt)
	}
}
