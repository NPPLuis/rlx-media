"use client";

import { useEffect, useState } from "react";
import { DownloadIcon, PrinterIcon } from "@/components/icons";

import { FONT_URL, buildPng, download, fileName, toDataUrl } from "@/components/design/editor/export";
import { measure } from "@/components/design/editor/state";
import { Button } from "@/components/ui/button";
import type { Card } from "@/lib/loyalty/card";
import { POSTER, posterSvg } from "@/lib/loyalty/poster";
import "@/components/design/editor/design.css";

import { BlobImage } from "./blob-image";
import { readPicture } from "./pictures";

/** A4 at 300 dots per inch. */
const PRINT_SCALE = 2480 / POSTER.width;

/**
 * The poster for the counter or the window, to look at, download and print.
 * `logo` is where the card's logo loads from, null for a card without one, and
 * `address` is what the QR code opens.
 */
export function Poster({ card, brandName, logo, address }: { card: Card; brandName: string; logo: string | null; address: string }) {
  const [poster, setPoster] = useState<{ svg: string; image: Blob } | null>(null);
  const [problem, setProblem] = useState<string>();
  const [working, setWorking] = useState(false);

  useEffect(() => {
    let live = true;
    // The lines are measured, so the font has to be there first.
    Promise.all([toDataUrl(FONT_URL), logo ? embedLogo(logo) : null, document.fonts.load('600 16px "Geist Design"')])
      .then(([font, drawn]) => posterSvg({ card, brandName, address, logo: drawn, font, measure }))
      .then(
        (svg) => live && setPoster({ svg, image: new Blob([svg], { type: "image/svg+xml" }) }),
        () => live && setProblem("The poster could not be made. Reload the page to try again"),
      );
    return () => {
      live = false;
    };
  }, [card, brandName, address, logo]);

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
    <div className="flex flex-col gap-6 sm:flex-row sm:items-center sm:gap-8">
      <div className="aspect-[210/297] w-full max-w-52 shrink-0 overflow-hidden rounded-sm bg-muted shadow-art">
        {poster && <BlobImage blob={poster.image} className="size-full" />}
      </div>
      <div className="flex flex-col items-start gap-4">
        <p className="max-w-xs text-sm text-pretty text-muted-foreground">
          An A4 page for the counter or the window. The QR code opens <span className="wrap-anywhere text-foreground">{address}</span>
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

/** The logo as a data URL, and whether it is a cut-out that needs a color behind it. */
async function embedLogo(address: string) {
  const response = await fetch(address);
  if (!response.ok) throw new Error(`The logo answered ${response.status}`);
  const { png, cutout } = await readPicture(await response.blob(), "logo");
  const url = URL.createObjectURL(png);
  try {
    return { url: await toDataUrl(url), framed: cutout.length > 0 };
  } finally {
    URL.revokeObjectURL(url);
  }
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
