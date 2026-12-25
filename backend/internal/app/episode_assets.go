package app

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"yingce/backend/internal/model"
)

// 分集素材绑定：把资源库里的图片/视频/音频/文档挂到某一集，按用途（参考图/成片素材/写作上下文/配音配乐）自动路由。
type EpisodeAssetTimeRange struct {
	StartMs int64 `json:"startMs"`
	EndMs   int64 `json:"endMs"`
}

type EpisodeAssetView struct {
	ID           string                  `json:"id"`
	EpisodeID    string                  `json:"episodeId"`
	ResourceID   string                  `json:"resourceId"`
	AssetID      string                  `json:"assetId,omitempty"`
	Role         string                  `json:"role"`
	Name         string                  `json:"name"`
	FolderPath   string                  `json:"folderPath"`
	TimeRanges   []EpisodeAssetTimeRange `json:"timeRanges"`
	Position     int                     `json:"position"`
	ResourceKind string                  `json:"resourceKind,omitempty"`
	MimeType     string                  `json:"mimeType,omitempty"`
	Missing      bool                    `json:"missing"`
	CreatedAt    time.Time               `json:"createdAt"`
	UpdatedAt    time.Time               `json:"updatedAt"`
}

type CreateEpisodeAssetRequest struct {
	ResourceID string                  `json:"resourceId"`
	AssetID    string                  `json:"assetId,omitempty"`
	Role       string                  `json:"role"`
	Name       string                  `json:"name,omitempty"`
	FolderPath string                  `json:"folderPath,omitempty"`
	TimeRanges []EpisodeAssetTimeRange `json:"timeRanges,omitempty"`
}

type UpdateEpisodeAssetRequest struct {
	Role       *string                  `json:"role,omitempty"`
	Name       *string                  `json:"name,omitempty"`
	FolderPath *string                  `json:"folderPath,omitempty"`
	TimeRanges *[]EpisodeAssetTimeRange `json:"timeRanges,omitempty"`
	Position   *int                     `json:"position,omitempty"`
}

func (s *Service) EpisodeAssets(userID, projectID, episodeID string) ([]EpisodeAssetView, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.DramaEpisode(project.ID, episodeID); err != nil {
		return nil, err
	}
	assets, err := s.repo.EpisodeAssets(episodeID)
	if err != nil {
		return nil, err
	}
	views := make([]EpisodeAssetView, 0, len(assets))
	for _, asset := range assets {
		views = append(views, s.episodeAssetView(&asset))
	}
	return views, nil
}

func (s *Service) episodeAssetView(asset *model.EpisodeAsset) EpisodeAssetView {
	view := EpisodeAssetView{
		ID: asset.ID, EpisodeID: asset.EpisodeID, ResourceID: asset.ResourceID, AssetID: asset.AssetID,
		Role: asset.Role, Name: asset.Name, FolderPath: asset.FolderPath,
		TimeRanges: decodeEpisodeAssetTimeRanges(asset.TimeRangesJSON), Position: asset.Position,
		CreatedAt: asset.CreatedAt, UpdatedAt: asset.UpdatedAt,
	}
	resource, err := s.repo.ResourceForUser(asset.UserID, asset.ResourceID)
	if err != nil {
		view.Missing = true
		return view
	}
	view.ResourceKind = resource.Kind
	view.MimeType = resource.MimeType
	if resource.Status != model.ResourceStatusReady {
		view.Missing = true
	}
	return view
}

func (s *Service) CreateEpisodeAsset(userID, projectID, episodeID string, req CreateEpisodeAssetRequest) (EpisodeAssetView, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return EpisodeAssetView{}, err
	}
	if _, err := s.repo.DramaEpisode(project.ID, episodeID); err != nil {
		return EpisodeAssetView{}, err
	}
	role := strings.TrimSpace(req.Role)
	if !model.ValidEpisodeAssetRole(role) {
		return EpisodeAssetView{}, BadAuthRequest("素材用途无效，仅支持 reference / footage / context / audio")
	}
	resourceID := strings.TrimSpace(req.ResourceID)
	if resourceID == "" {
		return EpisodeAssetView{}, BadAuthRequest("请选择要绑定的素材")
	}
	resource, err := s.repo.ResourceForUser(userID, resourceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return EpisodeAssetView{}, BadAuthRequest("素材不存在或无权访问")
		}
		return EpisodeAssetView{}, err
	}
	if resource.Status != model.ResourceStatusReady {
		return EpisodeAssetView{}, BadAuthRequest("素材尚未上传完成，暂不能绑定")
	}
	if _, err := s.repo.EpisodeAssetByEpisodeResourceRole(episodeID, resourceID, role); err == nil {
		return EpisodeAssetView{}, BadAuthRequest("该素材已绑定到此分集用途")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return EpisodeAssetView{}, err
	}
	timeRanges, err := normalizeEpisodeAssetTimeRanges(req.TimeRanges)
	if err != nil {
		return EpisodeAssetView{}, err
	}
	position, err := s.repo.NextEpisodeAssetPosition(episodeID)
	if err != nil {
		return EpisodeAssetView{}, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = resourceDisplayName(resource)
	}
	now := time.Now().UTC()
	asset := model.EpisodeAsset{
		ID: newID(), UserID: userID, ProjectID: project.ID, EpisodeID: episodeID,
		ResourceID: resourceID, AssetID: strings.TrimSpace(req.AssetID), Role: role, Name: name,
		FolderPath: strings.TrimSpace(req.FolderPath), TimeRangesJSON: encodeEpisodeAssetTimeRanges(timeRanges),
		Position: position, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.CreateEpisodeAsset(&asset); err != nil {
		return EpisodeAssetView{}, err
	}
	return s.episodeAssetView(&asset), nil
}

