"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  ArrowLeftIcon,
  CombineIcon,
  HistoryIcon,
  KeyboardIcon,
  PauseIcon,
  PlayIcon,
  PlusIcon,
  Redo2Icon,
  ScissorsIcon,
  SkipBackIcon,
  SparklesIcon,
  Trash2Icon,
  TypeIcon,
  Undo2Icon,
  ZoomInIcon,
  ZoomOutIcon,
} from "lucide-react";

import { listMedia, saveProject, type SaveResult } from "@/app/video/actions";
import { startExport } from "@/app/video/export-actions";
import { AssistantPanel } from "@/components/ai/assistant-panel";
import { BrandLogo } from "@/components/brands/brand-logo";
import { Button, buttonVariants } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import type { ToolCall, ToolOutcome } from "@/lib/ai/assistant";
import type { BrandColor } from "@/lib/brands/api";
import type { Media } from "@/lib/video/api";
import { runVideoTool, videoContext, videoTools } from "@/lib/video/assistant-tools";
import {
  addClip,
  addText,
  addTrack,
  cutItems,
  DEFAULT_ZOOM,
  duration,
  edges,
  findItem,
  formatTime,
  joinItems,
  joinPair,
  missingClips,
  moveItem,
  readTimeline,
  removeItems,
  removeTrack,
  renameTrack,
  setTrackFlag,
  transitionRoom,
  trimItem,
  updateClip,
  updateText,
  zoomStep,
  ZOOM_LEVELS,
  type ClipChange,
  type TextChange,
  type Timeline,
  type TrackKind,
} from "@/lib/video/timeline";
import { exportsPath } from "@/lib/video/exports";
import type { Frame } from "@/lib/video/projects";
import { cn } from "@/lib/utils";

import { ClipPanel } from "./clip-panel";
import { FrameSettings } from "./frame-settings";
import { useHistory } from "./history";
import { MediaPanel } from "./media-panel";
import { MissingClips } from "./missing-clips";
import { Preview, type TextMove } from "./preview";
import { Shortcuts } from "./shortcuts";
import { TextPanel, type LiveEdit } from "./text-panel";
import { TimelineView, type Gesture } from "./timeline-view";
import type { TrackChange } from "./track-header";

type Props = {
  brand: { id: string; name: string; has_logo: boolean; updated_at: string; colors: BrandColor[] };
  project: { id: string; name: string; width: number; height: number; fps: number; version: number; document: unknown };
  media: Media[] | null;
  readOnly: boolean;
};

type SaveState = { status: "saved" | "saving" | "unsaved" | "error"; message?: string; blocked?: boolean };

const SAVE_DELAY = 800;
// How close, in pixels, an edge has to come to another edge or the playhead to snap to it.
const SNAP_PIXELS = 8;

