# 上游同步记录（UPSTREAM_SYNC）

本仓库为 `ddcat-ai/open-ai-canvas` 的 fork（`origin = decomen/open-ai-canvas`，`upstream = ddcat-ai/open-ai-canvas`），在 `dev` 分支上维护知识视频模式等本地改动，并定期与上游主线同步。

## 分支模型

- `dev`：本地开发集成线（日常提交与联调）。
- `main`：发布线，只接受验证通过的 `dev` 合并。
- `upstream/main`：上游主线只读参考。

## 上游同步命令

```bash
cd ../open-ai-canvas

# 1. 拉取上游最新提交
git fetch upstream

# 2. 在 dev 上把本地改动变基到上游主线（也可用 merge，冲突时统一在 UPSTREAM_SYNC.md 记录）
git checkout dev
git rebase upstream/main

# 3. 解决冲突后继续（冲突处理记录见下方模板）
git rebase --continue

# 4. 跑同步验证（见下节）
```

> 同步前保证工作区干净（`git status --short` 无未提交改动），避免未提交内容混入变基。

## 同步后验证命令

```bash
cd ../open-ai-canvas

# 后端架构分层守卫
cd backend && go test ./internal -run TestArchitectureLayering -count=1 && cd ..

# 后端全量测试
cd backend && go test ./... && cd ..

# 前端类型检查与测试
cd web && bun run typecheck && bun run test && cd ..

# 推送前验证脚本
bun scripts/verify-before-push.mjs
```

## 改动文件清单（模板，每次同步前更新）

### 新增文件（知识视频模式）

| 文件 | 说明 |
| --- | --- |
| `UPSTREAM_SYNC.md` | 本同步记录 |
| `backend/internal/app/upload_policy.go` | 统一上传白名单与类型映射 |
| `backend/internal/app/upload_policy_test.go` | 上传策略测试 |
| `backend/internal/app/document_extract.go` | 文档/代码文本提取 |
| `backend/internal/app/document_extract_test.go` | 文档提取测试 |
| `backend/internal/app/project_zip_import.go` | ZIP 安全导入解压 |
| `backend/internal/app/project_zip_import_test.go` | ZIP 导入测试 |
| `backend/internal/app/knowledge_genre.go` | 题材包与自定义题材 |
| `backend/internal/app/knowledge_genre_test.go` | 题材测试 |
| `backend/internal/app/episode_assets.go` | 分集素材绑定 |
| `backend/internal/app/episode_assets_test.go` | 分集素材测试 |
| `backend/internal/app/knowledge_compliance.go` | 合规规则与检查 |
| `backend/internal/app/knowledge_compliance_test.go` | 合规检查测试 |
| `backend/internal/app/knowledge_production.go` | 口播/TTS 编排 |
| `backend/internal/app/knowledge_production_test.go` | 口播/TTS 测试 |
| `backend/internal/production/knowledge_script_import.go` | 整份 Markdown 脚本解析 |
| `backend/internal/production/knowledge_script_import_test.go` | 脚本解析测试 |
| `backend/internal/model/models_episode_asset.go` | 分集素材模型 |
| `backend/internal/knowledge/genres/*.json` | 题材种子 |
| `backend/internal/knowledge/compliance_seed.json` | 合规规则种子 |
| `web/src/lib/upload-policy.ts` | 前端统一上传策略 |
| `web/src/lib/upload-policy.test.ts` | 前端上传策略测试 |
| `web/src/lib/drama/knowledge-styles.ts` | 知识科普风格组 |
| `web/src/lib/drama/knowledge-styles.test.ts` | 风格测试 |
| `web/src/components/assets/zip-import-dialog.tsx` | ZIP 导入弹窗 |
| `web/src/components/projects/genre-picker.tsx` | 题材选择组件 |
| `web/src/components/projects/script-import-dialog.tsx` | 脚本导入弹窗 |
| `web/src/components/projects/compliance-panel.tsx` | 合规状态面板 |
| `web/src/pages/projects/studio/episode-assets-panel.tsx` | 分集素材面板 |
| `web/src/pages/projects/studio/narration-panel.tsx` | 口播/旁白面板 |
| `web/src/pages/projects/studio/timeline-editor.tsx` | 时间线编排 |

### 修改文件（薄钩子）

