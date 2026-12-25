package production

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
)

// 知识视频整份 Markdown 脚本解析：分镜表、逐镜提示词、素材对照、待补录、口播稿与合规红线候选。
// 只做本地解析，不调用文本模型；镜头、字幕与口播逐字保留。

type KnowledgeAssetMapping struct {
	Asset string   `json:"asset"`
	Shots []string `json:"shots"`
	Note  string   `json:"note,omitempty"`
}

type KnowledgePendingAsset struct {
	Shots   []string `json:"shots"`
	Content string   `json:"content"`
	Source  string   `json:"source,omitempty"`
}

type KnowledgeShotPrompt struct {
	ShotNumber string   `json:"shotNumber"`
	Title      string   `json:"title"`
	Prompt     string   `json:"prompt"`
	Notes      []string `json:"notes,omitempty"`
}

type KnowledgeScriptDocument struct {
	Title           string                  `json:"title"`
	Shots           []ScriptShot            `json:"shots"`
	ShotPrompts     []KnowledgeShotPrompt   `json:"shotPrompts"`
	AssetMappings   []KnowledgeAssetMapping `json:"assetMappings"`
	PendingAssets   []KnowledgePendingAsset `json:"pendingAssets"`
	Narration       string                  `json:"narration"`
	ComplianceLines []string                `json:"complianceLines"`
	Warnings        []string                `json:"warnings"`
	DurationMs      int64                   `json:"durationMs"`
}

type markdownSection struct {
	title string
	lines []string
}

var (
	knowledgeShotHeading = regexp.MustCompile(`^###\s*镜\s*(\d+)\s*[·•\-]?\s*(.*)$`)
	knowledgeShotRef     = regexp.MustCompile(`镜\s*(\d+)`)
	knowledgeNumberList  = regexp.MustCompile(`\d+`)
)

// ParseKnowledgeScript 解析整份知识视频 Markdown 脚本；分镜表缺失或时间码非法时返回中文错误。
func ParseKnowledgeScript(text string) (KnowledgeScriptDocument, error) {
	text = strings.TrimPrefix(strings.TrimSpace(text), "\ufeff")
	if text == "" {
		return KnowledgeScriptDocument{}, errors.New("脚本内容不能为空")
	}
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	doc := KnowledgeScriptDocument{
		Title: extractMarkdownTitle(lines), ShotPrompts: []KnowledgeShotPrompt{},
		AssetMappings: []KnowledgeAssetMapping{}, PendingAssets: []KnowledgePendingAsset{},
		ComplianceLines: []string{}, Warnings: []string{},
	}
	sections := splitMarkdownSections(lines)
	storyboardLines := sectionLines(sections, "分镜")
	if len(storyboardLines) == 0 {
		storyboardLines = lines
	}
	shots, err := parseKnowledgeStoryboardTable(storyboardLines)
	if err != nil {
		return KnowledgeScriptDocument{}, err
	}
	doc.Shots = shots
	var totalMs int64
	for _, shot := range shots {
		totalMs += int64(math.Round(shot.DurationSeconds * 1000))
	}
	doc.DurationMs = totalMs
	if promptLines := sectionLines(sections, "逐镜"); len(promptLines) > 0 {
		doc.ShotPrompts = parseKnowledgeShotPrompts(promptLines)
	}
	if narrationLines := sectionLines(sections, "口播"); len(narrationLines) > 0 {
		doc.Narration = extractFencedBlock(narrationLines)
		if strings.TrimSpace(doc.Narration) == "" {
			doc.Narration = strings.TrimSpace(strings.Join(narrationLines, "\n"))
		}
	} else {
		doc.Warnings = append(doc.Warnings, "缺少口播稿章节，可在后续补充")
	}
	if assetLines := sectionLines(sections, "素材"); len(assetLines) > 0 {
		doc.AssetMappings, doc.PendingAssets = parseKnowledgeAssetTables(assetLines)
	} else {
		doc.Warnings = append(doc.Warnings, "缺少素材对照表，待补录清单为空")
	}
	if complianceLines := sectionLines(sections, "合规"); len(complianceLines) > 0 {
		doc.ComplianceLines = parseKnowledgeComplianceLines(complianceLines)
	}
	return doc, nil
}

func extractMarkdownTitle(lines []string) string {
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
		}
	}
	return ""
}

