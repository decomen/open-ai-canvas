package model

import "time"

// 分集素材用途：一集可以挂参考图、成片素材、写作上下文文档与配音/配乐。
const (
	EpisodeAssetRoleReference = "reference"
	EpisodeAssetRoleFootage   = "footage"
	EpisodeAssetRoleContext   = "context"
	EpisodeAssetRoleAudio     = "audio"
)

// EpisodeAsset 把资源库资源绑定到某一集，按用途区分；同一资源可在同一集挂多种用途，
// 也可挂到多集。独立成表避免改动 DramaEpisode 核心列，便于上游同步与回滚。
type EpisodeAsset struct {
	ID             string    `json:"id" gorm:"primaryKey;size:36"`
	UserID         string    `json:"userId" gorm:"index;size:36"`
	ProjectID      string    `json:"projectId" gorm:"index;size:36"`
	EpisodeID      string    `json:"episodeId" gorm:"size:36;index:idx_episode_assets_episode_position,priority:1;uniqueIndex:idx_episode_assets_episode_resource_role,priority:1"`
	ResourceID     string    `json:"resourceId" gorm:"size:36;uniqueIndex:idx_episode_assets_episode_resource_role,priority:2;index"`
	AssetID        string    `json:"assetId,omitempty" gorm:"size:36"`
	Role           string    `json:"role" gorm:"size:16;uniqueIndex:idx_episode_assets_episode_resource_role,priority:3;index:idx_episode_assets_episode_role"`
	Name           string    `json:"name" gorm:"size:240"`
	FolderPath     string    `json:"folderPath" gorm:"size:500"`
	TimeRangesJSON string    `json:"timeRangesJson" gorm:"type:text"`
	Position       int       `json:"position" gorm:"index:idx_episode_assets_episode_position,priority:2"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// ValidEpisodeAssetRole 校验分集素材用途是否合法。
func ValidEpisodeAssetRole(role string) bool {
	switch role {
	case EpisodeAssetRoleReference, EpisodeAssetRoleFootage, EpisodeAssetRoleContext, EpisodeAssetRoleAudio:
		return true
	}
	return false
}
