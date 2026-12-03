// The assistant's conversations as the AI service shows them, and the rules the
// editors' assistant panel follows. No Next.js imports, so the tests can run it
// with node.

export type AssistantEditor = "design" | "video";

export type ConversationStatus = "idle" | "running" | "waiting" | "failed";

export type Part =
  | { type: "text"; text: string }
  | { type: "tool_use"; id: string; name: string; input?: unknown }
  | { type: "tool_result"; tool_use_id: string; text?: string; is_error?: boolean };

export type ConversationMessage = {
  id: string;
  seq: number;
  role: "user" | "assistant";
  /** `text` is the person, `tool_results` the tools' answers, `reply` Claude. */
  kind: "text" | "tool_results" | "reply";
  parts: Part[];
  stop_reason: string | null;
  created_at: string;
};

export type ToolCall = { id: string; name: string; input: unknown };

export type ConversationSummary = {
  id: string;
  brand_id: string;
  title: string;
  editor: AssistantEditor | null;
  subject_id: string | null;
  status: ConversationStatus;
  /** Why the last turn failed, in words for the person. */
  error: string | null;
  message_count: number;
  created_at: string;
  updated_at: string;
};

export type Conversation = ConversationSummary & {
  messages: ConversationMessage[];
  pending_tool_calls: ToolCall[];
};

/** A tool the editor offers Claude, in the Messages API shape. */
export type ToolDefinition = {
  name: string;
  description: string;
  input_schema: { type: "object"; properties?: Record<string, unknown>; required?: string[] } & Record<string, unknown>;
};

export type ToolResult = { tool_use_id: string; content: string; is_error: boolean };

/** What an editor's tool did, for the conversation. */
export type ToolOutcome = { content: string; isError: boolean };

export type McpServer = {
  name: string;
  status: "connected" | "unavailable";
  error: string | null;
  skipped_tools: number;
  checked_at: string | null;
  tools: { name: string; full_name: string; description: string }[];
};

export const MAX_MESSAGE_LENGTH = 8000;
export const MAX_CONTEXT_BYTES = 32 * 1024;
export const MAX_RESULT_BYTES = 100 * 1024;

/** Checks what the person typed. Null when it can be sent. */
export function checkMessage(text: string): string | null {
  if (!text.trim()) return "Write a message";
  if (text.length > MAX_MESSAGE_LENGTH) return `A message can be at most ${MAX_MESSAGE_LENGTH} characters`;
  return null;
}

const encoder = new TextEncoder();

/** Cuts text to a number of UTF-8 bytes without splitting a character. */
export function clip(text: string, maxBytes: number, marker = "\n[cut here]"): string {
  if (encoder.encode(text).length <= maxBytes) return text;
  const budget = maxBytes - encoder.encode(marker).length;
  let out = "";
  let used = 0;
  for (const ch of text) {
    const size = encoder.encode(ch).length;
    if (used + size > budget) break;
    out += ch;
    used += size;
  }
  return out + marker;
}

/** A tool result the service accepts: never blank, at most 100 KB. */
export function toolResult(call: ToolCall, outcome: ToolOutcome): ToolResult {
  const content = outcome.content.trim() ? outcome.content : outcome.isError ? "The tool failed." : "Done.";
  return { tool_use_id: call.id, content: clip(content, MAX_RESULT_BYTES), is_error: outcome.isError };
}

/** Whether Claude is still at work on the conversation, so the panel keeps polling it. */
export function isAnswering(status: ConversationStatus) {
  return status === "running";
}

/** "add_shape" reads "Add shape"; an MCP tool reads "search (docs)". */
export function toolLabel(name: string): string {
  const mcp = /^mcp__([a-z0-9-]+)__(.+)$/.exec(name);
  const base = (mcp ? mcp[2] : name).replace(/[_-]+/g, " ").trim();
  const label = base.charAt(0).toUpperCase() + base.slice(1);
  return mcp ? `${label} (${mcp[1]})` : label;
}

/** One line of the chat as the panel shows it. */
export type ChatItem =
  | { kind: "person"; id: string; text: string }
  | { kind: "claude"; id: string; text: string }
  | { kind: "tool"; id: string; label: string; state: "pending" | "done" | "failed" };

/**
 * Turns the stored messages into the lines of the chat: what the person wrote,
 * what Claude wrote, and one line per tool Claude used with how it went. The
 * tool results themselves are not shown.
 */
export function chatItems(messages: ConversationMessage[]): ChatItem[] {
  const results = new Map<string, boolean>();
  for (const message of messages) {
    for (const part of message.parts) {
      if (part.type === "tool_result") results.set(part.tool_use_id, Boolean(part.is_error));
    }
  }
  const items: ChatItem[] = [];
  for (const message of messages) {
    if (message.kind === "tool_results") continue;
    message.parts.forEach((part, i) => {
      const id = `${message.id}:${i}`;
      if (part.type === "text") {
        if (!part.text.trim()) return;
        items.push({ kind: message.role === "user" ? "person" : "claude", id, text: part.text.trim() });
      } else if (part.type === "tool_use") {
        const failed = results.get(part.id);
        items.push({
          kind: "tool",
          id,
          label: toolLabel(part.name),
          state: failed === undefined ? "pending" : failed ? "failed" : "done",
        });
      }
    });
  }
  return items;
}

/** The tool calls the panel should run now: the pending ones it has not answered yet. */
export function callsToRun(conversation: Pick<Conversation, "status" | "pending_tool_calls">, answered: ReadonlySet<string>) {
  if (conversation.status !== "waiting") return [];
  return conversation.pending_tool_calls.filter((call) => !answered.has(call.id));
}
