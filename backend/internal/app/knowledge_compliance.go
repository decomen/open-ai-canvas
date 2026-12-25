package app

import (
	"encoding/json"
	"errors"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"yingce/backend/internal/knowledge"
	"yingce/backend/internal/model"
)

// 知识视频合规检查：规则种子（禁用承诺词/广告法绝对化用语/命运断言）可配置，
// 写作后置检查与成片前检查共用同一匹配引擎，命中明细可追溯。

const complianceTailTemplateKey = "knowledge_compliance_tail_template"

const defaultComplianceTailTemplate = "本应用内容仅供文化学习与传统文化生活参考，不构成现实决策依据"

type KnowledgeComplianceRuleView struct {
	ID         string    `json:"id"`
	UserID     string    `json:"userId,omitempty"`
	Name       string    `json:"name"`
	MatchType  string    `json:"matchType"`
	Pattern    string    `json:"pattern"`
	Level      string    `json:"level"`
	Suggestion string    `json:"suggestion"`
	Scope      string    `json:"scope"`
	Enabled    bool      `json:"enabled"`
	Builtin    bool      `json:"builtin"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type KnowledgeComplianceRuleInput struct {
	Name       string `json:"name"`
	MatchType  string `json:"matchType"`
	Pattern    string `json:"pattern"`
	Level      string `json:"level"`
	Suggestion string `json:"suggestion"`
	Scope      string `json:"scope"`
	Enabled    *bool  `json:"enabled,omitempty"`
}

type ComplianceHit struct {
	RuleID     string `json:"ruleId"`
	RuleName   string `json:"ruleName"`
	Level      string `json:"level"`
	Matched    string `json:"matched"`
	Position   int    `json:"position"`
	Context    string `json:"context"`
	Suggestion string `json:"suggestion"`
	Scope      string `json:"scope"`
}

type ComplianceCheckResult struct {
	Status    string          `json:"status"`
	Hits      []ComplianceHit `json:"hits"`
	Scope     string          `json:"scope"`
	CheckedAt time.Time       `json:"checkedAt"`
	EpisodeID string          `json:"episodeId,omitempty"`
}

type EpisodeComplianceView struct {
	Status       string                     `json:"status"`
	Hits         []ComplianceHit            `json:"hits"`
	CheckedAt    *time.Time                 `json:"checkedAt,omitempty"`
	Scope        string                     `json:"scope,omitempty"`
	TailTemplate string                     `json:"tailTemplate"`
	History      []EpisodeComplianceHistory `json:"history"`
}

type EpisodeComplianceHistory struct {
	ID        string          `json:"id"`
	Scope     string          `json:"scope"`
	Status    string          `json:"status"`
	Hits      []ComplianceHit `json:"hits"`
	CheckedAt time.Time       `json:"checkedAt"`
}

func (s *Service) ensureComplianceSeeds() error {
	seed, err := knowledge.BuiltinComplianceSeed()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, item := range seed.Rules {
		exists, checkErr := s.repo.KnowledgeComplianceRuleExists(item.ID)
		if checkErr != nil {
			return checkErr
		}
		if exists {
			continue
		}
		rule := model.KnowledgeComplianceRule{
			ID: item.ID, UserID: "", Name: item.Name, MatchType: item.MatchType, Pattern: item.Pattern,
			Level: item.Level, Suggestion: item.Suggestion, Scope: item.Scope, Enabled: true, Builtin: true,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := s.repo.CreateKnowledgeComplianceRule(&rule); err != nil {
			return err
		}
	}
	if _, settingErr := s.repo.SystemSettingOptional(complianceTailTemplateKey); errors.Is(settingErr, gorm.ErrRecordNotFound) {
		value, _ := json.Marshal(defaultComplianceTailTemplate)
		if err := s.repo.SaveSystemSetting(&model.SystemSetting{Key: complianceTailTemplateKey, ValueJSON: string(value), CreatedAt: now, UpdatedAt: now}); err != nil {
			return err
		}
	}
	return nil
}

// KnowledgeComplianceRules 返回内置规则与当前用户的自定义规则；首次访问时幂等写入种子。
func (s *Service) KnowledgeComplianceRules(userID string) ([]KnowledgeComplianceRuleView, error) {
	if err := s.ensureComplianceSeeds(); err != nil {
		return nil, err
	}
	rules, err := s.repo.KnowledgeComplianceRules(userID)
	if err != nil {
		return nil, err
	}
	views := make([]KnowledgeComplianceRuleView, 0, len(rules))
	for index := range rules {
		views = append(views, knowledgeComplianceRuleView(&rules[index]))
	}
	return views, nil
}

func (s *Service) CreateKnowledgeComplianceRule(userID string, input KnowledgeComplianceRuleInput) (KnowledgeComplianceRuleView, error) {
	if err := s.ensureComplianceSeeds(); err != nil {
		return KnowledgeComplianceRuleView{}, err
	}
	normalized, err := normalizeComplianceRuleInput(input)
	if err != nil {
		return KnowledgeComplianceRuleView{}, err
	}
	now := time.Now().UTC()
	rule := model.KnowledgeComplianceRule{
		ID: newID(), UserID: userID, Name: normalized.Name, MatchType: normalized.MatchType,
		Pattern: normalized.Pattern, Level: normalized.Level, Suggestion: normalized.Suggestion,
		Scope: normalized.Scope, Enabled: normalized.Enabled, Builtin: false, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.CreateKnowledgeComplianceRule(&rule); err != nil {
		return KnowledgeComplianceRuleView{}, err
	}
	return knowledgeComplianceRuleView(&rule), nil
}

func (s *Service) UpdateKnowledgeComplianceRule(userID, id string, input KnowledgeComplianceRuleInput) (KnowledgeComplianceRuleView, error) {
	rule, err := s.repo.KnowledgeComplianceRuleForUser(userID, strings.TrimSpace(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return KnowledgeComplianceRuleView{}, BadAuthRequest("合规规则不存在")
		}
		return KnowledgeComplianceRuleView{}, err
	}
	normalized, err := normalizeComplianceRuleInput(input)
	if err != nil {
		return KnowledgeComplianceRuleView{}, err
	}
	rule.Name = normalized.Name
	rule.MatchType = normalized.MatchType
	rule.Pattern = normalized.Pattern
	rule.Level = normalized.Level
	rule.Suggestion = normalized.Suggestion
	rule.Scope = normalized.Scope
	rule.Enabled = normalized.Enabled
	rule.UpdatedAt = time.Now().UTC()
	if err := s.repo.SaveKnowledgeComplianceRule(rule); err != nil {
		return KnowledgeComplianceRuleView{}, err
	}
	return knowledgeComplianceRuleView(rule), nil
}

func (s *Service) DeleteKnowledgeComplianceRule(userID, id string) error {
	rule, err := s.repo.KnowledgeComplianceRuleForUser(userID, strings.TrimSpace(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return BadAuthRequest("合规规则不存在")
		}
		return err
	}
	if rule.Builtin {
		return BadAuthRequest("内置合规规则不能删除，可停用或编辑")
	}
	_, err = s.repo.DeleteKnowledgeComplianceRule(userID, rule.ID)
	return err
}

func (s *Service) ComplianceTailTemplate() string {
	setting, err := s.repo.SystemSettingOptional(complianceTailTemplateKey)
	if err != nil || setting == nil {
		return defaultComplianceTailTemplate
	}
	var template string
	if err := json.Unmarshal([]byte(setting.ValueJSON), &template); err != nil || strings.TrimSpace(template) == "" {
		return defaultComplianceTailTemplate
	}
	return template
}

type normalizedComplianceRule struct {
	Name       string
	MatchType  string
	Pattern    string
	Level      string
	Suggestion string
	Scope      string
	Enabled    bool
}

func normalizeComplianceRuleInput(input KnowledgeComplianceRuleInput) (normalizedComplianceRule, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return normalizedComplianceRule{}, BadAuthRequest("规则名称不能为空")
	}
	if utf8.RuneCountInString(name) > 120 {
		return normalizedComplianceRule{}, BadAuthRequest("规则名称不能超过 120 字")
	}
	matchType := strings.TrimSpace(input.MatchType)
	if matchType != model.ComplianceMatchKeyword && matchType != model.ComplianceMatchRegex {
		return normalizedComplianceRule{}, BadAuthRequest("匹配方式仅支持 keyword 或 regex")
	}
	pattern := strings.TrimSpace(input.Pattern)
	if pattern == "" {
		return normalizedComplianceRule{}, BadAuthRequest("匹配词或正则不能为空")
	}
	if utf8.RuneCountInString(pattern) > 500 {
		return normalizedComplianceRule{}, BadAuthRequest("匹配词或正则不能超过 500 字")
	}
	if matchType == model.ComplianceMatchRegex {
		if utf8.RuneCountInString(pattern) > 300 {
			return normalizedComplianceRule{}, BadAuthRequest("正则表达式不能超过 300 字")
		}
		if _, err := regexp.Compile(pattern); err != nil {
			return normalizedComplianceRule{}, BadAuthRequest("正则表达式格式非法：" + err.Error())
		}
	} else {
		keywords := 0
		for _, word := range strings.Split(pattern, "|") {
			if strings.TrimSpace(word) != "" {
				keywords++
			}
		}
		if keywords == 0 {
			return normalizedComplianceRule{}, BadAuthRequest("关键词规则至少需要一个匹配词")
		}
	}
	level := strings.TrimSpace(input.Level)
	if level != model.ComplianceLevelBlock && level != model.ComplianceLevelWarn {
		return normalizedComplianceRule{}, BadAuthRequest("规则级别仅支持 block 或 warn")
	}
	scope := strings.TrimSpace(input.Scope)
	switch scope {
	case "", "all":
		scope = "all"
	case "script", "narration", "subtitle":
	default:
		return normalizedComplianceRule{}, BadAuthRequest("适用范围仅支持 all / script / narration / subtitle")
	}
	suggestion := strings.TrimSpace(input.Suggestion)
	if utf8.RuneCountInString(suggestion) > 500 {
		return normalizedComplianceRule{}, BadAuthRequest("修改建议不能超过 500 字")
	}
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	return normalizedComplianceRule{Name: name, MatchType: matchType, Pattern: pattern, Level: level, Suggestion: suggestion, Scope: scope, Enabled: enabled}, nil
}

func knowledgeComplianceRuleView(rule *model.KnowledgeComplianceRule) KnowledgeComplianceRuleView {
	return KnowledgeComplianceRuleView{
		ID: rule.ID, UserID: rule.UserID, Name: rule.Name, MatchType: rule.MatchType, Pattern: rule.Pattern,
		Level: rule.Level, Suggestion: rule.Suggestion, Scope: rule.Scope, Enabled: rule.Enabled,
		Builtin: rule.Builtin, CreatedAt: rule.CreatedAt, UpdatedAt: rule.UpdatedAt,
	}
}

// checkComplianceText 用启用规则扫描文本；block 优先于 warn，均无命中返回 passed。
func (s *Service) checkComplianceText(userID, text, scope string) (ComplianceCheckResult, error) {
	if err := s.ensureComplianceSeeds(); err != nil {
		return ComplianceCheckResult{}, err
	}
	rules, err := s.repo.KnowledgeComplianceRules(userID)
	if err != nil {
		return ComplianceCheckResult{}, err
	}
	result := ComplianceCheckResult{Status: model.ComplianceStatusPassed, Hits: []ComplianceHit{}, Scope: scope, CheckedAt: time.Now().UTC()}
	if strings.TrimSpace(text) == "" {
		return result, nil
	}
	seen := map[string]bool{}
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		if rule.Scope != "" && rule.Scope != "all" && rule.Scope != scope {
			continue
		}
		hits := matchComplianceRule(&rule, text, scope)
		for _, hit := range hits {
			key := hit.RuleID + "|" + hit.Matched + "|" + strconv.Itoa(hit.Position)
			if seen[key] {
				continue
			}
			seen[key] = true
			result.Hits = append(result.Hits, hit)
		}
	}
	sort.SliceStable(result.Hits, func(i, j int) bool { return result.Hits[i].Position < result.Hits[j].Position })
	for _, hit := range result.Hits {
		if hit.Level == model.ComplianceLevelBlock {
			result.Status = model.ComplianceStatusBlocked
			break
		}
		if result.Status != model.ComplianceStatusBlocked && hit.Level == model.ComplianceLevelWarn {
			result.Status = model.ComplianceStatusWarn
		}
	}
	return result, nil
}

func matchComplianceRule(rule *model.KnowledgeComplianceRule, text, scope string) []ComplianceHit {
	hits := make([]ComplianceHit, 0)
	appendHit := func(index int, matched string) {
		hits = append(hits, ComplianceHit{
			RuleID: rule.ID, RuleName: rule.Name, Level: rule.Level, Matched: matched,
			Position: utf8.RuneCountInString(text[:index]), Context: complianceContext(text, index, len(matched)),
			Suggestion: rule.Suggestion, Scope: scope,
		})
	}
	if rule.MatchType == model.ComplianceMatchRegex {
		compiled, err := regexp.Compile(rule.Pattern)
		if err != nil {
			return hits
		}
		for _, location := range compiled.FindAllStringIndex(text, -1) {
			if location[0] >= 0 && location[1] > location[0] {
				appendHit(location[0], text[location[0]:location[1]])
			}
		}
		return hits
	}
	for _, keyword := range strings.Split(rule.Pattern, "|") {
		keyword = strings.TrimSpace(keyword)
		if keyword == "" {
			continue
		}
		offset := 0
		for {
			index := strings.Index(text[offset:], keyword)
			if index < 0 {
				break
			}
			appendHit(offset+index, keyword)
			offset += index + len(keyword)
		}
	}
	return hits
}

func complianceContext(text string, index, length int) string {
	start := index - 12
	if start < 0 {
		start = 0
	}
	for start > 0 && !utf8.RuneStart(text[start]) {
		start--
	}
	end := index + length + 12
	if end > len(text) {
		end = len(text)
	}
	for end < len(text) && !utf8.RuneStart(text[end]) {
		end++
	}
	return text[start:end]
}

// CheckEpisodeCompliance 对分集指定范围（script/narration/subtitle/all）执行合规检查并记录结果。
func (s *Service) CheckEpisodeCompliance(userID, projectID, episodeID, scope string) (ComplianceCheckResult, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return ComplianceCheckResult{}, err
	}
	episode, err := s.repo.DramaEpisode(project.ID, episodeID)
	if err != nil {
		return ComplianceCheckResult{}, BadAuthRequest("分集不存在或不属于当前作品")
	}
	scope = strings.TrimSpace(scope)
	switch scope {
	case "":
		scope = "all"
	case "script", "narration", "subtitle", "all":
	default:
		return ComplianceCheckResult{}, BadAuthRequest("检查范围仅支持 script / narration / subtitle / all")
	}
	shots, err := s.repo.DramaShots(episode.ID)
	if err != nil {
		return ComplianceCheckResult{}, err
	}
	text := s.episodeComplianceText(episode.ID, shots, scope)
	result, err := s.checkComplianceText(userID, text, scope)
	if err != nil {
		return ComplianceCheckResult{}, err
	}
	result.EpisodeID = episode.ID
	hitsJSON, _ := json.Marshal(result.Hits)
	check := model.KnowledgeComplianceCheck{
		ID: newID(), UserID: userID, ProjectID: project.ID, EpisodeID: episode.ID,
		Scope: scope, Status: result.Status, HitsJSON: string(hitsJSON), CheckedAt: result.CheckedAt,
	}
	if err := s.repo.CreateKnowledgeComplianceCheck(&check); err != nil {
		return ComplianceCheckResult{}, err
	}
	return result, nil
}

func (s *Service) episodeComplianceText(episodeID string, shots []model.DramaShot, scope string) string {
	var builder strings.Builder
	if scope == "script" || scope == "narration" || scope == "all" {
		if content, err := s.repo.KnowledgeEpisodeContent(episodeID); err == nil && content != nil && strings.TrimSpace(content.NarrationText) != "" {
			builder.WriteString(content.NarrationText)
			builder.WriteString("\n")
		}
	}
	for _, shot := range shots {
		switch scope {
		case "script", "all":
			builder.WriteString(shot.Dialogue + "\n" + shot.Subtitle + "\n" + shot.Action + "\n")
		case "narration":
			builder.WriteString(shot.Dialogue + "\n")
		case "subtitle":
			builder.WriteString(shot.Subtitle + "\n")
		}
	}
	return builder.String()
}

// EpisodeCompliance 返回分集最新合规状态、命中明细与历史记录；未检查时状态为 unchecked。
func (s *Service) EpisodeCompliance(userID, projectID, episodeID string) (EpisodeComplianceView, error) {
	project, _, err := s.dramaForUser(userID, projectID)
	if err != nil {
		return EpisodeComplianceView{}, err
	}
	if _, err := s.repo.DramaEpisode(project.ID, episodeID); err != nil {
		return EpisodeComplianceView{}, BadAuthRequest("分集不存在或不属于当前作品")
	}
	view := EpisodeComplianceView{Status: "unchecked", Hits: []ComplianceHit{}, TailTemplate: s.ComplianceTailTemplate(), History: []EpisodeComplianceHistory{}}
	checks, err := s.repo.KnowledgeComplianceChecks(episodeID)
	if err != nil {
		return EpisodeComplianceView{}, err
	}
	for index, check := range checks {
		var hits []ComplianceHit
		_ = json.Unmarshal([]byte(check.HitsJSON), &hits)
		if hits == nil {
			hits = []ComplianceHit{}
		}
		view.History = append(view.History, EpisodeComplianceHistory{ID: check.ID, Scope: check.Scope, Status: check.Status, Hits: hits, CheckedAt: check.CheckedAt})
		if index == 0 {
			checkedAt := check.CheckedAt
			view.Status, view.Hits, view.CheckedAt, view.Scope = check.Status, hits, &checkedAt, check.Scope
		}
	}
	return view, nil
}

// applyEpisodeComplianceAfterWrite 是写作后置钩子：对刚写入的镜头与口播稿做合规检查并记录；
// 命中 block 级规则时把本集退回待审阅并写入提示，不静默通过。
func (s *Service) applyEpisodeComplianceAfterWrite(project *model.Project, episodeID string) {
	if project == nil || episodeID == "" {
		return
	}
	shots, err := s.repo.DramaShots(episodeID)
	if err != nil {
		log.Printf("compliance after write skipped: episode=%s error=%v", episodeID, err)
		return
	}
	text := s.episodeComplianceText(episodeID, shots, "script")
	result, err := s.checkComplianceText(project.UserID, text, "script")
	if err != nil {
		log.Printf("compliance after write failed: episode=%s error=%v", episodeID, err)
		return
	}
	hitsJSON, _ := json.Marshal(result.Hits)
	check := model.KnowledgeComplianceCheck{
		ID: newID(), UserID: project.UserID, ProjectID: project.ID, EpisodeID: episodeID,
		Scope: "script", Status: result.Status, HitsJSON: string(hitsJSON), CheckedAt: result.CheckedAt,
	}
	if err := s.repo.CreateKnowledgeComplianceCheck(&check); err != nil {
		log.Printf("compliance check record failed: episode=%s error=%v", episodeID, err)
		return
	}
	if result.Status == model.ComplianceStatusBlocked {
		episode, episodeErr := s.repo.DramaEpisode(project.ID, episodeID)
		if episodeErr != nil {
			return
		}
		warning := "合规检查未通过：" + complianceHitSummary(result.Hits)
		if !strings.Contains(episode.Warning, "合规检查未通过") {
			if strings.TrimSpace(episode.Warning) != "" {
				warning = episode.Warning + "；" + warning
			}
			_ = s.repo.UpdateDramaEpisodeUser(episode.ID, map[string]any{"warning": warning, "stage": model.DramaEpisodeReview})
		}
	}
}

func complianceHitSummary(hits []ComplianceHit) string {
	parts := make([]string, 0, min(3, len(hits)))
	for _, hit := range hits {
		if hit.Level != model.ComplianceLevelBlock {
			continue
		}
		parts = append(parts, hit.RuleName+"「"+hit.Matched+"」")
		if len(parts) >= 3 {
			break
		}
	}
	if len(parts) == 0 {
		return "命中禁用词"
	}
	return strings.Join(parts, "、")
}
