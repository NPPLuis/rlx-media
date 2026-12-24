"use client";

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  ArrowLeftIcon,
  CircleIcon,
  DownloadIcon,
  HandIcon,
  ImageIcon,
  MinusIcon,
  MousePointer2Icon,
  PenToolIcon,
  PlusIcon,
  Redo2Icon,
  SlashIcon,
  SlidersHorizontalIcon,
  SparklesIcon,
  SquareIcon,
  TypeIcon,
  Undo2Icon,
  XIcon,
  type LucideIcon,
} from "lucide-react";

import { listBrandImages, saveDesign, type BrandImage, type SaveResult } from "@/app/design/actions";
import { AssistantPanel } from "@/components/ai/assistant-panel";
import { BrandLogo } from "@/components/brands/brand-logo";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { ToolCall, ToolOutcome } from "@/lib/ai/assistant";
import { useBrandFonts } from "@/components/fonts/use-brand-fonts";
import type { BrandColor } from "@/lib/brands/api";
import { fontFamilies, type BrandFont } from "@/lib/brands/fonts";
import { designContext, designTools, runDesignTool } from "@/lib/design/assistant-tools";
import { zoomSteps } from "@/lib/design/formats";
import { baseNode, newId, readDocument, selectionBounds, toDocument, type DesignNode, type Scene } from "@/lib/design/scene";
import { cn } from "@/lib/utils";

import { Canvas, MAX_ZOOM, MIN_ZOOM, type Defaults, type Viewport } from "./canvas";
import { buildPng, buildSvg, download, fileName } from "./export";
import { ImagePicker } from "./image-picker";
import { imageUrl } from "./node-view";
import { LayersPanel, PropertiesPanel } from "./panels";
import { layoutText, relayout, updateNodes, useSceneHistory, type Tool } from "./state";
import "./design.css";

type Props = {
  brand: { id: string; name: string; has_logo: boolean; updated_at: string; colors: BrandColor[]; fonts: BrandFont[] };
  design: { id: string; name: string; width: number; height: number; version: number; document: unknown };
  readOnly: boolean;
  /** Whether the design is in the gallery; null when that is not known. */
  published: boolean | null;
};

type SaveState = { status: "saved" | "saving" | "unsaved" | "error"; message?: string; blocked?: boolean };

const tools: { id: Tool; label: string; key: string; icon: LucideIcon }[] = [
  { id: "select", label: "Select", key: "V", icon: MousePointer2Icon },
  { id: "hand", label: "Hand", key: "H", icon: HandIcon },
  { id: "rect", label: "Rectangle", key: "R", icon: SquareIcon },
  { id: "ellipse", label: "Ellipse", key: "O", icon: CircleIcon },
  { id: "line", label: "Line", key: "L", icon: SlashIcon },
  { id: "pen", label: "Pen", key: "P", icon: PenToolIcon },
  { id: "text", label: "Text", key: "T", icon: TypeIcon },
];

const FIT_MARGIN = 48;
const SAVE_DELAY = 800;

/** Picks dark or light text for a background. */
function contrastText(hex: string) {
  const n = Number.parseInt(hex.slice(1), 16);
  const [r, g, b] = [(n >> 16) & 255, (n >> 8) & 255, n & 255];
  return (0.299 * r + 0.587 * g + 0.114 * b) / 255 > 0.6 ? "#111111" : "#ffffff";
}

