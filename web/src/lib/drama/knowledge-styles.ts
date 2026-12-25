import { formatDramaStylePrompt } from "./style-composition";

// 知识科普风格组：面向传统/国学/科普类知识视频的视觉风格，作为既有 68 套风格的追加组，不改动既有预设。
// 「国潮科技·易和太微」取色：中国红 #C94A44 / #C62828 + 宣纸米白 + 鎏金点缀（国潮 × 科技 × 可信）。

export type KnowledgeStyle = {
    id: string;
    name: string;
    category: "knowledge";
    hot?: boolean;
    tags: string[];
    description: string;
    palette: [string, string, string];
    prompt: string;
    detail: { medium: string; world: string; look: string; wardrobe: string; forbid: string };
};

type KnowledgeSpec = Omit<KnowledgeStyle, "prompt" | "category">;

const SPECS: KnowledgeSpec[] = [
    {
        id: "knowledge-guochao-keji",
        name: "国潮科技·易和太微",
        hot: true,
        tags: ["国潮", "科技", "知识视频", "传统文化"],
        description: "国潮 × 科技 × 可信：中国红与宣纸米白为底，鎏金点缀，适合国学与传统文化知识视频。",
        palette: ["#C94A44", "#C62828", "#E8C170"],
        detail: {
            medium: "国潮科技知识视频质感，宣纸米白底配中国红（#C94A44 / #C62828）与鎏金点缀，干净的信息可视化排版与细腻粒子光效",
            world: "新中式知识演播空间：宣纸纹理、印章与罗盘纹样、古籍版式与现代信息卡片结合",
            look: "中国红主色、宣纸米白大面积留白、鎏金线条点缀，柔和暖光与克制阴影，画面可信不浮夸",
            wardrobe: "不出现人物或仅出现简洁中式服饰剪影，避免夸张特效",
            forbid: "赛博霓虹、低饱和冷灰、卡通贴纸感、杂乱水印",
        },
    },
    {
        id: "knowledge-ink",
        name: "水墨意境",
        tags: ["水墨", "国风", "写意"],
        description: "水墨渲染与留白，适合经典释义与哲思类内容。",
        palette: ["#1f2937", "#9ca3af", "#f5f0e6"],
        detail: {
            medium: "中国水墨画风格，墨色浓淡渲染、宣纸纹理与大面积留白",
            world: "山水、竹石、亭台、书斋等写意场景",
            look: "黑白灰墨色为主，局部淡朱砂或花青点缀，层次以墨韵与飞白表现",
            wardrobe: "古风素雅服饰或剪影",
            forbid: "高饱和彩色、写实照片质感、现代霓虹",
        },
    },
    {
        id: "knowledge-qinglv",
        name: "青绿山水",
        tags: ["青绿", "山水", "国风"],
        description: "石青石绿重彩，适合山河地理、节气与传统文化题材。",
        palette: ["#0f766e", "#5eead4", "#fef3c7"],
        detail: {
            medium: "中国青绿山水画风格，石青石绿重彩与工整勾勒",
            world: "青绿群山、云海、溪流、古建与田野",
            look: "石青石绿主色配金色勾勒，明净通透，散点透视",
            wardrobe: "宽袍广袖或劳作装束，随题材而定",
            forbid: "现代霓虹、照片质感、杂乱涂鸦",
        },
    },
    {
        id: "knowledge-gongbi",
        name: "工笔重彩",
        tags: ["工笔", "重彩", "人物"],
        description: "细线工笔与重彩设色，适合器物、礼仪与人物故事。",
        palette: ["#b45309", "#f59e0b", "#fef3c7"],
        detail: {
            medium: "中国工笔重彩画风格，细线勾勒、层层晕染、矿物颜料质感",
            world: "宫廷、书斋、庭院、器物陈列",
            look: "朱砂、石青、石绿、泥金重彩设色，画面精致繁复而有秩序",
            wardrobe: "考究的历代服饰与发饰",
            forbid: "粗笔涂鸦、现代照片质感、过曝高光",
        },
    },
    {
        id: "knowledge-xuanzhi",
        name: "宣纸手绘",
        tags: ["手绘", "宣纸", "温暖"],
        description: "宣纸质感手绘插画，亲切易懂，适合科普与民俗。",
        palette: ["#f5e6c8", "#b08968", "#3d405b"],
        detail: {
            medium: "宣纸质感手绘插画风格，纸纹与柔和笔触清晰可见",
            world: "书桌、街巷、田野、节气生活场景",
            look: "米白宣纸底色，暖棕与墨蓝线条，色彩温和克制",
            wardrobe: "生活化服饰，造型简洁",
            forbid: "3D 渲染感、霓虹渐变、照片拼贴",
        },
    },
    {
        id: "knowledge-guji",
        name: "古籍版式",
        tags: ["古籍", "版式", "文字"],
        description: "竖排线装古籍版式与朱印，适合原文引读与字词考据。",
        palette: ["#e7d7b1", "#7c2d12", "#1c1917"],
        detail: {
            medium: "线装古籍版式视觉，竖排繁体字、朱丝栏、鱼尾与朱印元素",
            world: "书案、书架、线装书页与笔墨纸砚",
            look: "泛黄纸色配墨黑文字与朱红印章，低饱和、静谧",
            wardrobe: "不出现人物或素色长衫",
            forbid: "现代 UI 控件、荧光色、杂乱贴纸",
        },
    },
    {
        id: "knowledge-infographic",
        name: "知识信息图",
        tags: ["信息图", "科普", "图表"],
        description: "清晰的信息图与图表排版，适合原理拆解与数据科普。",
        palette: ["#0f172a", "#38bdf8", "#f8fafc"],
        detail: {
            medium: "现代知识信息图风格，清晰的图标、流程图、对比表与标注线",
            world: "干净的浅色背景与网格系统，图表卡片分层排布",
            look: "深蓝与亮蓝主色、浅灰留白，重点用暖色标注，字号层级明确",
            wardrobe: "不出现人物或简化扁平人物图标",
            forbid: "花哨特效、低对比度文字、杂乱装饰",
        },
    },
    {
        id: "knowledge-card",
        name: "知识卡片",
        tags: ["卡片", "要点", "短视频"],
        description: "竖屏知识卡片与大字要点，适合口播要点与金句字幕。",
        palette: ["#fef3c7", "#b45309", "#111827"],
        detail: {
            medium: "竖屏知识卡片视觉，大字要点、编号条目与色块分区",
            world: "纯色或浅纹理背景，卡片式信息模块",
            look: "暖米色底配深墨文字与琥珀色强调块，留白充足、易读",
            wardrobe: "不出现人物",
            forbid: "小字堆叠、渐变光斑、花哨边框",
        },
    },
    {
        id: "knowledge-screen-recording",
        name: "真实录屏风",
        tags: ["录屏", "演示", "教程"],
        description: "真实页面录屏与操作演示为主，配简洁标注与高亮圈注。",
        palette: ["#111827", "#22d3ee", "#f9fafb"],
        detail: {
            medium: "真实软件界面录屏与操作演示质感，保留真实 UI 细节",
            world: "浏览器或移动端真实页面、操作光标与步骤标注",
            look: "界面原色为主，使用高亮圈注、放大镜与步骤编号强调关键操作",
            wardrobe: "不出现人物或仅出现手部操作",
            forbid: "伪造 UI、夸张特效、失真文字",
        },
    },
];

function compile(spec: KnowledgeSpec): KnowledgeStyle {
    return { ...spec, category: "knowledge", prompt: formatDramaStylePrompt(spec.detail) };
}

export const KNOWLEDGE_STYLES: KnowledgeStyle[] = SPECS.map(compile);

export const KNOWLEDGE_STYLE_GROUP = {
    key: "knowledge" as const,
    label: "知识科普",
};

export function findKnowledgeStyle(id: string): KnowledgeStyle | undefined {
    return KNOWLEDGE_STYLES.find((style) => style.id === id);
}

/** 题材默认风格提示词：新建作品选题材且未单独选风格时使用。 */
export function knowledgeStylePrompt(styleId: string): { id: string; name: string; prompt: string } | undefined {
    const style = findKnowledgeStyle(styleId);
    return style ? { id: style.id, name: style.name, prompt: style.prompt } : undefined;
}