export function VideoEditor({ brand, project, media: initialMedia, readOnly }: Props) {
  const initial = useMemo(() => readTimeline(project.document), [project.document]);
  const history = useHistory<Timeline>(initial);
  const timeline = history.value;
  const [media, setMedia] = useState(initialMedia);
  const [name, setName] = useState(project.name);
  const [selectedId, setSelected] = useState<string | null>(null);
  const [time, setTime] = useState(0);
  const [playing, setPlaying] = useState(false);
  const [notice, setNotice] = useState("");
  const [save, setSave] = useState<SaveState>({ status: "saved" });
  const [scale, setScale] = useState(DEFAULT_ZOOM);
  const [frameSize, setFrame] = useState<Frame>({ width: project.width, height: project.height, fps: project.fps });
  const [assistant, setAssistant] = useState(false);
  // Mounted on first open and then only hidden, so a turn goes on while the panel is closed.
  const [assistantMounted, setAssistantMounted] = useState(false);

  const total = duration(timeline);
  // Undo can take the selected item away.
  const selectedItem = selectedId ? findItem(timeline, selectedId) : null;
  const selected = selectedItem ? selectedId : null;
  const names = useMemo(() => new Map((media ?? []).map((m) => [m.id, m.name])), [media]);
  // Without the list, nothing can be called missing.
  const available = useMemo(() => {
    if (media) return new Set(media.map((m) => m.id));
    const ids = new Set<string>();
    for (const t of timeline.tracks) for (const i of t.items) if (i.type === "clip") ids.add(i.resource_id);
    return ids;
  }, [media, timeline]);
  const missing = useMemo(() => missingClips(timeline, available), [timeline, available]);

  // Playback ------------------------------------------------------------------------

  const clock = useRef({ startTime: 0, startNow: 0 });
  // The clock reads the time without waiting for a render.
  const timeRef = useRef(0);
  const moveTo = useCallback((t: number) => {
    timeRef.current = t;
    setTime(t);
  }, []);

  const play = useCallback(() => {
    if (total === 0) return;
    const from = timeRef.current >= total ? 0 : timeRef.current;
    clock.current = { startTime: from, startNow: performance.now() };
    moveTo(from);
    setPlaying(true);
  }, [moveTo, total]);

  const pause = useCallback(() => setPlaying(false), []);

  useEffect(() => {
    if (!playing) return;
    let frame = 0;
    const tick = (now: number) => {
      const t = Math.round(clock.current.startTime + (now - clock.current.startNow));
      if (t >= total) {
        moveTo(total);
        setPlaying(false);
        return;
      }
      moveTo(t);
      frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [moveTo, playing, total]);

  const seek = useCallback((t: number) => {
    const next = Math.max(0, t);
    clock.current = { startTime: next, startNow: performance.now() };
    moveTo(next);
  }, [moveTo]);

  // Editing --------------------------------------------------------------------------

  // File lengths for trimming; a file that is gone or unknown has none.
  const lengths = useMemo(() => new Map((media ?? []).map((m) => [m.id, m.duration_ms])), [media]);
  const frame = 1000 / frameSize.fps;

  const commitTimeline = useCallback(
    (update: (t: Timeline) => Timeline | { error: string }, select?: (t: Timeline) => string | null) => {
      const result = update(history.current.current);
      if ("error" in result) {
        setNotice(result.error);
        return;
      }
      setNotice("");
      history.commit(() => result);
      if (select) setSelected(select(result));
    },
    [history],
  );

  // A drag works from the timeline as it was when it began, so a clip that
  // passes over others and comes back loses nothing on the way.
  const drag = useRef<{ origin: Timeline } | null>(null);
  const onGesture = useCallback(
    (gesture: Gesture) => {
      if (gesture.phase === "start") {
        drag.current = { origin: history.current.current };
        history.begin();
        setNotice("");
        return;
      }
      const origin = drag.current?.origin;
      if (!origin) return;
      if (gesture.phase === "end") {
        drag.current = null;
        history.end();
        return;
      }
      const found = findItem(origin, gesture.id);
      if (!found) return;
      const points = [...edges(origin, gesture.id), timeRef.current];
      const distance = (SNAP_PIXELS / scale) * 1000;
      history.preview(() => {
        if (gesture.mode === "move") {
          return moveItem(origin, gesture.id, gesture.trackId ?? found.track.id, gesture.delta, points, distance);
        }
        const item = found.item;
        const length = item.type === "clip" ? (lengths.get(item.resource_id) ?? null) : null;
        const at = (gesture.mode === "start" ? item.start : item.end) + gesture.delta;
        return trimItem(origin, gesture.id, gesture.mode, at, length, points, distance);
      });
    },
    [history, lengths, scale],
  );

  const cut = useCallback(() => {
    const at = timeRef.current;
    // The selected clip keeps its ID as the first part, so the selection stays on it.
    commitTimeline((t) => {
      const ids = selected ? [selected] : t.tracks.flatMap((x) => x.items.filter((i) => i.start < at && at < i.end).map((i) => i.id));
      const r = cutItems(t, ids, at);
      return "error" in r ? r : r.timeline;
    });
  }, [commitTimeline, selected]);

  const join = useCallback(() => {
    if (!selected) return;
    let joined: string | null = null;
    commitTimeline(
      (t) => {
        const r = joinItems(t, selected);
        if ("error" in r) return r;
        joined = r.id;
        return r.timeline;
      },
      () => joined,
    );
  }, [commitTimeline, selected]);

  // Moves the selected item by some milliseconds, or onto the next track of its kind above or below.
  const nudge = useCallback(
    (delta: number, trackStep = 0) => {
      if (!selected) return;
      commitTimeline((t) => {
        const found = findItem(t, selected);
        if (!found) return t;
        let trackId = found.track.id;
        if (trackStep) {
          const same = t.tracks.filter((x) => x.kind === found.track.kind);
          const next = same[same.indexOf(found.track) + trackStep];
          if (!next) return t;
          trackId = next.id;
        }
        return moveItem(t, selected, trackId, delta);
      });
    },
    [commitTimeline, selected],
  );

  const newTrack = useCallback(
    (kind: TrackKind) => commitTimeline((t) => addTrack(t, kind)?.timeline ?? { error: "A video has at most 20 tracks" }),
    [commitTimeline],
  );

  const changeTrack = useCallback(
    (id: string, change: TrackChange) => {
      commitTimeline((t) => {
        if (change.type === "rename") return renameTrack(t, id, change.name) ?? t;
        if (change.type === "remove") return removeTrack(t, id);
        return setTrackFlag(t, id, change.type, change.on);
      });
    },
    [commitTimeline],
  );

  const zoom = useCallback((direction: 1 | -1) => setScale((s) => zoomStep(s, direction)), []);

  const add = useCallback(
    (m: Media) => {
      const trackId = selected ? findItem(history.current.current, selected)?.track.id : undefined;
      const result = addClip(history.current.current, { ...m }, timeRef.current, trackId);
      if ("error" in result) {
        setNotice(result.error);
        return;
      }
      setNotice("");
      history.commit(() => result.timeline);
      setSelected(result.item.id);
    },
    [history, selected],
  );

  const newText = useCallback(() => {
    const t = history.current.current;
    const found = selected ? findItem(t, selected) : null;
    const trackId = found?.track.kind === "text" ? found.track.id : undefined;
    const result = addText(t, timeRef.current, frameSize.height, trackId);
    if ("error" in result) {
      setNotice(result.error);
      return;
    }
    setNotice("");
    history.commit(() => result.timeline);
    setSelected(result.item.id);
  }, [history, frameSize.height, selected]);

  const changeText = useCallback(
    (change: TextChange) => {
      if (selected) history.commit((t) => updateText(t, selected, change));
    },
    [history, selected],
  );

  const changeClip = useCallback(
    (change: ClipChange) => {
      if (selected) history.commit((t) => updateClip(t, selected, change));
    },
    [history, selected],
  );

  const { begin, preview, end } = history;
  const liveText = useMemo<LiveEdit>(
    () => ({
      begin,
      preview: (change) => {
        if (selected) preview((t) => updateText(t, selected, change));
      },
      end,
    }),
    [begin, end, preview, selected],
  );

  // Texts dragged in the preview are one undo step per drag.
  const moveText = useCallback(
    (move: TextMove) => {
      if (readOnly) return;
      if (move.phase === "start") return void history.begin();
      if (move.phase === "end") return void history.end();
      history.preview((t) => updateText(t, move.id, { x: move.x, y: move.y }));
    },
    [history, readOnly],
  );

  const removeMissing = useCallback(() => {
    history.commit((t) => removeItems(t, missingClips(t, available).map((m) => m.item.id)));
    setSelected(null);
  }, [available, history]);

  const showClip = useCallback(
    (item: { id: string; start: number }) => {
      setSelected(item.id);
      seek(item.start);
    },
    [seek],
  );

  const remove = useCallback(() => {
    if (!selected) return;
    history.commit((t) => removeItems(t, [selected]));
    setSelected(null);
  }, [history, selected]);

  // Keyboard ------------------------------------------------------------------------

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement;
      if (target.closest("input, textarea, select, [contenteditable=true], [role=dialog], [role=menu], [role=listbox], [data-assistant]")) return;
      const mod = event.metaKey || event.ctrlKey;
      const key = event.key.toLowerCase();
      if (key === " " && !target.closest("button")) {
        event.preventDefault();
        if (playing) pause();
        else play();
        return;
      }
      if (key === "home") return void (event.preventDefault(), seek(0));
      if (key === "end") return void (event.preventDefault(), seek(total));
      if (key === "escape") return void setSelected(null);
      if (!mod && (key === "=" || key === "+")) return void (event.preventDefault(), zoom(1));
      if (!mod && (key === "-" || key === "_")) return void (event.preventDefault(), zoom(-1));
      const arrow = key === "arrowleft" ? -1 : key === "arrowright" ? 1 : 0;
      if (arrow && !event.altKey && !target.closest("[role=slider]")) {
        event.preventDefault();
        return void seek(Math.round(timeRef.current + arrow * (event.shiftKey ? 1000 : frame)));
      }
      if (readOnly) return;
      if (arrow && event.altKey) return void (event.preventDefault(), nudge(Math.round(arrow * (event.shiftKey ? 1000 : frame))));
      if (event.altKey && (key === "arrowup" || key === "arrowdown")) return void (event.preventDefault(), nudge(0, key === "arrowup" ? -1 : 1));
      if (!mod && !event.altKey && key === "s") return void (event.preventDefault(), cut());
      if (!mod && !event.altKey && key === "j") return void (event.preventDefault(), join());
      if (!mod && !event.altKey && key === "t") return void (event.preventDefault(), newText());
      if (mod && key === "z") return void (event.preventDefault(), event.shiftKey ? history.redo() : history.undo());
      if (mod && key === "y") return void (event.preventDefault(), history.redo());
      if (key === "delete" || key === "backspace") return void (event.preventDefault(), remove());
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [cut, frame, history, join, newText, nudge, pause, play, playing, readOnly, remove, seek, total, zoom]);

  // Saving ---------------------------------------------------------------------------

  const version = useRef(project.version);
  const saved = useRef({ timeline: initial, name: project.name, frame: { width: project.width, height: project.height, fps: project.fps } });
  const inFlight = useRef(false);
  // A save asked for while another was on its way; it follows right after.
  const queued = useRef(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const [retry, setRetry] = useState(0);
  const latest = history.current;
  const latestName = useRef(name);
  const latestFrame = useRef(frameSize);
  useEffect(() => {
    latestName.current = name;
    latestFrame.current = frameSize;
  }, [name, frameSize]);

  const flush = useCallback(async (): Promise<boolean> => {
    if (readOnly) return true;
    if (inFlight.current) {
      queued.current = true;
      return false;
    }
    for (;;) {
      queued.current = false;
      const currentTimeline = latest.current;
      const currentName = latestName.current.trim();
      const last = saved.current;
      const change: Parameters<typeof saveProject>[2] = {};
      if (currentTimeline !== last.timeline) change.document = currentTimeline as unknown as Record<string, unknown>;
      if (currentName && currentName !== last.name) change.name = currentName;
      const currentFrame = latestFrame.current;
      if (!sameFrame(currentFrame, last.frame)) Object.assign(change, currentFrame);
      if (Object.keys(change).length === 0) {
        setSave({ status: "saved" });
        return true;
      }
      inFlight.current = true;
      setSave({ status: "saving" });
      const result = await saveProject(project.id, version.current, change).catch(
        (): SaveResult => ({ ok: false, reason: "unreachable", message: "Not saved. We could not reach the server, retrying" }),
      );
      inFlight.current = false;
      if (result.ok) {
        version.current = result.version;
        saved.current = { timeline: currentTimeline, name: change.name ?? last.name, frame: currentFrame };
        if (queued.current) continue;
        const stillChanged = latest.current !== currentTimeline;
        setSave({ status: stillChanged ? "unsaved" : "saved" });
        return !stillChanged;
      }
      const blocked = result.reason === "conflict" || result.reason === "forbidden";
      const detail = result.fields ? Object.values(result.fields)[0] : undefined;
      setSave({ status: "error", message: detail ? `${result.message}: ${detail}` : result.message, blocked });
      // A refused timeline is sent again only once it changes.
      if (result.reason === "unreachable") timer.current = setTimeout(() => setRetry((n) => n + 1), 5000);
      return false;
    }
  }, [latest, project.id, readOnly]);

  // A boolean, so a failed save (blocked: false) does not count as a change and send it again.
  const blocked = save.blocked === true;
  useEffect(() => {
    if (readOnly || blocked) return;
    const nameChanged = name.trim() !== "" && name.trim() !== saved.current.name;
    // Undo can lead back to what is saved; flushing then just says so.
    const changed = timeline !== saved.current.timeline || nameChanged || !sameFrame(frameSize, saved.current.frame);
    if (changed) setSave((s) => (s.status === "saving" ? s : { status: "unsaved" }));
    clearTimeout(timer.current);
    timer.current = setTimeout(() => void flush(), changed ? SAVE_DELAY : 0);
    return () => clearTimeout(timer.current);
  }, [timeline, name, frameSize, flush, readOnly, blocked, retry]);

  // Going to another page must not drop the last changes.
  useEffect(() => () => void flush(), [flush]);

  useEffect(() => {
    const onBeforeUnload = (event: BeforeUnloadEvent) => {
      if (save.status === "unsaved" || save.status === "saving" || (save.status === "error" && !save.blocked)) event.preventDefault();
    };
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => window.removeEventListener("beforeunload", onBeforeUnload);
  }, [save]);

  // Exporting -----------------------------------------------------------------------

  const router = useRouter();
  const [exporting, setExporting] = useState(false);

  // The export renders the saved version, so whatever is unsaved goes first.
  const exportVideo = useCallback(async () => {
    if (readOnly || exporting) return;
    setExporting(true);
    setNotice("");
    clearTimeout(timer.current);
    let saved = false;
    for (let i = 0; i < 50 && !saved; i++) {
      if (inFlight.current) await new Promise((r) => setTimeout(r, 200));
      else if (!(saved = await flush()) && !inFlight.current) break;
    }
    if (!saved) {
      setExporting(false);
      setNotice("The video could not be saved, so it was not exported");
      return;
    }
    const result = await startExport(brand.id, project.id, version.current);
    if (!result.ok) {
      setExporting(false);
      setNotice(result.message);
      return;
    }
    router.push(exportsPath(brand.id, project.id));
  }, [brand.id, exporting, flush, project.id, readOnly, router]);

  // The history page reads the saved project, so whatever is unsaved goes first; it stays here if that fails.
  const [leaving, setLeaving] = useState(false);
  const openHistory = async () => {
    setLeaving(true);
    setNotice("");
    clearTimeout(timer.current);
    for (let i = 0; i < 100 && inFlight.current; i++) await new Promise((r) => setTimeout(r, 100));
    if (await flush()) router.push(`/video/${brand.id}/${project.id}/history`);
    else {
      setLeaving(false);
      setNotice("The video could not be saved, so the history did not open");
    }
  };

  // Assistant -----------------------------------------------------------------------

  // Claude's tool calls run after awaits and one after another, so they read
  // the editor's state from refs rather than from a stale render.
  const timelineRef = useRef(timeline);
  const selectedRef = useRef(selected);
  const frameRef = useRef(frameSize);
  const mediaRef = useRef(media);
  useEffect(() => {
    timelineRef.current = timeline;
    selectedRef.current = selected;
    frameRef.current = frameSize;
    mediaRef.current = media;
  }, [timeline, selected, frameSize, media]);

  const assistantFiles = async (fresh: boolean) => {
    if (mediaRef.current && !fresh) return mediaRef.current;
    const next = await listMedia(brand.id);
    if (next) {
      mediaRef.current = next;
      setMedia(next);
    }
    return next ?? mediaRef.current;
  };

  const assistantContext = () => {
    const fileNames = new Map((mediaRef.current ?? []).map((m) => [m.id, m.name]));
    return videoContext(name.trim() || project.name, frameRef.current, timelineRef.current, timeRef.current, selectedRef.current, fileNames);
  };

  const runAssistantTool = async (call: ToolCall): Promise<ToolOutcome> => {
    // Listing the files loads them again, so files added since the editor opened show up.
    const fresh = call.name === "list_brand_files";
    const result = await runVideoTool(call, {
      timeline: () => timelineRef.current,
      selected: () => selectedRef.current,
      time: () => timeRef.current,
      frame: () => frameRef.current,
      files: () => assistantFiles(fresh),
    });
    // Each call is one step in the undo history, like the person's own edits.
    const next = result.timeline;
    if (next) {
      history.commit(() => next);
      timelineRef.current = next;
      setNotice("");
    }
    if (result.selected !== undefined) {
      selectedRef.current = result.selected;
      setSelected(result.selected);
    }
    if (result.time !== undefined) seek(result.time);
    return { content: result.content, isError: result.isError };
  };

  const saveText =
    save.status === "saved" ? "Saved" : save.status === "saving" ? "Saving" : save.status === "unsaved" ? "Unsaved changes" : save.message;

  // Layout ---------------------------------------------------------------------------

  return (
    // On a phone the page scrolls: the preview stays on top, the timeline comes
    // next and the panels last. From lg up everything fits the window.
    <div className="flex min-h-dvh flex-col bg-background lg:h-dvh">
      <header className="flex h-12 shrink-0 items-center gap-2 border-b px-2">
        <Link
          href={`/video/${brand.id}`}
          aria-label="All videos"
          title="All videos"
          className="inline-flex size-8 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
        >
          <ArrowLeftIcon className="size-4" />
        </Link>
        <div className="flex min-w-0 items-center gap-2">
          <BrandLogo brand={brand} size="xs" className="hidden sm:flex" />
          <span className="hidden truncate text-sm text-muted-foreground md:inline">{brand.name}</span>
          <span className="hidden text-muted-foreground md:inline" aria-hidden="true">
            /
          </span>
          <span className="truncate text-sm font-medium">{name.trim() || project.name}</span>
        </div>
        <span aria-live="polite" className={cn("hidden truncate text-xs sm:inline", save.status === "error" ? "text-destructive" : "text-muted-foreground")}>
          {readOnly ? "View only" : saveText}
        </span>
        {save.blocked && (
          <Button size="xs" variant="outline" onClick={() => window.location.reload()}>
            Reload
          </Button>
        )}
        <div className="ml-auto flex shrink-0 items-center gap-1">
          {!readOnly && (
            <>
              <Button
                variant="ghost"
                size="sm"
                aria-label="Assistant"
                title="Assistant"
                aria-pressed={assistant}
                onClick={() => {
                  setAssistantMounted(true);
                  setAssistant((open) => !open);
                }}
                className={cn(assistant && "bg-muted text-foreground")}
              >
                <SparklesIcon data-icon="inline-start" />
                <span className="hidden sm:inline">Assistant</span>
              </Button>
              <Button variant="ghost" size="icon-sm" aria-label="Undo" title="Undo (⌘Z)" disabled={!history.canUndo} onClick={history.undo}>
                <Undo2Icon />
              </Button>
              <Button variant="ghost" size="icon-sm" aria-label="Redo" title="Redo (⇧⌘Z)" disabled={!history.canRedo} onClick={history.redo}>
                <Redo2Icon />
              </Button>
            </>
          )}
          <Button
            variant="ghost"
            size="sm"
            aria-label="Version history"
            title="Version history"
            disabled={leaving}
            onClick={() => void openHistory()}
          >
            <HistoryIcon data-icon="inline-start" />
            <span className="hidden sm:inline">History</span>
          </Button>
          <Link href={exportsPath(brand.id, project.id)} className={buttonVariants({ variant: "ghost", size: "sm" })}>
            Exports
          </Link>
          {!readOnly && (
            <Button
              size="sm"
              title="Save and render the video to an MP4 file"
              disabled={total === 0 || exporting || save.blocked === true}
              aria-busy={exporting}
              onClick={() => void exportVideo()}
            >
              {exporting ? "Exporting" : "Export"}
            </Button>
          )}
        </div>
      </header>
      {save.status === "error" && (
        <p role="alert" className="border-b px-4 py-2 text-xs text-destructive sm:hidden">
          {save.message}
        </p>
      )}

      <div className="contents lg:order-1 lg:flex lg:min-h-0 lg:flex-1 lg:flex-row">
        <div className="sticky top-0 z-30 order-1 h-[36dvh] min-h-40 shrink-0 bg-background lg:static lg:h-auto lg:min-w-0 lg:flex-1">
          <div className="size-full bg-muted/30 p-4">
            <Preview
              brandId={brand.id}
              timeline={timeline}
              width={frameSize.width}
              height={frameSize.height}
              time={time}
              playing={playing}
              available={available}
              selected={selected}
              editable={!readOnly}
              onSelect={setSelected}
              onTextMove={moveText}
            />
          </div>
        </div>
        <aside
          aria-label="Project and files"
          className={cn(
            "order-3 flex flex-col border-t pb-4 lg:min-h-0 lg:w-80 lg:flex-none lg:border-t-0 lg:border-l lg:pb-0",
            // Next to the assistant the preview would get too narrow; the panels come back on wide screens.
            assistant && "lg:hidden 2xl:flex",
          )}
        >
          <div className="flex flex-col gap-2 px-4 pt-4">
            <Label htmlFor="project-name" className="text-xs font-medium text-muted-foreground">
              Name
            </Label>
            <Input
              id="project-name"
              value={name}
              maxLength={100}
              readOnly={readOnly}
              aria-invalid={name.trim() === "" ? true : undefined}
              onChange={(e) => setName(e.target.value)}
            />
            <div className="flex items-center justify-between gap-2">
              <p className="text-xs text-muted-foreground tabular-nums">
                {frameSize.width} × {frameSize.height}, {frameSize.fps} frames per second
              </p>
              {!readOnly && <FrameSettings frame={frameSize} onApply={setFrame} />}
            </div>
          </div>
          <Separator className="mt-4" />
          {selectedItem?.item.type === "text" ? (
            <TextPanel
              item={selectedItem.item}
              colors={brand.colors}
              readOnly={readOnly}
              onChange={changeText}
              live={liveText}
              onClose={() => setSelected(null)}
            />
          ) : selectedItem?.item.type === "clip" ? (
            <ClipPanel
              item={selectedItem.item}
              trackKind={selectedItem.track.kind}
              name={names.get(selectedItem.item.resource_id) ?? (available.has(selectedItem.item.resource_id) ? "" : null)}
              room={transitionRoom(timeline, selectedItem.item.id)}
              readOnly={readOnly}
              onChange={changeClip}
              onClose={() => setSelected(null)}
            />
          ) : (
            <>
              <MissingClips clips={missing} readOnly={readOnly} onSelect={showClip} onRemoveAll={removeMissing} />
              <MediaPanel brandId={brand.id} media={media} onMedia={setMedia} onAdd={add} readOnly={readOnly} />
            </>
          )}
        </aside>
        {assistantMounted && !readOnly && (
          <aside
            aria-label="Assistant"
            data-assistant
            hidden={!assistant}
            className={cn(
              // Over the editor on small screens, above the sticky preview; beside it from lg up.
              "fixed inset-x-0 top-12 bottom-0 z-40 flex-col bg-background lg:static lg:z-auto lg:order-4 lg:w-80 lg:shrink-0 lg:border-l",
              assistant ? "flex" : "hidden",
            )}
          >
            <AssistantPanel
              brandId={brand.id}
              editor="video"
              subjectId={project.id}
              subjectName="this video"
              tools={videoTools}
              context={assistantContext}
              runTool={runAssistantTool}
              onClose={() => setAssistant(false)}
            />
          </aside>
        )}
      </div>

      <section aria-label="Timeline" className="order-2 flex shrink-0 flex-col border-t lg:max-h-[45dvh]">
        <div className="flex flex-wrap items-center gap-2 px-2 py-1.5">
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={playing ? "Pause" : "Play"}
            title={playing ? "Pause (space)" : "Play (space)"}
            disabled={total === 0}
            onClick={playing ? pause : play}
          >
            {playing ? <PauseIcon /> : <PlayIcon />}
          </Button>
          <Button variant="ghost" size="icon-sm" aria-label="Back to the start" title="Back to the start (Home)" onClick={() => seek(0)}>
            <SkipBackIcon />
          </Button>
          <span className="text-xs text-muted-foreground tabular-nums">
            {formatTime(time, true)} / {formatTime(total, true)}
          </span>
          {!readOnly && (
            <>
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label={selected ? "Cut the selected clip at the playhead" : "Cut at the playhead"}
                title="Cut at the playhead (S)"
                disabled={total === 0}
                onClick={cut}
              >
                <ScissorsIcon />
              </Button>
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label="Join with the next part of the same file"
                title="Join (J)"
                disabled={!selected || !joinPair(timeline, selected)}
                onClick={join}
              >
                <CombineIcon />
              </Button>
              <Button variant="ghost" size="sm" title="Add a text at the playhead (T)" onClick={newText}>
                <TypeIcon data-icon="inline-start" />
                Text
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger
                  render={<Button variant="ghost" size="sm" disabled={timeline.tracks.length >= 20} title="Add a track" />}
                >
                  <PlusIcon data-icon="inline-start" />
                  Track
                </DropdownMenuTrigger>
                <DropdownMenuContent align="start" className="w-40">
                  <DropdownMenuItem onClick={() => newTrack("video")}>Video track</DropdownMenuItem>
                  <DropdownMenuItem onClick={() => newTrack("audio")}>Audio track</DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </>
          )}
          <Button variant="ghost" size="icon-sm" aria-label="Zoom out" title="Zoom out (-)" disabled={scale === ZOOM_LEVELS[0]} onClick={() => zoom(-1)}>
            <ZoomOutIcon />
          </Button>
          <Button variant="ghost" size="icon-sm" aria-label="Zoom in" title="Zoom in (+)" disabled={scale === ZOOM_LEVELS.at(-1)} onClick={() => zoom(1)}>
            <ZoomInIcon />
          </Button>
          <Shortcuts readOnly={readOnly} trigger={<Button variant="ghost" size="icon-sm" aria-label="Keyboard shortcuts" title="Keyboard shortcuts" />}>
            <KeyboardIcon />
          </Shortcuts>
          {notice && (
            <span role="alert" className="text-xs text-destructive">
              {notice}
            </span>
          )}
          {selectedItem && (
            <div className="ml-auto flex min-w-0 items-center gap-2">
              <span className="truncate text-xs text-muted-foreground tabular-nums">
                {selectedItem.item.type === "clip" ? (names.get(selectedItem.item.resource_id) ?? "Missing file") : selectedItem.item.text},{" "}
                {formatTime(selectedItem.item.start, true)} to {formatTime(selectedItem.item.end, true)}
              </span>
              {!readOnly && (
                <Button variant="ghost" size="icon-sm" aria-label="Delete the selected item" title="Delete (⌫)" onClick={remove}>
                  <Trash2Icon />
                </Button>
              )}
            </div>
          )}
        </div>
        <div className="min-h-0 overflow-y-auto border-t">
          <TimelineView
            timeline={timeline}
            time={time}
            scale={scale}
            selected={selected}
            names={names}
            available={available}
            editable={!readOnly}
            onSeek={seek}
            onSelect={setSelected}
            onGesture={onGesture}
            onTrack={changeTrack}
          />
        </div>
      </section>
    </div>
  );
}

function sameFrame(a: Frame, b: Frame) {
  return a.width === b.width && a.height === b.height && a.fps === b.fps;
}
