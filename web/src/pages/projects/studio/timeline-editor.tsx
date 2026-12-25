import { useCallback, useEffect, useRef, useState } from "react";
import { App, Button, Progress } from "antd";
import { Download, Film, RefreshCw, X } from "lucide-react";

import { getDramaEpisode, listEpisodeAssets, type EpisodeAssetView } from "@/services/api/drama";
import { getResourceAccess, resolveResourceAccessURL } from "@/services/api/resources";
import { downloadCutFile, importCutFile, writeCutDraft } from "@/services/drama-cut-media";
import { renderEpisodeCut, type CutRenderProgress } from "@/services/drama-cut-render";
import { createTimelineStudioProject } from "@/services/drama-timeline-studio";
import type { CutAudioLayer, CutClip, EpisodeCut } from "@/lib/drama/episode-cut";
import { knowledgeCaptionCues, knowledgeCutSources } from "@/lib/drama/knowledge-cut";

const CUT_KEY_PREFIX = "knowledge-cut:";

async function fetchResourceBlob(resourceId: string) {
    const access = await getResourceAccess(`resource:${resourceId}`, "display", "original");
    const response = await fetch(resolveResourceAccessURL(access.url), { credentials: "include" });
    if (!response.ok) throw new Error(`素材读取失败（HTTP ${response.status}）`);
    return response.blob();
}

/** 知识视频时间线：分集素材（成片素材视频 + 配音配乐）与镜头字幕组成时间线，本机导出 MP4 或外部工程包。 */
export function TimelineEditor({ projectId, episodeId, aspectRatio = "9:16" }: { projectId: string; episodeId: string; aspectRatio?: string }) {
    const { message } = App.useApp();
    const [assets, setAssets] = useState<EpisodeAssetView[]>([]);
    const [loading, setLoading] = useState(false);
    const [busy, setBusy] = useState<"mp4" | "timeline" | null>(null);
    const [progress, setProgress] = useState<CutRenderProgress | null>(null);
    const [lastExport, setLastExport] = useState("");
    const controllerRef = useRef<AbortController | null>(null);
    const cutKey = `${CUT_KEY_PREFIX}${episodeId}`;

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

    const buildCut = async (): Promise<{ cut: EpisodeCut; skipped: string[] }> => {
        const { footage, audio } = knowledgeCutSources(assets);
        const skipped: string[] = [];
        const clips: CutClip[] = [];
        for (const item of footage) {
            try {
                const blob = await fetchResourceBlob(item.resourceId);
                const file = new File([blob], item.name || `${item.resourceId}.webm`, { type: blob.type || item.mimeType || "video/webm" });
                const asset = await importCutFile(file, cutKey);
                clips.push({ id: asset.id, asset, inMs: 0, outMs: asset.durationMs, volume: 0, caption: "" });
            } catch {
                skipped.push(item.name || item.resourceId);
            }
        }
        const audioLayers: CutAudioLayer[] = [];
        for (const item of audio) {
            try {
                const blob = await fetchResourceBlob(item.resourceId);
                const file = new File([blob], item.name || `${item.resourceId}.mp3`, { type: blob.type || item.mimeType || "audio/mpeg" });
                const asset = await importCutFile(file, cutKey);
                audioLayers.push({ id: asset.id, role: "voice", asset, startMs: 0, volume: 1 });
            } catch {
                skipped.push(item.name || item.resourceId);
            }
        }
        let captions: EpisodeCut["captions"] = [];
        try {
            const detail = await getDramaEpisode(projectId, episodeId);
            captions = knowledgeCaptionCues(detail.shots);
        } catch {
            // 分集详情读取失败时仅导出画面与旁白。
        }
        const cut: EpisodeCut = { clips, music: null, audioLayers, captions };
        await writeCutDraft(cutKey, cut);
        return { cut, skipped };
    };

    const exportCut = async (format: "mp4" | "timeline") => {
        if (busy) return;
        setBusy(format);
        setProgress({ kind: "indeterminate", label: "正在准备素材…" });
        const controller = new AbortController();
        controllerRef.current = controller;
        try {
            const { cut, skipped } = await buildCut();
            if (!cut.clips.length) throw new Error("时间线没有可导出的画面素材：请先在「分集素材」绑定成片素材（视频）或 ZIP 导入录屏");
            if (skipped.length) message.warning(`以下素材读取失败已跳过：${skipped.join("、")}`);
            const report = (value: CutRenderProgress) => {
                if (!controller.signal.aborted) setProgress(value);
            };
            const base = `知识视频-第${episodeId.slice(0, 6)}集`;
            if (format === "timeline") {
                const blob = await createTimelineStudioProject(cut, cutKey, aspectRatio, controller.signal, report);
                downloadCutFile(blob, `${base}-外部工程.timeline`);
                setLastExport(`${base}-外部工程.timeline`);
                message.success("外部工程包已下载（含画面素材、旁白与字幕）");
            } else {
                const { blob } = await renderEpisodeCut(cut, cutKey, aspectRatio, controller.signal, report);
                downloadCutFile(blob, `${base}-成片.mp4`);
                setLastExport(`${base}-成片.mp4`);
                message.success("MP4 成片已在本机导出");
            }
        } catch (error) {
            if (controller.signal.aborted) message.info("已取消导出");
            else message.error(error instanceof Error ? error.message : "导出失败");
        } finally {
            controllerRef.current = null;
            setBusy(null);
            setProgress(null);
        }
    };

    const cancel = () => controllerRef.current?.abort();
    const cutSources = knowledgeCutSources(assets);
    const footageCount = cutSources.footage.length;
    const audioCount = cutSources.audio.length;
    const missingCount = cutSources.missing.length;

    return (
        <section className="space-y-2 rounded-md border border-[var(--line)] p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                    <span className="text-sm font-medium">时间线与成片导出</span>
                    <span className="text-xs text-foreground/55">
                        画面素材 {footageCount} 段 · 旁白/配乐 {audioCount} 条
                    </span>
                    {missingCount > 0 ? <span className="text-xs font-medium text-amber-600">缺失素材 {missingCount} 项</span> : null}
                </div>
                <div className="flex flex-wrap items-center gap-2">
                    <Button size="small" icon={<RefreshCw className="size-3.5" />} loading={loading} disabled={Boolean(busy)} onClick={() => void reload()}>
                        刷新素材
                    </Button>
                    <Button size="small" type="primary" icon={<Film className="size-3.5" />} loading={busy === "mp4"} disabled={Boolean(busy)} onClick={() => void exportCut("mp4")}>
                        导出 MP4
                    </Button>
                    <Button size="small" icon={<Download className="size-3.5" />} loading={busy === "timeline"} disabled={Boolean(busy)} onClick={() => void exportCut("timeline")}>
                        导出外部工程
                    </Button>
                    {busy ? (
                        <Button size="small" icon={<X className="size-3.5" />} onClick={cancel}>
                            取消
                        </Button>
                    ) : null}
                </div>
            </div>
            {progress ? (
                <div className="space-y-1">
                    <Progress percent={progress.kind === "determinate" ? progress.percent : undefined} size="small" status={busy ? "active" : "normal"} />
                    <div className="text-xs text-foreground/55">{progress.label}</div>
                </div>
            ) : null}
            {lastExport ? <div className="text-xs text-emerald-600">最近导出：{lastExport}</div> : null}
            <div className="text-xs text-foreground/45">画面素材取自分集素材「成片素材」（视频）；旁白/配乐取自分集素材「配音配乐」；字幕取自镜头字幕或口播。导出在本机浏览器合成，失败可直接重试。</div>
        </section>
    );
}
