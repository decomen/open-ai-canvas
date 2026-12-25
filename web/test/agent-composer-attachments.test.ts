import { describe, expect, test } from "bun:test";
import { AGENT_ATTACHMENT_MAX, agentAttachmentFileKey, checkAgentAttachmentFiles } from "../src/lib/canvas/agent-composer-attachments";

function attachmentFile(name: string, type: string, size = 1024) {
    return new File([new Uint8Array(size)], name, { type });
}

const options = { existingCount: 0, existingKeys: new Set<string>(), maxBytes: 50 * 1024 * 1024 };

describe("Agent 输入框全量附件校验", () => {
    test("接受图片、视频、音频、文档与代码附件", () => {
        const files = [
            attachmentFile("cover.png", "image/png"),
            attachmentFile("shot05a-daily.webm", "video/webm"),
            attachmentFile("voice.mp3", "audio/mpeg"),
            attachmentFile("讲义.pdf", "application/pdf"),
            attachmentFile("helper.mjs", ""),
            attachmentFile("script.py", "text/x-python"),
        ];
        const result = checkAgentAttachmentFiles(files, options);
        expect(result.accepted.length).toBe(6);
        expect(result.problems).toEqual([]);
        expect(result.hasGif).toBe(false);
    });

    test("拒绝 ZIP、HEIC、非法格式与超限文件并给出中文提示", () => {
        const result = checkAgentAttachmentFiles(
            [attachmentFile("bundle.zip", "application/zip"), attachmentFile("photo.heic", "image/heic"), attachmentFile("tool.exe", "application/octet-stream"), attachmentFile("big.png", "image/png", 60 * 1024 * 1024)],
            options,
        );
        expect(result.accepted.length).toBe(0);
        const text = result.problems.join(" ");
        expect(text).toContain("ZIP");
        expect(text).toContain("HEIC");
        expect(text).toContain("不支持的文件格式");
        expect(text).toContain("50MB");
    });

    test("遵守每条消息数量上限并跳过重复附件", () => {
        const files = Array.from({ length: AGENT_ATTACHMENT_MAX + 2 }, (_, index) => attachmentFile(`note-${index}.md`, "text/markdown"));
        const result = checkAgentAttachmentFiles(files, options);
        expect(result.accepted.length).toBe(AGENT_ATTACHMENT_MAX);
        expect(result.problems.join(" ")).toContain(`最多 ${AGENT_ATTACHMENT_MAX}`);

        const duplicate = attachmentFile("same.md", "text/markdown");
        const deduped = checkAgentAttachmentFiles([duplicate, duplicate], { ...options, existingKeys: new Set([agentAttachmentFileKey(duplicate)]) });
        expect(deduped.accepted.length).toBe(0);
        expect(deduped.problems.join(" ")).toContain("已经添加过");
    });
});