| 文件 | 改动要点 |
| --- | --- |
| `backend/internal/app/resource_store.go` | 接入上传策略与文档提取后置 |
| `backend/internal/app/upload_quota.go` | 分片上限与普通上传一致 |
| `backend/internal/canvas/user_asset_document.go` | `userAssetKinds` 兼容 document/code |
| `backend/internal/app/drama_types.go` | `settings_json` 追加 genre/mode 字段 |
| `backend/internal/app/drama_service.go` | 题材校验与默认风格 |
| `backend/internal/production/prompts.go` | 题材/风格/合规提示词注入钩子 |
| `backend/internal/production/storyboard_import.go` | 表头与时间码扩展 |
| `backend/internal/production/storyboard_passthrough.go` | 直通导入兼容 |
| `backend/internal/handler/drama_routes.go` | 新增知识视频路由 |
| `backend/internal/handler/user_data.go` | ZIP 导入路由 |
| `backend/internal/model/models_drama.go` | 关联分集素材模型（如需要） |
| `backend/internal/app/drama_actions.go` | 分集素材自动路由接入 |
| `backend/internal/app/drama_orchestrator.go` | 合规后置与口播接入 |
| `web/src/lib/canvas/canvas-file-upload.ts` | 引用统一上传策略 |
| `web/src/pages/assets/asset-batch-upload-modal.tsx` | 全量格式批量上传 |
| `web/src/pages/assets/index.tsx` | 素材库类型筛选与 ZIP 入口 |
| `web/src/pages/create/creation-assets.ts` | 引用统一上传策略 |
| `web/src/pages/create/creation-references.ts` | 文档文本注入 |
| `web/src/pages/create/index.tsx` | 拖拽全量附件与 Agent 入口 |
| `web/src/pages/create/creation-agent-entry.tsx` | 首页 Agent 输入框 |
| `web/src/lib/canvas/agent-composer-attachments.ts` | Agent 全量附件校验 |
| `web/src/components/canvas/canvas-cloud-agent-composer.tsx` | Agent 附件类型扩展 |
| `web/src/components/canvas/canvas-cloud-agent-panel.tsx` | Agent 附件类型扩展 |
| `web/src/lib/drama/drama-styles.ts` | 追加知识科普风格组 |
| `web/src/pages/projects/create.tsx` | 题材/风格/脚本导入入口 |
| `web/src/pages/projects/studio/panels.tsx` | 合规与风格面板 |
| `web/src/pages/projects/detail.tsx` | 分集素材入口 |
| `web/src/services/api/drama.ts` | 知识视频 API |
| `web/src/pages/projects/studio/final-view.tsx` | 口播/字幕/混剪入口 |
| `web/src/services/drama-cut-render.ts` | 字幕叠加与导出参数 |

## 冲突处理记录（模板）

| 日期 | 上游提交 | 冲突文件 | 处理方式 | 验证结果 |
| --- | --- | --- | --- | --- |
| 2026-12-25 | 初始基线 `85e2cb91` | 无 | 建立 upstream 与 dev 分支 | `go test ./internal -run TestArchitectureLayering` 通过；`bun run typecheck` 通过 |

## 净增度量

| 日期 | 新增行 | 删除行 | 删除比 | 新建源码文件数 | 备注 |
| --- | --- | --- | --- | --- | --- |
| 2026-12-25 | 已跟踪修改 +847 行、未跟踪新增 5961 行（含测试） | 128 行 | 0.13 | 26（源码）+ 10（测试） | 知识视频模式 P0 主体与 P1 口播/字幕基础；共 45 个已跟踪文件修改、41 个新增文件 |

### 补充：本次新增但上表未列出的文件

- 后端：`internal/model/models_knowledge.go`、`internal/model/models_episode_asset.go`、`internal/repository/episode_assets.go`、`internal/repository/knowledge.go`、`internal/handler/knowledge_video_routes.go`、`internal/service/aliases_knowledge_video.go`、`internal/knowledge/genres.go`、`internal/knowledge/compliance_seed.go`、`internal/knowledge/compliance_seed.json`、`internal/knowledge/genres/{guoxue,traditional,science}.json`。
- 前端：`web/src/components/projects/{genre-picker,script-import-dialog,compliance-panel}.tsx`、`web/src/pages/projects/studio/{knowledge-video-panel,episode-assets-panel,narration-panel}.tsx`、`web/test/{upload-policy,knowledge-styles}.test.ts`。
- 迁移：132 `knowledge_video_episode_assets`、133 `knowledge_video_genres_compliance`、134 `knowledge_video_episode_content`、135 `knowledge_video_shot_subtitle`（`CurrentSchemaVersion = 135`）。