func splitMarkdownSections(lines []string) []markdownSection {
	sections := make([]markdownSection, 0)
	current := markdownSection{title: ""}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") && !strings.HasPrefix(trimmed, "### ") {
			if current.title != "" || len(current.lines) > 0 {
				sections = append(sections, current)
			}
			current = markdownSection{title: strings.TrimSpace(strings.TrimPrefix(trimmed, "## "))}
			continue
		}
		current.lines = append(current.lines, line)
	}
	if current.title != "" || len(current.lines) > 0 {
		sections = append(sections, current)
	}
	return sections
}

func sectionLines(sections []markdownSection, keyword string) []string {
	for _, section := range sections {
		if strings.Contains(section.title, keyword) {
			return section.lines
		}
	}
	return nil
}

// parseKnowledgeStoryboardTable 解析分镜表：镜/时间/板块/画面/字幕/口播/音效。
func parseKnowledgeStoryboardTable(lines []string) ([]ScriptShot, error) {
	headerIndex := -1
	var columns []storyboardColumn
	for index, line := range lines {
		if !strings.Contains(line, "|") {
			continue
		}
		cells := splitStoryboardCells(line, true)
		mapped := make([]storyboardColumn, len(cells))
		found := map[storyboardColumn]bool{}
		for i, cell := range cells {
			mapped[i] = storyboardHeader(cell)
			found[mapped[i]] = true
		}
		if !found[columnNumber] {
			continue
		}
		if !found[columnDuration] && !found[columnImage] && !found[columnAction] && !found[columnNarration] && !found[columnDialogue] {
			continue
		}
		if !found[columnDuration] {
			return nil, errors.New("分镜表缺少「时间」或「时长」列")
		}
		if !found[columnImage] && !found[columnAction] {
			return nil, errors.New("分镜表缺少「画面」列")
		}
		if !found[columnNarration] && !found[columnDialogue] {
			return nil, errors.New("分镜表缺少「口播」列")
		}
		headerIndex = index
		columns = mapped
		break
	}
	if headerIndex < 0 {
		return nil, errors.New("未找到分镜表表头（至少需要 镜、时间、画面、口播 列）")
	}
	shots := make([]ScriptShot, 0)
	for index := headerIndex + 1; index < len(lines); index++ {
		line := strings.TrimSpace(lines[index])
		if line == "" || !strings.Contains(line, "|") {
			break
		}
		cells := splitStoryboardCells(line, true)
		if isMarkdownRule(cells) {
			continue
		}
		shot := ScriptShot{}
		narration := ""
		var durationErr error
		for i, cell := range cells {
			if i >= len(columns) || cell == "" {
				continue
			}
			switch columns[i] {
			case columnNumber:
				shot.SourceNumber = cell
			case columnSegment:
				shot.SourceSegment = cell
			case columnImage:
				shot.Action = joinField(shot.Action, htmlBreak.ReplaceAllString(cell, "；"))
			case columnAction:
				shot.Action = joinField(shot.Action, htmlBreak.ReplaceAllString(cell, "；"))
			case columnSubtitle:
				shot.Subtitle = cell
			case columnNarration:
				narration = cell
			case columnDialogue:
				shot.Dialogue = cell
			case columnDuration:
				value, parseErr := parseStoryboardDurationCell(cell)
				if parseErr != nil {
					durationErr = parseErr
					continue
				}
				shot.DurationSeconds = value
			}
		}
		shotNumber := firstNonEmpty(shot.SourceNumber, fmt.Sprintf("第 %d 行", index+1))
		if durationErr != nil {
			return nil, fmt.Errorf("镜 %s 的%s", shotNumber, durationErr.Error())
		}
		if shot.DurationSeconds <= 0 {
			return nil, fmt.Errorf("镜 %s 的时间码无法换算为有效时长", shotNumber)
		}
		if strings.TrimSpace(shot.Dialogue) == "" && narration != "" && narration != "-" && narration != "—" && narration != "无" {
			shot.Speaker, shot.Dialogue = "旁白", narration
		}
		if strings.TrimSpace(shot.Action) == "" && strings.TrimSpace(shot.Dialogue) == "" {
			return nil, fmt.Errorf("镜 %s 缺少画面或口播内容", shotNumber)
		}
		if shot.ImagePrompt == "" {
			shot.ImagePrompt = shot.Action
		}
		shots = append(shots, shot)
	}
	if len(shots) == 0 {
		return nil, errors.New("分镜表没有数据行")
	}
	return normalizeScriptShots(shots)
}

