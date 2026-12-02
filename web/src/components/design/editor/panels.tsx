"use client";

import { useState, type ReactNode } from "react";
import {
  AlignCenterHorizontalIcon,
  AlignCenterVerticalIcon,
  AlignEndHorizontalIcon,
  AlignEndVerticalIcon,
  AlignStartHorizontalIcon,
  AlignStartVerticalIcon,
  CircleIcon,
  EyeIcon,
  EyeOffIcon,
  ImageIcon,
  LockIcon,
  PenToolIcon,
  SquareIcon,
  TextAlignCenterIcon,
  TextAlignEndIcon,
  TextAlignStartIcon,
  TypeIcon,
  UnlockIcon,
  type LucideIcon,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Separator } from "@/components/ui/separator";
import type { BrandColor } from "@/lib/brands/api";
import { formats } from "@/lib/design/formats";
import {
  fontNames,
  round,
  selectionBounds,
  type DesignNode,
  type FontFamily,
  type Paint,
  type Scene,
  type TextAlign,
  type TextNode,
} from "@/lib/design/scene";
import { cn } from "@/lib/utils";

import { layoutText, updateNodes, type SceneHistory } from "./state";

const HEX = /^#[0-9a-fA-F]{6}$/;

// Small building blocks ---------------------------------------------------------------

function PanelSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-3 p-4">
      <h2 className="text-xs font-medium text-muted-foreground">{title}</h2>
      {children}
    </section>
  );
}

/** A number input that applies its value on Enter or when it loses focus. */
function NumberField({
  label,
  value,
  onCommit,
  min,
  max,
  step = 1,
  suffix,
  disabled,
}: {
  label: string;
  value: number;
  onCommit: (value: number) => void;
  min?: number;
  max?: number;
  step?: number;
  suffix?: string;
  disabled?: boolean;
}) {
  const shown = String(round(value, 2));
  const [draft, setDraft] = useState<string | null>(null);
  const apply = () => {
    if (draft === null) return;
    const n = Number(draft);
    setDraft(null);
    if (!Number.isFinite(n)) return;
    onCommit(Math.min(max ?? Infinity, Math.max(min ?? -Infinity, n)));
  };
  return (
    <label className="flex items-center gap-2 text-xs text-muted-foreground">
      <span className="w-4 shrink-0">{label}</span>
      <span className="relative flex-1">
        <Input
          type="number"
          inputMode="decimal"
          value={draft ?? shown}
          step={step}
          min={min}
          max={max}
          disabled={disabled}
          aria-label={labelNames[label] ?? label}
          onChange={(e) => setDraft(e.target.value)}
          onBlur={apply}
          onKeyDown={(e) => {
            if (e.key === "Enter") apply();
            if (e.key === "Escape") setDraft(null);
            e.stopPropagation();
          }}
          className={cn("h-7 px-2 text-xs tabular-nums", suffix && "pr-6")}
        />
        {suffix && <span className="pointer-events-none absolute top-1/2 right-2 -translate-y-1/2">{suffix}</span>}
      </span>
    </label>
  );
}

const labelNames: Record<string, string> = { X: "X position", Y: "Y position", W: "Width", H: "Height", "↻": "Rotation" };

function IconToggle({
  label,
  icon: Icon,
  pressed,
  onClick,
}: {
  label: string;
  icon: LucideIcon;
  pressed?: boolean;
  onClick: () => void;
}) {
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      onClick={onClick}
      className={cn(pressed && "bg-muted text-foreground")}
    >
      <Icon />
    </Button>
  );
}

