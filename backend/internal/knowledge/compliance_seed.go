package knowledge

import (
	_ "embed"
	"encoding/json"
)

// 合规规则种子：来自《易和太微》脚本 §6 红线（禁用承诺词、广告法绝对化用语、命运断言）与尾板小字模板。
//
//go:embed compliance_seed.json
var complianceSeedJSON []byte

type ComplianceSeedRule struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	MatchType  string `json:"matchType"`
	Pattern    string `json:"pattern"`
	Level      string `json:"level"`
	Suggestion string `json:"suggestion"`
	Scope      string `json:"scope"`
}

type ComplianceSeed struct {
	TailTemplate string               `json:"tailTemplate"`
	Rules        []ComplianceSeedRule `json:"rules"`
}

// BuiltinComplianceSeed 解析内置合规规则种子。
func BuiltinComplianceSeed() (ComplianceSeed, error) {
	var seed ComplianceSeed
	if err := json.Unmarshal(complianceSeedJSON, &seed); err != nil {
		return ComplianceSeed{}, err
	}
	return seed, nil
}
