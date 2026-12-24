"use client";

import { useState } from "react";
import {
  AlignMiddleIcon,
  AlignCenterIcon,
  AlignBottomIcon,
  AlignRightIcon,
  AlignTopIcon,
  AlignLeftIcon,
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
  type Icon,
} from "@/components/icons";

import { IconToggle } from "@/components/editor/icon-toggle";
import { NumberField, quietBox, quietSelect } from "@/components/editor/number-field";
import { PanelSection } from "@/components/editor/panel-section";
import { ColorPicker } from "@/components/forms/color-picker";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { BrandColor } from "@/lib/brands/api";
import { familyKey, fontFamilies, fontKey, type BrandFont } from "@/lib/brands/fonts";
import { formatOf, formats } from "@/lib/design/formats";
import {
  fontNames,
  round,
  selectionBounds,
  type DesignNode,
  type FontFamily,
  type FontWeight,
  type Scene,
  type TextAlign,
  type TextNode,
} from "@/lib/design/scene";
import { cn } from "@/lib/utils";

import { layoutText, updateNodes, type SceneHistory } from "./state";

// Tools ---------------------------------------------------------------------------

export const typeIcons: Record<DesignNode["type"], Icon> = {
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
    return <p className="px-4 pb-2 text-xs text-muted-foreground">Nothing on the artboard yet. Pick a tool and draw</p>;
  }

  return (
    <ul className="flex flex-col gap-px px-2" aria-label="Layers, front first">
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
              "group flex h-8 items-center gap-2.5 rounded-md pr-0.5 pl-2 text-xs pointer-coarse:h-11 pointer-coarse:text-sm",
              active ? "bg-primary/14 font-medium" : "hover:bg-muted",
              over === node.id && dragged !== node.id && "inset-ring-2 inset-ring-primary",
              !node.visible && "opacity-60",
            )}
          >
            <Icon className={active ? "text-link" : "text-muted-foreground"} />
            {renaming === node.id ? (
              <Input
                autoFocus
                aria-label="Layer name"
                defaultValue={node.name}
                maxLength={60}
                className="h-6 rounded-sm px-1.5 text-xs pointer-coarse:h-8"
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
                aria-pressed={active}
                className="h-full min-w-0 flex-1 truncate rounded-sm text-left"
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
              <span className={cn("flex shrink-0", !node.locked && node.visible && "pointer-fine:opacity-0 pointer-fine:group-hover:opacity-100 pointer-fine:group-focus-within:opacity-100")}>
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

const alignments: { how: Align; label: string; icon: Icon }[] = [
  { how: "left", label: "Align left", icon: AlignLeftIcon },
  { how: "hcenter", label: "Align centers horizontally", icon: AlignCenterIcon },
  { how: "right", label: "Align right", icon: AlignRightIcon },
  { how: "top", label: "Align top", icon: AlignTopIcon },
  { how: "vcenter", label: "Align centers vertically", icon: AlignMiddleIcon },
  { how: "bottom", label: "Align bottom", icon: AlignBottomIcon },
];

const textAligns: { value: TextAlign; label: string; icon: Icon }[] = [
  { value: "left", label: "Align text left", icon: TextAlignStartIcon },
  { value: "center", label: "Center text", icon: TextAlignCenterIcon },
  { value: "right", label: "Align text right", icon: TextAlignEndIcon },
];

const weights = [
  { value: "100", label: "Thin" },
  { value: "200", label: "Extra light" },
  { value: "300", label: "Light" },
  { value: "400", label: "Regular" },
  { value: "500", label: "Medium" },
  { value: "600", label: "Semibold" },
  { value: "700", label: "Bold" },
  { value: "800", label: "Extra bold" },
  { value: "900", label: "Black" },
];

const BRAND_PREFIX = "brand:";

/** The text with a built-in family and no brand font. */
function withFamily(node: TextNode, fontFamily: FontFamily): TextNode {
  const next: TextNode = { ...node, fontFamily };
  delete next.brandFont;
  return next;
}

export function PropertiesPanel({
  history,
  selection,
  colors,
  fonts,
  name,
  onRename,
  readOnly,
}: {
  history: SceneHistory;
  selection: string[];
  colors: BrandColor[];
  /** The brand's font files; the text section offers their families first. */
  fonts: BrandFont[];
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
        <p className="text-xs text-muted-foreground">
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

  const rect = single?.type === "rect" ? single : null;
  return (
    <div className="flex flex-col">
      <PanelSection title={single ? single.name : `${selected.length} layers`}>
        <div className="-mx-1.5 flex justify-between">
          {alignments.map((a) => (
            <IconToggle key={a.how} label={a.label} icon={a.icon} onClick={() => history.commit((s) => align(s, selection, a.how))} />
          ))}
        </div>
        <div className="grid grid-cols-2 gap-2">
          {single && (
            <>
              <NumberField label="X" name="X position" value={single.x} onCommit={(x) => change((n) => ({ ...n, x }))} />
              <NumberField label="Y" name="Y position" value={single.y} onCommit={(y) => change((n) => ({ ...n, y }))} />
              <NumberField label="W" name="Width" value={single.width} min={1} onCommit={(width) => change((n) => ({ ...n, width }))} />
              <NumberField
                label="H"
                name="Height"
                value={single.height}
                min={1}
                disabled={single.type === "text"}
                onCommit={(height) => change((n) => ({ ...n, height }))}
              />
              <NumberField
                label="Turn"
                name="Rotation"
                value={single.rotation}
                suffix="°"
                onCommit={(r) => change((n) => ({ ...n, rotation: ((r % 360) + 360) % 360 }))}
              />
            </>
          )}
          {rect && (
            <NumberField
              label="Corners"
              name="Corner radius"
              value={rect.radius}
              min={0}
              onCommit={(radius) => change((n) => (n.type === "rect" ? { ...n, radius } : n))}
            />
          )}
          <NumberField
            label="Opacity"
            value={Math.round(first.opacity * 100)}
            min={0}
            max={100}
            suffix="%"
            onCommit={(v) => change((n) => ({ ...n, opacity: v / 100 }))}
          />
        </div>
      </PanelSection>
      {texts.length === selected.length && <TextProperties node={texts[0]} fonts={fonts} change={change} />}
      {fillable.length > 0 && (
        <PanelSection title={texts.length === selected.length ? "Color" : "Fill"}>
          <ColorPicker
            label="Fill"
            value={"fill" in fillable[0] ? fillable[0].fill : null}
            colors={colors}
            allowNone={texts.length !== selected.length}
            onChange={(fill) => change((n) => ("fill" in n && (n.type !== "path" || n.closed) ? { ...n, fill } : n))}
          />
        </PanelSection>
      )}
      {strokable.length > 0 && (
        <PanelSection title="Stroke">
          <ColorPicker
            label="Stroke"
            value={"stroke" in strokable[0] ? strokable[0].stroke : null}
            colors={colors}
            allowNone
            onChange={(stroke) => change((n) => ("stroke" in n ? { ...n, stroke } : n))}
          />
          <NumberField
            label="Width"
            name="Stroke width"
            value={"strokeWidth" in strokable[0] ? strokable[0].strokeWidth : 0}
            min={0}
            max={500}
            suffix="px"
            onCommit={(strokeWidth) => change((n) => ("strokeWidth" in n ? { ...n, strokeWidth } : n))}
          />
        </PanelSection>
      )}
    </div>
  );
}

function relayoutIfText(node: DesignNode) {
  return node.type === "text" ? layoutText(node) : node;
}

function TextProperties({
  node,
  fonts,
  change,
}: {
  node: TextNode;
  fonts: BrandFont[];
  change: (update: (n: DesignNode) => DesignNode) => void;
}) {
  const brandFamilies = fontFamilies(fonts).map((f) => f.name);
  const current = node.brandFont ? brandFamilies.find((f) => familyKey(f) === familyKey(node.brandFont!)) : undefined;
  // A text copied from another brand keeps its font's name; say it is not here, and draw the fallback.
  const missing = node.brandFont && !current ? node.brandFont : undefined;
  const families = [
    ...brandFamilies.map((f) => ({ value: BRAND_PREFIX + f, label: f, brand: f })),
    ...(missing ? [{ value: BRAND_PREFIX + missing, label: `${missing}, not in this brand`, brand: undefined }] : []),
    ...(Object.keys(fontNames) as FontFamily[]).map((f) => ({ value: f, label: fontNames[f], brand: undefined })),
  ];
  const value = node.brandFont ? BRAND_PREFIX + (current ?? node.brandFont) : node.fontFamily;
  const text = (update: (n: TextNode) => TextNode) => change((n) => (n.type === "text" ? update(n) : n));
  const choose = (v: string) =>
    text((n) => (v.startsWith(BRAND_PREFIX) ? { ...n, brandFont: v.slice(BRAND_PREFIX.length) } : withFamily(n, v as FontFamily)));
  return (
    <PanelSection title="Text">
      <Select items={families} value={value} onValueChange={(v) => v && choose(v)}>
        <SelectTrigger size="sm" aria-label="Font" className={quietSelect}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {families.map((f) => (
            <SelectItem key={f.value} value={f.value} style={f.brand ? { fontFamily: `"${fontKey(f.brand)}", var(--font-sans)` } : undefined}>
              {f.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      <div className="grid grid-cols-2 gap-2">
        <Select items={weights} value={String(node.fontWeight)} onValueChange={(v) => v && text((n) => ({ ...n, fontWeight: Number(v) as FontWeight }))}>
          <SelectTrigger size="sm" aria-label="Weight" className={quietSelect}>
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
        <NumberField label="Size" value={node.fontSize} min={1} max={2000} onCommit={(fontSize) => text((n) => ({ ...n, fontSize }))} />
      </div>
      <div className="grid grid-cols-2 items-center gap-2">
        <div className="-ml-1.5 flex gap-0.5">
          {textAligns.map((a) => (
            <IconToggle key={a.value} label={a.label} icon={a.icon} pressed={node.align === a.value} onClick={() => text((n) => ({ ...n, align: a.value }))} />
          ))}
        </div>
        <NumberField label="Lines" name="Line height" value={node.lineHeight} min={0.5} max={4} step={0.05} onCommit={(lineHeight) => text((n) => ({ ...n, lineHeight }))} />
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
  const preset = formatOf(scene.width, scene.height);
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
          className={cn(quietBox, "px-2.5 inset-ring-0")}
        />
      </PanelSection>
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
          <SelectTrigger size="sm" aria-label="Artboard format" className={quietSelect}>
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
          <NumberField label="W" name="Width" value={scene.width} min={1} max={10000} disabled={readOnly} onCommit={(w) => resize(Math.round(w), scene.height)} />
          <NumberField label="H" name="Height" value={scene.height} min={1} max={10000} disabled={readOnly} onCommit={(h) => resize(scene.width, Math.round(h))} />
        </div>
        {preset?.safeZone && !readOnly && <p className="text-xs text-muted-foreground">{preset.safeZone.note}</p>}
      </PanelSection>
      <PanelSection title="Background">
        {readOnly ? (
          <span className="flex items-center gap-2 text-xs uppercase tabular-nums">
            <span className="size-6 rounded-md ring-1 ring-foreground/15 ring-inset" style={{ backgroundColor: scene.background }} />
            {scene.background}
          </span>
        ) : (
          <ColorPicker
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

