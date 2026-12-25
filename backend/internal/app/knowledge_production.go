package app

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"yingce/backend/internal/model"
	"yingce/backend/internal/production"
)

// 知识视频制作：口播稿读写与字幕（SRT）生成。TTS 旁白复用现有 canvas_audio 任务与豆包流式 TTS 渠道，
// 成片合成沿用浏览器本机 renderEpisodeCut；本文件只补齐服务端需要持久化与校验的部分。

type EpisodeNarrationView struct {
	Text      string     `json:"text"`
	WordCount int        `json:"wordCount"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

type EpisodeSubtitlesView struct {
	SRT      string `json:"srt"`
	Source   string `json:"source"`
	Segments int    `json:"segments"`
	Warning  string `json:"warning,omitempty"`
}

type NarrationGenerationView struct {
	TaskID string `json:"taskId"`
	Prompt string `json:"prompt"`
}

// GenerateEpisodeNarration 基于题材规则、分镜口播/字幕、参考文档与目标时长构造提示词，
// 创建 canvas_text 文本任务生成口播稿；结果由前端轮询任务后保存到分集口播稿。
func (s *Service) GenerateEpisodeNarration(userID, projectID, episodeID string) (NarrationGenerationView, error) {
	project, productionRow, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return NarrationGenerationView{}, err
	}
	episode, err := s.repo.DramaEpisode(project.ID, episodeID)
	if err != nil {
		return NarrationGenerationView{}, BadAuthRequest("分集不存在或不属于当前作品")
	}
	settings := parseDramaSettings(productionRow.SettingsJSON)
	choice := settings.Models.Text
	if choice.Empty() {
		return NarrationGenerationView{}, BadAuthRequest("还没有可用的文本模型，请先在作品设置里选择文本模型")
	}
	shots, err := s.repo.DramaShots(episode.ID)
	if err != nil {
		return NarrationGenerationView{}, err
	}
	narrationShots := make([]production.NarrationShot, 0, len(shots))
	for _, shot := range shots {
		narrationShots = append(narrationShots, production.NarrationShot{
			Index: shot.Position + 1, Segment: shot.SegmentTitle, Subtitle: shot.Subtitle,
			Dialogue: shot.Dialogue, Action: shot.Action, DurationMs: shot.DurationMs,
		})
	}
	existing := ""
	if content, contentErr := s.repo.KnowledgeEpisodeContent(episode.ID); contentErr == nil && content != nil {
		existing = content.NarrationText
	}
	prompt := production.NarrationPrompt(production.NarrationPromptInput{
		Title: project.Name, EpisodeNumber: episode.Number, EpisodeTitle: episode.Title, DurationMs: episode.DurationMs,
		GenreName: settings.GenreName, GenrePrompt: settings.GenrePrompt, ExistingNarration: existing,
		ContextDocs: s.episodeContextDocuments(episode.ID), Shots: narrationShots,
	})
	const system = "你是知识视频口播稿撰写助手。根据分镜、题材规则与参考文档撰写可直接配音的中文口播稿；只输出口播稿正文，一行一句，不写标题、编号说明或解释。"
	config := map[string]any{"systemPrompt": system}
	if choice.ChannelID != "" {
		config["channelId"], config["model"], config["channelModelKey"] = choice.ChannelID, choice.ModelKey, choice.ModelKey
	}
	input := map[string]any{"config": config, "mode": "text", "prompt": prompt, "textOptions": map[string]any{"stream": true}}
	req := CreateTaskRequest{ProjectID: project.ID, Type: "canvas_text", Operation: "text", Prompt: prompt, LogicalModelID: choice.LogicalModelID, Model: choice.ModelKey, Input: input}
	task, err := s.CreateTask(userID, req)
	if err != nil {
		return NarrationGenerationView{}, err
	}
	s.wakeTaskDispatcher()
	return NarrationGenerationView{TaskID: task.ID, Prompt: prompt}, nil
}

func (s *Service) EpisodeNarration(userID, projectID, episodeID string) (EpisodeNarrationView, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return EpisodeNarrationView{}, err
	}
	if _, err := s.repo.DramaEpisode(project.ID, episodeID); err != nil {
		return EpisodeNarrationView{}, BadAuthRequest("分集不存在或不属于当前作品")
	}
	content, err := s.repo.KnowledgeEpisodeContent(episodeID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return EpisodeNarrationView{Text: "", WordCount: 0}, nil
	}
	if err != nil {
		return EpisodeNarrationView{}, err
	}
	updatedAt := content.UpdatedAt
	return EpisodeNarrationView{Text: content.NarrationText, WordCount: utf8.RuneCountInString(strings.TrimSpace(content.NarrationText)), UpdatedAt: &updatedAt}, nil
}

func (s *Service) SaveEpisodeNarration(userID, projectID, episodeID, text string) (EpisodeNarrationView, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return EpisodeNarrationView{}, err
	}
	if _, err := s.repo.DramaEpisode(project.ID, episodeID); err != nil {
		return EpisodeNarrationView{}, BadAuthRequest("分集不存在或不属于当前作品")
	}
	trimmed := strings.TrimSpace(text)
	if utf8.RuneCountInString(trimmed) > 20000 {
		return EpisodeNarrationView{}, BadAuthRequest("口播稿不能超过 2 万字")
	}
	existing, err := s.repo.KnowledgeEpisodeContent(episodeID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return EpisodeNarrationView{}, err
	}
	now := time.Now().UTC()
	content := model.KnowledgeEpisodeContent{EpisodeID: episodeID, UserID: userID, ProjectID: project.ID, NarrationText: trimmed, UpdatedAt: now}
	if existing != nil {
		content.ScriptSource = existing.ScriptSource
	}
	if err := s.repo.SaveKnowledgeEpisodeContent(&content); err != nil {
		return EpisodeNarrationView{}, err
	}
	return EpisodeNarrationView{Text: trimmed, WordCount: utf8.RuneCountInString(trimmed), UpdatedAt: &now}, nil
}

// GenerateEpisodeSubtitles 按口播稿（优先）或镜头字幕/台词生成 SRT 并保存到分集字幕字段。
func (s *Service) GenerateEpisodeSubtitles(userID, projectID, episodeID string) (EpisodeSubtitlesView, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return EpisodeSubtitlesView{}, err
	}
	episode, err := s.repo.DramaEpisode(project.ID, episodeID)
	if err != nil {
		return EpisodeSubtitlesView{}, BadAuthRequest("分集不存在或不属于当前作品")
	}
	shots, err := s.repo.DramaShots(episode.ID)
	if err != nil {
		return EpisodeSubtitlesView{}, err
	}
	view := EpisodeSubtitlesView{SRT: "", Source: "shots", Segments: 0}
	narration := ""
	if content, contentErr := s.repo.KnowledgeEpisodeContent(episode.ID); contentErr == nil && content != nil {
		narration = strings.TrimSpace(content.NarrationText)
	}
	if narration != "" {
		totalMs := episode.DurationMs
		if totalMs <= 0 {
			for _, shot := range shots {
				totalMs += shot.DurationMs
			}
		}
		srt, segments, warning := buildNarrationSRT(narration, totalMs)
		view.SRT, view.Source, view.Segments, view.Warning = srt, "narration", segments, warning
	} else {
		srt, segments := buildShotSRT(shots)
		view.SRT, view.Segments = srt, segments
		if segments == 0 {
			return EpisodeSubtitlesView{}, BadAuthRequest("口播稿与镜头字幕均为空，无法生成字幕；请先生成口播稿或手动录入字幕")
		}
	}
	if err := s.repo.UpdateDramaEpisodeUser(episode.ID, map[string]any{"subtitle_srt": view.SRT}); err != nil {
		return EpisodeSubtitlesView{}, err
	}
	return view, nil
}

func (s *Service) EpisodeSubtitles(userID, projectID, episodeID string) (EpisodeSubtitlesView, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return EpisodeSubtitlesView{}, err
	}
	episode, err := s.repo.DramaEpisode(project.ID, episodeID)
	if err != nil {
		return EpisodeSubtitlesView{}, BadAuthRequest("分集不存在或不属于当前作品")
	}
	srt := episode.SubtitleSRT
	segments := 0
	for _, line := range strings.Split(srt, "\n") {
		if strings.Contains(line, "-->") {
			segments++
		}
	}
	return EpisodeSubtitlesView{SRT: srt, Source: "stored", Segments: segments}, nil
}

const narrationCharsPerSecond = 4.5

// buildNarrationSRT 按句切分口播稿并按语速估算每句时长；超过分集总时长时裁剪并给出提示。
func buildNarrationSRT(narration string, totalMs int64) (string, int, string) {
	sentences := splitNarrationSentences(narration)
	if len(sentences) == 0 {
		return "", 0, ""
	}
	var builder strings.Builder
	var cursor int64
	segments := 0
	warning := ""
	for _, sentence := range sentences {
		chars := utf8.RuneCountInString(sentence)
		duration := int64(float64(max(chars, 1)) / narrationCharsPerSecond * 1000)
		if duration < 800 {
			duration = 800
		}
		end := cursor + duration
		if totalMs > 0 && end > totalMs {
			end = totalMs
			if end <= cursor {
				warning = "口播稿总时长超过分集时长，超出部分字幕已裁剪"
				break
			}
			warning = "口播稿总时长超过分集时长，超出部分字幕已裁剪"
		}
		segments++
		fmt.Fprintf(&builder, "%d\n%s --> %s\n%s\n\n", segments, formatSRTTime(cursor), formatSRTTime(end), sentence)
		cursor = end
		if totalMs > 0 && cursor >= totalMs {
			break
		}
	}
	return strings.TrimSpace(builder.String()) + "\n", segments, warning
}

func splitNarrationSentences(text string) []string {
	normalized := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "。", "。\n")
	normalized = strings.ReplaceAll(normalized, "！", "！\n")
	normalized = strings.ReplaceAll(normalized, "？", "？\n")
	lines := make([]string, 0)
	for _, line := range strings.Split(normalized, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func buildShotSRT(shots []model.DramaShot) (string, int) {
	var builder strings.Builder
	var cursor int64
	segments := 0
	for _, shot := range shots {
		text := strings.TrimSpace(shot.Subtitle)
		if text == "" {
			text = strings.TrimSpace(shot.Dialogue)
		}
		if text != "" && shot.DurationMs > 0 {
			end := cursor + shot.DurationMs
			segments++
			fmt.Fprintf(&builder, "%d\n%s --> %s\n%s\n\n", segments, formatSRTTime(cursor), formatSRTTime(end), text)
		}
		cursor += shot.DurationMs
	}
	return strings.TrimSpace(builder.String()) + "\n", segments
}

func formatSRTTime(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	hours := ms / 3_600_000
	ms %= 3_600_000
	minutes := ms / 60_000
	ms %= 60_000
	seconds := ms / 1000
	millis := ms % 1000
	return fmt.Sprintf("%02d:%02d:%02d,%03d", hours, minutes, seconds, millis)
}
