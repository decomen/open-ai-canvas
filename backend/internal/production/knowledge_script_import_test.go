package production

import (
	"os"
	"strings"
	"testing"
)

func knowledgeScriptSample() string {
	lines := []string{
		"# 易和太微 App 宣传视频 · 分镜脚本（竖屏 9:16 · 约 2 分钟 · 四板块版）",
		"",
		"## 2. 分镜脚本总表",
		"",
		"| 镜 | 时间 | 板块 | 画面（详见 §3） | 字幕 | 口播 |",
		"|----|------|------|----------------|------|------|",
		"| 1 | 0-3s | 钩子 | 清晨手机亮起，浮出「今日 · 谶语」微光卡片 | 每天一句话，只说给你听 | 每天打开手机，有一句话，只说给你听。 |",
		"| 2 | 3-8s | 一·谶语 | 真实录屏 daily：今日谶语卡展开、评分环 | 每日谶语 · 你的专属命理智能体 | 这是每日谶语，你个人的命理智能体。 |",
		"| 3 | 8-16s | 一·谶语 | 真实录屏：谶语正文 + 总结 + 建议 + 避免（逐条高亮） | 不是星座运势 · 按你的生辰与当天干支现算 | 不是星座运势——结合你的生辰与当天干支，算出今天的状态、宜与忌。 |",
		"| 4 | 16-22s | 一·谶语 | 真实录屏快切：幸运色/穿戴/饮食 + 日周月年切换 | 日 · 周 · 月 · 年 · 越用越懂你 | 一件小事，一句提醒，日积月累，越来越懂你。 |",
		"| 5 | 22-26s | 转场 | 谶语卡片拉远，光粒汇成命盘星轨，引出「命谱」 | 它为什么懂你？ | 它为什么懂你？ |",
		"| 6 | 26-34s | 二·命谱 | 真实录屏：录入生辰 → 命谱生成，报告展开 | 录一次生辰 · 二十二个视角读懂自己 | 因为你只录了一次生辰。八字命谱，把你的生辰展开成二十二个视角。 |",
		"| 7 | 34-41s | 二·命谱 | 真实录屏特写：天赋脑图 | 天赋脑图 · 看见你的天赋结构 | 天赋脑图，一眼看见你的天赋结构； |",
		"| 8 | 41-48s | 二·命谱 | 真实录屏：人生K线曲线展开 | 人生K线 · 一生起落，一眼看清 | 人生K线，一生起落，一眼看清； |",
		"| 9 | 48-52s | 二·命谱 | 真实录屏快切：MBTI 命格卡 + 流年推算 | MBTI命格 · 流年推算 | MBTI命格、流年推算—— |",
		"| 10 | 52-56s | 二·命谱 | 真实录屏：命谱报告/22 视角全览翻页 | 从性格到运势 · 一次看全 | 从性格到运势，一次看全。 |",
		"| 11 | 56-64s | 三·易微 | 真实录屏：易微首页 → 输入问题 → 发送 | 易微 AI · 会排盘的智能顾问 | 还想问得更深？交给易微——会排盘的智能顾问。 |",
		"| 12 | 64-72s | 三·易微 | 真实录屏特写：Agent 处理过程 | 先听懂问题 · 再动手排盘 | 它先听懂你的问题，再动手排盘：拆解问题，调用排盘工具与知识库，多步推理。 |",
		"| 13 | 72-79s | 三·易微 | 真实录屏：命谱档案自动调取 | 它记得你是谁 · 直接调取命谱档案 | 它记得你是谁——直接调取命谱档案，不用每次重复交代生辰。 |",
		"| 14 | 79-87s | 三·易微 | 真实录屏六连快切 | 六大术数学科 · 同一问题，六种视角 | 子平八字、奇门、六爻、择日、堪舆、紫微，同一个问题，换六种视角。 |",
		"| 15 | 87-94s | 三·易微 | 真实录屏：继续追问 + 回答逐条引用盘面 | 可追问 · 不是一句话直接生成 | 而且可以一路追问——不是一句话直接生成。 |",
		"| 16 | 94-100s | 四·引擎 | 混合（文生视频 + 多盘录屏） | 13类自研引擎 · 现场起盘 | 而这一切的底气，是确定性的计算：十三类自研引擎，现场起盘。 |",
		"| 17 | 100-106s | 四·引擎 | 真实录屏分屏叠合：同一生辰两次起盘 | 同一生辰 · 永远同一张盘 · 共用一份命盘档案 | 同一生辰，永远得到同一张盘；各门术数共用一份命盘档案，口径一致。 |",
		"| 18 | 106-112s | 四·引擎 | 真实录屏特写：AI 回答逐条对应盘面依据高亮 | 易微 AI 只做解读 · 依据可回溯 · 不生造结论 | 易微 AI 只做解读：基于盘面逐条讲清，依据可回溯，不生造结论。 |",
		"| 19 | 112-120s | 定版 | 九宫格收拢成罗盘 → 金色 Logo + 标语 | 易和太微 · 执古之道，御今之有 | 易和太微——执古之道，御今之有。 |",
		"| 尾 | +2s | 合规 | 米白底小字渐显，无口播 | 内容仅供文化学习与传统文化生活参考 | — |",
		"",
		"## 3. 逐镜画面提示词与执行说明",
		"",
		"### 镜1 · 开场钩子（0-3s）｜AI 文生视频",
		"> 竖屏实拍感画面：清晨柔和窗光，年轻人拿起手机，屏幕点亮，浮出一张极简金色谶语卡片，微光颗粒从屏幕飘散，浅景深，暖色调，电影质感，国潮克制美学。",
		"",
		"- 音效：清晨鸟鸣 + 轻心跳底鼓",
		"- 字幕：宣纸质感白字，居中下三分之一处；「今日 · 谶语」可用后期贴片",
		"",
		"### 镜2 · 每日谶语卡（3-8s）｜⚠️ 真实录屏驱动（daily 页）",
		"> 素材：`pages/daily/index` 录屏——进入每日谶语卡，评分环/各项分值渐次亮起；后期加淡金粒子与数字滚动微动效。",
		"",
		"- 音效：卡片展开\"叮\"+ 轻垫乐",
		"- 注意：已有素材 `shot05a-daily.webm` 可覆盖部分画面",
		"",
		"## 4. 口播稿全文（配音工具一键粘贴）",
		"",
		"```text",
		"每天打开手机，有一句话，只说给你听。",
		"这是每日谶语，你个人的命理智能体。",
		"易和太微——执古之道，御今之有。",
		"```",
		"",
		"## 5. 素材对照表",
		"",
		"### 5.1 已备素材映射（`.local/promo-rec/`）",
		"",
		"| 已备素材 | 服务新镜号 | 说明 |",
		"|---------|-----------|------|",
		"| `videos/shot05a-daily.webm` | 镜2、镜3、镜4（主力） | 每日谶语板块现有录屏 |",
		"| `videos/shot03-bazi.webm` | 镜14（八字快切）、镜17 | 四柱盘面 |",
		"",
		"### 5.2 待补录/待制素材清单（按镜号）",
		"",
		"| 镜 | 待补内容 | 路由 / 来源 |",
		"|----|---------|------------|",
		"| 1、5、16、19 | 氛围/转场/引擎/定版 | AI 文生视频，用 §3 提示词直接投喂 |",
		"| 6 | 命谱入口/新建命例/命谱生成 | `pages/yiwei/mingpu/index` |",
		"",
		"## 6. 合规红线（文案审校对照，成片前自查）",
		"",
		"- **不得出现**：改运 / 转运 / 必准 / 包好 / 化解灾祸 / 预测决定命运等承诺性、断言性表述。",
		"- **统一口径**：文化学习、传统智慧、传统文化生活参考。",
		"- **尾板小字必须保留**：「本应用内容仅供文化学习与传统文化生活参考，不构成现实决策依据」。",
	}
	return strings.Join(lines, "\n")
}