func parseKnowledgeShotPrompts(lines []string) []KnowledgeShotPrompt {
	prompts := make([]KnowledgeShotPrompt, 0)
	var current *KnowledgeShotPrompt
	var promptLines []string
	var notes []string
	flush := func() {
		if current == nil {
			return
		}
		current.Prompt = strings.TrimSpace(strings.Join(promptLines, "\n"))
		current.Notes = notes
		prompts = append(prompts, *current)
		current, promptLines, notes = nil, nil, nil
	}
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if match := knowledgeShotHeading.FindStringSubmatch(line); match != nil {
			flush()
			title := strings.TrimSpace(match[2])
			if cut := strings.Index(title, "｜"); cut >= 0 {
				title = strings.TrimSpace(title[:cut])
			}
			if cut := strings.Index(title, "（"); cut >= 0 {
				title = strings.TrimSpace(title[:cut])
			}
			current = &KnowledgeShotPrompt{ShotNumber: match[1], Title: title, Notes: []string{}}
			continue
		}
		if current == nil {
			continue
		}
		if strings.HasPrefix(line, "> ") {
			promptLines = append(promptLines, strings.TrimSpace(strings.TrimPrefix(line, "> ")))
		} else if strings.HasPrefix(line, "- ") {
			notes = append(notes, strings.TrimSpace(strings.TrimPrefix(line, "- ")))
		}
	}
	flush()
	return prompts
}

func extractFencedBlock(lines []string) string {
	var builder strings.Builder
	inside := false
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "```") {
			if inside {
				break
			}
			inside = true
			continue
		}
		if inside {
			if builder.Len() > 0 {
				builder.WriteString("\n")
			}
			builder.WriteString(raw)
		}
	}
	if !inside {
		return ""
	}
	return strings.TrimSpace(builder.String())
}

// parseKnowledgeAssetTables 解析 §5 的已备素材映射表与待补录清单表。
func parseKnowledgeAssetTables(lines []string) ([]KnowledgeAssetMapping, []KnowledgePendingAsset) {
	mappings := make([]KnowledgeAssetMapping, 0)
	pending := make([]KnowledgePendingAsset, 0)
	mode := ""
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			mode = ""
			continue
		}
		if !strings.Contains(line, "|") {
			if strings.HasPrefix(line, "#") {
				mode = ""
			}
			continue
		}
		cells := splitStoryboardCells(line, true)
		if isMarkdownRule(cells) {
			continue
		}
		header := strings.Join(cells, "|")
		switch {
		case strings.Contains(header, "已备素材") || strings.Contains(header, "素材映射"):
			mode = "mapping"
			continue
		case strings.Contains(header, "待补"):
			mode = "pending"
			continue
		}
		switch mode {
		case "mapping":
			if len(cells) < 2 {
				continue
			}
			asset := strings.Trim(strings.TrimSpace(cells[0]), "`")
			asset = strings.TrimSpace(asset)
			if asset == "" {
				continue
			}
			shots := extractShotNumbers(cells[1])
			note := ""
			if len(cells) > 2 {
				note = strings.TrimSpace(cells[2])
			}
			mappings = append(mappings, KnowledgeAssetMapping{Asset: asset, Shots: shots, Note: note})
		case "pending":
			if len(cells) < 2 {
				continue
			}
			shots := extractShotNumbers(cells[0])
			content := strings.TrimSpace(cells[1])
			source := ""
			if len(cells) > 2 {
				source = strings.TrimSpace(cells[2])
			}
			if content == "" && len(shots) == 0 {
				continue
			}
			pending = append(pending, KnowledgePendingAsset{Shots: shots, Content: content, Source: source})
		}
	}
	return mappings, pending
}

func extractShotNumbers(cell string) []string {
	numbers := make([]string, 0)
	seen := map[string]bool{}
	for _, match := range knowledgeShotRef.FindAllStringSubmatch(cell, -1) {
		if !seen[match[1]] {
			seen[match[1]] = true
			numbers = append(numbers, match[1])
		}
	}
	if len(numbers) > 0 {
		return numbers
	}
	for _, number := range knowledgeNumberList.FindAllString(cell, -1) {
		if !seen[number] {
			seen[number] = true
			numbers = append(numbers, number)
		}
	}
	return numbers
}

func parseKnowledgeComplianceLines(lines []string) []string {
	result := make([]string, 0)
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if !strings.HasPrefix(line, "- ") {
			continue
		}
		text := strings.TrimSpace(strings.TrimPrefix(line, "- "))
		text = strings.ReplaceAll(text, "**", "")
		if text != "" {
			result = append(result, text)
		}
	}
	return result
}
