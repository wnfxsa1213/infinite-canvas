export type ModelChannelProtocol = "openai" | "gemini" | "grok2api" | "metaso" | "apimart" | "kie" | "mimo";

export const modelChannelDefaultBaseUrls: Record<ModelChannelProtocol, string> = {
    openai: "https://api.openai.com",
    gemini: "https://generativelanguage.googleapis.com",
    grok2api: "",
    metaso: "https://metaso.cn/api/minimax",
    apimart: "https://api.apimart.ai/v1",
    kie: "https://api.kie.ai/api/v1",
    mimo: "https://api.xiaomimimo.com",
};

export const modelChannelApiKeyUrls: Partial<Record<ModelChannelProtocol, string>> = {
    // 联盟推广链接暂时关闭；后续接入广告时取消对应行注释。
    // metaso: "https://metaso.cn/minimax-h3/?s=tt",
    // apimart: "https://apimart.ai/register?aff=fWMrEv",
    // mimo: "https://platform.xiaomimimo.com/?ref=JFZQR2",
};
