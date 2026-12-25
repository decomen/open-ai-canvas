import { useState } from "react";
import { Button } from "antd";
import { FileInput } from "lucide-react";

import { ScriptImportDialog } from "@/components/projects/script-import-dialog";
import { CompliancePanel } from "@/components/projects/compliance-panel";
import { EpisodeAssetsPanel } from "./episode-assets-panel";
import { NarrationPanel } from "./narration-panel";
import { TimelineEditor } from "./timeline-editor";

/** 知识视频模式面板：整份脚本导入、分集素材（含 ZIP 导入）、口播稿与字幕、合规检查、时间线与成片导出。 */
export function KnowledgeVideoPanel({ projectId, episodeId, aspectRatio, onImported }: { projectId: string; episodeId: string; aspectRatio?: string; onImported?: () => void }) {
    const [importOpen, setImportOpen] = useState(false);
    return (
        <section className="space-y-3 border-t border-[var(--line)] p-3">
            <div className="flex items-center justify-between gap-2">
                <span className="text-sm font-medium">知识视频模式</span>
                <Button size="small" icon={<FileInput className="size-3.5" />} onClick={() => setImportOpen(true)}>
                    导入 Markdown 脚本
                </Button>
            </div>
            <EpisodeAssetsPanel projectId={projectId} episodeId={episodeId} />
            <NarrationPanel projectId={projectId} episodeId={episodeId} />
            <CompliancePanel projectId={projectId} episodeId={episodeId} />
            <TimelineEditor projectId={projectId} episodeId={episodeId} aspectRatio={aspectRatio} />
            <ScriptImportDialog open={importOpen} projectId={projectId} episodeId={episodeId} onClose={() => setImportOpen(false)} onImported={() => onImported?.()} />
        </section>
    );
}
