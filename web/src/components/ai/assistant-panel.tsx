"use client";

import { startTransition, useActionState, useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { CheckIcon, CircleDashedIcon, HistoryIcon, PlusIcon, SendIcon, Trash2Icon, WrenchIcon, XIcon } from "lucide-react";

import {
  deleteConversation,
  getConversation,
  loadAssistant,
  sendAssistantMessage,
  sendToolResults,
  type AssistantInfo,
} from "@/app/ai/assistant-actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { Textarea } from "@/components/ui/textarea";
import {
  callsToRun,
  chatItems,
  checkMessage,
  isAnswering,
  toolLabel,
  toolResult,
  type AssistantEditor,
  type Conversation,
  type ConversationSummary,
  type ToolCall,
  type ToolDefinition,
  type ToolOutcome,
} from "@/lib/ai/assistant";
import { cn } from "@/lib/utils";

type Props = {
  brandId: string;
  editor: AssistantEditor;
  /** The design or video project the editor has open. */
  subjectId: string;
  /** What the editor can do, offered to Claude with every message. */
  tools: ToolDefinition[];
  /** Where the person is in the editor, sent with every message. */
  context: () => string;
  /** Runs one of the editor's tools when Claude calls it. */
  runTool: (call: ToolCall) => Promise<ToolOutcome>;
  /** What the editor is called in the empty state ("this design"). */
  subjectName: string;
  onClose: () => void;
};

const POLL_MS = 1000;

type SendState = { message?: string; text?: string };

/**
 * The assistant in an editor: a chat with Claude about the open project. The
 * conversation lives in the AI service; when Claude calls one of the editor's
 * tools, the panel runs it here and sends back what happened.
 */
export function AssistantPanel({ brandId, editor, subjectId, tools, context, runTool, subjectName, onClose }: Props) {
  const [info, setInfo] = useState<AssistantInfo | null>(null);
  const [loadError, setLoadError] = useState<string>();
  const [conversation, setConversation] = useState<Conversation | null>(null);
  const [opening, setOpening] = useState(false);
  const [working, setWorking] = useState(false);
  const [notice, setNotice] = useState<string>();
  const [draft, setDraft] = useState("");
  const [toolsOpen, setToolsOpen] = useState(false);
  // Turns started from this panel since it opened: only those run the editor's
  // tools, so a call left from an earlier visit never changes the project unasked.
  const [armed, setArmed] = useState<ReadonlySet<string>>(new Set());
  const [retry, setRetry] = useState(0);
  const answered = useRef(new Set<string>());
  const currentId = useRef<string | null>(null);
  const scroller = useRef<HTMLDivElement>(null);
  const form = useRef<HTMLFormElement>(null);
  // The editor's callbacks change with every render; the panel always calls the latest.
  const editorRef = useRef({ runTool, context });
  useEffect(() => {
    editorRef.current = { runTool, context };
  }, [runTool, context]);

  const show = useCallback((next: Conversation | null) => {
    currentId.current = next?.id ?? null;
    setConversation(next);
  }, []);

  const remember = useCallback((summary: ConversationSummary) => {
    setInfo((i) => i && { ...i, conversations: [summary, ...i.conversations.filter((c) => c.id !== summary.id)] });
  }, []);

  const open = useCallback(
    async (id: string) => {
      setOpening(true);
      setNotice(undefined);
      const result = await getConversation(id);
      setOpening(false);
      if (result.ok) show(result.conversation);
      else {
        setNotice(result.message);
        if (result.gone) setInfo((i) => i && { ...i, conversations: i.conversations.filter((c) => c.id !== id) });
      }
    },
    [show],
  );

  // Load once: whether the assistant works here, and the latest conversation about this project.
  useEffect(() => {
    let live = true;
    loadAssistant(brandId, editor, subjectId).then((result) => {
      if (!live) return;
      if (!result.ok) return setLoadError(result.message);
      setInfo(result.info);
      const latest = result.info.conversations[0];
      if (latest) void open(latest.id);
    });
    return () => {
      live = false;
    };
  }, [brandId, editor, subjectId, open]);

  const refresh = useCallback(async (id: string) => {
    const result = await getConversation(id);
    if (currentId.current !== id) return;
    if (result.ok) {
      setRetry(0);
      setConversation(result.conversation);
      remember(result.conversation);
    } else if (result.gone) {
      currentId.current = null;
      setConversation(null);
      setNotice(result.message);
    } else {
      setNotice(result.message);
      // Keep trying: the answer is still on its way.
      setRetry((n) => n + 1);
    }
  }, [remember]);

  const runCalls = useCallback(
    async (id: string, calls: ToolCall[]) => {
      for (const call of calls) answered.current.add(call.id);
      setWorking(true);
      const results = [];
      for (const call of calls) {
        let outcome: ToolOutcome;
        try {
          outcome = await editorRef.current.runTool(call);
        } catch {
          outcome = { content: "The editor could not run this tool.", isError: true };
        }
        results.push(toolResult(call, outcome));
      }
      const sent = await sendToolResults(id, results);
      setWorking(false);
      if (!sent.ok) setNotice(sent.message);
      await refresh(id);
    },
    [refresh],
  );

  // Follow the conversation: poll while Claude answers, run the tools it calls.
  useEffect(() => {
    if (!conversation) return;
    if (isAnswering(conversation.status)) {
      const timer = setTimeout(() => void refresh(conversation.id), retry > 0 ? POLL_MS * 3 : POLL_MS);
      return () => clearTimeout(timer);
    }
    if (!armed.has(conversation.id)) return;
    const calls = callsToRun(conversation, answered.current);
    if (calls.length === 0) return;
    // Run outside the effect's own pass, since running the tools sets state.
    const timer = setTimeout(() => void runCalls(conversation.id, calls), 0);
    return () => clearTimeout(timer);
  }, [conversation, armed, retry, refresh, runCalls]);

  const items = conversation ? chatItems(conversation.messages) : [];

  // Keep the newest line in view.
  useLayoutEffect(() => {
    const element = scroller.current;
    if (element) element.scrollTop = element.scrollHeight;
  }, [items.length, working, conversation?.status]);

  const [sendState, send, sending] = useActionState(async (_prev: SendState, data: FormData): Promise<SendState> => {
    const text = String(data.get("text") ?? "");
    const invalid = checkMessage(text);
    if (invalid) return { message: invalid, text };
    setNotice(undefined);
    const result = await sendAssistantMessage({
      brandId,
      editor,
      subjectId,
      conversationId: currentId.current,
      text,
      context: editorRef.current.context(),
      tools,
    });
    if (!result.ok) {
      if (result.gone) show(null);
      return { message: result.message, text };
    }
    const id = result.conversation.id;
    setArmed((ids) => new Set(ids).add(id));
    setRetry(0);
    show(result.conversation);
    remember(result.conversation);
    setDraft("");
    return {};
  }, {});

  const busy = sending || working || (conversation !== null && isAnswering(conversation.status));
  const stale =
    conversation?.status === "waiting" && !armed.has(conversation.id) && conversation.pending_tool_calls.length > 0;

  const remove = async () => {
    const id = conversation?.id;
    if (!id) return {};
    const result = await deleteConversation(id);
    if (!result.message) {
      show(null);
      setInfo((i) => i && { ...i, conversations: i.conversations.filter((c) => c.id !== id) });
    }
    return result;
  };

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex h-12 shrink-0 items-center gap-1 border-b pr-2 pl-4">
        <h2 className="min-w-0 flex-1 truncate text-sm font-medium" title={conversation?.title}>
          {conversation?.title || "Assistant"}
        </h2>
        <Button variant="ghost" size="icon-sm" aria-label="Tools the assistant can use" title="Tools" onClick={() => setToolsOpen(true)}>
          <WrenchIcon />
        </Button>
        {info && info.conversations.length > 0 && (
          <DropdownMenu>
            <DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" aria-label="Earlier conversations" title="Earlier conversations" />}>
              <HistoryIcon />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-64">
              <DropdownMenuGroup>
                <DropdownMenuLabel>Conversations about {subjectName}</DropdownMenuLabel>
                {info.conversations.map((c) => (
                  <DropdownMenuItem key={c.id} onClick={() => void open(c.id)} className="flex flex-col items-start gap-0">
                    <span className="w-full truncate">{c.title || "Untitled"}</span>
                    <span className="text-xs text-muted-foreground tabular-nums">{new Date(c.updated_at).toLocaleString()}</span>
                  </DropdownMenuItem>
                ))}
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>
        )}
        {info?.configured && (
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="New conversation"
            title="New conversation"
            disabled={conversation === null}
            onClick={() => {
              show(null);
              setNotice(undefined);
            }}
          >
            <PlusIcon />
          </Button>
        )}
        {conversation && (
          <ConfirmButton
            variant="ghost"
            size="icon-sm"
            label="Delete this conversation"
            title="Delete this conversation"
            description="The messages are deleted for good. The changes Claude made stay in the editor."
            confirm="Delete"
            action={remove}
          >
            <Trash2Icon />
          </ConfirmButton>
        )}
        <Button variant="ghost" size="icon-sm" aria-label="Close the assistant" title="Close" onClick={onClose}>
          <XIcon />
        </Button>
      </div>

      <div ref={scroller} className="min-h-0 flex-1 overflow-y-auto px-4 py-4" aria-live="polite">
        {loadError ? (
          <p role="alert" className="text-sm text-destructive">
            {loadError}
          </p>
        ) : !info || opening ? (
          <div className="flex flex-col gap-3" aria-hidden="true">
            <Skeleton className="h-4 w-3/4" />
            <Skeleton className="h-4 w-1/2" />
          </div>
        ) : !info.configured && !conversation ? (
          <p className="text-sm text-muted-foreground">
            The assistant is not configured on this server. It needs a Claude API key in the AI service&apos;s settings.
          </p>
        ) : items.length === 0 ? (
          <div className="flex flex-col gap-2 text-sm text-muted-foreground">
            <p>Ask Claude to change {subjectName}. It reads the project and works through the editor&apos;s own actions.</p>
            <p>Each change it makes can be undone like your own.</p>
          </div>
        ) : (
          <ol className="flex flex-col gap-4">
            {items.map((item) =>
              item.kind === "tool" ? (
                <li key={item.id} className="flex items-center gap-2 text-xs text-muted-foreground">
                  {item.state === "done" ? (
                    <CheckIcon className="size-3.5" aria-hidden="true" />
                  ) : item.state === "failed" ? (
                    <XIcon className="size-3.5 text-destructive" aria-hidden="true" />
                  ) : (
                    <CircleDashedIcon className="size-3.5" aria-hidden="true" />
                  )}
                  <span>
                    {item.label}
                    <span className="sr-only">{item.state === "done" ? ", done" : item.state === "failed" ? ", failed" : ", waiting"}</span>
                  </span>
                </li>
              ) : (
                <li key={item.id} className="flex flex-col gap-1">
                  <span className="text-xs font-medium text-muted-foreground">{item.kind === "person" ? "You" : "Claude"}</span>
                  <p className="text-sm break-words whitespace-pre-wrap">{item.text}</p>
                </li>
              ),
            )}
          </ol>
        )}

        {conversation && (
          <div className="mt-4 flex flex-col gap-2 text-sm">
            {working ? (
              <p className="text-muted-foreground">Working in the editor</p>
            ) : isAnswering(conversation.status) ? (
              <p className="text-muted-foreground">Claude is answering</p>
            ) : null}
            {stale && (
              <p className="text-muted-foreground">
                Claude was waiting for the editor when this conversation was last open. Write again to go on.
              </p>
            )}
            {conversation.error && !isAnswering(conversation.status) && (
              <p role="alert" className="text-destructive">
                {conversation.error}
              </p>
            )}
          </div>
        )}
        {notice && (
          <p role="alert" className="mt-4 text-sm text-destructive">
            {notice}
          </p>
        )}
      </div>

      {info?.configured && (
        <form
          ref={form}
          // Sent by hand so a failed message stays in the box instead of the form resetting.
          onSubmit={(e) => {
            e.preventDefault();
            const data = new FormData(e.currentTarget);
            startTransition(() => send(data));
          }}
          className="flex shrink-0 flex-col gap-2 border-t p-4">
          <label htmlFor="assistant-text" className="sr-only">
            Message to Claude
          </label>
          <div className="flex items-end gap-2">
            <Textarea
              id="assistant-text"
              name="text"
              rows={2}
              maxLength={8000}
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
                  e.preventDefault();
                  if (!busy) form.current?.requestSubmit();
                }
              }}
              placeholder="Make the headline bigger and use the brand's blue"
              aria-invalid={Boolean(sendState.message) || undefined}
              aria-describedby={sendState.message ? "assistant-error" : undefined}
              className="max-h-40 min-h-9 resize-none"
            />
            <Button type="submit" size="icon" aria-label="Send" title="Send (Enter)" disabled={busy}>
              <SendIcon />
            </Button>
          </div>
          {sendState.message && (
            <p id="assistant-error" role="alert" className="text-sm text-destructive">
              {sendState.message}
            </p>
          )}
        </form>
      )}

      <Dialog open={toolsOpen} onOpenChange={setToolsOpen}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>Tools the assistant can use</DialogTitle>
            <DialogDescription>Claude acts only through these. Changes in the editor can be undone.</DialogDescription>
          </DialogHeader>
          <div className="flex max-h-[60vh] flex-col gap-4 overflow-y-auto">
            <section className="flex flex-col gap-2">
              <h3 className="text-sm font-medium">The editor</h3>
              <ul className="flex flex-col gap-1 text-sm text-muted-foreground">
                {tools.map((t) => (
                  <li key={t.name}>{toolLabel(t.name)}</li>
                ))}
              </ul>
            </section>
            <Separator />
            <section className="flex flex-col gap-2">
              <h3 className="text-sm font-medium">MCP servers</h3>
              {!info || info.servers.length === 0 ? (
                <p className="text-sm text-muted-foreground">No MCP servers are configured on this server.</p>
              ) : (
                <ul className="flex flex-col gap-3">
                  {info.servers.map((server) => (
                    <li key={server.name} className="flex flex-col gap-1 text-sm">
                      <span className="font-medium">
                        {server.name}
                        <span className={cn("ml-2 font-normal", server.status === "connected" ? "text-muted-foreground" : "text-destructive")}>
                          {server.status === "connected" ? "Connected" : `Unavailable: ${server.error ?? "not reached"}`}
                        </span>
                      </span>
                      {server.tools.length > 0 && (
                        <ul className="flex flex-col gap-0.5 text-muted-foreground">
                          {server.tools.map((t) => (
                            <li key={t.full_name} title={t.description}>
                              {toolLabel(t.name)}
                            </li>
                          ))}
                        </ul>
                      )}
                    </li>
                  ))}
                </ul>
              )}
            </section>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