export function DesignEditor({ brand, design, readOnly, published }: Props) {
  const initial = useMemo(() => readDocument(design.document, design.width, design.height), [design]);
  const history = useSceneHistory(initial);
  const { scene } = history;
  const [selection, setSelection] = useState<string[]>([]);
  const [tool, setTool] = useState<Tool>("select");
  const [viewport, setViewport] = useState<Viewport>({ zoom: 0.5, x: 0, y: 0 });
  const [editingId, setEditingId] = useState<string | null>(null);
  const [space, setSpace] = useState(false);
  const [name, setName] = useState(design.name);
  const [save, setSave] = useState<SaveState>({ status: "saved" });
  const [picker, setPicker] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const [assistant, setAssistant] = useState(false);
  // Once opened the panel stays mounted while hidden, so a turn under way keeps running the editor's tools.
  const [assistantMounted, setAssistantMounted] = useState(false);
  // Below the lg breakpoint the layers and properties sit in a sheet over the canvas instead of beside it.
  const [panels, setPanels] = useState(false);
  const router = useRouter();
  const stage = useRef<HTMLDivElement>(null);
  const clipboard = useRef<DesignNode[]>([]);

  const families = useMemo(() => fontFamilies(brand.fonts).map((f) => f.name), [brand.fonts]);
  const fontsLoaded = useBrandFonts(brand.id, brand.fonts);
  const defaults: Defaults = useMemo(() => {
    const colors = brand.colors.map((c) => c.hex);
    const different = colors.find((c) => c.toLowerCase() !== scene.background.toLowerCase());
    return {
      fill: different ?? "#d4d4d4",
      stroke: contrastText(scene.background),
      text: contrastText(scene.background),
      // New texts start in the brand's first font.
      font: families[0],
    };
  }, [brand.colors, families, scene.background]);

  // Viewport ------------------------------------------------------------------------

  const fit = useCallback(() => {
    const element = stage.current;
    if (!element) return;
    const { width, height } = element.getBoundingClientRect();
    const zoom = Math.max(
      MIN_ZOOM,
      Math.min(4, (width - FIT_MARGIN * 2) / scene.width, (height - FIT_MARGIN * 2) / scene.height),
    );
    setViewport({ zoom, x: (width - scene.width * zoom) / 2, y: (height - scene.height * zoom) / 2 });
  }, [scene.width, scene.height]);

  // Fit once on open and whenever the artboard changes size.
  useLayoutEffect(() => {
    fit();
  }, [fit]);

  const zoomTo = useCallback((zoom: number) => {
    const element = stage.current;
    if (!element) return;
    const { width, height } = element.getBoundingClientRect();
    setViewport((v) => {
      const z = Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, zoom));
      const cx = width / 2;
      const cy = height / 2;
      return { zoom: z, x: cx - ((cx - v.x) / v.zoom) * z, y: cy - ((cy - v.y) / v.zoom) * z };
    });
  }, []);

  const step = useCallback(
    (direction: 1 | -1) => {
      const z = viewport.zoom;
      const next = direction > 0 ? zoomSteps.find((s) => s > z + 0.001) : [...zoomSteps].reverse().find((s) => s < z - 0.001);
      zoomTo(next ?? (direction > 0 ? z * 1.25 : z / 1.25));
    },
    [viewport.zoom, zoomTo],
  );

  // Text heights depend on the font, so lay text out again once it has loaded.
  useEffect(() => {
    let live = true;
    document.fonts.load('16px "Geist Design"').then(() => {
      if (live) history.silent((s) => ({ ...s, nodes: s.nodes.map(relayout) }));
    });
    return () => {
      live = false;
    };
    // Only on open: later changes lay text out as they happen.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // The brand's fonts arrive after the first layout, so lay text out again with them.
  useEffect(() => {
    if (fontsLoaded > 0) history.silent((s) => ({ ...s, nodes: s.nodes.map(relayout) }));
    // Only when a batch of fonts has loaded.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [fontsLoaded]);

  // Editing commands ----------------------------------------------------------------

  const selectedNodes = scene.nodes.filter((n) => selection.includes(n.id));

  const remove = useCallback(() => {
    if (selection.length === 0) return;
    history.commit((s) => ({ ...s, nodes: s.nodes.filter((n) => !selection.includes(n.id) || n.locked) }));
    setSelection([]);
  }, [history, selection]);

  const paste = useCallback(
    (nodes: DesignNode[], offset: number) => {
      if (nodes.length === 0) return;
      const copies = nodes.map((n) => ({ ...n, id: newId(), name: `${n.name} copy`, x: n.x + offset, y: n.y + offset, locked: false }));
      history.commit((s) => ({ ...s, nodes: [...s.nodes, ...copies] }));
      setSelection(copies.map((n) => n.id));
    },
    [history],
  );

  const reorder = useCallback(
    (how: "forward" | "backward" | "front" | "back") => {
      if (selection.length === 0) return;
      history.commit((s) => {
        const chosen = s.nodes.filter((n) => selection.includes(n.id));
        const rest = s.nodes.filter((n) => !selection.includes(n.id));
        if (how === "front") return { ...s, nodes: [...rest, ...chosen] };
        if (how === "back") return { ...s, nodes: [...chosen, ...rest] };
        const nodes = [...s.nodes];
        const indexes = nodes.map((n, i) => (selection.includes(n.id) ? i : -1)).filter((i) => i >= 0);
        const order = how === "forward" ? [...indexes].reverse() : indexes;
        for (const i of order) {
          const j = how === "forward" ? i + 1 : i - 1;
          if (j < 0 || j >= nodes.length || selection.includes(nodes[j].id)) continue;
          [nodes[i], nodes[j]] = [nodes[j], nodes[i]];
        }
        return { ...s, nodes };
      });
    },
    [history, selection],
  );

  const nudge = useCallback(
    (dx: number, dy: number) => {
      history.commit((s) => updateNodes(s, selection, (n) => (n.locked ? n : { ...n, x: n.x + dx, y: n.y + dy })));
    },
    [history, selection],
  );

  const placeImage = (image: BrandImage, size: { width: number; height: number }) => {
    // Fit inside half the artboard, centered, keeping the image's proportions.
    const scale = Math.min(1, (scene.width * 0.5) / size.width, (scene.height * 0.5) / size.height);
    const width = Math.round(size.width * scale);
    const height = Math.round(size.height * scale);
    const box = { x: Math.round((scene.width - width) / 2), y: Math.round((scene.height - height) / 2), width, height };
    let id = "";
    history.commit((s) => {
      const node: DesignNode = {
        ...baseNode(s.nodes, "image", box, image.name.replace(/\.[^.]+$/, "").slice(0, 60) || undefined),
        type: "image",
        brandId: brand.id,
        resourceId: image.id,
      };
      id = node.id;
      return { ...s, nodes: [...s.nodes, node] };
    });
    setSelection([id]);
    setTool("select");
  };

  // Keyboard ------------------------------------------------------------------------

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement;
      if (target.closest("input, textarea, select, [contenteditable=true], [role=dialog], [role=menu], [role=listbox], [data-assistant]")) return;
      const mod = event.metaKey || event.ctrlKey;
      const key = event.key.toLowerCase();

      if (key === " " && !space) {
        setSpace(true);
        event.preventDefault();
        return;
      }
      if (mod && (key === "=" || key === "+")) return void (event.preventDefault(), step(1));
      if (mod && key === "-") return void (event.preventDefault(), step(-1));
      if (mod && key === "0") return void (event.preventDefault(), fit());
      if (mod && key === "1") return void (event.preventDefault(), zoomTo(1));
      if (readOnly) return;

      if (mod && key === "z") return void (event.preventDefault(), event.shiftKey ? history.redo() : history.undo());
      if (mod && key === "y") return void (event.preventDefault(), history.redo());
      if (mod && key === "a") {
        event.preventDefault();
        setSelection(scene.nodes.filter((n) => n.visible && !n.locked).map((n) => n.id));
        return;
      }
      if (mod && key === "c") {
        clipboard.current = selectedNodes;
        return;
      }
      if (mod && key === "x") {
        clipboard.current = selectedNodes;
        remove();
        return;
      }
      if (mod && key === "v") return void (event.preventDefault(), paste(clipboard.current, 20));
      if (mod && key === "d") return void (event.preventDefault(), paste(selectedNodes, 20));
      if (mod && event.key === "]") return void (event.preventDefault(), reorder(event.shiftKey ? "front" : "forward"));
      if (mod && event.key === "[") return void (event.preventDefault(), reorder(event.shiftKey ? "back" : "backward"));

      if (key === "delete" || key === "backspace") return void (event.preventDefault(), remove());
      if (key === "escape") {
        setSelection([]);
        setTool("select");
        return;
      }
      if (key === "enter" && selectedNodes.length === 1 && selectedNodes[0].type === "text") {
        event.preventDefault();
        setEditingId(selectedNodes[0].id);
        return;
      }
      const arrows: Record<string, [number, number]> = { arrowleft: [-1, 0], arrowright: [1, 0], arrowup: [0, -1], arrowdown: [0, 1] };
      if (arrows[key] && selection.length > 0) {
        event.preventDefault();
        const d = event.shiftKey ? 10 : 1;
        nudge(arrows[key][0] * d, arrows[key][1] * d);
        return;
      }
      if (!mod && !event.altKey) {
        const found = tools.find((t) => t.key.toLowerCase() === key);
        if (found) setTool(found.id);
        else if (key === "i") setPicker(true);
      }
    };
    const onKeyUp = (event: KeyboardEvent) => {
      if (event.key === " ") setSpace(false);
    };
    window.addEventListener("keydown", onKeyDown);
    window.addEventListener("keyup", onKeyUp);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("keyup", onKeyUp);
    };
  }, [fit, history, nudge, paste, readOnly, remove, reorder, scene.nodes, selectedNodes, selection, space, step, zoomTo]);

  // Saving ----------------------------------------------------------------------------

  const version = useRef(design.version);
  const saved = useRef({ scene: initial, name: design.name });
  const inFlight = useRef(false);
  // A save asked for while another was on its way; it follows right after.
  const queued = useRef(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const [retry, setRetry] = useState(0);

  const latestScene = history.current;
  const latestName = useRef(name);
  useEffect(() => {
    latestName.current = name;
  }, [name]);

  /** Saves what changed. True when everything is saved afterwards. */
  const flush = useCallback(async (): Promise<boolean> => {
    if (readOnly) return true;
    if (inFlight.current) {
      queued.current = true;
      return false;
    }
    for (;;) {
      queued.current = false;
      const currentScene = latestScene.current;
      const currentName = latestName.current;
      const last = saved.current;
      const change: Parameters<typeof saveDesign>[2] = {};
      if (currentScene.width !== last.scene.width) change.width = currentScene.width;
      if (currentScene.height !== last.scene.height) change.height = currentScene.height;
      if (currentScene.nodes !== last.scene.nodes || currentScene.background !== last.scene.background) {
        change.document = toDocument(currentScene) as unknown as Record<string, unknown>;
      }
      if (currentName !== last.name) change.name = currentName;
      if (Object.keys(change).length === 0) {
        setSave({ status: "saved" });
        return true;
      }
      inFlight.current = true;
      setSave({ status: "saving" });
      const result = await saveDesign(design.id, version.current, change).catch(
        (): SaveResult => ({ ok: false, reason: "unreachable", message: "Not saved. We could not reach the server, retrying" }),
      );
      inFlight.current = false;
      if (result.ok) {
        version.current = result.version;
        saved.current = { scene: currentScene, name: currentName };
        if (queued.current) continue;
        const stillChanged = latestScene.current !== currentScene;
        setSave({ status: stillChanged ? "unsaved" : "saved" });
        return !stillChanged;
      } else {
        const blocked = result.reason === "conflict" || result.reason === "forbidden";
        setSave({ status: "error", message: result.message, blocked });
        // Only a network failure is worth sending again as it is; a refused (422) one waits for the next change.
        if (result.reason === "unreachable") timer.current = setTimeout(() => setRetry((n) => n + 1), 5000);
        return false;
      }
    }
  }, [design.id, latestScene, readOnly]);

  // A boolean, so a failed save (blocked: false) does not count as a change and send it again.
  const blocked = save.blocked === true;
  // Save a moment after the last change.
  useEffect(() => {
    if (readOnly || blocked) return;
    // Undo can lead back to what is saved; flushing then just says so.
    const changed = scene !== saved.current.scene || name !== saved.current.name;
    if (changed) setSave((s) => (s.status === "saving" ? s : { status: "unsaved" }));
    clearTimeout(timer.current);
    timer.current = setTimeout(() => void flush(), changed ? SAVE_DELAY : 0);
    return () => clearTimeout(timer.current);
  }, [scene, name, flush, readOnly, blocked, retry]);

  // Going to another page must not drop the last changes.
  useEffect(() => () => void flush(), [flush]);

  // Warn before leaving with changes that are not saved yet.
  useEffect(() => {
    const onBeforeUnload = (event: BeforeUnloadEvent) => {
      if (save.status === "unsaved" || save.status === "saving" || (save.status === "error" && !save.blocked)) event.preventDefault();
    };
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => window.removeEventListener("beforeunload", onBeforeUnload);
  }, [save]);

  // Publishing and history ----------------------------------------------------------------

  // The publish and history pages read the saved design, so save first and stay if that fails.
  const leaveTo = async (page: "publish" | "history") => {
    setLeaving(true);
    clearTimeout(timer.current);
    for (let i = 0; i < 100 && inFlight.current; i++) await new Promise((r) => setTimeout(r, 100));
    if (await flush()) router.push(`/design/${brand.id}/${design.id}/${page}`);
    else setLeaving(false);
  };

  // Export ------------------------------------------------------------------------------

  const runExport = async (kind: "svg" | "png1" | "png2") => {
    const content = stage.current?.querySelector<SVGGElement>("#artboard-content");
    if (!content) return;
    setExporting(true);
    try {
      const svg = await buildSvg(content, scene, { brandId: brand.id, fonts: brand.fonts });
      if (kind === "svg") download(new Blob([svg], { type: "image/svg+xml" }), fileName(name, "svg"));
      else download(await buildPng(svg, scene, kind === "png2" ? 2 : 1), fileName(name, "png"));
    } catch {
      setSave((s) => ({ ...s, status: "error", message: "The export failed. Try again" }));
    } finally {
      setExporting(false);
    }
  };

  // Assistant -----------------------------------------------------------------------------

  // Claude's tool calls run after awaits and one after another, so they read
  // the scene and the selection from refs rather than from a stale render.
  const selectionRef = useRef(selection);
  const sceneRef = useRef(scene);
  useEffect(() => {
    selectionRef.current = selection;
    sceneRef.current = scene;
  }, [selection, scene]);

  const assistantContext = () => designContext(name, sceneRef.current, selectionRef.current, families);

  const runAssistantTool = async (call: ToolCall): Promise<ToolOutcome> => {
    const result = await runDesignTool(call, {
      scene: () => sceneRef.current,
      selection: () => selectionRef.current,
      brandId: brand.id,
      defaults,
      fonts: families,
      layoutText,
      listImages: () => listBrandImages(brand.id),
      imageSize: (resourceId) =>
        new Promise((resolve) => {
          const element = new Image();
          element.onload = () => resolve({ width: element.naturalWidth || 400, height: element.naturalHeight || 400 });
          element.onerror = () => resolve({ width: 400, height: 400 });
          element.src = imageUrl(brand.id, resourceId);
        }),
    });
    // Each call is one step in the undo history, like the person's own edits.
    const next = result.scene;
    if (next) {
      history.commit(() => next);
      sceneRef.current = next;
    }
    if (result.selection) {
      selectionRef.current = result.selection;
      setSelection(result.selection);
    }
    return { content: result.content, isError: result.isError };
  };

  // Layout --------------------------------------------------------------------------------

  const exportLabel = exporting ? "Exporting" : leaving ? "Saving" : "Export";
  const saveText =
    save.status === "saved" ? "Saved" : save.status === "saving" ? "Saving" : save.status === "unsaved" ? "Unsaved changes" : save.message;

  return (
    <div className="flex h-dvh flex-col bg-background">
      <header className="flex h-12 shrink-0 items-center gap-2 border-b px-2">
        <Link
          href={`/design/${brand.id}`}
          aria-label="All designs"
          title="All designs"
          className="inline-flex size-8 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
        >
          <ArrowLeftIcon className="size-4" />
        </Link>
        <div className="flex min-w-0 items-center gap-2">
          <BrandLogo brand={brand} size="xs" className="hidden sm:flex" />
          <span className="hidden truncate text-sm text-muted-foreground md:inline">{brand.name}</span>
          <span className="hidden text-muted-foreground md:inline" aria-hidden="true">
            /
          </span>
          <span className="truncate text-sm font-medium">{name}</span>
        </div>
        <span
          aria-live="polite"
          className={cn("hidden truncate text-xs sm:inline", save.status === "error" ? "text-destructive" : "text-muted-foreground")}
        >
          {readOnly ? "View only" : saveText}
        </span>
        {save.blocked && (
          <Button size="xs" variant="outline" onClick={() => window.location.reload()}>
            Reload
          </Button>
        )}

        <div className="ml-auto flex items-center gap-1">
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
                  setPanels(false);
                  // The stage changes width with the panel; fit the artboard to it once laid out.
                  requestAnimationFrame(() => fit());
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
          <span className="mx-1 hidden h-5 w-px bg-border sm:block" aria-hidden="true" />
          <Button variant="ghost" size="icon-sm" aria-label="Zoom out" title="Zoom out (⌘−)" onClick={() => step(-1)}>
            <MinusIcon />
          </Button>
          <Button variant="ghost" size="sm" className="w-14 tabular-nums" aria-label="Fit the artboard to the window" title="Fit (⌘0)" onClick={fit}>
            {Math.round(viewport.zoom * 100)}%
          </Button>
          <Button variant="ghost" size="icon-sm" aria-label="Zoom in" title="Zoom in (⌘+)" onClick={() => step(1)}>
            <PlusIcon />
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger
              render={<Button size="sm" className="ml-1" disabled={exporting || leaving} aria-label={exportLabel} title={exportLabel} />}
            >
              <DownloadIcon data-icon="inline-start" />
              {/* On a phone the icon alone leaves room for the design's name. */}
              <span className="hidden sm:inline">{exportLabel}</span>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-48">
              <DropdownMenuGroup>
                <DropdownMenuLabel>Download the artboard</DropdownMenuLabel>
                <DropdownMenuItem onClick={() => runExport("png1")}>PNG</DropdownMenuItem>
                <DropdownMenuItem onClick={() => runExport("png2")}>PNG at 2x</DropdownMenuItem>
                <DropdownMenuItem onClick={() => runExport("svg")}>SVG</DropdownMenuItem>
              </DropdownMenuGroup>
              <DropdownMenuSeparator />
              <DropdownMenuGroup>
                <DropdownMenuLabel>History</DropdownMenuLabel>
                <DropdownMenuItem disabled={leaving} onClick={() => void leaveTo("history")}>
                  Version history
                </DropdownMenuItem>
              </DropdownMenuGroup>
              {!readOnly && (
                <>
                  <DropdownMenuSeparator />
                  <DropdownMenuGroup>
                    <DropdownMenuLabel>Gallery</DropdownMenuLabel>
                    <DropdownMenuItem disabled={leaving} onClick={() => void leaveTo("publish")}>
                      {published ? "Manage the template" : "Publish as a template"}
                    </DropdownMenuItem>
                  </DropdownMenuGroup>
                </>
              )}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </header>

      <div className="flex min-h-0 flex-1">
        {!readOnly && (
          <nav aria-label="Tools" className="flex w-12 shrink-0 flex-col items-center gap-1 border-r py-2">
            {tools.map((t) => (
              <Button
                key={t.id}
                variant="ghost"
                size="icon"
                aria-label={`${t.label} (${t.key})`}
                title={`${t.label} (${t.key})`}
                aria-pressed={tool === t.id}
                onClick={() => setTool(t.id)}
                className={cn(tool === t.id && "bg-muted text-foreground")}
              >
                <t.icon />
              </Button>
            ))}
            <span className="my-1 h-px w-6 bg-border" aria-hidden="true" />
            <Button variant="ghost" size="icon" aria-label="Place an image (I)" title="Place an image (I)" onClick={() => setPicker(true)}>
              <ImageIcon />
            </Button>
            <span className="my-1 h-px w-6 bg-border lg:hidden" aria-hidden="true" />
            <Button
              variant="ghost"
              size="icon"
              aria-label="Layers and properties"
              title="Layers and properties"
              aria-pressed={panels}
              aria-controls="design-panels"
              onClick={() => {
                setPanels((open) => !open);
                setAssistant(false);
              }}
              className={cn("lg:hidden", panels && "bg-muted text-foreground")}
            >
              <SlidersHorizontalIcon />
            </Button>
          </nav>
        )}

        <aside aria-label="Layers" className="hidden w-60 shrink-0 flex-col overflow-y-auto border-r lg:flex">
          <h2 className="px-4 pt-4 pb-3 text-xs font-medium text-muted-foreground">Layers</h2>
          <LayersPanel history={history} selection={selection} onSelect={setSelection} readOnly={readOnly} />
        </aside>

        <div ref={stage} className="min-w-0 flex-1 bg-muted/30">
          <Canvas
            history={history}
            selection={selection}
            onSelect={setSelection}
            tool={tool}
            onTool={setTool}
            viewport={viewport}
            onViewport={setViewport}
            editingId={editingId}
            onEdit={setEditingId}
            defaults={defaults}
            panning={space}
            readOnly={readOnly}
          />
        </div>

        <aside
          aria-label="Properties"
          className={cn("hidden w-64 shrink-0 overflow-y-auto border-l lg:block", assistant && "lg:hidden 2xl:block")}
        >
          <PropertiesPanel
            history={history}
            selection={selection}
            colors={brand.colors}
            fonts={brand.fonts}
            name={name}
            onRename={setName}
            readOnly={readOnly}
          />
        </aside>

        {panels && !readOnly && (
          <aside
            id="design-panels"
            aria-label="Layers and properties"
            className="fixed inset-x-0 bottom-0 z-20 max-h-[50dvh] overflow-y-auto border-t bg-background lg:hidden"
          >
            <div className="flex items-center justify-between px-4 pt-3">
              <h2 className="text-xs font-medium text-muted-foreground">Layers and properties</h2>
              <Button variant="ghost" size="icon-sm" aria-label="Close layers and properties" title="Close" onClick={() => setPanels(false)}>
                <XIcon />
              </Button>
            </div>
            <PropertiesPanel
              history={history}
              selection={selection}
              colors={brand.colors}
              fonts={brand.fonts}
              name={name}
              onRename={setName}
              readOnly={readOnly}
            />
            <h2 className="px-4 pt-4 pb-3 text-xs font-medium text-muted-foreground">Layers</h2>
            <div className="pb-4">
              <LayersPanel history={history} selection={selection} onSelect={setSelection} readOnly={readOnly} />
            </div>
          </aside>
        )}

        {assistantMounted && !readOnly && (
          <aside
            aria-label="Assistant"
            data-assistant
            hidden={!assistant}
            className={cn(
              "fixed inset-x-0 top-12 bottom-0 z-20 flex-col bg-background lg:static lg:z-auto lg:w-80 lg:shrink-0 lg:border-l",
              assistant ? "flex" : "hidden",
            )}
          >
            <AssistantPanel
              brandId={brand.id}
              editor="design"
              subjectId={design.id}
              subjectName="this design"
              tools={designTools}
              context={assistantContext}
              runTool={runAssistantTool}
              onClose={() => {
                setAssistant(false);
                requestAnimationFrame(() => fit());
              }}
            />
          </aside>
        )}
      </div>

      <ImagePicker brandId={brand.id} open={picker} onOpenChange={setPicker} onPick={placeImage} />
      <SelectionStatus scene={scene} selection={selection} />
    </div>
  );
}

/** Announces the size of the selection to screen readers. */
function SelectionStatus({ scene, selection }: { scene: Scene; selection: string[] }) {
  const nodes = scene.nodes.filter((n) => selection.includes(n.id));
  const b = selectionBounds(nodes);
  return (
    <p className="sr-only" aria-live="polite">
      {nodes.length === 0
        ? "Nothing selected"
        : `${nodes.length === 1 ? nodes[0].name : `${nodes.length} layers`} selected, ${Math.round(b!.width)} by ${Math.round(b!.height)} pixels`}
    </p>
  );
}

