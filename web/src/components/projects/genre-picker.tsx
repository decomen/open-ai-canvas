import { useCallback, useEffect, useState } from "react";
import { App, Button, Input, Modal, Select } from "antd";
import { Plus } from "lucide-react";

import { createKnowledgeGenre, deleteKnowledgeGenre, listKnowledgeGenres, updateKnowledgeGenre, type KnowledgeGenre, type KnowledgeGenreInput } from "@/services/api/drama";
import { knowledgeStylePrompt } from "@/lib/drama/knowledge-styles";

const EMPTY_FORM: KnowledgeGenreInput = { name: "", description: "", planRules: "", writeRules: "", narrationTemplate: "", defaultStyleId: "", keywords: [] };

/** 内容题材选择器：内置国学/传统文化/科普 + 自定义题材；选中后同步题材默认风格提示词。 */
export function GenrePicker({ value, onChange, onDefaultStyle, disabled }: { value: string; onChange: (genreId: string) => void; onDefaultStyle?: (style: { id: string; name: string; prompt: string }) => void; disabled?: boolean }) {
    const { message } = App.useApp();
    const [genres, setGenres] = useState<KnowledgeGenre[]>([]);
    const [loading, setLoading] = useState(false);
    const [editorOpen, setEditorOpen] = useState(false);
    const [editingId, setEditingId] = useState<string | null>(null);
    const [form, setForm] = useState<KnowledgeGenreInput>(EMPTY_FORM);
    const [keywordText, setKeywordText] = useState("");
    const [saving, setSaving] = useState(false);

    const reload = useCallback(
        async (selectId?: string) => {
            setLoading(true);
            try {
                const list = await listKnowledgeGenres();
                setGenres(list);
                if (selectId) onChange(selectId);
            } catch (error) {
                message.error(error instanceof Error ? error.message : "题材加载失败");
            } finally {
                setLoading(false);
            }
        },
        [message, onChange],
    );

    useEffect(() => {
        void reload();
    }, [reload]);

    const applyDefaultStyle = (genreId: string) => {
        const genre = genres.find((item) => item.id === genreId);
        if (!genre?.defaultStyleId || !onDefaultStyle) return;
        const style = knowledgeStylePrompt(genre.defaultStyleId);
        if (style) onDefaultStyle(style);
    };

    const openCreate = () => {
        setEditingId(null);
        setForm(EMPTY_FORM);
        setKeywordText("");
        setEditorOpen(true);
    };

    const openEdit = () => {
        const genre = genres.find((item) => item.id === value);
        if (!genre) return;
        setEditingId(genre.id);
        setForm({
            name: genre.name,
            description: genre.description,
            planRules: genre.planRules,
            writeRules: genre.writeRules,
            narrationTemplate: genre.narrationTemplate,
            defaultStyleId: genre.defaultStyleId,
            keywords: genre.keywords,
        });
        setKeywordText(genre.keywords.join("、"));
        setEditorOpen(true);
    };

    const save = async () => {
        const keywords = keywordText
            .split(/[、,，\s]+/)
            .map((item) => item.trim())
            .filter(Boolean);
        const payload: KnowledgeGenreInput = { ...form, keywords };
        setSaving(true);
        try {
            const saved = editingId ? await updateKnowledgeGenre(editingId, payload) : await createKnowledgeGenre(payload);
            setEditorOpen(false);
            await reload(saved.id);
            applyDefaultStyle(saved.id);
            message.success(editingId ? "题材已更新" : "自定义题材已创建");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "题材保存失败");
        } finally {
            setSaving(false);
        }
    };

    const remove = async () => {
        const genre = genres.find((item) => item.id === value);
        if (!genre || genre.builtin) return;
        try {
            await deleteKnowledgeGenre(genre.id);
            message.success("自定义题材已删除");
            await reload();
            onChange("");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "删除失败");
        }
    };

    const selected = genres.find((item) => item.id === value);

    return (
        <section>
            <div className="drama-section-title">
                <h2>内容题材</h2>
                <span>选题材后拆集、写作与口播按题材规则生效；未选风格时采用题材默认风格</span>
            </div>
            <div className="flex flex-wrap items-center gap-2">
                <Select
                    className="min-w-[240px] flex-1"
                    value={value || ""}
                    loading={loading}
                    disabled={disabled}
                    options={[{ value: "", label: "不选题材（按默认规则）" }, ...genres.map((genre) => ({ value: genre.id, label: `${genre.name}${genre.builtin ? "（内置）" : ""}` }))]}
                    onChange={(next) => {
                        onChange(next);
                        if (next) applyDefaultStyle(next);
                    }}
                />
                <Button icon={<Plus className="size-4" />} onClick={openCreate} disabled={disabled}>
                    新建题材
                </Button>
                {selected ? (
                    <Button onClick={openEdit} disabled={disabled}>
                        编辑
                    </Button>
                ) : null}
                {selected && !selected.builtin ? (
                    <Button danger onClick={() => void remove()} disabled={disabled}>
                        删除
                    </Button>
                ) : null}
            </div>
            {selected ? (
                <div className="mt-2 space-y-1 rounded-md border border-[var(--line)] p-3 text-xs text-foreground/70">
                    <p>{selected.description || "（无描述）"}</p>
                    {selected.planRules ? <p>拆集规则：{selected.planRules}</p> : null}
                    {selected.writeRules ? <p>写作规则：{selected.writeRules}</p> : null}
                    {selected.defaultStyleId ? <p>默认风格：{knowledgeStylePrompt(selected.defaultStyleId)?.name || selected.defaultStyleId}</p> : null}
                </div>
            ) : null}
            <Modal title={editingId ? "编辑题材" : "新建自定义题材"} open={editorOpen} onCancel={() => setEditorOpen(false)} onOk={() => void save()} confirmLoading={saving} okText="保存" cancelText="取消" destroyOnHidden width={640}>
                <div className="space-y-3">
                    <label className="block text-xs text-foreground/65">
                        题材名称
                        <Input className="mt-1" value={form.name} maxLength={80} placeholder="如：节气科普" onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        描述
                        <Input.TextArea className="mt-1" rows={2} value={form.description} onChange={(event) => setForm((current) => ({ ...current, description: event.target.value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        拆集规则
                        <Input.TextArea className="mt-1" rows={2} value={form.planRules} onChange={(event) => setForm((current) => ({ ...current, planRules: event.target.value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        写作规则
                        <Input.TextArea className="mt-1" rows={3} value={form.writeRules} onChange={(event) => setForm((current) => ({ ...current, writeRules: event.target.value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        口播稿模板
                        <Input.TextArea className="mt-1" rows={2} value={form.narrationTemplate} onChange={(event) => setForm((current) => ({ ...current, narrationTemplate: event.target.value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        默认风格标识
                        <Input className="mt-1" value={form.defaultStyleId} placeholder="如 knowledge-guochao-keji" onChange={(event) => setForm((current) => ({ ...current, defaultStyleId: event.target.value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        关键词（顿号或逗号分隔）
                        <Input className="mt-1" value={keywordText} onChange={(event) => setKeywordText(event.target.value)} />
                    </label>
                </div>
            </Modal>
        </section>
    );
}
