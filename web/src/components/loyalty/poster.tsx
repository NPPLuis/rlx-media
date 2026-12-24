"use client";

import { useEffect, useState } from "react";
import { DownloadIcon, PrinterIcon } from "lucide-react";

import { FONT_URL, buildPng, download, fileName, toDataUrl } from "@/components/design/editor/export";
import { measure } from "@/components/design/editor/state";
import { Button } from "@/components/ui/button";
import type { Card } from "@/lib/loyalty/card";
import { POSTER, posterSvg } from "@/lib/loyalty/poster";
import "@/components/design/editor/design.css";

import { BlobImage } from "./blob-image";
import type { Picture } from "./pictures";

/** A4 at 300 dots per inch. */
const PRINT_SCALE = 2480 / POSTER.width;

/** The poster for the counter or the window, to look at, download and print. */
export function Poster({ card, brandName, logo, address }: { card: Card; brandName: string; logo: Picture | null; address: string }) {
  const [poster, setPoster] = useState<{ svg: string; image: Blob } | null>(null);
  const [problem, setProblem] = useState<string>();
  const [working, setWorking] = useState(false);
  const png = logo?.png;
  const framed = (logo?.cutout.length ?? 0) > 0;

  useEffect(() => {
    let live = true;
    const draw = async () => {
      const picture = png && URL.createObjectURL(png);
      try {
        // The lines are measured, so the font has to be there first.
        const [font, url] = await Promise.all([toDataUrl(FONT_URL), picture ? toDataUrl(picture) : null, document.fonts.load('600 16px "Geist Design"')]);
        const svg = posterSvg({ card, brandName, address, logo: url ? { url, framed } : null, font, measure });
        if (live) setPoster({ svg, image: new Blob([svg], { type: "image/svg+xml" }) });
      } catch {
        if (live) setProblem("The poster could not be made. Reload the page to try again");
      } finally {
        if (picture) URL.revokeObjectURL(picture);
      }
    };
    void draw();
    return () => {
      live = false;
    };
  }, [card, brandName, address, png, framed]);

  const name = (extension: string) => fileName(`${brandName} poster`, extension);
  const savePng = async () => {
    if (!poster) return;
    setWorking(true);
    setProblem(undefined);
    try {
      download(await buildPng(poster.svg, POSTER, PRINT_SCALE), name("png"));
    } catch {
      setProblem("This browser could not make the PNG. Download the SVG instead");
    } finally {
      setWorking(false);
    }
  };

  return (
    <div className="flex flex-col gap-6 sm:flex-row sm:items-start sm:gap-10">
      <div className="aspect-[210/297] w-full max-w-64 shrink-0 overflow-hidden rounded-lg bg-muted">
        {poster && <BlobImage blob={poster.image} className="size-full" />}
      </div>
      <div className="flex flex-col items-start gap-4">
        <p className="max-w-sm text-sm text-pretty text-muted-foreground">
          An A4 page for the counter or the window. The QR code opens <span className="break-all text-foreground">{address}</span>
        </p>
        <div className="flex flex-wrap gap-2">
          <Button type="button" disabled={!poster} onClick={() => poster && print(poster.svg)}>
            <PrinterIcon data-icon="inline-start" />
            Print
          </Button>
          <Button type="button" variant="outline" disabled={!poster || working} aria-busy={working} onClick={() => void savePng()}>
            <DownloadIcon data-icon="inline-start" />
            PNG
          </Button>
          <Button type="button" variant="outline" disabled={!poster} onClick={() => poster && download(poster.image, name("svg"))}>
            <DownloadIcon data-icon="inline-start" />
            SVG
          </Button>
        </div>
        <p role="alert" className="text-sm text-destructive empty:hidden">
          {problem}
        </p>
      </div>
    </div>
  );
}

/** Prints the poster alone, on one A4 page, from a frame that holds nothing else. */
function print(svg: string) {
  const frame = document.createElement("iframe");
  frame.title = "Poster";
  // Out of sight but not hidden: some browsers print a hidden frame empty.
  frame.style.cssText = "position:fixed;right:0;bottom:0;width:0;height:0;border:0";
  frame.onload = () => {
    const page = frame.contentWindow!;
    page.onafterprint = () => frame.remove();
    void page.document.fonts.ready.then(() => {
      page.focus();
      page.print();
    });
  };
  frame.srcdoc = `<!doctype html><title>Poster</title><style>@page{size:A4;margin:0}html,body{margin:0;height:100%}svg{display:block;width:100%;height:100vh;print-color-adjust:exact;-webkit-print-color-adjust:exact}</style>${svg}`;
  document.body.appendChild(frame);
}