func (s *Service) UpdateEpisodeAsset(userID, projectID, episodeID, assetID string, req UpdateEpisodeAssetRequest) (EpisodeAssetView, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return EpisodeAssetView{}, err
	}
	if _, err := s.repo.DramaEpisode(project.ID, episodeID); err != nil {
		return EpisodeAssetView{}, err
	}
	asset, err := s.repo.EpisodeAssetForUser(userID, assetID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return EpisodeAssetView{}, BadAuthRequest("分集素材不存在")
		}
		return EpisodeAssetView{}, err
	}
	if asset.EpisodeID != episodeID {
		return EpisodeAssetView{}, BadAuthRequest("分集素材不属于当前分集")
	}
	if req.Role != nil {
		role := strings.TrimSpace(*req.Role)
		if !model.ValidEpisodeAssetRole(role) {
			return EpisodeAssetView{}, BadAuthRequest("素材用途无效，仅支持 reference / footage / context / audio")
		}
		asset.Role = role
	}
	if req.Name != nil {
		asset.Name = strings.TrimSpace(*req.Name)
	}
	if req.FolderPath != nil {
		asset.FolderPath = strings.TrimSpace(*req.FolderPath)
	}
	if req.TimeRanges != nil {
		timeRanges, rangeErr := normalizeEpisodeAssetTimeRanges(*req.TimeRanges)
		if rangeErr != nil {
			return EpisodeAssetView{}, rangeErr
		}
		asset.TimeRangesJSON = encodeEpisodeAssetTimeRanges(timeRanges)
	}
	if req.Position != nil && *req.Position >= 0 {
		asset.Position = *req.Position
	}
	asset.UpdatedAt = time.Now().UTC()
	if err := s.repo.SaveEpisodeAsset(asset); err != nil {
		return EpisodeAssetView{}, err
	}
	return s.episodeAssetView(asset), nil
}

func (s *Service) DeleteEpisodeAsset(userID, projectID, episodeID, assetID string) error {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return err
	}
	if _, err := s.repo.DramaEpisode(project.ID, episodeID); err != nil {
		return err
	}
	asset, err := s.repo.EpisodeAssetForUser(userID, assetID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return BadAuthRequest("分集素材不存在")
		}
		return err
	}
	if asset.EpisodeID != episodeID {
		return BadAuthRequest("分集素材不属于当前分集")
	}
	_, err = s.repo.DeleteEpisodeAsset(userID, assetID)
	return err
}

// episodeContextDocuments 汇总某集 role=context 的文档正文（带预算上限），供写作/口播提示词注入。
func (s *Service) episodeContextDocuments(episodeID string) string {
	assets, err := s.repo.EpisodeAssets(episodeID)
	if err != nil {
		return ""
	}
	const maxContextBytes = 12000
	var builder strings.Builder
	for _, asset := range assets {
		if asset.Role != model.EpisodeAssetRoleContext {
			continue
		}
		if builder.Len() >= maxContextBytes {
			break
		}
		text, readErr := s.ResourceDocumentText(asset.UserID, asset.ResourceID)
		if readErr != nil || strings.TrimSpace(text) == "" {
			continue
		}
		name := strings.TrimSpace(asset.Name)
		if name == "" {
			name = asset.ResourceID
		}
		section := "《" + name + "》\n" + text + "\n"
		if builder.Len()+len(section) > maxContextBytes {
			remaining := maxContextBytes - builder.Len()
			if remaining > 0 {
				builder.WriteString(section[:remaining])
			}
			break
		}
		builder.WriteString(section)
	}
	return strings.TrimSpace(builder.String())
}

// EpisodeAssetsByRole 返回某集指定用途的素材，供生成、写作、混剪与配音按用途自动路由。
func (s *Service) EpisodeAssetsByRole(userID, episodeID, role string) ([]EpisodeAssetView, error) {
	assets, err := s.repo.EpisodeAssets(episodeID)
	if err != nil {
		return nil, err
	}
	views := make([]EpisodeAssetView, 0, len(assets))
	for index := range assets {
		if assets[index].Role != role || assets[index].UserID != userID {
			continue
		}
		views = append(views, s.episodeAssetView(&assets[index]))
	}
	return views, nil
}

func normalizeEpisodeAssetTimeRanges(ranges []EpisodeAssetTimeRange) ([]EpisodeAssetTimeRange, error) {
	if len(ranges) == 0 {
		return nil, nil
	}
	result := make([]EpisodeAssetTimeRange, 0, len(ranges))
	for _, item := range ranges {
		if item.StartMs < 0 || item.EndMs <= item.StartMs {
			return nil, BadAuthRequest("素材时间片段无效：结束时间必须大于开始时间")
		}
		result = append(result, item)
	}
	return result, nil
}

func encodeEpisodeAssetTimeRanges(ranges []EpisodeAssetTimeRange) string {
	if len(ranges) == 0 {
		return ""
	}
	encoded, err := json.Marshal(ranges)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func decodeEpisodeAssetTimeRanges(raw string) []EpisodeAssetTimeRange {
	if strings.TrimSpace(raw) == "" {
		return []EpisodeAssetTimeRange{}
	}
	var ranges []EpisodeAssetTimeRange
	if err := json.Unmarshal([]byte(raw), &ranges); err != nil || ranges == nil {
		return []EpisodeAssetTimeRange{}
	}
	return ranges
}

func resourceDisplayName(resource *model.Resource) string {
	if resource == nil {
		return ""
	}
	base := resource.ObjectKey
	if slash := strings.LastIndex(base, "/"); slash >= 0 {
		base = base[slash+1:]
	}
	if strings.TrimSpace(base) == "" {
		return resource.ID
	}
	return base
}