/** None, the brand's colors and any hex code. */
function PaintPicker({
  label,
  value,
  colors,
  allowNone,
  onChange,
}: {
  label: string;
  value: Paint;
  colors: BrandColor[];
  allowNone: boolean;
  onChange: (paint: Paint) => void;
}) {
  const [draft, setDraft] = useState<string | null>(null);
  const shown = draft ?? (value ?? "").toUpperCase();
  const apply = () => {
    if (draft === null) return;
    const hex = draft.startsWith("#") ? draft : `#${draft}`;
    setDraft(null);
    if (HEX.test(hex)) onChange(hex.toLowerCase());
  };
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <input
          type="color"
          aria-label={`${label} color`}
          value={value ?? "#000000"}
          onChange={(e) => onChange(e.target.value)}
          className="size-7 shrink-0 cursor-pointer rounded-md border border-input bg-transparent p-0.5"
        />
        <Input
          aria-label={`${label} hex code`}
          value={value === null && draft === null ? "" : shown}
          placeholder={value === null ? "None" : "#000000"}
          maxLength={7}
          onChange={(e) => setDraft(e.target.value)}
          onBlur={apply}
          onKeyDown={(e) => {
            if (e.key === "Enter") apply();
            e.stopPropagation();
          }}
          className="h-7 px-2 font-mono text-xs uppercase"
        />
        {allowNone && (
          <Button
            type="button"
            variant="ghost"
            size="xs"
            aria-pressed={value === null}
            onClick={() => onChange(null)}
            className={cn(value === null && "bg-muted")}
          >
            None
          </Button>
        )}
      </div>
      {colors.length > 0 && (
        <ul className="flex flex-wrap gap-1.5" aria-label={`Brand colors for ${label.toLowerCase()}`}>
          {colors.map((c) => (
            <li key={`${c.name}-${c.hex}`}>
              <button
                type="button"
                title={`${c.name} ${c.hex.toUpperCase()}`}
                aria-label={`${c.name}, ${c.hex.toUpperCase()}`}
                aria-pressed={value?.toLowerCase() === c.hex.toLowerCase()}
                onClick={() => onChange(c.hex.toLowerCase())}
                className={cn(
                  "size-6 rounded-md ring-1 ring-foreground/15 ring-inset outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
                  value?.toLowerCase() === c.hex.toLowerCase() && "ring-2 ring-foreground ring-offset-1 ring-offset-background",
                )}
                style={{ backgroundColor: c.hex }}
              />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

// Tools ---------------------------------------------------------------------------

export const typeIcons: Record<DesignNode["type"], LucideIcon> = {
  rect: SquareIcon,
  ellipse: CircleIcon,
  path: PenToolIcon,
  text: TypeIcon,
  image: ImageIcon,
};

// Layers --------------------------------------------------------------------------------

export function LayersPanel({
  history,
  selection,
  onSelect,
  readOnly,
}: {
  history: SceneHistory;
  selection: string[];
  onSelect: (ids: string[]) => void;
  readOnly: boolean;
}) {
  const { scene } = history;
  const [renaming, setRenaming] = useState<string | null>(null);
  const [dragged, setDragged] = useState<string | null>(null);
  const [over, setOver] = useState<string | null>(null);
  // Top of the list is the front of the artboard.
  const ordered = [...scene.nodes].reverse();

  const move = (id: string, beforeId: string) => {
    if (id === beforeId) return;
    history.commit((s) => {
      const node = s.nodes.find((n) => n.id === id);
      if (!node) return s;
      const rest = s.nodes.filter((n) => n.id !== id);
      // Dropping on a row puts the layer just in front of it.
      const index = rest.findIndex((n) => n.id === beforeId);
      rest.splice(index + 1, 0, node);
      return { ...s, nodes: rest };
    });
  };

  if (ordered.length === 0) {
    return <p className="px-4 text-sm text-muted-foreground">Nothing on the artboard yet. Pick a tool on the left and draw</p>;
  }

  return (
    <ul className="flex flex-col px-2" aria-label="Layers, front first">
      {ordered.map((node) => {
        const Icon = typeIcons[node.type];
        const active = selection.includes(node.id);
        return (
          <li
            key={node.id}
            draggable={!readOnly && renaming !== node.id}
            onDragStart={(e) => {
              setDragged(node.id);
              e.dataTransfer.effectAllowed = "move";
            }}
            onDragOver={(e) => {
              if (!dragged) return;
              e.preventDefault();
              setOver(node.id);
            }}
            onDragLeave={() => setOver((o) => (o === node.id ? null : o))}
            onDrop={(e) => {
              e.preventDefault();
              if (dragged) move(dragged, node.id);
              setDragged(null);
              setOver(null);
            }}
            onDragEnd={() => {
              setDragged(null);
              setOver(null);
            }}
            className={cn(
              "group flex h-8 items-center gap-2 rounded-md pr-1 pl-2 text-sm",
              active ? "bg-muted text-foreground" : "text-muted-foreground hover:bg-muted/50 hover:text-foreground",
              over === node.id && dragged !== node.id && "ring-1 ring-primary",
              !node.visible && "opacity-60",
            )}
          >
            <Icon aria-hidden="true" className="size-3.5 shrink-0" />
            {renaming === node.id ? (
              <Input
                autoFocus
                aria-label="Layer name"
                defaultValue={node.name}
                maxLength={60}
                className="h-6 px-1 text-sm"
                onKeyDown={(e) => {
                  e.stopPropagation();
                  if (e.key === "Enter") (e.target as HTMLInputElement).blur();
                  if (e.key === "Escape") setRenaming(null);
                }}
                onBlur={(e) => {
                  const name = e.target.value.trim();
                  if (name && name !== node.name) history.commit((s) => updateNodes(s, [node.id], (n) => ({ ...n, name })));
                  setRenaming(null);
                }}
              />
            ) : (
              <button
                type="button"
                className="min-w-0 flex-1 truncate text-left outline-none focus-visible:underline"
                onClick={(e) =>
                  onSelect(
                    e.shiftKey
                      ? active
                        ? selection.filter((id) => id !== node.id)
                        : [...selection, node.id]
                      : [node.id],
                  )
                }
                onDoubleClick={() => !readOnly && setRenaming(node.id)}
              >
                {node.name}
              </button>
            )}
            {!readOnly && (
              <span className={cn("flex shrink-0", !node.locked && node.visible && "opacity-0 group-hover:opacity-100 group-focus-within:opacity-100")}>
                <IconToggle
                  label={node.visible ? `Hide ${node.name}` : `Show ${node.name}`}
                  icon={node.visible ? EyeIcon : EyeOffIcon}
                  onClick={() => history.commit((s) => updateNodes(s, [node.id], (n) => ({ ...n, visible: !n.visible })))}
                />
                <IconToggle
                  label={node.locked ? `Unlock ${node.name}` : `Lock ${node.name}`}
                  icon={node.locked ? LockIcon : UnlockIcon}
                  onClick={() => {
                    history.commit((s) => updateNodes(s, [node.id], (n) => ({ ...n, locked: !n.locked })));
                    if (!node.locked) onSelect(selection.filter((id) => id !== node.id));
                  }}
                />
              </span>
            )}
          </li>
        );
      })}
    </ul>
  );
}

// Properties ------------------------------------------------------------------------------

type Align = "left" | "hcenter" | "right" | "top" | "vcenter" | "bottom";

function align(scene: Scene, ids: string[], how: Align): Scene {
  const nodes = scene.nodes.filter((n) => ids.includes(n.id) && !n.locked);
  // One node lines up with the artboard; several line up with each other.
  const target = nodes.length === 1 ? { x: 0, y: 0, width: scene.width, height: scene.height } : selectionBounds(nodes);
  if (!target) return scene;
  return updateNodes(scene, nodes.map((n) => n.id), (n) => {
    const b = selectionBounds([n])!;
    const dx =
      how === "left" ? target.x - b.x : how === "right" ? target.x + target.width - (b.x + b.width) : how === "hcenter" ? target.x + target.width / 2 - (b.x + b.width / 2) : 0;
    const dy =
      how === "top" ? target.y - b.y : how === "bottom" ? target.y + target.height - (b.y + b.height) : how === "vcenter" ? target.y + target.height / 2 - (b.y + b.height / 2) : 0;
    return dx || dy ? { ...n, x: round(n.x + dx), y: round(n.y + dy) } : n;
  });
}

const alignments: { how: Align; label: string; icon: LucideIcon }[] = [
  { how: "left", label: "Align left", icon: AlignStartVerticalIcon },
  { how: "hcenter", label: "Align centers horizontally", icon: AlignCenterVerticalIcon },
  { how: "right", label: "Align right", icon: AlignEndVerticalIcon },
  { how: "top", label: "Align top", icon: AlignStartHorizontalIcon },
  { how: "vcenter", label: "Align centers vertically", icon: AlignCenterHorizontalIcon },
  { how: "bottom", label: "Align bottom", icon: AlignEndHorizontalIcon },
];

const textAligns: { value: TextAlign; label: string; icon: LucideIcon }[] = [
  { value: "left", label: "Align text left", icon: TextAlignStartIcon },
  { value: "center", label: "Center text", icon: TextAlignCenterIcon },
  { value: "right", label: "Align text right", icon: TextAlignEndIcon },
];

const weights = [
  { value: "400", label: "Regular" },
  { value: "500", label: "Medium" },
  { value: "600", label: "Semibold" },
  { value: "700", label: "Bold" },
];

export function PropertiesPanel({
  history,
  selection,
  colors,
  name,
  onRename,
  readOnly,
}: {
  history: SceneHistory;
  selection: string[];
  colors: BrandColor[];
  name: string;
  onRename: (name: string) => void;
  readOnly: boolean;
}) {
  const { scene } = history;
  const selected = scene.nodes.filter((n) => selection.includes(n.id));
  const change = (update: (n: DesignNode) => DesignNode) =>
    history.commit((s) => updateNodes(s, selected.map((n) => n.id), (n) => (n.locked ? n : relayoutIfText(update(n)))));

  if (selected.length === 0) {
    return <ArtboardProperties history={history} colors={colors} name={name} onRename={onRename} readOnly={readOnly} />;
  }
  if (readOnly) {
    return (
      <PanelSection title="Selection">
        <p className="text-sm text-muted-foreground">
          {selected.length === 1 ? selected[0].name : `${selected.length} layers`}. You can look but not change this design
        </p>
      </PanelSection>
    );
  }

  const single = selected.length === 1 ? selected[0] : null;
  const first = selected[0];
  const fillable = selected.filter((n) => n.type !== "image" && !(n.type === "path" && !n.closed));
  const strokable = selected.filter((n) => n.type === "rect" || n.type === "ellipse" || n.type === "path");
  const texts = selected.filter((n): n is TextNode => n.type === "text");

  return (
    <div className="flex flex-col">
      <PanelSection title={single ? single.name : `${selected.length} layers`}>
        <div className="flex flex-wrap gap-0.5">
          {alignments.map((a) => (
            <IconToggle key={a.how} label={a.label} icon={a.icon} onClick={() => history.commit((s) => align(s, selection, a.how))} />
          ))}
        </div>
      </PanelSection>
      <Separator />
      {single && (
        <>
          <PanelSection title="Position and size">
            <div className="grid grid-cols-2 gap-2">
              <NumberField label="X" value={single.x} onCommit={(x) => change((n) => ({ ...n, x }))} />
              <NumberField label="Y" value={single.y} onCommit={(y) => change((n) => ({ ...n, y }))} />
              <NumberField label="W" value={single.width} min={1} onCommit={(width) => change((n) => ({ ...n, width }))} />
              <NumberField
                label="H"
                value={single.height}
                min={1}
                disabled={single.type === "text"}
                onCommit={(height) => change((n) => ({ ...n, height }))}
              />
              <NumberField label="↻" value={single.rotation} suffix="°" onCommit={(r) => change((n) => ({ ...n, rotation: ((r % 360) + 360) % 360 }))} />
            </div>
          </PanelSection>
          <Separator />
        </>
      )}
      <PanelSection title="Opacity">
        <NumberField
          label=""
          value={Math.round(first.opacity * 100)}
          min={0}
          max={100}
          suffix="%"
          onCommit={(v) => change((n) => ({ ...n, opacity: v / 100 }))}
        />
      </PanelSection>
      {fillable.length > 0 && (
        <>
          <Separator />
          <PanelSection title={texts.length === selected.length ? "Color" : "Fill"}>
            <PaintPicker
              label="Fill"
              value={"fill" in fillable[0] ? fillable[0].fill : null}
              colors={colors}
              allowNone={texts.length !== selected.length}
              onChange={(fill) => change((n) => ("fill" in n && (n.type !== "path" || n.closed) ? { ...n, fill } : n))}
            />
          </PanelSection>
        </>
      )}
      {strokable.length > 0 && (
        <>
          <Separator />
          <PanelSection title="Stroke">
            <PaintPicker
              label="Stroke"
              value={"stroke" in strokable[0] ? strokable[0].stroke : null}
              colors={colors}
              allowNone
              onChange={(stroke) => change((n) => ("stroke" in n ? { ...n, stroke } : n))}
            />
            <NumberField
              label=""
              value={"strokeWidth" in strokable[0] ? strokable[0].strokeWidth : 0}
              min={0}
              max={500}
              suffix="px"
              onCommit={(strokeWidth) => change((n) => ("strokeWidth" in n ? { ...n, strokeWidth } : n))}
            />
          </PanelSection>
        </>
      )}
      {single?.type === "rect" && (
        <>
          <Separator />
          <PanelSection title="Corner radius">
            <NumberField label="" value={single.radius} min={0} suffix="px" onCommit={(radius) => change((n) => (n.type === "rect" ? { ...n, radius } : n))} />
          </PanelSection>
        </>
      )}
      {texts.length === selected.length && (
        <>
          <Separator />
          <TextProperties node={texts[0]} change={change} />
        </>
      )}
    </div>
  );
}

function relayoutIfText(node: DesignNode) {
  return node.type === "text" ? layoutText(node) : node;
}

function TextProperties({ node, change }: { node: TextNode; change: (update: (n: DesignNode) => DesignNode) => void }) {
  const families = (Object.keys(fontNames) as FontFamily[]).map((f) => ({ value: f, label: fontNames[f] }));
  const text = (update: (n: TextNode) => TextNode) => change((n) => (n.type === "text" ? update(n) : n));
  return (
    <PanelSection title="Text">
      <Select items={families} value={node.fontFamily} onValueChange={(v) => v && text((n) => ({ ...n, fontFamily: v as FontFamily }))}>
        <SelectTrigger size="sm" aria-label="Font" className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {families.map((f) => (
            <SelectItem key={f.value} value={f.value}>
              {f.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      <div className="grid grid-cols-2 gap-2">
        <Select items={weights} value={String(node.fontWeight)} onValueChange={(v) => v && text((n) => ({ ...n, fontWeight: Number(v) as TextNode["fontWeight"] }))}>
          <SelectTrigger size="sm" aria-label="Weight" className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {weights.map((w) => (
              <SelectItem key={w.value} value={w.value}>
                {w.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <NumberField label="" value={node.fontSize} min={1} max={2000} suffix="px" onCommit={(fontSize) => text((n) => ({ ...n, fontSize }))} />
      </div>
      <div className="flex items-center justify-between gap-2">
        <div className="flex gap-0.5">
          {textAligns.map((a) => (
            <IconToggle key={a.value} label={a.label} icon={a.icon} pressed={node.align === a.value} onClick={() => text((n) => ({ ...n, align: a.value }))} />
          ))}
        </div>
        <div className="w-24">
          <NumberField label="" value={node.lineHeight} min={0.5} max={4} step={0.05} onCommit={(lineHeight) => text((n) => ({ ...n, lineHeight }))} />
        </div>
      </div>
      <p className="text-xs text-muted-foreground">Double-click the text on the artboard to edit it</p>
    </PanelSection>
  );
}

function ArtboardProperties({
  history,
  colors,
  name,
  onRename,
  readOnly,
}: {
  history: SceneHistory;
  colors: BrandColor[];
  name: string;
  onRename: (name: string) => void;
  readOnly: boolean;
}) {
  const { scene } = history;
  const preset = formats.find((f) => f.width === scene.width && f.height === scene.height);
  const presetItems = [...formats.map((f) => ({ value: f.id, label: `${f.name}` })), { value: "custom", label: "Custom" }];
  const resize = (width: number, height: number) => history.commit((s) => (s.width === width && s.height === height ? s : { ...s, width, height }));
  const backgrounds: BrandColor[] = [{ name: "White", hex: "#ffffff" }, ...colors];

  return (
    <div className="flex flex-col">
      <PanelSection title="Design">
        <Input
          aria-label="Design name"
          defaultValue={name}
          key={name}
          maxLength={100}
          disabled={readOnly}
          onKeyDown={(e) => {
            e.stopPropagation();
            if (e.key === "Enter") (e.target as HTMLInputElement).blur();
          }}
          onBlur={(e) => {
            const next = e.target.value.trim();
            if (next && next !== name) onRename(next);
            else e.target.value = name;
          }}
          className="h-8"
        />
      </PanelSection>
      <Separator />
      <PanelSection title="Artboard">
        <Select
          items={presetItems}
          value={preset?.id ?? "custom"}
          disabled={readOnly}
          onValueChange={(v) => {
            const f = formats.find((x) => x.id === v);
            if (f) resize(f.width, f.height);
          }}
        >
          <SelectTrigger size="sm" aria-label="Artboard format" className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {presetItems.map((f) => (
              <SelectItem key={f.value} value={f.value} disabled={f.value === "custom"}>
                {f.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <div className="grid grid-cols-2 gap-2">
          <NumberField label="W" value={scene.width} min={1} max={10000} disabled={readOnly} onCommit={(w) => resize(Math.round(w), scene.height)} />
          <NumberField label="H" value={scene.height} min={1} max={10000} disabled={readOnly} onCommit={(h) => resize(scene.width, Math.round(h))} />
        </div>
      </PanelSection>
      <Separator />
      <PanelSection title="Background">
        {readOnly ? (
          <span className="flex items-center gap-2 font-mono text-xs uppercase">
            <span className="size-6 rounded-md ring-1 ring-foreground/15 ring-inset" style={{ backgroundColor: scene.background }} />
            {scene.background}
          </span>
        ) : (
          <PaintPicker
            label="Background"
            value={scene.background}
            colors={backgrounds}
            allowNone={false}
            onChange={(paint) => paint && history.commit((s) => (s.background === paint ? s : { ...s, background: paint }))}
          />
        )}
      </PanelSection>
    </div>
  );
}

