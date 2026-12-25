import { workspacePath } from "@/lib/workspace-routes";
import { useTranslation } from "react-i18next";
import { useRef, useState } from "react";
import { App, Button } from "antd";
import { ArrowUpRight, FolderOpen, ArrowRight, Paperclip } from "lucide-react";
import { useNavigate } from "react-router";
import localforage from "localforage";
import { useAuthEntry } from "@/hooks/use-auth-entry";
import { AgentOrb } from "@/components/ui/agent-orb";
import { UPLOAD_ACCEPT, isUploadAccepted, uploadCategoryForFile, uploadRejectionMessage } from "@/lib/upload-policy";
import { canvasDraftNavigationState, useCanvasStore } from "@/stores/canvas/use-canvas-store";
import { useUserStore } from "@/stores/use-user-store";
import { hasRemoteUserDataSyncSession } from "@/services/user-data-sync";

/** 首页 Agent 草稿：文本写入 sessionStorage，附件 File 写入 localforage，进入画布后自动插入节点。 */
export const CREATION_AGENT_DRAFT_KEY = "creation-agent-draft";
export const CREATION_AGENT_DRAFT_FILES_KEY = "creation-agent-draft-files";

/** 进入时只分配草稿 ID；明确提交创作时再建立同一画布的服务端记录。 */
export function CreationAgentEntry() {
    const { t } = useTranslation();
    const navigate = useNavigate();
    const { openAuth } = useAuthEntry();
    const { message } = App.useApp();
    const hydrated = useCanvasStore((state) => state.hydrated);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState("");
    const [draftText, setDraftText] = useState("");
    const [draftFiles, setDraftFiles] = useState<File[]>([]);
    const [draftError, setDraftError] = useState("");
    const fileInputRef = useRef<HTMLInputElement>(null);
    const lock = useRef(false);
    const created = useRef<{ id: string; userId: string } | null>(null);
    const chooseFiles = (files: File[]) => {
        const accepted: File[] = [];
        const rejected: string[] = [];
        for (const file of files) {
            const category = uploadCategoryForFile(file);
            if (category === "zip") {
                rejected.push(`${file.name} 是 ZIP 压缩包，请在项目素材区使用 ZIP 导入`);
                continue;
            }
            if (isUploadAccepted(file)) accepted.push(file);
            else rejected.push(`${file.name}：${uploadRejectionMessage(file)}`);
        }
        if (rejected.length) setDraftError(rejected[0]);
        if (accepted.length) {
            setDraftFiles((current) => [...current, ...accepted]);
            setDraftError("");
        }
    };
    const start = async () => {
        if (lock.current) return;
        if (!useUserStore.getState().user) {
            openAuth({ preferDialog: true });
            return;
        }
        lock.current = true;
        setBusy(true);
        setError("");
        const userId = useUserStore.getState().user?.id;
        try {
            if (!userId || !hasRemoteUserDataSyncSession()) throw new Error(t("create.agentEntry.sessionNotReady"));
            if (!hydrated) throw new Error(t("create.agentEntry.canvasRestoring"));
            if (created.current?.userId !== userId) created.current = null;
            if (!created.current) {
                const id = useCanvasStore.getState().createDraftProject(t("create.agentEntry.canvasTitle"));
                created.current = { id, userId };
            }
            if (useUserStore.getState().user?.id !== userId) return;
            if (draftText.trim() || draftFiles.length) {
                sessionStorage.setItem(CREATION_AGENT_DRAFT_KEY, JSON.stringify({ text: draftText.trim() }));
                if (draftFiles.length) await localforage.setItem(CREATION_AGENT_DRAFT_FILES_KEY, draftFiles);
                else await localforage.removeItem(CREATION_AGENT_DRAFT_FILES_KEY);
            }
            navigate(workspacePath(`/canvas/${encodeURIComponent(created.current.id)}?agent=1`), { state: canvasDraftNavigationState(created.current.id) });
        } catch (cause) {
            if (useUserStore.getState().user?.id === userId) {
                const detail = cause instanceof Error ? cause.message : t("create.agentEntry.startFailed");
                setError(detail);
                message.error(detail);
            }
        } finally {
            lock.current = false;
            setBusy(false);
        }
    };
    return (
        <section className="creation-agent-entry" aria-label={t("create.agentEntry.region")}>
            <div className="creation-agent-orb" aria-hidden>
                <AgentOrb size={88} />
            </div>
            <div className="creation-agent-copy">
                <span className="creation-agent-eyebrow">CANVAS AGENT</span>
                <h2>{t("create.agentEntry.title")}</h2>
                <p>{t("create.agentEntry.description")}</p>
            </div>
            <div className="creation-agent-compose space-y-2">
                <textarea
                    className="w-full rounded-md border border-[var(--line)] bg-transparent px-3 py-2 text-sm"
                    rows={2}
                    value={draftText}
                    disabled={busy}
                    placeholder="直接描述你想做什么（可附加图片、视频、音频、文档或代码）"
                    onChange={(event) => setDraftText(event.target.value)}
                />
                <div className="flex flex-wrap items-center gap-2 text-xs text-foreground/65">
                    <Button size="small" icon={<Paperclip className="size-3.5" />} disabled={busy} onClick={() => fileInputRef.current?.click()}>
                        添加附件
                    </Button>
                    <input
                        ref={fileInputRef}
                        type="file"
                        hidden
                        multiple
                        accept={UPLOAD_ACCEPT}
                        onChange={(event) => {
                            chooseFiles(Array.from(event.target.files || []));
                            event.currentTarget.value = "";
                        }}
                    />
                    {draftFiles.length ? (
                        <span className="min-w-0 flex-1 truncate" title={draftFiles.map((file) => file.name).join("、")}>
                            已选 {draftFiles.length} 个附件：{draftFiles.map((file) => file.name).join("、")}
                        </span>
                    ) : (
                        <span>支持图片/视频/音频/文档/代码；进入画布后自动放入画布并引用给 Agent</span>
                    )}
                    {draftFiles.length ? (
                        <Button size="small" type="text" onClick={() => setDraftFiles([])} disabled={busy}>
                            清空附件
                        </Button>
                    ) : null}
                </div>
                {draftError ? (
                    <p className="creation-agent-error" role="alert">
                        {draftError}
                    </p>
                ) : null}
            </div>
            <div className="creation-agent-actions">
                <Button type="primary" icon={<ArrowRight />} loading={busy} disabled={!hydrated} onClick={() => void start()}>
                    {created.current ? t("create.agentEntry.retryEnter") : t("create.agentEntry.newCanvas")}
                    <ArrowUpRight />
                </Button>
                <Button icon={<FolderOpen />} disabled={busy} onClick={() => navigate(workspacePath("/canvas?agent=1"))}>
                    {t("create.agentEntry.continueExisting")}
                </Button>
            </div>
            {error ? (
                <p className="creation-agent-error" role="alert">
                    {error}
                </p>
            ) : null}
        </section>
    );
}
