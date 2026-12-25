package app

import (
	"math"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"yingce/backend/internal/model"
	"yingce/backend/internal/production"
)

// 知识视频脚本导入：整份 Markdown 解析 → 预览 → 确认后事务落库（分集、镜头、口播稿），
// 并按素材对照表自动匹配/绑定已上传素材；未匹配项进入待补录清单提示。

type ImportKnowledgeScriptRequest struct {
	Content   string `json:"content"`
	FileName  string `json:"fileName,omitempty"`
	Confirm   bool   `json:"confirm"`
	EpisodeID string `json:"episodeId,omitempty"`
	Title     string `json:"title,omitempty"`
}

type KnowledgeScriptAssetMatch struct {
	Asset          string   `json:"asset"`
	Shots          []string `json:"shots"`
	Status         string   `json:"status"`
	ResourceID     string   `json:"resourceId,omitempty"`
	EpisodeAssetID string   `json:"episodeAssetId,omitempty"`
	Name           string   `json:"name,omitempty"`
	Note           string   `json:"note,omitempty"`
}

type KnowledgeScriptImportResult struct {
	Mode                 string                             `json:"mode"`
	EpisodeID            string                             `json:"episodeId,omitempty"`
	Title                string                             `json:"title"`
	DurationMs           int64                              `json:"durationMs"`
	ShotCount            int                                `json:"shotCount"`
	Shots                []production.ScriptShot            `json:"shots"`
	ShotPrompts          []production.KnowledgeShotPrompt   `json:"shotPrompts"`
	AssetMatches         []KnowledgeScriptAssetMatch        `json:"assetMatches"`
	PendingAssets        []production.KnowledgePendingAsset `json:"pendingAssets"`
	Narration            string                             `json:"narration"`
	ComplianceCandidates []string                           `json:"complianceCandidates"`
	Warnings             []string                           `json:"warnings"`
}

// ImportKnowledgeScript 解析整份知识视频脚本；confirm=false 只返回预览，confirm=true 落库。
func (s *Service) ImportKnowledgeScript(userID, projectID string, req ImportKnowledgeScriptRequest) (KnowledgeScriptImportResult, error) {
	project, productionRow, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return KnowledgeScriptImportResult{}, err
	}
	doc, err := production.ParseKnowledgeScript(req.Content)
	if err != nil {
		return KnowledgeScriptImportResult{}, BadAuthRequest(err.Error())
	}
	episodeID := strings.TrimSpace(req.EpisodeID)
	if episodeID != "" {
		if _, episodeErr := s.repo.DramaEpisode(project.ID, episodeID); episodeErr != nil {
			return KnowledgeScriptImportResult{}, BadAuthRequest("分集不存在或不属于当前作品")
		}
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = doc.Title
	}
	if title == "" {
		title = "知识视频分集"
	}
	title = truncateRunes(title, 60)
	matches, pending := s.matchKnowledgeAssets(project.ID, doc.AssetMappings, doc.PendingAssets)
	result := KnowledgeScriptImportResult{
		Mode: "preview", Title: title, DurationMs: doc.DurationMs, ShotCount: len(doc.Shots),
		Shots: doc.Shots, ShotPrompts: doc.ShotPrompts, AssetMatches: matches, PendingAssets: pending,
		Narration: doc.Narration, ComplianceCandidates: doc.ComplianceLines, Warnings: doc.Warnings,
	}
	if !req.Confirm {
		return result, nil
	}
	now := time.Now().UTC()
	if episodeID == "" {
		// 整份脚本即分集内容：直通模式不需要模型分集规划，落库前结束规划阶段。
		if !productionRow.PlanDone || productionRow.Stage == model.DramaStageBible {
			updates := map[string]any{"plan_done": true, "stage": model.DramaStageProduce}
			if err := s.repo.UpdateDramaProduction(project.ID, updates); err != nil {
				return KnowledgeScriptImportResult{}, err
			}
		}
		chapter := model.ProjectUnit{
			ID: newID(), ProjectID: project.ID, Kind: model.ProjectUnitKindChapter, Title: title,
			SourceText: req.Content, WordCount: utf8.RuneCountInString(req.Content),
			Status: model.ProjectUnitStatusReady, CreatedAt: now, UpdatedAt: now,
		}
		episode := newDramaChapterEpisode(project.ID, 0, chapter, production.SourceStoryboard, now)
		episode.Title = title
		episode.Passthrough = true
		if err := s.addDramaEpisodeSource(project.ID, &chapter, &episode, nil); err != nil {
			return KnowledgeScriptImportResult{}, err
		}
		episodeID = episode.ID
		revision := episode.Revision
		if err := s.applyKnowledgeShots(project.ID, episodeID, &revision, doc); err != nil {
			return KnowledgeScriptImportResult{}, err
		}
	} else {
		episode, episodeErr := s.repo.DramaEpisode(project.ID, episodeID)
		if episodeErr != nil {
			return KnowledgeScriptImportResult{}, BadAuthRequest("分集不存在或不属于当前作品")
		}
		revision := episode.Revision
		if err := s.applyKnowledgeShots(project.ID, episodeID, &revision, doc); err != nil {
			return KnowledgeScriptImportResult{}, err
		}
	}
	// 自动绑定：脚本素材对照表匹配到的资源绑定到目标分集（footage 用途）。
	for index := range result.AssetMatches {
		match := &result.AssetMatches[index]
		if match.Status != "matched" || match.ResourceID == "" {
			continue
		}
		if existing, findErr := s.repo.EpisodeAssetByEpisodeResourceRole(episodeID, match.ResourceID, model.EpisodeAssetRoleFootage); findErr == nil {
			match.EpisodeAssetID = existing.ID
			continue
		}
		created, createErr := s.CreateEpisodeAsset(userID, project.ID, episodeID, CreateEpisodeAssetRequest{
			ResourceID: match.ResourceID, Role: model.EpisodeAssetRoleFootage, Name: match.Asset,
		})
		if createErr == nil {
			match.EpisodeAssetID = created.ID
		}
	}
	if strings.TrimSpace(doc.Narration) != "" {
		content := model.KnowledgeEpisodeContent{
			EpisodeID: episodeID, UserID: userID, ProjectID: project.ID,
			NarrationText: doc.Narration, ScriptSource: req.Content, UpdatedAt: now,
		}
		if err := s.repo.SaveKnowledgeEpisodeContent(&content); err != nil {
			return KnowledgeScriptImportResult{}, err
		}
	}
	result.Mode = "imported"
	result.EpisodeID = episodeID
	s.wakeDramaScheduler()
	return result, nil
}

