# SOURCE：Video Shotcraft 内置技能包来源与移植说明

## 来源

- 上游仓库：https://github.com/Vincentwei1021/video-shotcraft
- 来源版本：本地工作区技能副本 `.claude/skills/video-shotcraft`（安装记录 commit `16e66b02`，2026-12-17）
- 移植日期：2026-12-25
- 搬运方式：全量快照（56MB / 1230 文件），一次性移植，不跟上游自动同步
- 上游许可：Apache-2.0（见包根 `LICENSE`）；镜头卡与音效署名见 `references/shots/ATTRIBUTION.md`、`assets/audio/ATTRIBUTION.md`

## 修改点（相对上游快照）

1. `SKILL.md` 顶层 `name` 由 `video-shotcraft` 改为展示名「Video Shotcraft · 产品宣传片与动效镜头卡」。
2. `SKILL.md` frontmatter 追加 `metadata` 块（`skillId: video-shotcraft`、`version: "1.0.0"`、`author: Vincentwei1021`、`tag: creative`），供影策内置技能目录解析。
3. 新增本文件 `SOURCE.md`。
4. 其余文件保持上游快照原样。

## 许可提示

- 包内 `demos/`、`template/`、`workbench/`、`assets/lib/` 含 Remotion 相关代码与文档；Remotion 渲染引擎有独立许可（个人与小团队免费，公司商用可能需要付费），在产品中运行前需自行确认。
- 包内脚本（`assets/scripts/`、`workbench/scripts/` 等）依赖 Node/Python/ffmpeg/librosa/Playwright 等本机环境，影策仅托管与展示技能文件，不自动执行。
