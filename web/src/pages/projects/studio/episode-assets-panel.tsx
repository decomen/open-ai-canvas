import { useCallback, useEffect, useState } from "react";
import { App, Button, Input, Modal, Select } from "antd";
import { Trash2, UploadCloud } from "lucide-react";

import { ZipImportDialog } from "@/components/assets/zip-import-dialog";
import { createEpisodeAsset, deleteEpisodeAsset, listEpisodeAssets, type EpisodeAssetRole, type EpisodeAssetView } from "@/services/api/drama";

const ROLE_OPTIONS: Array<{ value: EpisodeAssetRole; label: string; hint: string }> = [
    { value: "reference", label: "参考图", hint: "生图/视频参考图（含锁风格参考图）" },
    { value: "footage", label: "成片素材", hint: "时间线混剪的画面片段" },
    { value: "context", label: "写作上下文", hint: "拆集/剧本/口播稿参考文档" },
    { value: "audio", label: "配音配乐", hint: "旁白参考与背景音乐" },
];

/** 分集素材区：按用途（参考图/成片素材/写作上下文/配音配乐）绑定素材，支持 ZIP 导入与缺失提示。 */
export function EpisodeAssetsPanel({ projectId, episodeId }: { projectId: string; episodeId: string }) {
    const { message } = App.useApp();
    const [assets, setAssets] = useState<EpisodeAssetView[]>([]);
    const [loading, setLoading] = useState(false);
    const [zipOpen, setZipOpen] = useState(false);
    const [addOpen, setAddOpen] = useState(false);
    const [saving, setSaving] = useState(false);
    const [form, setForm] = useState<{ resourceId: string; role: EpisodeAssetRole; name: string; startSec: string; endSec: string }>({ resourceId: "", role: "footage", name: "", startSec: "", endSec: "" });

    const reload = useCallback(async () => {
        if (!projectId || !episodeId) return;
        setLoading(true);
        try {
            setAssets(await listEpisodeAssets(projectId, episodeId));
        } catch (error) {
            message.error(error instanceof Error ? error.message : "分集素材加载失败");
        } finally {
            setLoading(false);
        }
    }, [projectId, episodeId, message]);

    useEffect(() => {
        void reload();
    }, [reload]);

    const addAsset = async () => {
        if (!form.resourceId.trim()) {
            message.warning("请填写素材资源 ID（上传素材后可在素材详情中获取）");
            return;
        }
        const startMs = Math.round(Number(form.startSec || 0) * 1000);
        const endMs = Math.round(Number(form.endSec || 0) * 1000);
        setSaving(true);
        try {
            await createEpisodeAsset(projectId, episodeId, {
                resourceId: form.resourceId.trim(),
                role: form.role,
                name: form.name.trim() || undefined,
                timeRanges: endMs > startMs && startMs >= 0 ? [{ startMs, endMs }] : undefined,
            });
            setAddOpen(false);
            setForm({ resourceId: "", role: "footage", name: "", startSec: "", endSec: "" });
            await reload();
            message.success("素材已绑定到本集");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "素材绑定失败");
        } finally {
            setSaving(false);
        }
    };

    const removeAsset = async (asset: EpisodeAssetView) => {
        try {
            await deleteEpisodeAsset(projectId, episodeId, asset.id);
            await reload();
        } catch (error) {
            message.error(error instanceof Error ? error.message : "素材移除失败");
        }
    };

    const missingCount = assets.filter((asset) => asset.missing).length;

    return (
        <section className="space-y-2 rounded-md border border-[var(--line)] p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                    <span className="text-sm font-medium">分集素材</span>
                    <span className="text-xs text-foreground/55">{assets.length} 项</span>
                    {missingCount > 0 ? <span className="text-xs font-medium text-amber-600">缺素材 {missingCount} 项</span> : null}
                </div>
                <div className="flex items-center gap-2">
                    <Button size="small" icon={<UploadCloud className="size-3.5" />} onClick={() => setZipOpen(true)}>
                        ZIP 导入
                    </Button>
                    <Button size="small" type="primary" onClick={() => setAddOpen(true)}>
                        绑定素材
                    </Button>
                </div>
            </div>
            {loading ? <div className="text-xs text-foreground/55">加载中…</div> : null}
            {!loading && assets.length === 0 ? <div className="text-xs text-foreground/55">还没有分集素材：可用 ZIP 导入录屏/文档，或绑定素材库资源。</div> : null}
            {ROLE_OPTIONS.map((role) => {
                const items = assets.filter((asset) => asset.role === role.value);
                if (!items.length) return null;
                return (
                    <div key={role.value} className="space-y-1">
                        <div className="text-xs font-medium text-foreground/65" title={role.hint}>
                            {role.label}
                        </div>
                        {items.map((asset) => (
                            <div key={asset.id} className="flex items-center gap-2 rounded border border-[var(--line)] px-2 py-1 text-xs">
                                <span className="min-w-0 flex-1 truncate" title={asset.name || asset.folderPath || asset.resourceId}>
                                    {asset.name || asset.folderPath || asset.resourceId}
                                </span>
                                {asset.timeRanges.length ? <span className="text-foreground/55">{asset.timeRanges.map((range) => `${(range.startMs / 1000).toFixed(1)}-${(range.endMs / 1000).toFixed(1)}s`).join("、")}</span> : null}
                                {asset.missing ? <span className="font-medium text-amber-600">素材缺失</span> : null}
                                <Button size="small" type="text" danger icon={<Trash2 className="size-3.5" />} aria-label="移除分集素材" onClick={() => void removeAsset(asset)} />
                            </div>
                        ))}
                    </div>
                );
            })}
            <ZipImportDialog open={zipOpen} projectId={projectId} episodeId={episodeId} onClose={() => setZipOpen(false)} onImported={() => void reload()} />
            <Modal title="绑定素材到本集" open={addOpen} onCancel={() => setAddOpen(false)} onOk={() => void addAsset()} confirmLoading={saving} okText="绑定" cancelText="取消" destroyOnHidden>
                <div className="space-y-3">
                    <label className="block text-xs text-foreground/65">
                        素材资源 ID
                        <Input className="mt-1" value={form.resourceId} placeholder="resource 资源 ID" onChange={(event) => setForm((current) => ({ ...current, resourceId: event.target.value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        用途
                        <Select className="mt-1 w-full" value={form.role} options={ROLE_OPTIONS.map((role) => ({ value: role.value, label: `${role.label}（${role.hint}）` }))} onChange={(value) => setForm((current) => ({ ...current, role: value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        显示名称（可选）
                        <Input className="mt-1" value={form.name} onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))} />
                    </label>
                    <div className="grid grid-cols-2 gap-3">
                        <label className="block text-xs text-foreground/65">
                            片段开始（秒，可选）
                            <Input className="mt-1" value={form.startSec} onChange={(event) => setForm((current) => ({ ...current, startSec: event.target.value }))} />
                        </label>
                        <label className="block text-xs text-foreground/65">
                            片段结束（秒，可选）
                            <Input className="mt-1" value={form.endSec} onChange={(event) => setForm((current) => ({ ...current, endSec: event.target.value }))} />
                        </label>
                    </div>
                </div>
            </Modal>
        </section>
    );
}
