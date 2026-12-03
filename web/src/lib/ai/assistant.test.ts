import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  callsToRun,
  chatItems,
  checkMessage,
  clip,
  isAnswering,
  MAX_RESULT_BYTES,
  toolLabel,
  toolResult,
  type ConversationMessage,
} from "./assistant.ts";

const message = (seq: number, role: "user" | "assistant", kind: ConversationMessage["kind"], parts: ConversationMessage["parts"]) => ({
  id: `m${seq}`,
  seq,
  role,
  kind,
  parts,
  stop_reason: null,
  created_at: "2026-12-03T10:00:00Z",
});

describe("checkMessage", () => {
  const cases: [string, string, string | null][] = [
    ["blank", "   \n ", "Write a message"],
    ["text", "Make the title bigger", null],
    ["at the limit", "a".repeat(8000), null],
    ["too long", "a".repeat(8001), "A message can be at most 8000 characters"],
  ];
  for (const [name, text, want] of cases) it(name, () => assert.equal(checkMessage(text), want));
});

describe("clip", () => {
  it("keeps short text", () => assert.equal(clip("hello", 10), "hello"));
  it("cuts on a character, not inside one", () => {
    const out = clip("ééééééééé", 12, "…");
    assert.ok(new TextEncoder().encode(out).length <= 12);
    assert.equal(out, "éééé…");
  });
});

describe("toolResult", () => {
  const call = { id: "toolu_1", name: "get_design", input: {} };
  it("passes content and error through", () => {
    assert.deepEqual(toolResult(call, { content: "Failed.", isError: true }), { tool_use_id: "toolu_1", content: "Failed.", is_error: true });
  });
  it("never sends a blank result", () => {
    assert.equal(toolResult(call, { content: " ", isError: false }).content, "Done.");
    assert.equal(toolResult(call, { content: "", isError: true }).content, "The tool failed.");
  });
  it("cuts a large result to the service's limit", () => {
    const out = toolResult(call, { content: "x".repeat(MAX_RESULT_BYTES * 2), isError: false });
    assert.ok(new TextEncoder().encode(out.content).length <= MAX_RESULT_BYTES);
  });
});

describe("toolLabel", () => {
  const cases: [string, string][] = [
    ["add_shape", "Add shape"],
    ["get_design", "Get design"],
    ["mcp__docs__search_pages", "Search pages (docs)"],
    ["mcp__stock-photos__find", "Find (stock-photos)"],
  ];
  for (const [name, want] of cases) it(name, () => assert.equal(toolLabel(name), want));
});

describe("chatItems", () => {
  const messages: ConversationMessage[] = [
    message(1, "user", "text", [{ type: "text", text: "Add a title" }]),
    message(2, "assistant", "reply", [
      { type: "text", text: "Reading the design first." },
      { type: "tool_use", id: "t1", name: "get_design", input: {} },
      { type: "tool_use", id: "t2", name: "mcp__docs__search", input: {} },
    ]),
    message(3, "user", "tool_results", [
      { type: "tool_result", tool_use_id: "t1", text: "{}" },
      { type: "tool_result", tool_use_id: "t2", text: "No", is_error: true },
    ]),
    message(4, "assistant", "reply", [
      { type: "text", text: "  " },
      { type: "tool_use", id: "t3", name: "add_text", input: {} },
    ]),
  ];

  it("shows the person, Claude and each tool with how it went, and hides results and blank text", () => {
    assert.deepEqual(
      chatItems(messages).map((i) => (i.kind === "tool" ? `${i.label}: ${i.state}` : `${i.kind}: ${i.text}`)),
      [
        "person: Add a title",
        "claude: Reading the design first.",
        "Get design: done",
        "Search (docs): failed",
        "Add text: pending",
      ],
    );
  });

  it("gives every line a stable key", () => {
    const ids = chatItems(messages).map((i) => i.id);
    assert.equal(new Set(ids).size, ids.length);
  });
});

describe("callsToRun", () => {
  const pending = [
    { id: "a", name: "get_design", input: {} },
    { id: "b", name: "add_text", input: {} },
  ];
  const cases: [string, "idle" | "running" | "waiting" | "failed", string[], string[]][] = [
    ["waiting, none answered", "waiting", [], ["a", "b"]],
    ["waiting, one answered", "waiting", ["a"], ["b"]],
    ["waiting, all answered", "waiting", ["a", "b"], []],
    ["running", "running", [], []],
    ["idle", "idle", [], []],
  ];
  for (const [name, status, answered, want] of cases) {
    it(name, () => {
      assert.deepEqual(
        callsToRun({ status, pending_tool_calls: pending }, new Set(answered)).map((c) => c.id),
        want,
      );
    });
  }
});

describe("isAnswering", () => {
  it("only while running", () => {
    assert.equal(isAnswering("running"), true);
    assert.equal(isAnswering("waiting"), false);
    assert.equal(isAnswering("failed"), false);
  });
});
