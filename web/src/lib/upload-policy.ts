// 统一上传策略（前端）：与后端 backend/internal/app/upload_policy.go 保持同一份扩展名白名单。
// 画布节点、素材库批量、创作首页、Agent 对话框四个入口的 accept 与校验都引用本文件。

export type UploadCategory = "image" | "video" | "audio" | "document" | "code" | "zip";

export const UPLOAD_EXTENSION_CATEGORIES: Record<string, UploadCategory> = {
    // 图片
    ".jpg": "image",
    ".jpeg": "image",
    ".png": "image",
    ".gif": "image",
    ".webp": "image",
    ".bmp": "image",
    ".tif": "image",
    ".tiff": "image",
    ".avif": "image",
    ".heic": "image",
    ".heif": "image",
    ".svg": "image",
    ".ico": "image",
    // 视频
    ".mp4": "video",
    ".mov": "video",
    ".webm": "video",
    ".mkv": "video",
    ".avi": "video",
    ".m4v": "video",
    ".mpg": "video",
    ".mpeg": "video",
    ".flv": "video",
    ".3gp": "video",
    ".wmv": "video",
    // 音频
    ".mp3": "audio",
    ".wav": "audio",
    ".ogg": "audio",
    ".oga": "audio",
    ".m4a": "audio",
    ".aac": "audio",
    ".flac": "audio",
    ".opus": "audio",
    ".wma": "audio",
    ".amr": "audio",
    // 文档
    ".pdf": "document",
    ".doc": "document",
    ".docx": "document",
    ".xls": "document",
    ".xlsx": "document",
    ".ppt": "document",
    ".pptx": "document",
    ".txt": "document",
    ".md": "document",
    ".markdown": "document",
    ".csv": "document",
    ".tsv": "document",
    ".rtf": "document",
    ".odt": "document",
    ".ods": "document",
    ".odp": "document",
    ".json": "document",
    ".xml": "document",
    ".html": "document",
    ".htm": "document",
    ".epub": "document",
    // 代码与纯文本
    ".js": "code",
    ".mjs": "code",
    ".cjs": "code",
    ".jsx": "code",
    ".ts": "code",
    ".tsx": "code",
    ".py": "code",
    ".rb": "code",
    ".go": "code",
    ".rs": "code",
    ".java": "code",
    ".c": "code",
    ".h": "code",
    ".cpp": "code",
    ".hpp": "code",
    ".cs": "code",
    ".php": "code",
    ".sh": "code",
    ".bash": "code",
    ".zsh": "code",
    ".sql": "code",
    ".yaml": "code",
    ".yml": "code",
    ".toml": "code",
    ".ini": "code",
    ".css": "code",
    ".scss": "code",
    ".less": "code",
    ".vue": "code",
    ".svelte": "code",
    ".swift": "code",
    ".kt": "code",
    ".kts": "code",
    ".lua": "code",
    ".pl": "code",
    ".r": "code",
    ".dart": "code",
    // 压缩包
    ".zip": "zip",
};

export const UPLOAD_ALLOWED_EXTENSIONS = Object.keys(UPLOAD_EXTENSION_CATEGORIES).sort();
export const UPLOAD_ACCEPT = UPLOAD_ALLOWED_EXTENSIONS.join(",");

export const UPLOAD_CATEGORY_LABELS: Record<UploadCategory, string> = {
    image: "图片",
    video: "视频",
    audio: "音频",
    document: "文档",
    code: "代码文本",
    zip: "ZIP 压缩包",
};

export function uploadFileExtension(fileName: string) {
    const trimmed = fileName.trim().toLowerCase();
    const dot = trimmed.lastIndexOf(".");
    return dot > 0 ? trimmed.slice(dot) : "";
}

export function uploadCategoryForFile(file: Pick<File, "name" | "type">): UploadCategory | null {
    const ext = uploadFileExtension(file.name);
    if (ext && UPLOAD_EXTENSION_CATEGORIES[ext]) return UPLOAD_EXTENSION_CATEGORIES[ext];
    const mime = (file.type || "").toLowerCase().split(";")[0].trim();
    if (mime.startsWith("image/")) return "image";
    if (mime.startsWith("video/")) return "video";
    if (mime.startsWith("audio/")) return "audio";
    if (mime === "application/pdf") return "document";
    if (mime === "application/zip" || mime === "application/x-zip-compressed") return "zip";
    return null;
}

export function isUploadAccepted(file: Pick<File, "name" | "type">) {
    return uploadCategoryForFile(file) !== null;
}

/** 不合法文件的中文拒绝提示，与后端 validateUploadFileType 文案保持一致。 */
export function uploadRejectionMessage(file: Pick<File, "name">) {
    const ext = uploadFileExtension(file.name);
    if (!ext) return "不支持的文件格式：文件缺少扩展名，仅支持图片、视频、音频、文档、代码和 ZIP 压缩包";
    return `不支持的文件格式 ${ext}：仅支持图片、视频、音频、文档、代码和 ZIP 压缩包`;
}

export function uploadMaxBytes(resourceUploadMB: number) {
    return Math.max(1, resourceUploadMB || 50) * 1024 * 1024;
}

export function uploadLimitMessage(resourceUploadMB: number) {
    return `单个上传文件必须小于 ${Math.max(1, resourceUploadMB || 50)}MB`;
}
