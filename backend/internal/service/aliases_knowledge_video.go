package service

import "yingce/backend/internal/app"

// 知识视频模式对外类型别名：handler 只经 service 包引用 app 层类型。
type (
	EpisodeAssetTimeRange        = app.EpisodeAssetTimeRange
	EpisodeAssetView             = app.EpisodeAssetView
	CreateEpisodeAssetRequest    = app.CreateEpisodeAssetRequest
	UpdateEpisodeAssetRequest    = app.UpdateEpisodeAssetRequest
	ProjectZipImportItem         = app.ProjectZipImportItem
	ProjectZipImportResult       = app.ProjectZipImportResult
	KnowledgeGenreView           = app.KnowledgeGenreView
	KnowledgeGenreInput          = app.KnowledgeGenreInput
	ImportKnowledgeScriptRequest = app.ImportKnowledgeScriptRequest
	KnowledgeScriptImportResult  = app.KnowledgeScriptImportResult
	KnowledgeScriptAssetMatch    = app.KnowledgeScriptAssetMatch
	KnowledgeComplianceRuleView  = app.KnowledgeComplianceRuleView
	KnowledgeComplianceRuleInput = app.KnowledgeComplianceRuleInput
	ComplianceCheckResult        = app.ComplianceCheckResult
	ComplianceHit                = app.ComplianceHit
	EpisodeComplianceView        = app.EpisodeComplianceView
	EpisodeComplianceHistory     = app.EpisodeComplianceHistory
	EpisodeNarrationView         = app.EpisodeNarrationView
	EpisodeSubtitlesView         = app.EpisodeSubtitlesView
	NarrationGenerationView      = app.NarrationGenerationView
)
