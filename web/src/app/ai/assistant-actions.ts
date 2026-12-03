"use server";

import { aiRequest, type Capabilities } from "@/lib/ai/api";
import {
  checkMessage,
  clip,
  MAX_CONTEXT_BYTES,
  type AssistantEditor,
  type Conversation,
  type ConversationSummary,
  type McpServer,
  type ToolDefinition,
  type ToolResult,
} from "@/lib/ai/assistant";
import { requireAccount } from "@/lib/auth/session";
import { sentence, UNREACHABLE, type FormState } from "@/lib/forms";
import type { Page, Result } from "@/lib/http";

// The editors' assistant panel. The conversation lives in the AI service; the
// panel polls it and runs the editor's tools in the browser, and these actions
// carry each step to the service with the person's token.

const conversationPath = (id: string) => `/conversations/${encodeURIComponent(id)}`;
const editors: AssistantEditor[] = ["design", "video"];

const messages: Record<string, string> = {
  not_configured: "The assistant is not configured on this server",
  conversation_not_found: "This conversation does not exist any more",
  conversation_busy: "Claude is still answering. Wait for the answer, then write again",
  conversation_full: "This conversation is full. Start a new one",
  not_waiting_for_tools: "Claude is not waiting for the editor any more",
  brand_not_found: "This brand does not exist any more",
  forbidden: "Only the brand's owner and editors can use the assistant",
};

function problem(result: Extract<Result<unknown>, { ok: false }>): string {
  if (messages[result.error.code]) return messages[result.error.code];
  if (result.status === 0 || result.status >= 500) return UNREACHABLE;
  return sentence(result.error.message);
}

export type AssistantInfo = {
  configured: boolean;
  model: string | null;
  conversations: ConversationSummary[];
  servers: McpServer[];
};

/** What the panel shows when it opens: whether the assistant works here, the person's earlier conversations about this project and the MCP servers. */
export async function loadAssistant(
  brandId: string,
  editor: AssistantEditor,
  subjectId: string,
): Promise<{ ok: true; info: AssistantInfo } | { ok: false; message: string }> {
  if (!editors.includes(editor)) return { ok: false, message: "Unknown editor" };
  const { token } = await requireAccount();
  const query = new URLSearchParams({ editor, subject_id: subjectId, sort: "-updated_at", per_page: "20" });
  const [caps, list, servers] = await Promise.all([
    aiRequest<Capabilities>("/capabilities", { token }),
    aiRequest<Page<ConversationSummary>>(`/brands/${encodeURIComponent(brandId)}/conversations?${query}`, { token }),
    aiRequest<Page<McpServer>>("/mcp/servers?per_page=100", { token }),
  ]);
  if (!caps.ok) return { ok: false, message: problem(caps) };
  if (!list.ok) return { ok: false, message: problem(list) };
  return {
    ok: true,
    info: {
      configured: caps.data.assistant.configured,
      model: caps.data.assistant.configured ? caps.data.assistant.model : null,
      conversations: list.data.data,
      // The tool list is only for showing; the service offers the tools to Claude itself.
      servers: servers.ok ? servers.data.data : [],
    },
  };
}

export async function getConversation(id: string): Promise<{ ok: true; conversation: Conversation } | { ok: false; message: string; gone?: boolean }> {
  const { token } = await requireAccount();
  const result = await aiRequest<Conversation>(conversationPath(id), { token });
  if (!result.ok) return { ok: false, message: problem(result), gone: result.status === 404 };
  return { ok: true, conversation: result.data };
}

export type SendResult =
  | { ok: true; conversation: Conversation }
  | { ok: false; message: string; field?: string; gone?: boolean };

/**
 * Sends what the person wrote, with the editor's note and tools. Without a
 * conversation it starts one about the open project first.
 */
export async function sendAssistantMessage(input: {
  brandId: string;
  editor: AssistantEditor;
  subjectId: string;
  conversationId: string | null;
  text: string;
  context: string;
  tools: ToolDefinition[];
}): Promise<SendResult> {
  const text = typeof input.text === "string" ? input.text : "";
  const invalid = checkMessage(text);
  if (invalid) return { ok: false, message: invalid, field: "text" };
  if (!editors.includes(input.editor)) return { ok: false, message: "Unknown editor" };
  const { token } = await requireAccount();

  let id = input.conversationId;
  if (!id) {
    const created = await aiRequest<ConversationSummary>(`/brands/${encodeURIComponent(input.brandId)}/conversations`, {
      method: "POST",
      body: { editor: input.editor, subject_id: input.subjectId },
      token,
    });
    if (!created.ok) return { ok: false, message: problem(created) };
    id = created.data.id;
  }

  const sent = await aiRequest(`${conversationPath(id)}/messages`, {
    method: "POST",
    body: { text: text.trim(), context: clip(input.context ?? "", MAX_CONTEXT_BYTES), tools: input.tools ?? [] },
    token,
  });
  if (!sent.ok) {
    if (sent.status === 422 && sent.error.fields?.text) return { ok: false, message: `The message ${sent.error.fields.text}`, field: "text" };
    return { ok: false, message: problem(sent), gone: sent.status === 404 };
  }
  const read = await getConversation(id);
  return read.ok ? read : { ok: false, message: read.message, gone: read.gone };
}

/** Answers the tool calls Claude waits for with what the editor did. */
export async function sendToolResults(id: string, results: ToolResult[]): Promise<{ ok: true } | { ok: false; message: string }> {
  const { token } = await requireAccount();
  const result = await aiRequest(`${conversationPath(id)}/tool-results`, { method: "POST", body: { results }, token });
  return result.ok ? { ok: true } : { ok: false, message: problem(result) };
}

export async function deleteConversation(id: string): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await aiRequest(conversationPath(id), { method: "DELETE", token });
  if (!result.ok && result.status !== 404) return { message: problem(result) };
  return { done: Date.now() };
}