func TestParseKnowledgeScriptFullSample(t *testing.T) {
	doc, err := ParseKnowledgeScript(knowledgeScriptSample())
	if err != nil {
		t.Fatal(err)
	}
	if doc.Title == "" || !strings.Contains(doc.Title, "易和太微") {
		t.Fatalf("title = %q", doc.Title)
	}
	if len(doc.Shots) != 20 {
		t.Fatalf("shots = %d, want 19 + 尾板", len(doc.Shots))
	}
	first := doc.Shots[0]
	if first.SourceNumber != "1" || first.DurationSeconds != 3 || first.SourceSegment != "钩子" {
		t.Fatalf("first shot = %+v", first)
	}
	if first.Subtitle != "每天一句话，只说给你听" || first.Speaker != "旁白" || first.Dialogue != "每天打开手机，有一句话，只说给你听。" {
		t.Fatalf("first shot text = %+v", first)
	}
	if !strings.Contains(first.Action, "清晨手机亮起") {
		t.Fatalf("first shot action = %q", first.Action)
	}
	if doc.Shots[1].DurationSeconds != 5 || doc.Shots[18].DurationSeconds != 8 {
		t.Fatalf("durations = %v, %v", doc.Shots[1].DurationSeconds, doc.Shots[18].DurationSeconds)
	}
	tail := doc.Shots[19]
	if tail.SourceNumber != "尾" || tail.DurationSeconds != 2 || tail.Dialogue != "" {
		t.Fatalf("tail shot = %+v", tail)
	}
	if doc.DurationMs != 122000 {
		t.Fatalf("durationMs = %d, want 122000", doc.DurationMs)
	}
	if len(doc.ShotPrompts) != 2 {
		t.Fatalf("shot prompts = %d", len(doc.ShotPrompts))
	}
	if doc.ShotPrompts[0].ShotNumber != "1" || !strings.Contains(doc.ShotPrompts[0].Prompt, "清晨柔和窗光") || len(doc.ShotPrompts[0].Notes) != 2 {
		t.Fatalf("shot prompt 1 = %+v", doc.ShotPrompts[0])
	}
	if !strings.Contains(doc.Narration, "每天打开手机") || !strings.Contains(doc.Narration, "执古之道") {
		t.Fatalf("narration = %q", doc.Narration)
	}
	if len(doc.AssetMappings) != 2 {
		t.Fatalf("asset mappings = %+v", doc.AssetMappings)
	}
	if doc.AssetMappings[0].Asset != "videos/shot05a-daily.webm" || strings.Join(doc.AssetMappings[0].Shots, ",") != "2,3,4" {
		t.Fatalf("mapping 0 = %+v", doc.AssetMappings[0])
	}
	if strings.Join(doc.AssetMappings[1].Shots, ",") != "14,17" {
		t.Fatalf("mapping 1 = %+v", doc.AssetMappings[1])
	}
	if len(doc.PendingAssets) != 2 || strings.Join(doc.PendingAssets[0].Shots, ",") != "1,5,16,19" {
		t.Fatalf("pending = %+v", doc.PendingAssets)
	}
	if len(doc.ComplianceLines) != 3 || !strings.Contains(doc.ComplianceLines[0], "不得出现") {
		t.Fatalf("compliance lines = %+v", doc.ComplianceLines)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %+v", doc.Warnings)
	}
}

