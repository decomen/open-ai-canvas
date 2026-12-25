import { useCallback, useEffect, useState } from "react";
import { App, Button, Input, Modal, Select, Switch } from "antd";

import { checkEpisodeCompliance, createComplianceRule, deleteComplianceRule, getEpisodeCompliance, listComplianceRules, updateComplianceRule, type ComplianceRule, type ComplianceRuleInput, type EpisodeCompliance } from "@/services/api/drama";

const STATUS_LABELS: Record<string, { label: string; tone: string }> = {
    unchecked: { label: "未检查", tone: "text-foreground/55" },
    passed: { label: "通过", tone: "text-emerald-600" },
    warn: { label: "告警", tone: "text-amber-600" },
    block: { label: "阻断", tone: "text-red-600" },
};

const EMPTY_RULE: ComplianceRuleInput = { name: "", matchType: "keyword", pattern: "", level: "warn", suggestion: "", scope: "all", enabled: true };

/** 分集合规状态与命中明细 + 规则管理（内置规则可编辑/停用，自定义规则可增删改）。 */
export function CompliancePanel({ projectId, episodeId }: { projectId: string; episodeId: string }) {
    const { message } = App.useApp();
    const [view, setView] = useState<EpisodeCompliance | null>(null);
    const [rules, setRules] = useState<ComplianceRule[]>([]);
    const [scope, setScope] = useState<"script" | "narration" | "subtitle" | "all">("all");
    const [checking, setChecking] = useState(false);
    const [rulesOpen, setRulesOpen] = useState(false);
    const [editorOpen, setEditorOpen] = useState(false);
    const [editingId, setEditingId] = useState<string | null>(null);
    const [ruleForm, setRuleForm] = useState<ComplianceRuleInput>(EMPTY_RULE);
    const [saving, setSaving] = useState(false);

    const reload = useCallback(async () => {
        if (!projectId || !episodeId) return;
        try {
            setView(await getEpisodeCompliance(projectId, episodeId));
        } catch (error) {
            message.error(error instanceof Error ? error.message : "合规状态加载失败");
        }
    }, [projectId, episodeId, message]);

    const reloadRules = useCallback(async () => {
        try {
            setRules(await listComplianceRules());
        } catch (error) {
            message.error(error instanceof Error ? error.message : "合规规则加载失败");
        }
    }, [message]);

    useEffect(() => {
        void reload();
    }, [reload]);

    const runCheck = async () => {
        setChecking(true);
        try {
            const result = await checkEpisodeCompliance(projectId, episodeId, scope);
            await reload();
            message[result.status === "block" ? "error" : result.status === "warn" ? "warning" : "success"](
                result.status === "block" ? "合规检查未通过：命中阻断级规则，已阻止进入下一步" : result.status === "warn" ? "合规检查有告警，请确认后继续" : "合规检查通过",
            );
        } catch (error) {
            message.error(error instanceof Error ? error.message : "合规检查失败");
        } finally {
            setChecking(false);
        }
    };

    const openRules = async () => {
        setRulesOpen(true);
        await reloadRules();
    };

    const openRuleEditor = (rule?: ComplianceRule) => {
        if (rule) {
            setEditingId(rule.id);
            setRuleForm({ name: rule.name, matchType: rule.matchType, pattern: rule.pattern, level: rule.level, suggestion: rule.suggestion, scope: rule.scope, enabled: rule.enabled });
        } else {
            setEditingId(null);
            setRuleForm(EMPTY_RULE);
        }
        setEditorOpen(true);
    };

    const saveRule = async () => {
        setSaving(true);
        try {
            if (editingId) await updateComplianceRule(editingId, ruleForm);
            else await createComplianceRule(ruleForm);
            setEditorOpen(false);
            await reloadRules();
            message.success("规则已保存");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "规则保存失败");
        } finally {
            setSaving(false);
        }
    };

    const toggleRule = async (rule: ComplianceRule, enabled: boolean) => {
        try {
            await updateComplianceRule(rule.id, { name: rule.name, matchType: rule.matchType, pattern: rule.pattern, level: rule.level, suggestion: rule.suggestion, scope: rule.scope, enabled });
            await reloadRules();
        } catch (error) {
            message.error(error instanceof Error ? error.message : "规则更新失败");
        }
    };

    const removeRule = async (rule: ComplianceRule) => {
        try {
            await deleteComplianceRule(rule.id);
            await reloadRules();
        } catch (error) {
            message.error(error instanceof Error ? error.message : "规则删除失败");
        }
    };

    const status = view?.status || "unchecked";
    const statusMeta = STATUS_LABELS[status] || STATUS_LABELS.unchecked;

    return (
        <section className="space-y-2 rounded-md border border-[var(--line)] p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                    <span className="text-sm font-medium">合规检查</span>
                    <span className={`text-xs font-medium ${statusMeta.tone}`}>{statusMeta.label}</span>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                    <Select
                        size="small"
                        value={scope}
                        className="w-28"
                        options={[
                            { value: "all", label: "全部" },
                            { value: "script", label: "剧本/分镜" },
                            { value: "narration", label: "口播稿" },
                            { value: "subtitle", label: "字幕" },
                        ]}
                        onChange={(value) => setScope(value)}
                    />
                    <Button size="small" type="primary" loading={checking} onClick={() => void runCheck()}>
                        检查
                    </Button>
                    <Button size="small" onClick={() => void openRules()}>
                        规则管理
                    </Button>
                </div>
            </div>
            {view?.tailTemplate ? <div className="text-xs text-foreground/55">尾板口径：{view.tailTemplate}</div> : null}
            {view && view.hits.length > 0 ? (
                <div className="space-y-1">
                    {view.hits.map((hit, index) => (
                        <div key={`${hit.ruleId}-${hit.position}-${index}`} className="rounded bg-red-50/60 px-2 py-1 text-xs dark:bg-red-950/30">
                            <div className="flex items-center gap-2">
                                <span className={hit.level === "block" ? "font-medium text-red-600" : "font-medium text-amber-600"}>{hit.level === "block" ? "阻断" : "告警"}</span>
                                <span className="font-medium">{hit.ruleName}</span>
                                <span>「{hit.matched}」</span>
                                <span className="text-foreground/55">第 {hit.position} 字</span>
                            </div>
                            <div className="truncate text-foreground/65" title={hit.context}>
                                …{hit.context}…
                            </div>
                            {hit.suggestion ? <div className="text-foreground/55">建议：{hit.suggestion}</div> : null}
                        </div>
                    ))}
                </div>
            ) : view && status === "passed" ? (
                <div className="text-xs text-emerald-600">未命中禁用规则</div>
            ) : null}
            <Modal title="合规规则管理" open={rulesOpen} onCancel={() => setRulesOpen(false)} footer={null} destroyOnHidden width={760}>
                <div className="space-y-2">
                    <div className="flex justify-end">
                        <Button size="small" type="primary" onClick={() => openRuleEditor()}>
                            新增规则
                        </Button>
                    </div>
                    {rules.map((rule) => (
                        <div key={rule.id} className="flex flex-wrap items-center gap-2 rounded border border-[var(--line)] px-2 py-1.5 text-xs">
                            <Switch size="small" checked={rule.enabled} onChange={(checked) => void toggleRule(rule, checked)} />
                            <span className="font-medium">{rule.name}</span>
                            <span className={rule.level === "block" ? "text-red-600" : "text-amber-600"}>{rule.level === "block" ? "阻断" : "告警"}</span>
                            <span className="min-w-0 flex-1 truncate text-foreground/65" title={rule.pattern}>
                                {rule.matchType === "regex" ? "正则" : "关键词"}：{rule.pattern}
                            </span>
                            {rule.builtin ? <span className="text-foreground/45">内置</span> : null}
                            <Button size="small" onClick={() => openRuleEditor(rule)}>
                                编辑
                            </Button>
                            {!rule.builtin ? (
                                <Button size="small" danger onClick={() => void removeRule(rule)}>
                                    删除
                                </Button>
                            ) : null}
                        </div>
                    ))}
                </div>
            </Modal>
            <Modal title={editingId ? "编辑合规规则" : "新增合规规则"} open={editorOpen} onCancel={() => setEditorOpen(false)} onOk={() => void saveRule()} confirmLoading={saving} okText="保存" cancelText="取消" destroyOnHidden>
                <div className="space-y-3">
                    <label className="block text-xs text-foreground/65">
                        规则名称
                        <Input className="mt-1" value={ruleForm.name} onChange={(event) => setRuleForm((current) => ({ ...current, name: event.target.value }))} />
                    </label>
                    <div className="grid grid-cols-2 gap-3">
                        <label className="block text-xs text-foreground/65">
                            匹配方式
                            <Select
                                className="mt-1 w-full"
                                value={ruleForm.matchType}
                                options={[
                                    { value: "keyword", label: "关键词（| 分隔）" },
                                    { value: "regex", label: "正则表达式" },
                                ]}
                                onChange={(value) => setRuleForm((current) => ({ ...current, matchType: value }))}
                            />
                        </label>
                        <label className="block text-xs text-foreground/65">
                            级别
                            <Select
                                className="mt-1 w-full"
                                value={ruleForm.level}
                                options={[
                                    { value: "block", label: "阻断" },
                                    { value: "warn", label: "告警" },
                                ]}
                                onChange={(value) => setRuleForm((current) => ({ ...current, level: value }))}
                            />
                        </label>
                    </div>
                    <label className="block text-xs text-foreground/65">
                        匹配词或正则
                        <Input.TextArea className="mt-1" rows={2} value={ruleForm.pattern} onChange={(event) => setRuleForm((current) => ({ ...current, pattern: event.target.value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        修改建议
                        <Input.TextArea className="mt-1" rows={2} value={ruleForm.suggestion} onChange={(event) => setRuleForm((current) => ({ ...current, suggestion: event.target.value }))} />
                    </label>
                    <label className="block text-xs text-foreground/65">
                        适用范围
                        <Select
                            className="mt-1 w-full"
                            value={ruleForm.scope || "all"}
                            options={[
                                { value: "all", label: "全部" },
                                { value: "script", label: "剧本/分镜" },
                                { value: "narration", label: "口播稿" },
                                { value: "subtitle", label: "字幕" },
                            ]}
                            onChange={(value) => setRuleForm((current) => ({ ...current, scope: value }))}
                        />
                    </label>
                </div>
            </Modal>
        </section>
    );
}
