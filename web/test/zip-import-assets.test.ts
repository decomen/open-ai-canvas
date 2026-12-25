import { afterEach, describe, expect, test } from "bun:test";
import { assetFromZipItem } from "../src/lib/zip-import-assets";
import type { ProjectZipImportItem } from "../src/services/api/drama";

const originalFetch = globalThis.fetch;

afterEach(() => {
    globalThis.fetch = originalFetch;
});

const item = (patch: Partial<ProjectZipImportItem>): ProjectZipImportItem => ({
    path: "素材/文件.png",
    status: "imported",
    resourceId: "abc123",
    category: "image",
    mimeType: "image/png",
    bytes: 1024,
    width: 800,
    height: 600,
    ...patch,
});

describe("素材库 ZIP 导入结果转素材记录", () => {
    test("图片/视频/音频按资源元数据创建对应素材", async () => {
        const image = await assetFromZipItem(item({}));
        expect(image?.kind).toBe("image");
        expect(image?.title).toBe("文件");
        if (image?.kind === "image") {
            expect(image.data.storageKey).toBe("resource:abc123");
            expect(image.data.width).toBe(800);
            expect(image.data.bytes).toBe(1024);
        }

        const video = await assetFromZipItem(item({ path: "成片/镜头1.mp4", category: "video", mimeType: "video/mp4", durationMs: 5000, width: 1920, height: 1080 }));
        expect(video?.kind).toBe("video");
        if (video?.kind === "video") {
            expect(video.data.storageKey).toBe("resource:abc123");
            expect(video.data.durationMs).toBe(5000);
        }

        const audio = await assetFromZipItem(item({ path: "配音/旁白.mp3", category: "audio", mimeType: "audio/mpeg", durationMs: 3000 }));
        expect(audio?.kind).toBe("audio");
        if (audio?.kind === "audio") expect(audio.data.durationMs).toBe(3000);
    });

    test("文档/代码转为文本素材并读取可读正文", async () => {
        globalThis.fetch = (async () => new Response("# 讲义正文", { status: 200 })) as typeof fetch;
        const doc = await assetFromZipItem(item({ path: "docs/讲义.md", category: "document", mimeType: "text/markdown" }));
        expect(doc?.kind).toBe("text");
        if (doc?.kind === "text") {
            expect(doc.data.content).toBe("# 讲义正文");
            expect(doc.metadata?.assetKind).toBe("document");
            expect(doc.metadata?.storageKey).toBe("resource:abc123");
        }

        const code = await assetFromZipItem(item({ path: "code/helper.mjs", category: "code", mimeType: "text/javascript" }));
        expect(code?.kind).toBe("text");
        if (code?.kind === "text") expect(code.metadata?.assetKind).toBe("code");
    });

    test("二进制文档不读取正文，未导入或未知类别返回 null", async () => {
        globalThis.fetch = (async () => new Response("binary", { status: 200 })) as typeof fetch;
        const pdf = await assetFromZipItem(item({ path: "docs/讲义.pdf", category: "document", mimeType: "application/pdf" }));
        expect(pdf?.kind).toBe("text");
        if (pdf?.kind === "text") expect(pdf.data.content).toBe("");

        expect(await assetFromZipItem(item({ status: "skipped" }))).toBeNull();
        expect(await assetFromZipItem(item({ category: "zip" }))).toBeNull();
    });
});
