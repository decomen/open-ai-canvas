import { useRef, useState } from "react";
import { App, Button, Input, Modal } from "antd";
import { FileText, UploadCloud } from "lucide-react";

import { importDramaScript, type KnowledgeScriptImportResult } from "@/services/api/drama";

/** 知识视频整份 Markdown 脚本导入：先预览（镜数/时长/素材匹配/待补录/合规候选），确认后落库。 */
export function ScriptImportDialog({ open, projectId, episodeId, onClose, onImported }: { open: boolean; projectId: string; episodeId?: string; onClose: () => void; onImported?: (result: KnowledgeScriptImportResult) => void }) {
    const { message } = App.useApp();
    const inputRef = useRef<HTMLInputElement>(null);
    const [content, setContent] = useState("");
    const [fileName, setFileName] = useState("");
    const [preview, setPreview] = useState<KnowledgeScriptImportResult | null>(null);
    const [busy, setBusy] = useState(false);

    const reset = () => {
        setContent("");
        setFileName("");
        setPreview(null);
        if (inputRef.current) inputRef.current.value = "";
    };

    const close = () => {
        if (busy) return;
        reset();
        onClose();
    };

    const run = async (confirm: boolean) => {
        if (!content.trim()) {
            message.warning("请粘贴或选择 Markdown 脚本内容");
            return;
        }
        setBusy(true);
        try {
            const result = await importDramaScript(projectId, { content, fileName: fileName || undefined, confirm, episodeId: episodeId || undefined });
            setPreview(result);
            if (confirm) {
                message.success(`脚本已导入：${result.shotCount} 镜 · ${(result.durationMs / 1000).toFixed(1)} 秒`);
                onImported?.(result);
                reset();
                onClose();
            }
        } catch (error) {
            message.error(error instanceof Error ? error.message : "脚本解析失败");
        } finally {
            setBusy(false);
        }
    };

    const pickFile = async (file: File | null) => {
        if (!file) return;
        setFileName(file.name);
        setPreview(null);
        try {
            setContent(await file.text());
        } catch {
            message.error("文件读取失败");
        }
    };

    return (
        <Modal title="导入知识视频脚本（Markdown）" open={open} onCancel={close} footer={null} destroyOnHidden width={760}>
            <div className="space-y-3">
                <div className="flex items-center gap-2">
                    <Button icon={<UploadCloud className="size-4" />} onClick={() => inputRef.current?.click()} disabled={busy}>
                        选择 .md 文件
                    </Button>
                    <span className="text-xs text-foreground/60">{fileName || "或直接粘贴整份 Markdown 脚本"}</span>
                    <input ref={inputRef} type="file" hidden accept=".md,.markdown,.txt,text/markdown,text/plain" onChange={(event) => void pickFile(event.target.files?.[0] || null)} />
                </div>
                <Input.TextArea
                    rows={8}
                    value={content}
                    disabled={busy}
                    placeholder="粘贴整份脚本（含分镜表：镜 | 时间 | 板块 | 画面 | 字幕 | 口播）"
                    onChange={(event) => {
                        setContent(event.target.value);
                        setPreview(null);
                    }}
                />
                {preview ? (
                    <div className="space-y-2 rounded-md border border-[var(--line)] p-3 text-xs">
                        <div className="font-medium">{preview.title}</div>
                        <div className="text-foreground/65">
                            {preview.shotCount} 镜 · {(preview.durationMs / 1000).toFixed(1)} 秒 · 逐镜提示词 {preview.shotPrompts.length} 条 · 口播稿 {preview.narration ? "已识别" : "缺失"}
                        </div>
                        {preview.assetMatches.length ? (
                            <div>
                                <div className="font-medium">素材对照</div>
                                {preview.assetMatches.map((match) => (
                                    <div key={match.asset} className="flex items-center justify-between gap-2">
                                        <span className="truncate" title={match.asset}>
                                            {match.asset}（镜 {match.shots.join("、")}）
                                        </span>
                                        <span className={match.status === "matched" ? "text-emerald-600" : "text-amber-600"}>{match.status === "matched" ? "已匹配" : "待补录"}</span>
                                    </div>
                                ))}
                            </div>
                        ) : null}
                        {preview.pendingAssets.length ? (
                            <div>
                                <div className="font-medium">待补录清单</div>
                                {preview.pendingAssets.map((item, index) => (
                                    <div key={`${item.content}-${index}`} className="text-foreground/65">
                                        镜 {item.shots.join("、") || "—"}：{item.content}
                                    </div>
                                ))}
                            </div>
                        ) : null}
                        {preview.complianceCandidates.length ? (
                            <div>
                                <div className="font-medium">合规红线候选（不自动写入规则）</div>
                                {preview.complianceCandidates.map((line, index) => (
                                    <div key={index} className="text-foreground/65">
                                        {line}
                                    </div>
                                ))}
                            </div>
                        ) : null}
                        {preview.warnings.length ? <div className="text-amber-600">提示：{preview.warnings.join("；")}</div> : null}
                    </div>
                ) : null}
                <div className="flex justify-end gap-2">
                    <Button onClick={close} disabled={busy}>
                        取消
                    </Button>
                    <Button icon={<FileText className="size-4" />} onClick={() => void run(false)} loading={busy}>
                        预览
                    </Button>
                    <Button type="primary" onClick={() => void run(true)} loading={busy} disabled={!content.trim()}>
                        确认导入
                    </Button>
                </div>
            </div>
        </Modal>
    );
}
