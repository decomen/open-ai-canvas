import { useRef, useState } from "react";
import { App, Button, Modal, Progress, Select } from "antd";
import { UploadCloud } from "lucide-react";

import { importDramaZip, importLibraryZip, type EpisodeAssetRole, type ProjectZipImportResult } from "@/services/api/drama";
import { addLibraryZipAssets } from "@/lib/zip-import-assets";
import { saveRemoteUserDataNow } from "@/services/user-data-sync";

const ROLE_OPTIONS: Array<{ value: EpisodeAssetRole; label: string }> = [
    { value: "footage", label: "成片素材" },
    { value: "reference", label: "参考图" },
    { value: "context", label: "写作上下文" },
    { value: "audio", label: "配音配乐" },
];

/** 项目/分集 ZIP 导入：上传压缩包后由后端安全解压、按白名单逐文件入库并返回逐文件结果。
 * mode="library" 时直接导入用户素材库（不绑定作品），导入成功的文件同步登记为素材记录。 */
export function ZipImportDialog({ open, projectId, episodeId, mode = "project", onClose, onImported }: { open: boolean; projectId?: string; episodeId?: string; mode?: "project" | "library"; onClose: () => void; onImported?: () => void }) {
    const { message } = App.useApp();
    const inputRef = useRef<HTMLInputElement>(null);
    const [file, setFile] = useState<File | null>(null);
    const [target, setTarget] = useState<"project" | "episode">(episodeId ? "episode" : "project");
    const [role, setRole] = useState<EpisodeAssetRole>("footage");
    const [uploading, setUploading] = useState(false);
    const [percent, setPercent] = useState(0);
    const [result, setResult] = useState<ProjectZipImportResult | null>(null);

    const reset = () => {
        setFile(null);
        setPercent(0);
        setResult(null);
        if (inputRef.current) inputRef.current.value = "";
    };

    const close = () => {
        if (uploading) return;
        reset();
        onClose();
    };

    const startImport = async () => {
        if (!file || uploading) return;
        setUploading(true);
        setPercent(0);
        setResult(null);
        try {
            let imported: ProjectZipImportResult;
            if (mode === "library") {
                imported = await importLibraryZip(file, setPercent);
                if (await addLibraryZipAssets(imported)) {
                    await saveRemoteUserDataNow([]).catch(() => undefined);
                }
            } else {
                if (!projectId) throw new Error("请选择要导入素材的作品");
                const importTarget = target === "episode" && episodeId ? `episode:${episodeId}` : "project";
                imported = await importDramaZip(projectId, file, importTarget, role, setPercent);
            }
            setResult(imported);
            if (imported.failed > 0) message.warning(`导入完成：成功 ${imported.imported} 个，跳过 ${imported.skipped} 个，失败 ${imported.failed} 个`);
            else message.success(`导入完成：成功 ${imported.imported} 个，跳过 ${imported.skipped} 个`);
            onImported?.();
        } catch (error) {
            message.error(error instanceof Error ? error.message : "ZIP 导入失败");
        } finally {
            setUploading(false);
        }
    };

    return (
        <Modal title="ZIP 导入素材" open={open} onCancel={close} footer={null} destroyOnHidden>
            <div className="space-y-4">
                {mode === "library" ? (
                    <div className="text-xs text-foreground/65">直接导入到素材库，不绑定作品；支持图片、视频、音频、文档与代码文件。</div>
                ) : (
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="text-xs font-medium text-foreground/65">
                            导入目标
                            <Select
                                className="mt-1 w-full"
                                value={target}
                                disabled={uploading || !episodeId}
                                options={[
                                    { value: "project", label: "项目素材库" },
                                    { value: "episode", label: "当前分集素材" },
                                ]}
                                onChange={(value) => setTarget(value)}
                            />
                        </label>
                        <label className="text-xs font-medium text-foreground/65">
                            素材用途
                            <Select className="mt-1 w-full" value={role} disabled={uploading} options={ROLE_OPTIONS} onChange={(value) => setRole(value)} />
                        </label>
                    </div>
                )}
                <button
                    type="button"
                    className="batch-upload-dropzone"
                    disabled={uploading}
                    onClick={() => {
                        if (!uploading) inputRef.current?.click();
                    }}
                >
                    <UploadCloud className="size-7" />
                    <strong>{file ? file.name : "选择 ZIP 压缩包"}</strong>
                    <span>解压后按目录结构入库；保留中文文件名，非法路径与超限压缩包会被整体拒绝</span>
                </button>
                <input
                    ref={inputRef}
                    type="file"
                    hidden
                    accept=".zip,application/zip"
                    disabled={uploading}
                    onChange={(event) => {
                        const picked = event.target.files?.[0] || null;
                        setFile(picked);
                        setResult(null);
                    }}
                />
                {uploading ? <Progress percent={percent} size="small" /> : null}
                {result ? (
                    <div className="space-y-2">
                        <div className="text-xs text-foreground/65">
                            成功 {result.imported} 个 · 跳过 {result.skipped} 个 · 失败 {result.failed} 个
                        </div>
                        <div className="batch-upload-list">
                            {result.items.map((item) => (
                                <div key={`${item.path}-${item.status}`} className="batch-upload-item">
                                    <span className="min-w-0 flex-1">
                                        <span className="block truncate" title={item.path}>
                                            {item.path}
                                        </span>
                                        {item.error ? (
                                            <span className="block truncate text-[var(--fs-label)] text-red-500" title={item.error}>
                                                {item.error}
                                            </span>
                                        ) : null}
                                    </span>
                                    <span className="shrink-0 text-xs text-foreground/60">{item.status === "imported" ? "已导入" : item.status === "skipped" ? "已跳过" : "失败"}</span>
                                </div>
                            ))}
                        </div>
                    </div>
                ) : null}
                <div className="flex justify-end gap-2">
                    <Button onClick={close} disabled={uploading}>
                        取消
                    </Button>
                    <Button type="primary" icon={<UploadCloud className="size-4" />} onClick={() => void startImport()} disabled={!file} loading={uploading}>
                        开始导入
                    </Button>
                </div>
            </div>
        </Modal>
    );
}
