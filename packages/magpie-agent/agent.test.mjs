import { expect, test } from "bun:test"
import { agent, connect } from "./agent.js"

const gateway = { url: "http://127.0.0.1:3425", v1: "http://127.0.0.1:3425/v1", key: "magpie-phygital-mail" }
const haiku = { id: "group/claude-haiku-5-5", name: "Claude Haiku 5.5", context: 1000000, efforts: ["low", "high"] }
const cheap = { id: "group/cheap-first", name: "Cheap", context: 1048576 }

test("says where Phygital Mail reads magpie's settings", () => {
  expect(agent).toMatchObject({ id: "phygital-mail", dir: "~/.phygital-mail/external", config: "~/.phygital-mail/external/models.json", model: "magpie.defaultModel" })
  expect(agent.library).toEqual({
    instructions: "~/.phygital-mail/external/AGENTS.md",
    mcp: "~/.phygital-mail/external/mcp.json",
    mcpFormat: "claude",
    skills: "~/.phygital-mail/external/skills",
  })
})

test("shows Phygital Mail's own icon, as the package gives it", async () => {
  const pkg = await Bun.file(new URL("./package.json", import.meta.url)).json()
  expect(agent.icon).toBe("https://phygital-mail.example/icon.png")
  expect(pkg.magpie.icon).toBe(agent.icon)
})

const jev = { id: "typesafe/jev-latest", name: "jev-latest", provider: "typesafe", endpoints: ["/v1/systemone", "/v1/decisions"] }

test("writes the service key by key, with magpie's generate and judge models as it describes them", () => {
  const out = connect({ gateway, model: cheap, models: [haiku, cheap], decisionModels: [jev], agent: { id: "phygital-mail" } })
  expect(out).toEqual({
    "magpie.by": "magpie",
    "magpie.baseURL": "http://127.0.0.1:3425/v1",
    "magpie.apiKey": "magpie-phygital-mail", // a key of its own: magpie reads it to tell Phygital Mail is connected
    "magpie.kind": "openai",
    "magpie.generateModels": [haiku, cheap],
    "magpie.judgeModels": [jev],
  })
})

test("writes no judge models before magpie gives any", () => {
  expect(connect({ gateway, models: [haiku] })["magpie.judgeModels"]).toEqual([])
})

test("offers the chosen model even when the list leaves it out", () => {
  const out = connect({ gateway, model: cheap, models: [haiku] })
  expect(out["magpie.generateModels"].map((m) => m.id)).toEqual([haiku.id, cheap.id])
})

test("writes nothing without a gateway", () => {
  expect(() => connect({ gateway: { v1: "" }, models: [] })).toThrow()
})
