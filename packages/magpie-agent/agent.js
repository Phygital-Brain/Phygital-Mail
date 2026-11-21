// The Phygital Mail agent for magpie (https://usemagpie.ai/docs/plugins#agents).
// magpie writes these files and restores them when the user disconnects;
// Phygital Mail mirrors them as read-only settings (ADR 0041 in the Phygital Mail repo).
// One path on every system: this file runs in moejs and cannot tell them apart.
// Phygital Mail creates the folder when it starts, which is how magpie finds it installed.
const dir = "~/.phygital-mail/external"

export const agent = {
  id: "phygital-mail",
  name: "Phygital Mail",
  bin: "phygital-mail",
  dir,
  config: `${dir}/models.json`,
  model: "magpie.defaultModel", // the default model Phygital Mail reads while connected
  ua: ["phygital-mail"],
  notice: "Phygital Mail picks this up within a few seconds.",
  library: {
    instructions: `${dir}/AGENTS.md`,
    mcp: `${dir}/mcp.json`,
    mcpFormat: "claude",
    skills: `${dir}/skills`,
  },
}

// connect is the service Phygital Mail adds: the gateway's address, this agent's own
// key, and magpie's models in Phygital Mail's words: generate models (magpie's
// models) and judge models (magpie's decisionModels), each as magpie describes
// it; Phygital Mail takes what it uses. Key by key, not one object: magpie tells it
// is connected by the key holding its key, and the default model's key sits
// beside them. magpie calls it again when the models change.
export function connect({ gateway, model, models, decisionModels }) {
  if (!gateway?.v1 || !gateway?.key) throw new Error("magpie gave no gateway address or key")
  const list = [...(models ?? [])]
  if (model?.id && !list.some((m) => m.id === model.id)) list.push(model) // the chosen one is always offered
  return {
    "magpie.by": "magpie",
    "magpie.baseURL": gateway.v1,
    "magpie.apiKey": gateway.key,
    "magpie.kind": "openai",
    "magpie.generateModels": list,
    "magpie.judgeModels": decisionModels ?? [], // magpie 0.1.4170 on
  }
}
