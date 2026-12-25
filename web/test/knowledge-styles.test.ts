import { describe, expect, test } from "bun:test";
import { DRAMA_STYLES, filterDramaStyles, findDramaStyle } from "../src/lib/drama/drama-styles";
import { KNOWLEDGE_STYLES, findKnowledgeStyle, knowledgeStylePrompt } from "../src/lib/drama/knowledge-styles";

describe("知识科普风格组", () => {
    test("包含国潮科技·易和太微与其余八套知识风格", () => {
        const ids = KNOWLEDGE_STYLES.map((style) => style.id);
        for (const required of ["knowledge-guochao-keji", "knowledge-ink", "knowledge-qinglv", "knowledge-gongbi", "knowledge-xuanzhi", "knowledge-guji", "knowledge-infographic", "knowledge-card", "knowledge-screen-recording"]) {
            expect(ids).toContain(required);
        }
        expect(new Set(ids).size).toBe(ids.length);
    });

    test("国潮科技·易和太微使用中国红与鎏金配色并生成提示词", () => {
        const style = findKnowledgeStyle("knowledge-guochao-keji");
        expect(style).toBeDefined();
        expect(style!.name).toBe("国潮科技·易和太微");
        expect(style!.palette).toContain("#C94A44");
        expect(style!.palette).toContain("#C62828");
        expect(style!.prompt).toContain("表现形式：");
        expect(style!.prompt).toContain("色彩光影：");
        expect(style!.prompt).toContain("中国红");
        const prompt = knowledgeStylePrompt("knowledge-guochao-keji");
        expect(prompt?.name).toBe("国潮科技·易和太微");
        expect(prompt?.prompt).toBe(style!.prompt);
    });

    test("每套风格字段完整且不覆盖既有 68 套预设", () => {
        for (const style of KNOWLEDGE_STYLES) {
            expect(style.category).toBe("knowledge");
            expect(style.description.length).toBeGreaterThan(0);
            expect(style.tags.length).toBeGreaterThan(0);
            expect(style.detail.medium).toBeTruthy();
            expect(style.detail.look).toBeTruthy();
            expect(style.prompt.length).toBeGreaterThan(10);
        }
        expect(DRAMA_STYLES.length).toBeGreaterThanOrEqual(68 + KNOWLEDGE_STYLES.length);
        expect(findDramaStyle("live-ceo")).toBeDefined();
        expect(findDramaStyle("knowledge-guochao-keji")?.name).toBe("国潮科技·易和太微");
        expect(filterDramaStyles("knowledge", "").length).toBe(KNOWLEDGE_STYLES.length);
    });
});
