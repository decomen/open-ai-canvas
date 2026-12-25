package model

import "time"

// 知识视频模式的题材包、合规规则与合规检查记录。

const (
	KnowledgeGenreBuiltinGuoxue      = "genre-guoxue"
	KnowledgeGenreBuiltinTraditional = "genre-traditional"
	KnowledgeGenreBuiltinScience     = "genre-science"

	ComplianceMatchKeyword = "keyword"
	ComplianceMatchRegex   = "regex"

	ComplianceLevelBlock = "block"
	ComplianceLevelWarn  = "warn"

	ComplianceStatusPassed  = "passed"
	ComplianceStatusWarn    = "warn"
	ComplianceStatusBlocked = "block"
)

// KnowledgeGenre 内容题材包：内置三类（UserID 为空）与用户自定义题材；驱动拆集、写作、默认风格与合规。
type KnowledgeGenre struct {
	ID                    string    `json:"id" gorm:"primaryKey;size:36"`
	UserID                string    `json:"userId" gorm:"index;size:36"`
	Name                  string    `json:"name" gorm:"size:80"`
	Description           string    `json:"description" gorm:"type:text"`
	PlanRules             string    `json:"planRules" gorm:"type:text"`
	WriteRules            string    `json:"writeRules" gorm:"type:text"`
	NarrationTemplate     string    `json:"narrationTemplate" gorm:"type:text"`
	DefaultStyleID        string    `json:"defaultStyleId" gorm:"size:80"`
	ComplianceProfileJSON string    `json:"complianceProfileJson" gorm:"type:text"`
	KeywordsJSON          string    `json:"keywordsJson" gorm:"type:text"`
	Builtin               bool      `json:"builtin"`
	Editable              bool      `json:"editable"`
	CreatedAt             time.Time `json:"createdAt"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

// KnowledgeComplianceRule 合规规则：匹配词/正则、级别、提示与适用范围。
type KnowledgeComplianceRule struct {
	ID         string    `json:"id" gorm:"primaryKey;size:36"`
	UserID     string    `json:"userId" gorm:"index;size:36"`
	Name       string    `json:"name" gorm:"size:120"`
	MatchType  string    `json:"matchType" gorm:"size:16"`
	Pattern    string    `json:"pattern" gorm:"type:text"`
	Level      string    `json:"level" gorm:"size:16"`
	Suggestion string    `json:"suggestion" gorm:"type:text"`
	Scope      string    `json:"scope" gorm:"size:32"`
	Enabled    bool      `json:"enabled"`
	Builtin    bool      `json:"builtin"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// KnowledgeEpisodeContent 知识视频分集的口播稿与原始脚本文本（与 DramaEpisode 核心列解耦）。
type KnowledgeEpisodeContent struct {
	EpisodeID     string    `json:"episodeId" gorm:"primaryKey;size:36"`
	UserID        string    `json:"userId" gorm:"index;size:36"`
	ProjectID     string    `json:"projectId" gorm:"index;size:36"`
	NarrationText string    `json:"narrationText" gorm:"type:text"`
	ScriptSource  string    `json:"scriptSource" gorm:"type:text"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// KnowledgeComplianceCheck 一次合规检查的结果记录，供分集状态展示与追溯。
type KnowledgeComplianceCheck struct {
	ID        string    `json:"id" gorm:"primaryKey;size:36"`
	UserID    string    `json:"userId" gorm:"index;size:36"`
	ProjectID string    `json:"projectId" gorm:"index;size:36"`
	EpisodeID string    `json:"episodeId" gorm:"index;size:36"`
	Scope     string    `json:"scope" gorm:"size:32"`
	Status    string    `json:"status" gorm:"size:16"`
	HitsJSON  string    `json:"hitsJson" gorm:"type:text"`
	CheckedAt time.Time `json:"checkedAt"`
}
