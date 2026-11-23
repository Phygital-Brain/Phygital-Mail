import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { StrictMode } from "react";
import { ComposePage } from "./ComposePage";

const h = vi.hoisted(() => ({
  closing: undefined as undefined | ((gen: number) => void),
  theme: undefined as undefined | ((t: unknown) => void),
  glow: undefined as undefined | ((g: { x: number; y: number; w: number; h: number }) => void),
  command: undefined as
    | undefined
    | ((c: { action: string; x: number; y: number; id: number }) => void),
}));
vi.mock("@/shared/material", () => ({ material: false, inline: true }));
vi.mock("@/mygo", () => ({
  ComposePage: {
    load: vi.fn(),
    save: vi.fn(),
    closed: vi.fn(),
    latest: vi.fn(),
    setAccount: vi.fn(),
    addAttachments: vi.fn(),
    removeAttachment: vi.fn(),
    send: vi.fn(),
    popupMenu: vi.fn(),
    setModel: vi.fn(),
    titleBar: vi.fn(),
    toast: vi.fn(),
    toastBar: vi.fn(),
    leave: vi.fn(),
    bar: vi.fn(async () => {}),
  },
  events: {
    closing: {
      on: (f: (gen: number) => void) => {
        h.closing = f;
        return () => {};
      },
    },
    theme: {
      on: (f: (t: unknown) => void) => {
        h.theme = f;
        return () => {};
      },
    },
    composeCommand: {
      on: (f: (c: { action: string; x: number; y: number; id: number }) => void) => {
        h.command = f;
        return () => {};
      },
    },
    pageGlow: {
      on: (f: (g: { x: number; y: number; w: number; h: number }) => void) => {
        h.glow = f;
        return () => {};
      },
    },
  },
}));
// Plate has its own tests; here the body is a textarea that, like Plate, reads `initial` at mount
// and takes no input while read-only.
vi.mock("./editor/Editor", async () => {
  const { useImperativeHandle, useState } = await import("react");
  return {
    Editor(p: {
      initial: string;
      readOnly: boolean;
      onChange(html: string): void;
      t(k: string): string;
      attach?: React.ReactNode;
      ref?: React.Ref<{ setValue(html: string): void }>;
    }) {
      const [v, setV] = useState(p.initial);
      useImperativeHandle(p.ref, () => ({ setValue: setV }), []);
      return (
        <div>
          {p.attach}
          <textarea
            aria-label={p.t("compose.body")}
            value={v}
            readOnly={p.readOnly}
            onChange={(e) => {
              if (p.readOnly) return;
              setV(e.target.value);
              p.onChange(e.target.value);
            }}
          />
        </div>
      );
    },
  };
});

import { ComposePage as api, type ComposeState as ComposeStateT } from "@/mygo";

const theme = { mode: "light", light: {}, dark: {}, fontSize: 14, bodyFontSize: 14 };
const state = {
  draftId: 1,
  accounts: [
    { id: 1, email: "me@x.com" },
    { id: 2, email: "work@x.com" },
  ],
  from: 1,
  to: ["a@x.com"],
  cc: [],
  bcc: [],
  replyTo: "",
  subject: "你好",
  body: "正文",
  quote: "> 原文",
  signatureHtml: "<p>-- me</p>",
  attachments: [],
  revision: 7,
  updatedAt: new Date(2026, 9, 10, 9, 5).getTime(),
  theme,
  locale: "zh-Hans",
  fromProgram: false,
  assistant: {
    enabled: false,
    translateOnly: false,
    skills: [],
    languages: [],
    chips: [],
    model: "",
  },
};
const noWarnings = { sent: false, conflict: false, warnings: [], digest: "", blocked: null };

beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(api.load).mockResolvedValue(state);
  vi.mocked(api.save).mockResolvedValue({ revision: 8, conflict: false });
  vi.mocked(api.closed).mockResolvedValue();
  vi.mocked(api.send).mockResolvedValue({ ...noWarnings, sent: true });
  for (const f of [api.titleBar, api.toast, api.toastBar, api.leave])
    vi.mocked(f).mockResolvedValue();
});

const body = () => screen.findByRole("textbox", { name: "正文" });

// Inside the main window (compose.html?inline) the page leaves its background clear, and Escape and
// ⌘[ leave the compose through the host (ComposePage.Leave), which flushes the page first.
test("inline: clear background, Escape and ⌘[ leave", async () => {
  render(<ComposePage />);
  await body();
  expect(screen.getByRole("main")).toHaveClass("bg-transparent");
  fireEvent.keyDown(window, { key: "Escape" });
  expect(api.leave).toHaveBeenCalledTimes(1);
  fireEvent.keyDown(window, { key: "[", metaKey: true });
  expect(api.leave).toHaveBeenCalledTimes(2);
});

// Where the main window says the page sits, the page paints the window's glow behind it, lined up
// with the window's own: the glow from the bottom left corner and the one from the top right.
test("inline: the window's glow behind the page, where the window says it sits", async () => {
  render(<ComposePage />);
  await body();
  expect(screen.getByRole("main").style.backgroundImage).toBe("");
  act(() => h.glow?.({ x: 100, y: 76, w: 1200, h: 800 }));
  const bg = screen.getByRole("main").style.backgroundImage;
  expect(bg).toContain("circle 480px at 1100px -76px");
  expect(bg).toContain("circle 540px at -100px 724px");
});

// The top bar (native, design "Write" v6) holds Send, From, attach, formatting and send later: the
// page tells it their state and does what its buttons ask.
test("inline: the top bar hears the state and its buttons act on the page", async () => {
  render(<ComposePage />);
  await body();
  await waitFor(() => expect(api.bar).toHaveBeenCalled());
  const last = () => vi.mocked(api.bar).mock.calls.at(-1)?.[0];
  expect(last()).toMatchObject({ off: false, formatting: false });
  act(() => h.command?.({ action: "formatting", x: 0, y: 0, id: 0 }));
  await waitFor(() => expect(last()).toMatchObject({ formatting: true }));
  vi.mocked(api.popupMenu).mockResolvedValue("");
  act(() => h.command?.({ action: "send-menu", x: 640, y: -12, id: 0 }));
  await waitFor(() => expect(api.popupMenu).toHaveBeenCalled());
  const [entries, x, y] = vi.mocked(api.popupMenu).mock.calls.at(-1) ?? [];
  expect([x, y]).toEqual([640, -12]);
  expect((entries as { id: string }[]).map((e) => e.id)).toContain("later");
  localStorage.removeItem("compose.formatting");
});

test("inline: an Escape something on the page used, or one under a dialog, stays on the page", async () => {
  render(<ComposePage />);
  const b = await body();
  b.addEventListener("keydown", (e) => e.preventDefault(), { once: true });
  fireEvent.keyDown(b, { key: "Escape" });
  expect(api.leave).not.toHaveBeenCalled();
  const dialog = document.createElement("div");
  dialog.setAttribute("role", "dialog");
  document.body.append(dialog);
  fireEvent.keyDown(window, { key: "Escape" });
  dialog.remove();
  expect(api.leave).not.toHaveBeenCalled();
});
