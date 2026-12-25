package repository

import (
	"yingce/backend/internal/model"
)

// 知识视频题材与合规的持久化查询；业务校验留在 app 层。

func (r *Repository) KnowledgeGenres(userID string) ([]model.KnowledgeGenre, error) {
	var genres []model.KnowledgeGenre
	err := r.db.Where("user_id = '' OR user_id = ?", userID).Order("builtin desc, created_at asc").Find(&genres).Error
	return genres, err
}

func (r *Repository) KnowledgeGenreForUser(userID string, id string) (*model.KnowledgeGenre, error) {
	var genre model.KnowledgeGenre
	if err := r.db.First(&genre, "id = ? AND (user_id = '' OR user_id = ?)", id, userID).Error; err != nil {
		return nil, err
	}
	return &genre, nil
}

func (r *Repository) KnowledgeGenreExists(id string) (bool, error) {
	var count int64
	err := r.db.Model(&model.KnowledgeGenre{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *Repository) KnowledgeGenreNameExists(userID string, name string, excludeID string) (bool, error) {
	query := r.db.Model(&model.KnowledgeGenre{}).Where("(user_id = '' OR user_id = ?) AND name = ?", userID, name)
	if excludeID != "" {
		query = query.Where("id <> ?", excludeID)
	}
	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

func (r *Repository) CreateKnowledgeGenre(genre *model.KnowledgeGenre) error {
	return r.db.Create(genre).Error
}

func (r *Repository) SaveKnowledgeGenre(genre *model.KnowledgeGenre) error {
	return r.db.Save(genre).Error
}

func (r *Repository) DeleteKnowledgeGenre(userID string, id string) (int64, error) {
	result := r.db.Where("id = ? AND user_id = ? AND builtin = ?", id, userID, false).Delete(&model.KnowledgeGenre{})
	return result.RowsAffected, result.Error
}

func (r *Repository) KnowledgeEpisodeContent(episodeID string) (*model.KnowledgeEpisodeContent, error) {
	var content model.KnowledgeEpisodeContent
	if err := r.db.First(&content, "episode_id = ?", episodeID).Error; err != nil {
		return nil, err
	}
	return &content, nil
}

func (r *Repository) SaveKnowledgeEpisodeContent(content *model.KnowledgeEpisodeContent) error {
	return r.db.Save(content).Error
}

func (r *Repository) EpisodeAssetsForProject(projectID string) ([]model.EpisodeAsset, error) {
	var assets []model.EpisodeAsset
	err := r.db.Where("project_id = ?", projectID).Order("episode_id asc, position asc").Find(&assets).Error
	return assets, err
}

// 合规规则与检查记录。

func (r *Repository) KnowledgeComplianceRules(userID string) ([]model.KnowledgeComplianceRule, error) {
	var rules []model.KnowledgeComplianceRule
	err := r.db.Where("user_id = '' OR user_id = ?", userID).Order("builtin desc, created_at asc").Find(&rules).Error
	return rules, err
}

func (r *Repository) KnowledgeComplianceRuleForUser(userID string, id string) (*model.KnowledgeComplianceRule, error) {
	var rule model.KnowledgeComplianceRule
	if err := r.db.First(&rule, "id = ? AND (user_id = '' OR user_id = ?)", id, userID).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *Repository) KnowledgeComplianceRuleExists(id string) (bool, error) {
	var count int64
	err := r.db.Model(&model.KnowledgeComplianceRule{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *Repository) CreateKnowledgeComplianceRule(rule *model.KnowledgeComplianceRule) error {
	return r.db.Create(rule).Error
}

func (r *Repository) SaveKnowledgeComplianceRule(rule *model.KnowledgeComplianceRule) error {
	return r.db.Save(rule).Error
}

func (r *Repository) DeleteKnowledgeComplianceRule(userID string, id string) (int64, error) {
	result := r.db.Where("id = ? AND user_id = ? AND builtin = ?", id, userID, false).Delete(&model.KnowledgeComplianceRule{})
	return result.RowsAffected, result.Error
}

func (r *Repository) CreateKnowledgeComplianceCheck(check *model.KnowledgeComplianceCheck) error {
	return r.db.Create(check).Error
}

func (r *Repository) LatestKnowledgeComplianceCheck(episodeID string, scope string) (*model.KnowledgeComplianceCheck, error) {
	var check model.KnowledgeComplianceCheck
	query := r.db.Where("episode_id = ?", episodeID)
	if scope != "" {
		query = query.Where("scope = ?", scope)
	}
	if err := query.Order("checked_at desc").First(&check).Error; err != nil {
		return nil, err
	}
	return &check, nil
}

func (r *Repository) KnowledgeComplianceChecks(episodeID string) ([]model.KnowledgeComplianceCheck, error) {
	var checks []model.KnowledgeComplianceCheck
	err := r.db.Where("episode_id = ?", episodeID).Order("checked_at desc").Limit(20).Find(&checks).Error
	return checks, err
}
