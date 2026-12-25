import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import path from "node:path";
import { UPLOAD_ACCEPT, UPLOAD_ALLOWED_EXTENSIONS, UPLOAD_EXTENSION_CATEGORIES, isUploadAccepted, uploadCategoryForFile, uploadFileExtension, uploadLimitMessage, uploadMaxBytes, uploadRejectionMessage } from "../src/lib/upload-policy";

describe("统一上传策略", () => {
    test("扩展名清单与后端 upload_policy.go 完全一致", () => {
        const goSource = readFileSync(path.join(import.meta.dir, "../../backend/internal/app/upload_policy.go"), "utf8");
        const goEntries = new Map<string, string>();
        for (const match of goSource.matchAll(/"(\.[a-z0-9]+)":\s*UploadCategory([A-Za-z]+)/g)) {
            goEntries.set(match[1], match[2].toLowerCase());
        }
        expect(goEntries.size).toBeGreaterThan(20);
        const frontEntries = Object.entries(UPLOAD_EXTENSION_CATEGORIES);
        expect(frontEntries.length).toBe(goEntries.size);
        for (const [ext, category] of frontEntries) {
            expect(goEntries.get(ext)).toBe(category);
        }
    });

    test("白名单包含知识视频常用格式且排序", () => {
        const extensions = UPLOAD_ALLOWED_EXTENSIONS;
        for (const ext of [".jpg", ".mp4", ".webm", ".mp3", ".txt", ".md", ".pdf", ".docx", ".mjs", ".py", ".js", ".zip"]) {
            expect(extensions).toContain(ext);
        }
        expect([...extensions].sort()).toEqual(extensions);
        expect(UPLOAD_ACCEPT).toBe(extensions.join(","));
    });

    test("按扩展名与 MIME 分类", () => {
        expect(uploadCategoryForFile({ name: "shot05a-daily.webm", type: "video/webm" })).toBe("video");
        expect(uploadCategoryForFile({ name: "讲义.pdf", type: "application/pdf" })).toBe("document");
        expect(uploadCategoryForFile({ name: "helper.mjs", type: "" })).toBe("code");
        expect(uploadCategoryForFile({ name: "封面.png", type: "image/png" })).toBe("image");
        expect(uploadCategoryForFile({ name: "素材.zip", type: "application/zip" })).toBe("zip");
        expect(uploadCategoryForFile({ name: "blob", type: "audio/mpeg" })).toBe("audio");
        expect(uploadCategoryForFile({ name: "blob", type: "application/pdf" })).toBe("document");
    });

    test("拒绝非法格式并给出中文提示", () => {
        expect(isUploadAccepted({ name: "tool.exe", type: "application/octet-stream" })).toBe(false);
        expect(uploadCategoryForFile({ name: "noext", type: "application/octet-stream" })).toBeNull();
        expect(uploadRejectionMessage({ name: "tool.exe" })).toContain("不支持的文件格式 .exe");
        expect(uploadRejectionMessage({ name: "noext" })).toContain("缺少扩展名");
    });

    test("读取配置化上传上限", () => {
        expect(uploadMaxBytes(120)).toBe(120 * 1024 * 1024);
        expect(uploadLimitMessage(120)).toBe("单个上传文件必须小于 120MB");
        expect(uploadLimitMessage(0)).toBe("单个上传文件必须小于 50MB");
        expect(uploadFileExtension("Drama.Shot05A.WebM")).toBe(".webm");
    });
});
