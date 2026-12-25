import { describe, expect, test } from "bun:test";
import { knowledgeCaptionCues, knowledgeCutSources } from "../src/lib/drama/knowledge-cut";

describe("知识视频时间线纯函数", () => {
    test("按用途筛选成片素材与配音，并列出缺失素材", () => {
        const assets = [
            { id: "a1", resourceId: "r1", role: "footage", name: "shot05a-daily.webm", mimeType: "video/webm", missing: false },
            { id: "a2", resourceId: "r2", role: "footage", name: "cover.png", mimeType: "image/png", missing: false },
            { id: "a3", resourceId: "r3", role: "footage", name: "缺失.webm", mimeType: "video/webm", missing: true },
            { id: "a4", resourceId: "r4", role: "audio", name: "旁白.mp3", mimeType: "audio/mpeg", missing: false },
            { id: "a5", resourceId: "r5", role: "context", name: "讲义.md", mimeType: "text/markdown", missing: false },
            { id: "a6", resourceId: "r6", role: "audio", name: "缺失旁白.mp3", mimeType: "audio/mpeg", missing: true },
        ];
        const sources = knowledgeCutSources(assets);
        expect(sources.footage.map((item) => item.id)).toEqual(["a1"]);
        expect(sources.audio.map((item) => item.id)).toEqual(["a4"]);
        expect(sources.missing.map((item) => item.id)).toEqual(["a3", "a6"]);
    });

    test("镜头字幕换算为时间线字幕条目（优先字幕，其次口播）", () => {
        const cues = knowledgeCaptionCues([
            { id: "s1", subtitle: "每天一句话", dialogue: "每天打开手机，有一句话。", durationMs: 3000 },
            { id: "s2", dialogue: "这是每日谶语。", durationMs: 5000 },
            { id: "s3", subtitle: " ", durationMs: 2000 },
            { id: "s4", subtitle: "易和太微", durationMs: 4000 },
        ]);
        expect(cues.length).toBe(3);
        expect(cues[0]).toEqual({ id: "s1", startMs: 0, endMs: 3000, text: "每天一句话" });
        expect(cues[1]).toEqual({ id: "s2", startMs: 3000, endMs: 8000, text: "这是每日谶语。" });
        expect(cues[2]).toEqual({ id: "s4", startMs: 10000, endMs: 14000, text: "易和太微" });
    });
});
