package repository

import (
	"yingce/backend/internal/model"
)

// 分集素材绑定的持久化查询；业务校验（归属、用途、唯一性提示）留在 app 层。

func (r *Repository) CreateEpisodeAsset(asset *model.EpisodeAsset) error {
	return r.db.Create(asset).Error
}

func (r *Repository) EpisodeAssets(episodeID string) ([]model.EpisodeAsset, error) {
	var assets []model.EpisodeAsset
	err := r.db.Where("episode_id = ?", episodeID).Order("position asc, created_at asc").Find(&assets).Error
	return assets, err
}

func (r *Repository) EpisodeAssetForUser(userID string, id string) (*model.EpisodeAsset, error) {
	var asset model.EpisodeAsset
	if err := r.db.First(&asset, "id = ? AND user_id = ?", id, userID).Error; err != nil {
		return nil, err
	}
	return &asset, nil
}

func (r *Repository) EpisodeAssetByEpisodeResourceRole(episodeID string, resourceID string, role string) (*model.EpisodeAsset, error) {
	var asset model.EpisodeAsset
	if err := r.db.First(&asset, "episode_id = ? AND resource_id = ? AND role = ?", episodeID, resourceID, role).Error; err != nil {
		return nil, err
	}
	return &asset, nil
}

func (r *Repository) SaveEpisodeAsset(asset *model.EpisodeAsset) error {
	return r.db.Save(asset).Error
}

func (r *Repository) DeleteEpisodeAsset(userID string, id string) (int64, error) {
	result := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.EpisodeAsset{})
	return result.RowsAffected, result.Error
}

func (r *Repository) DeleteEpisodeAssetsForEpisode(episodeID string) error {
	return r.db.Where("episode_id = ?", episodeID).Delete(&model.EpisodeAsset{}).Error
}

func (r *Repository) EpisodeAssetReferencesForResource(resourceID string) ([]model.EpisodeAsset, error) {
	var assets []model.EpisodeAsset
	err := r.db.Where("resource_id = ?", resourceID).Find(&assets).Error
	return assets, err
}

func (r *Repository) NextEpisodeAssetPosition(episodeID string) (int, error) {
	var row struct{ Maximum int }
	err := r.db.Model(&model.EpisodeAsset{}).Select("COALESCE(MAX(position), -1) AS maximum").Where("episode_id = ?", episodeID).Scan(&row).Error
	return row.Maximum + 1, err
}
