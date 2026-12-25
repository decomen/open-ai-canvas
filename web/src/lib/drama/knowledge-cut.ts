import type { CutCue } from "./episode-cut";

// 知识视频时间线的纯函数：按分集素材用途筛选可入时间线的素材，并把镜头字幕换算为时间线字幕条目。

export type KnowledgeCutAsset = {
    id: string;
    resourceId: string;
    role: string;
    name: string;
    mimeType?: string;
    missing: boolean;
};

export function knowledgeCutSources(assets: KnowledgeCutAsset[]) {
    const footage = assets.filter((item) => item.role === "footage" && !item.missing && (item.mimeType || "").startsWith("video/"));
    const audio = assets.filter((item) => item.role === "audio" && !item.missing);
    const missing = assets.filter((item) => item.missing);
    return { footage, audio, missing };
}

/** 镜头字幕优先，其次口播/旁白；按镜头时长累加生成时间线字幕。 */
export function knowledgeCaptionCues(shots: Array<{ id: string; subtitle?: string; dialogue?: string; durationMs: number }>): CutCue[] {
    const cues: CutCue[] = [];
    let cursor = 0;
    for (const shot of shots) {
        const text = (shot.subtitle || shot.dialogue || "").trim();
        if (text && shot.durationMs > 0) cues.push({ id: shot.id, startMs: cursor, endMs: cursor + shot.durationMs, text });
        cursor += Math.max(0, shot.durationMs);
    }
    return cues;
}