func (s *Service) applyKnowledgeShots(projectID, episodeID string, revision *int64, doc production.KnowledgeScriptDocument) error {
	shots := buildKnowledgeShotRows(projectID, episodeID, doc.Shots)
	fields := map[string]any{
		"shot_count": len(shots), "duration_ms": doc.DurationMs, "stage": model.DramaEpisodeReview,
		"source_format": production.SourceStoryboard, "passthrough": true, "error": "",
	}
	applied, err := s.repo.ApplyDramaScript(episodeID, revision, fields, shots)
	if err != nil {
		return err
	}
	if !applied {
		return BadAuthRequest("分集内容已变化，请刷新后重试")
	}
	return nil
}

func buildKnowledgeShotRows(projectID, episodeID string, shots []production.ScriptShot) []model.DramaShot {
	now := time.Now().UTC()
	rows := make([]model.DramaShot, 0, len(shots))
	segmentIndex := 0
	previousSegment := ""
	for index, shot := range shots {
		segment := strings.TrimSpace(shot.SourceSegment)
		if index > 0 && segment != "" && segment != previousSegment {
			segmentIndex++
		}
		if segment != "" {
			previousSegment = segment
		}
		rows = append(rows, model.DramaShot{
			ID: newID(), ProjectID: projectID, EpisodeID: episodeID, Position: index,
			SourceNumber: shot.SourceNumber, SegmentIndex: segmentIndex, SegmentTitle: truncateRunes(segment, 240),
			Scene: truncateRunes(shot.Scene, 240), Speaker: truncateRunes(shot.Speaker, 120),
			Dialogue: shot.Dialogue, Action: shot.Action, ShotSize: truncateRunes(shot.ShotSize, 40),
			Camera: truncateRunes(shot.Camera, 80), Transition: shot.Transition,
			DurationMs:  int64(math.Round(shot.DurationSeconds * 1000)),
			ImagePrompt: shot.ImagePrompt, VideoPrompt: shot.VideoPrompt, Subtitle: shot.Subtitle,
			CreatedAt: now, UpdatedAt: now,
		})
	}
	return rows
}

// matchKnowledgeAssets 按文件名/路径把脚本素材对照表匹配到项目下已导入的分集素材。
func (s *Service) matchKnowledgeAssets(projectID string, mappings []production.KnowledgeAssetMapping, pending []production.KnowledgePendingAsset) ([]KnowledgeScriptAssetMatch, []production.KnowledgePendingAsset) {
	assets, err := s.repo.EpisodeAssetsForProject(projectID)
	if err != nil {
		assets = nil
	}
	matches := make([]KnowledgeScriptAssetMatch, 0, len(mappings))
	unmatched := make([]production.KnowledgePendingAsset, 0)
	for _, mapping := range mappings {
		base := strings.ToLower(path.Base(strings.ReplaceAll(mapping.Asset, "\\", "/")))
		found := false
		for _, asset := range assets {
			name := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(asset.Name, "\\", "/")))
			folder := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(asset.FolderPath, "\\", "/")))
			if strings.EqualFold(name, strings.ToLower(mapping.Asset)) || path.Base(name) == base || path.Base(folder) == base {
				matches = append(matches, KnowledgeScriptAssetMatch{
					Asset: mapping.Asset, Shots: mapping.Shots, Status: "matched",
					ResourceID: asset.ResourceID, EpisodeAssetID: asset.ID, Name: asset.Name, Note: mapping.Note,
				})
				found = true
				break
			}
		}
		if !found {
			matches = append(matches, KnowledgeScriptAssetMatch{Asset: mapping.Asset, Shots: mapping.Shots, Status: "pending", Note: mapping.Note})
			unmatched = append(unmatched, production.KnowledgePendingAsset{Shots: mapping.Shots, Content: "脚本素材对照表未找到已上传素材：" + mapping.Asset, Source: mapping.Note})
		}
	}
	combined := make([]production.KnowledgePendingAsset, 0, len(pending)+len(unmatched))
	combined = append(combined, pending...)
	combined = append(combined, unmatched...)
	return matches, combined
}
