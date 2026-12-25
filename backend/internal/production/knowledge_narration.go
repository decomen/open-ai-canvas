package production

import (
	"fmt"
	"strings"
)

// 知识视频口播稿提示词：按题材规则、分镜口播/字幕、目标时长与参考文档生成可直接配音的中文口播稿。

type NarrationShot struct {
	Index      int
	Segment    string
	Subtitle   string
	Dialogue   string
	Action     string
	DurationMs int64
}

type NarrationPromptInput struct {
	Title             string
	EpisodeNumber     int
	EpisodeTitle      string
	DurationMs        int64
	GenreName         string
	GenrePrompt       string
	NarrationTemplate string
	ExistingNarration string
	ContextDocs       string
	Shots             []NarrationShot
}

// NarrationPrompt 组装口播稿生成提示词；未选题材/无参考文档时对应段落省略，保持旧作品行为。
func NarrationPrompt(in NarrationPromptInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, "作品：%s\n第 %d 集《%s》\n", firstNonEmpty(in.Title, "知识视频"), max(in.EpisodeNumber, 1), firstNonEmpty(in.EpisodeTitle, "未命名分集"))
	if in.DurationMs > 0 {
		seconds := int(in.DurationMs / 1000)
		fmt.Fprintf(&b, "目标时长：约 %d 秒（按 3.2–4.5 字/秒估算，约 %d–%d 字）\n", seconds, int(float64(seconds)*3.2), int(float64(seconds)*4.5))
	}
	if genre := strings.TrimSpace(in.GenrePrompt); genre != "" {
		fmt.Fprintf(&b, "【题材规则 · %s】\n%s\n", firstNonEmpty(in.GenreName, "当前题材"), genre)
	}
	if template := strings.TrimSpace(in.NarrationTemplate); template != "" {
		b.WriteString("【口播稿模板】\n" + template + "\n")
	}
	if len(in.Shots) > 0 {
		b.WriteString("【分镜口播与字幕】\n")
		for _, shot := range in.Shots {
			parts := make([]string, 0, 3)
			if subtitle := strings.TrimSpace(shot.Subtitle); subtitle != "" {
				parts = append(parts, "字幕："+subtitle)
			}
			if dialogue := strings.TrimSpace(shot.Dialogue); dialogue != "" {
				parts = append(parts, "口播："+dialogue)
			}
			if action := strings.TrimSpace(shot.Action); action != "" && len(parts) == 0 {
				parts = append(parts, "画面："+truncateNarration(action, 60))
			}
			segment := strings.TrimSpace(shot.Segment)
			if segment != "" {
				segment = "[" + segment + "] "
			}
			fmt.Fprintf(&b, "%d. %s%s\n", shot.Index, segment, strings.Join(parts, "｜"))
		}
	}
	if docs := strings.TrimSpace(in.ContextDocs); docs != "" {
		b.WriteString("【参考文档】\n" + docs + "\n")
	}
	if existing := strings.TrimSpace(in.ExistingNarration); existing != "" {
		b.WriteString("【现有口播稿（可在此基础上润色，保留原意与事实）】\n" + existing + "\n")
	}
	b.WriteString("要求：按分镜顺序逐段输出口播稿，一行一句、口语化、可直接配音；引用原文时逐字保留；遵守题材规则与统一口径，不出现承诺性、绝对化用语；只输出口播稿正文，不写标题、编号说明或解释。")
	return b.String()
}

func truncateNarration(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
