package app

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"yingce/backend/internal/knowledge"
	"yingce/backend/internal/model"
)

// 内容题材：内置国学/传统文化/科普三类种子 + 用户自定义题材；作品 settings_json 只保存题材快照
// （genreId/genreName/genrePrompt），不依赖题材后续变更。
type KnowledgeGenreView struct {
	ID                string          `json:"id"`
	UserID            string          `json:"userId,omitempty"`
	Name              string          `json:"name"`
	Description       string          `json:"description"`
	PlanRules         string          `json:"planRules"`
	WriteRules        string          `json:"writeRules"`
	NarrationTemplate string          `json:"narrationTemplate"`
	DefaultStyleID    string          `json:"defaultStyleId"`
	ComplianceProfile json.RawMessage `json:"complianceProfile,omitempty"`
	Keywords          []string        `json:"keywords"`
	Builtin           bool            `json:"builtin"`
	Editable          bool            `json:"editable"`
	CreatedAt         time.Time       `json:"createdAt"`
	UpdatedAt         time.Time       `json:"updatedAt"`
}

// KnowledgeGenreInput 新建或整体更新题材的请求体。
type KnowledgeGenreInput struct {
	Name              string          `json:"name"`
	Description       string          `json:"description"`
	PlanRules         string          `json:"planRules"`
	WriteRules        string          `json:"writeRules"`
	NarrationTemplate string          `json:"narrationTemplate"`
	DefaultStyleID    string          `json:"defaultStyleId"`
	ComplianceProfile json.RawMessage `json:"complianceProfile,omitempty"`
	Keywords          []string        `json:"keywords"`
}

