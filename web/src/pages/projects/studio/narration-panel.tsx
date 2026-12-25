import { useCallback, useEffect, useState } from "react";
import { App, Button, Input, Select } from "antd";
import { Download, Save, Sparkles, Subtitles } from "lucide-react";

import { createEpisodeAsset, generateEpisodeNarration, generateEpisodeSubtitles, getEpisodeNarration, getEpisodeSubtitles, saveEpisodeNarration } from "@/services/api/drama";
import { requestAudioGeneration, storeGeneratedAudio } from "@/services/api/audio";
import { resourceIdFromStorageKey } from "@/services/api/resources";
import { queryGenerationTask } from "@/services/api/task-center";
import { doubaoAudioVoiceOptions, doubaoDefaultAudioVoice } from "@/lib/doubao-audio-voices";
import { useEffectiveConfig } from "@/stores/use-config-store";

/** 知识视频口播与字幕：口播稿编辑保存、字数/时长估算、SRT 生成与下载。 */
export function NarrationPanel({ projectId, episodeId }: { projectId: string; episodeId: string }) {
    const { message } = App.useApp();
    const config = useEffectiveConfig();
    const [voice, setVoice] = useState(doubaoDefaultAudioVoice);
    const [ttsBusy, setTtsBusy] = useState(false);
    const [text, setText] = useState("");
    const [savedText, setSavedText] = useState("");
    const [srt, setSrt] = useState("");
    const [warning, setWarning] = useState("");
    const [loading, setLoading] = useState(false);
    const [saving, setSaving] = useState(false);
    const [generating, setGenerating] = useState(false);
    const [generatingNarration, setGeneratingNarration] = useState(false);

    const reload = useCallback(async () => {
        if (!projectId || !episodeId) return;
        setLoading(true);
        try {
            const [narration, subtitles] = await Promise.all([getEpisodeNarration(projectId, episodeId), getEpisodeSubtitles(projectId, episodeId)]);
            setText(narration.text || "");
            setSavedText(narration.text || "");
            setSrt(subtitles.srt || "");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "口播稿加载失败");
        } finally {
            setLoading(false);
        }
    }, [projectId, episodeId, message]);

    useEffect(() => {
        void reload();
    }, [reload]);

    const save = async () => {
        setSaving(true);
        try {
            const saved = await saveEpisodeNarration(projectId, episodeId, text);
            setSavedText(saved.text);
            message.success("口播稿已保存");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "口播稿保存失败");
        } finally {
            setSaving(false);
        }
    };

    const generateNarration = async () => {
        setGeneratingNarration(true);
        try {
            const generation = await generateEpisodeNarration(projectId, episodeId);
            let generated = "";
            for (let attempt = 0; attempt < 150; attempt++) {
                await new Promise((resolve) => setTimeout(resolve, 2000));
                const task = await queryGenerationTask(generation.taskId);
                if (task.status === "failed" || task.status === "cancelled") throw new Error(task.errorCode || "口播稿生成失败，请检查文本模型渠道后重试");
                if (task.status === "succeeded") {
                    try {
                        const parsed = JSON.parse(task.resultJson || "{}") as { text?: string; content?: string };
                        generated = String(parsed.text || parsed.content || "").trim();
                    } catch {
                        generated = "";
                    }
                    break;
                }
            }
            if (!generated) throw new Error("口播稿生成未返回文本，请重试");
            const saved = await saveEpisodeNarration(projectId, episodeId, generated);
            setText(saved.text);
            setSavedText(saved.text);
            message.success("口播稿已生成并保存");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "口播稿生成失败");
        } finally {
            setGeneratingNarration(false);
        }
    };

    const generateVoice = async () => {
        const narration = text.trim();
        if (!narration) {
            message.warning("请先填写或生成口播稿，再生成旁白");
            return;
        }
        if (!config.audioModel) {
            message.warning("请先在模型配置中选择音频模型（豆包流式 TTS）");
            return;
        }
        setTtsBusy(true);
        try {
            const blob = await requestAudioGeneration({ ...config, model: config.audioModel, audioVoice: voice, audioFormat: "mp3" }, narration);
            const uploaded = await storeGeneratedAudio(blob, "mp3");
            const resourceId = resourceIdFromStorageKey(uploaded.storageKey);
            if (!resourceId) throw new Error("旁白音频上传未完成，请重试");
            await createEpisodeAsset(projectId, episodeId, { resourceId, role: "audio", name: "旁白（豆包 TTS）" });
            message.success("旁白已生成并绑定到本集「配音配乐」");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "旁白生成失败");
        } finally {
            setTtsBusy(false);
        }
    };

    const generate = async () => {
        setGenerating(true);
        try {
            const result = await generateEpisodeSubtitles(projectId, episodeId);
            setSrt(result.srt || "");
            setWarning(result.warning || "");
            message.success(`已生成字幕 ${result.segments} 条`);
        } catch (error) {
            message.error(error instanceof Error ? error.message : "字幕生成失败");
        } finally {
            setGenerating(false);
        }
    };

    const downloadSrt = () => {
        if (!srt) return;
        const blob = new Blob([srt], { type: "text/plain;charset=utf-8" });
        const url = URL.createObjectURL(blob);
        const link = document.createElement("a");
        link.href = url;
        link.download = `episode-${episodeId}.srt`;
        link.click();
        URL.revokeObjectURL(url);
    };

    const chars = text.replace(/\s+/g, "").length;
    const estimatedSeconds = Math.round((chars / 4.5) * 10) / 10;

    return (
        <section className="space-y-2 rounded-md border border-[var(--line)] p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                    <span className="text-sm font-medium">口播稿与字幕</span>
                    <span className="text-xs text-foreground/55">
                        {chars} 字 · 约 {estimatedSeconds} 秒（3.2–4.5 字/秒）
                    </span>
                </div>
                <div className="flex items-center gap-2">
                    <Button size="small" icon={<Sparkles className="size-3.5" />} loading={generatingNarration} disabled={loading} onClick={() => void generateNarration()}>
                        生成口播稿
                    </Button>
                    <Button size="small" icon={<Save className="size-3.5" />} loading={saving} disabled={loading || text === savedText} onClick={() => void save()}>
                        保存口播稿
                    </Button>
                    <Button size="small" type="primary" icon={<Subtitles className="size-3.5" />} loading={generating} onClick={() => void generate()}>
                        生成字幕
                    </Button>
                    <Button size="small" icon={<Download className="size-3.5" />} disabled={!srt} onClick={downloadSrt}>
                        下载 SRT
                    </Button>
                </div>
            </div>
            <Input.TextArea rows={6} value={text} disabled={loading} placeholder="输入或粘贴本集口播稿（一行一句）；保存后生成字幕会按语速估算时间轴" onChange={(event) => setText(event.target.value)} />
            {warning ? <div className="text-xs text-amber-600">{warning}</div> : null}
            {srt ? (
                <div className="max-h-40 overflow-auto whitespace-pre-wrap rounded bg-black/5 p-2 text-xs text-foreground/70 dark:bg-white/5">{srt}</div>
            ) : (
                <div className="text-xs text-foreground/55">还没有字幕：保存口播稿或先导入含「字幕/口播」列的脚本后点击生成字幕。</div>
            )}
            <div className="flex flex-wrap items-center gap-2 border-t border-[var(--line)] pt-2">
                <span className="text-xs font-medium text-foreground/65">旁白配音（豆包流式 TTS）</span>
                <Select
                    size="small"
                    className="w-52"
                    value={voice}
                    showSearch
                    optionFilterProp="label"
                    options={doubaoAudioVoiceOptions.map((option) => ({ value: option.value, label: `${option.label}（${option.scene}）` }))}
                    onChange={(value) => setVoice(value)}
                />
                <Button size="small" loading={ttsBusy} onClick={() => void generateVoice()}>
                    生成旁白并绑定
                </Button>
                <span className="text-xs text-foreground/45">使用模型配置中的豆包流式 TTS 音频模型；生成后自动绑定为分集「配音配乐」素材</span>
            </div>
        </section>
    );
}