func TestParseKnowledgeScriptRealFile(t *testing.T) {
	path := "../../../../tw-ai-workspace/docs/商业设计/易和太微App宣传视频_分镜脚本_竖屏40s.md"
	content, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("真实脚本样本不在预期路径（%s），跳过；内嵌样本测试已覆盖同结构", path)
	}
	doc, err := ParseKnowledgeScript(string(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Shots) != 20 {
		t.Fatalf("real script shots = %d, want 20", len(doc.Shots))
	}
	if doc.DurationMs != 122000 {
		t.Fatalf("real script duration = %d", doc.DurationMs)
	}
	if len(doc.ShotPrompts) < 19 {
		t.Fatalf("real script shot prompts = %d, want >= 19", len(doc.ShotPrompts))
	}
	if len(doc.AssetMappings) == 0 || len(doc.PendingAssets) == 0 || doc.Narration == "" || len(doc.ComplianceLines) == 0 {
		t.Fatalf("real script missing sections: mappings=%d pending=%d narration=%d compliance=%d", len(doc.AssetMappings), len(doc.PendingAssets), len(doc.Narration), len(doc.ComplianceLines))
	}
}

func TestParseKnowledgeScriptValidationErrors(t *testing.T) {
	base := "## 2. 分镜脚本总表\n\n| 镜 | 时间 | 板块 | 画面 | 字幕 | 口播 |\n|----|------|------|------|------|------|\n"
	if _, err := ParseKnowledgeScript(base + "| 1 | 0-3s | 钩子 | 画面 | 字幕 | 口播 |\n"); err != nil {
		t.Fatalf("minimal table should parse: %v", err)
	}
	if _, err := ParseKnowledgeScript(base + "| 1 | abc | 钩子 | 画面 | 字幕 | 口播 |\n"); err == nil || !strings.Contains(err.Error(), "时间码") {
		t.Fatalf("bad duration error = %v", err)
	}
	if _, err := ParseKnowledgeScript(base + "| 1 | 5-3s | 钩子 | 画面 | 字幕 | 口播 |\n"); err == nil || !strings.Contains(err.Error(), "时间码") {
		t.Fatalf("reversed range error = %v", err)
	}
	if _, err := ParseKnowledgeScript("## 2. 分镜\n\n| 镜 | 时间 | 字幕 |\n|---|---|---|\n| 1 | 0-3s | 字幕 |\n"); err == nil || !strings.Contains(err.Error(), "画面") {
		t.Fatalf("missing image column error = %v", err)
	}
	if _, err := ParseKnowledgeScript("## 2. 分镜\n\n| 镜 | 时间 | 画面 |\n|---|---|---|\n| 1 | 0-3s | 画面 |\n"); err == nil || !strings.Contains(err.Error(), "口播") {
		t.Fatalf("missing narration column error = %v", err)
	}
	if _, err := ParseKnowledgeScript("随便写的一段文字"); err == nil || !strings.Contains(err.Error(), "分镜表") {
		t.Fatalf("missing table error = %v", err)
	}
	doc, err := ParseKnowledgeScript("## 2. 分镜\n\n| 镜 | 时间 | 画面 | 口播 |\n|---|---|---|---|\n| 1 | 0-3s | 画面 | 口播 |\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Warnings) == 0 || !strings.Contains(strings.Join(doc.Warnings, " "), "口播稿") {
		t.Fatalf("missing section warnings = %+v", doc.Warnings)
	}
}