func (s *Service) ensureKnowledgeGenreSeeds() error {
	seeds, err := knowledge.BuiltinGenreSeeds()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, seed := range seeds {
		exists, checkErr := s.repo.KnowledgeGenreExists(seed.ID)
		if checkErr != nil {
			return checkErr
		}
		if exists {
			continue
		}
		profile := strings.TrimSpace(string(seed.ComplianceProfile))
		if profile == "" {
			profile = "{}"
		}
		keywords, marshalErr := json.Marshal(seed.Keywords)
		if marshalErr != nil {
			keywords = []byte("[]")
		}
		genre := model.KnowledgeGenre{
			ID: seed.ID, UserID: "", Name: seed.Name, Description: seed.Description,
			PlanRules: seed.PlanRules, WriteRules: seed.WriteRules, NarrationTemplate: seed.NarrationTemplate,
			DefaultStyleID: seed.DefaultStyleID, ComplianceProfileJSON: profile, KeywordsJSON: string(keywords),
			Builtin: true, Editable: true, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.repo.CreateKnowledgeGenre(&genre); err != nil {
			return err
		}
	}
	return nil
}

// KnowledgeGenres 返回内置题材与当前用户的自定义题材；首次访问时幂等写入内置种子。
func (s *Service) KnowledgeGenres(userID string) ([]KnowledgeGenreView, error) {
	if err := s.ensureKnowledgeGenreSeeds(); err != nil {
		return nil, err
	}
	genres, err := s.repo.KnowledgeGenres(userID)
	if err != nil {
		return nil, err
	}
	views := make([]KnowledgeGenreView, 0, len(genres))
	for index := range genres {
		views = append(views, knowledgeGenreView(&genres[index]))
	}
	return views, nil
}

func (s *Service) KnowledgeGenre(userID, id string) (KnowledgeGenreView, error) {
	genre, err := s.repo.KnowledgeGenreForUser(userID, strings.TrimSpace(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return KnowledgeGenreView{}, BadAuthRequest("题材不存在")
		}
		return KnowledgeGenreView{}, err
	}
	return knowledgeGenreView(genre), nil
}

// CreateKnowledgeGenre 创建用户自定义题材，校验名称与规则长度。
func (s *Service) CreateKnowledgeGenre(userID string, input KnowledgeGenreInput) (KnowledgeGenreView, error) {
	normalized, err := normalizeKnowledgeGenreInput(input)
	if err != nil {
		return KnowledgeGenreView{}, err
	}
	if conflict, conflictErr := s.repo.KnowledgeGenreNameExists(userID, normalized.Name, ""); conflictErr != nil {
		return KnowledgeGenreView{}, conflictErr
	} else if conflict {
		return KnowledgeGenreView{}, BadAuthRequest("已存在同名题材：" + normalized.Name)
	}
	now := time.Now().UTC()
	genre := model.KnowledgeGenre{
		ID: newID(), UserID: userID, Name: normalized.Name, Description: normalized.Description,
		PlanRules: normalized.PlanRules, WriteRules: normalized.WriteRules, NarrationTemplate: normalized.NarrationTemplate,
		DefaultStyleID: normalized.DefaultStyleID, ComplianceProfileJSON: normalized.ComplianceProfileJSON,
		KeywordsJSON: normalized.KeywordsJSON, Builtin: false, Editable: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.CreateKnowledgeGenre(&genre); err != nil {
		return KnowledgeGenreView{}, err
	}
	return knowledgeGenreView(&genre), nil
}

// UpdateKnowledgeGenre 整体更新题材；内置题材允许编辑（本地单机用户即管理员），自定义题材仅本人可改。
func (s *Service) UpdateKnowledgeGenre(userID, id string, input KnowledgeGenreInput) (KnowledgeGenreView, error) {
	genre, err := s.repo.KnowledgeGenreForUser(userID, strings.TrimSpace(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return KnowledgeGenreView{}, BadAuthRequest("题材不存在")
		}
		return KnowledgeGenreView{}, err
	}
	normalized, err := normalizeKnowledgeGenreInput(input)
	if err != nil {
		return KnowledgeGenreView{}, err
	}
	if conflict, conflictErr := s.repo.KnowledgeGenreNameExists(userID, normalized.Name, genre.ID); conflictErr != nil {
		return KnowledgeGenreView{}, conflictErr
	} else if conflict {
		return KnowledgeGenreView{}, BadAuthRequest("已存在同名题材：" + normalized.Name)
	}
	genre.Name = normalized.Name
	genre.Description = normalized.Description
	genre.PlanRules = normalized.PlanRules
	genre.WriteRules = normalized.WriteRules
	genre.NarrationTemplate = normalized.NarrationTemplate
	genre.DefaultStyleID = normalized.DefaultStyleID
	genre.ComplianceProfileJSON = normalized.ComplianceProfileJSON
	genre.KeywordsJSON = normalized.KeywordsJSON
	genre.UpdatedAt = time.Now().UTC()
	if err := s.repo.SaveKnowledgeGenre(genre); err != nil {
		return KnowledgeGenreView{}, err
	}
	return knowledgeGenreView(genre), nil
}

// DeleteKnowledgeGenre 删除自定义题材；内置题材不可删除，被作品引用的题材删除后作品快照不受影响。
func (s *Service) DeleteKnowledgeGenre(userID, id string) error {
	genre, err := s.repo.KnowledgeGenreForUser(userID, strings.TrimSpace(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return BadAuthRequest("题材不存在")
		}
		return err
	}
	if genre.Builtin {
		return BadAuthRequest("内置题材不能删除")
	}
	_, err = s.repo.DeleteKnowledgeGenre(userID, genre.ID)
	return err
}

type normalizedKnowledgeGenre struct {
	Name                  string
	Description           string
	PlanRules             string
	WriteRules            string
	NarrationTemplate     string
	DefaultStyleID        string
	ComplianceProfileJSON string
	KeywordsJSON          string
}

func normalizeKnowledgeGenreInput(input KnowledgeGenreInput) (normalizedKnowledgeGenre, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return normalizedKnowledgeGenre{}, BadAuthRequest("题材名称不能为空")
	}
	if utf8.RuneCountInString(name) > 80 {
		return normalizedKnowledgeGenre{}, BadAuthRequest("题材名称不能超过 80 字")
	}
	description := strings.TrimSpace(input.Description)
	if utf8.RuneCountInString(description) > 1000 {
		return normalizedKnowledgeGenre{}, BadAuthRequest("题材描述不能超过 1000 字")
	}
	planRules := strings.TrimSpace(input.PlanRules)
	writeRules := strings.TrimSpace(input.WriteRules)
	narration := strings.TrimSpace(input.NarrationTemplate)
	for label, value := range map[string]string{"拆集规则": planRules, "写作规则": writeRules, "口播稿模板": narration} {
		if utf8.RuneCountInString(value) > 4000 {
			return normalizedKnowledgeGenre{}, BadAuthRequest(label + "不能超过 4000 字")
		}
	}
	defaultStyleID := strings.TrimSpace(input.DefaultStyleID)
	if utf8.RuneCountInString(defaultStyleID) > 80 {
		return normalizedKnowledgeGenre{}, BadAuthRequest("默认风格标识不能超过 80 字")
	}
	keywords := make([]string, 0, len(input.Keywords))
	for _, keyword := range input.Keywords {
		keyword = strings.TrimSpace(keyword)
		if keyword == "" {
			continue
		}
		if utf8.RuneCountInString(keyword) > 40 {
			return normalizedKnowledgeGenre{}, BadAuthRequest("题材关键词不能超过 40 字")
		}
		keywords = append(keywords, keyword)
	}
	if len(keywords) > 20 {
		return normalizedKnowledgeGenre{}, BadAuthRequest("题材关键词不能超过 20 个")
	}
	profile := strings.TrimSpace(string(input.ComplianceProfile))
	if profile == "" {
		profile = "{}"
	}
	if !json.Valid([]byte(profile)) {
		return normalizedKnowledgeGenre{}, BadAuthRequest("题材合规配置必须是合法 JSON")
	}
	if len(profile) > 8000 {
		return normalizedKnowledgeGenre{}, BadAuthRequest("题材合规配置过长")
	}
	keywordsJSON, err := json.Marshal(keywords)
	if err != nil {
		return normalizedKnowledgeGenre{}, err
	}
	return normalizedKnowledgeGenre{
		Name: name, Description: description, PlanRules: planRules, WriteRules: writeRules,
		NarrationTemplate: narration, DefaultStyleID: defaultStyleID,
		ComplianceProfileJSON: profile, KeywordsJSON: string(keywordsJSON),
	}, nil
}

func knowledgeGenreView(genre *model.KnowledgeGenre) KnowledgeGenreView {
	keywords := []string{}
	if strings.TrimSpace(genre.KeywordsJSON) != "" {
		_ = json.Unmarshal([]byte(genre.KeywordsJSON), &keywords)
	}
	var profile json.RawMessage
	if strings.TrimSpace(genre.ComplianceProfileJSON) != "" && json.Valid([]byte(genre.ComplianceProfileJSON)) {
		profile = json.RawMessage(genre.ComplianceProfileJSON)
	}
	return KnowledgeGenreView{
		ID: genre.ID, UserID: genre.UserID, Name: genre.Name, Description: genre.Description,
		PlanRules: genre.PlanRules, WriteRules: genre.WriteRules, NarrationTemplate: genre.NarrationTemplate,
		DefaultStyleID: genre.DefaultStyleID, ComplianceProfile: profile, Keywords: keywords,
		Builtin: genre.Builtin, Editable: genre.Editable, CreatedAt: genre.CreatedAt, UpdatedAt: genre.UpdatedAt,
	}
}

// composeGenrePrompt 把题材规则拼成注入写作/拆集/分镜提示词的快照文本。
func composeGenrePrompt(genre *model.KnowledgeGenre) string {
	parts := make([]string, 0, 3)
	if rules := strings.TrimSpace(genre.PlanRules); rules != "" {
		parts = append(parts, "拆集规则："+rules)
	}
	if rules := strings.TrimSpace(genre.WriteRules); rules != "" {
		parts = append(parts, "写作规则："+rules)
	}
	if template := strings.TrimSpace(genre.NarrationTemplate); template != "" {
		parts = append(parts, "口播稿模板："+template)
	}
	return strings.Join(parts, "\n")
}

// applyDramaGenre 按 genreId 填充作品设置中的题材快照；题材缺失时回退默认（清空题材字段），不阻断创建。
func (s *Service) applyDramaGenre(userID string, settings *DramaSettings) {
	genreID := strings.TrimSpace(settings.GenreID)
	if genreID == "" {
		settings.GenreName = ""
		settings.GenrePrompt = ""
		return
	}
	if err := s.ensureKnowledgeGenreSeeds(); err != nil {
		settings.GenreID, settings.GenreName, settings.GenrePrompt = "", "", ""
		return
	}
	genre, err := s.repo.KnowledgeGenreForUser(userID, genreID)
	if err != nil {
		settings.GenreID, settings.GenreName, settings.GenrePrompt = "", "", ""
		return
	}
	settings.GenreName = genre.Name
	settings.GenrePrompt = composeGenrePrompt(genre)
}
