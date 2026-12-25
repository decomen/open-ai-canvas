import type { ProjectZipImportItem, ProjectZipImportResult } from "@/services/api/drama";
import { resourceFileUrl, resourceStorageKey } from "@/services/api/resources";
import { flushAssetStorePersistence, useAssetStore, type Asset, type NewAsset } from "@/stores/use-asset-store";

// 可读文本扩展名：与素材库批量上传保持一致，文档/代码素材读取正文写入文本类素材。
const READABLE_TEXT_EXTENSIONS = /\.(txt|md|markdown|csv|tsv|json|xml|html|htm|yaml|yml|toml|ini|sql|js|mjs|cjs|jsx|ts|tsx|py|rb|go|rs|java|c|h|cpp|hpp|cs|php|sh|bash|zsh|css|scss|less|vue|svelte|swift|kt|lua|pl|r|dart)$/i;

/** 把素材库直接导入 ZIP 的资源结果转成素材记录（图片/视频/音频/文档/代码），返回新增条数。
 * 同一资源已登记为素材时跳过，避免重复导入同一 ZIP 产生重复素材。 */
export async function addLibraryZipAssets(result: ProjectZipImportResult): Promise<number> {
    const addAsset = useAssetStore.getState().addAsset;
    const existingKeys = new Set<string>();
    for (const asset of useAssetStore.getState().assets) {
        const key = assetStorageKey(asset);
        if (key) existingKeys.add(key);
    }
    let added = 0;
    for (const item of result.items) {
        if (item.status !== "imported" || !item.resourceId) continue;
        const storageKey = resourceStorageKey(item.resourceId);
        if (existingKeys.has(storageKey)) continue;
        const asset = await assetFromZipItem(item);
        if (!asset) continue;
        addAsset(asset);
        existingKeys.add(storageKey);
        added++;
    }
    if (added) await flushAssetStorePersistence();
    return added;
}

export async function assetFromZipItem(item: ProjectZipImportItem): Promise<NewAsset | null> {
    if (item.status !== "imported" || !item.resourceId) return null;
    const category = item.category || "";
    const resourceId = item.resourceId;
    const storageKey = resourceStorageKey(resourceId);
    const url = resourceFileUrl(resourceId);
    const fileName = item.path.split("/").pop() || item.path;
    const title = fileName.replace(/\.[^.]+$/, "") || fileName;
    const base = { title, coverUrl: "", tags: [] as string[], source: "ZIP 导入" };
    switch (category) {
        case "image": {
            // 素材记录要求图片有真实宽高；后端未探测到（如 svg/ico）时在浏览器里读一次。
            let width = item.width || 0;
            let height = item.height || 0;
            if (!width || !height) {
                const size = await readImageSize(url);
                width = size.width;
                height = size.height;
            }
            if (!width || !height) return null;
            return { ...base, kind: "image", metadata: { source: "zip-import" }, data: { dataUrl: url, storageKey, width, height, bytes: item.bytes || 0, mimeType: item.mimeType || "image/png" } };
        }
        case "video":
            return { ...base, kind: "video", metadata: { source: "zip-import" }, data: { url, storageKey, width: item.width || 0, height: item.height || 0, durationMs: item.durationMs, bytes: item.bytes || 0, mimeType: item.mimeType || "video/mp4" } };
        case "audio":
            return { ...base, kind: "audio", metadata: { source: "zip-import" }, data: { url, storageKey, durationMs: item.durationMs, bytes: item.bytes || 0, mimeType: item.mimeType || "audio/mpeg" } };
        case "document":
        case "code": {
            let content = "";
            if (READABLE_TEXT_EXTENSIONS.test(fileName)) {
                content = await fetch(url, { credentials: "include" })
                    .then((response) => (response.ok ? response.text() : ""))
                    .catch(() => "");
            }
            return { ...base, kind: "text", metadata: { source: "zip-import", assetKind: category, fileName, mimeType: item.mimeType || "", storageKey }, data: { content } };
        }
        default:
            return null;
    }
}

/** 素材记录关联的资源存储键：文本类素材存在 metadata.storageKey，媒体类存在 data.storageKey。 */
function assetStorageKey(asset: Asset): string {
    if (asset.kind === "text") return typeof asset.metadata?.storageKey === "string" ? asset.metadata.storageKey : "";
    return "storageKey" in asset.data ? (asset.data.storageKey ?? "") : "";
}

async function readImageSize(url: string) {
    try {
        const image = new Image();
        image.src = url;
        await image.decode();
        return { width: image.naturalWidth, height: image.naturalHeight };
    } catch {
        return { width: 0, height: 0 };
    }
}
