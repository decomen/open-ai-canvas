package knowledge

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"
)

// 题材种子：内置国学、传统文化、科普三类内容题材包，启动/查询时幂等写入 knowledge_genres 表。
//
//go:embed genres/*.json
var genreFS embed.FS

// GenreSeed 是题材包 JSON 种子结构；ComplianceProfile 以对象存储，入库时序列化为字符串。
type GenreSeed struct {
	ID                string          `json:"id"`
	Name              string          `json:"name"`
	Description       string          `json:"description"`
	PlanRules         string          `json:"planRules"`
	WriteRules        string          `json:"writeRules"`
	NarrationTemplate string          `json:"narrationTemplate"`
	DefaultStyleID    string          `json:"defaultStyleId"`
	ComplianceProfile json.RawMessage `json:"complianceProfile"`
	Keywords          []string        `json:"keywords"`
}

// BuiltinGenreSeeds 读取并返回按 ID 排序的内置题材种子。
func BuiltinGenreSeeds() ([]GenreSeed, error) {
	entries, err := genreFS.ReadDir("genres")
	if err != nil {
		return nil, err
	}
	seeds := make([]GenreSeed, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, readErr := genreFS.ReadFile("genres/" + entry.Name())
		if readErr != nil {
			return nil, readErr
		}
		var seed GenreSeed
		if err := json.Unmarshal(data, &seed); err != nil {
			return nil, fmt.Errorf("题材种子 %s 解析失败：%w", entry.Name(), err)
		}
		if seed.ID == "" || seed.Name == "" {
			return nil, fmt.Errorf("题材种子 %s 缺少 id 或 name", entry.Name())
		}
		seeds = append(seeds, seed)
	}
	sort.Slice(seeds, func(i, j int) bool { return seeds[i].ID < seeds[j].ID })
	return seeds, nil
}
