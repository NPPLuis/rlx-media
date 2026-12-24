"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";

import { listDesigns, openDesign } from "@/app/loyalty/actions";
import { buildPng, buildSvg } from "@/components/design/editor/export";
import { NodeView } from "@/components/design/editor/node-view";
import { useBrandFonts } from "@/components/fonts/use-brand-fonts";
import { buttonVariants } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import type { BrandFont } from "@/lib/brands/fonts";
import { formatOf } from "@/lib/design/formats";
import { readDocument } from "@/lib/design/scene";
import type { Design, DesignSummary } from "@/lib/designs/api";
import "@/components/design/editor/design.css";

import { readPicture, type Picture } from "./pictures";

const isCard = (design: { width: number; height: number }) => formatOf(design.width, design.height)?.id === "loyalty";

/** Chooses one of the brand's designs for the background of its card. */
export function DesignPicker({
  brandId,
  open,
  onOpenChange,
  onPick,
}: {
  brandId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onPick: (design: DesignSummary) => void;
}) {
  const [designs, setDesigns] = useState<DesignSummary[] | null | undefined>(undefined);

  useEffect(() => {
    if (!open) return;
    let live = true;
    listDesigns(brandId).then((result) => live && setDesigns(result));
    return () => {
      live = false;
    };
  }, [open, brandId]);

  // Designs made for a card first; the sort keeps the rest by last edit.
  const sorted = designs?.toSorted((a, b) => Number(isCard(b)) - Number(isCard(a)));

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Choose a design</DialogTitle>
          <DialogDescription>
            Designs in the Loyalty card format fit as they are. Others show their middle
          </DialogDescription>
        </DialogHeader>
        {sorted === undefined && designs === undefined ? (
          <Skeleton className="h-40 w-full" />
        ) : !sorted ? (
          <p role="alert" className="text-sm text-destructive">
            The designs could not be loaded. Try again in a moment
          </p>
        ) : sorted.length === 0 ? (
          <div className="flex flex-col items-start gap-3">
            <p className="text-sm text-muted-foreground">This brand has no designs yet</p>
            <Link href={`/design/${brandId}`} className={buttonVariants({ variant: "outline" })}>
              Make one in Design
            </Link>
          </div>
        ) : (
          <ul className="flex max-h-[60vh] flex-col overflow-y-auto">
            {sorted.map((design) => (
              <li key={design.id}>
                <button
                  type="button"
                  onClick={() => {
                    onPick(design);
                    onOpenChange(false);
                  }}
                  className="flex w-full items-center gap-3 rounded-lg p-2 text-left transition-colors outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
                >
                  <span className="flex size-10 shrink-0 items-center justify-center">
                    <span
                      aria-hidden="true"
                      className="max-h-full max-w-full rounded-sm bg-foreground/10 ring-1 ring-foreground/15"
                      style={{ aspectRatio: `${design.width} / ${design.height}`, [design.width >= design.height ? "width" : "height"]: "100%" }}
                    />
                  </span>
                  <span className="flex min-w-0 flex-col">
                    <span className="truncate text-sm font-medium">{design.name}</span>
                    <span className="text-xs text-muted-foreground tabular-nums">
                      {isCard(design) ? "Loyalty card" : `${design.width} × ${design.height}`}
                    </span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </DialogContent>
    </Dialog>
  );
}

type Drawn = { picture: Picture; version: number };

/** Opens a design and makes a PNG of it, the way the Design app exports one. It shows nothing. */
export function DesignPicture({
  brandId,
  fonts,
  designId,
  onDone,
  onFail,
}: {
  brandId: string;
  fonts: BrandFont[];
  designId: string;
  onDone: (drawn: Drawn) => void;
  onFail: () => void;
}) {
  const [design, setDesign] = useState<Design | null>(null);
  const [geist, setGeist] = useState(false);
  const brandFonts = useBrandFonts(brandId, fonts);
  const content = useRef<SVGGElement>(null);
  const scene = useMemo(() => design && readDocument(design.document, design.width, design.height), [design]);
  // Text breaks into lines by the width of its letters, so it is drawn once its fonts are here.
  const ready = design !== null && geist && (fonts.length === 0 || brandFonts > 0);

  // The latest callbacks, so a new one from the parent does not start over.
  const answer = useRef({ onDone, onFail });
  useEffect(() => {
    answer.current = { onDone, onFail };
  }, [onDone, onFail]);

  useEffect(() => {
    let live = true;
    openDesign(brandId, designId).then(
      (result) => live && (result ? setDesign(result) : answer.current.onFail()),
      () => live && answer.current.onFail(),
    );
    document.fonts.load('16px "Geist Design"').finally(() => live && setGeist(true));
    return () => {
      live = false;
    };
  }, [brandId, designId]);

  useEffect(() => {
    if (!ready || !scene || !content.current) return;
    let live = true;
    buildSvg(content.current, scene, { brandId, fonts })
      .then((svg) => buildPng(svg, scene, 1))
      .then((png) => readPicture(png, "background"))
      .then(
        (picture) => live && answer.current.onDone({ picture, version: design!.version }),
        () => live && answer.current.onFail(),
      );
    return () => {
      live = false;
    };
  }, [ready, scene, design, brandId, fonts]);

  if (!ready || !scene) return null;
  return (
    <svg aria-hidden="true" className="absolute size-0">
      <g ref={content}>
        <rect width={scene.width} height={scene.height} fill={scene.background} />
        {scene.nodes.map((node) => (
          <NodeView key={node.id} node={node} />
        ))}
      </g>
    </svg>
  );
}
