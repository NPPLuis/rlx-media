"use client";

import { familyKey, fontFamilies, fontFormat, fontKey, weightDescriptor, type BrandFont } from "@/lib/brands/fonts";
import type { Scene } from "@/lib/design/scene";

const SVG_NS = "http://www.w3.org/2000/svg";
export const FONT_URL = "/fonts/Geist-Variable.woff2";

export async function toDataUrl(url: string) {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`Could not load ${url}`);
  const blob = await response.blob();
  return await new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as string);
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(blob);
  });
}

/**
 * A standalone SVG of the artboard, copied from what the canvas draws, with
 * images and the font embedded so the file works anywhere.
 */
export async function buildSvg(content: SVGGElement, scene: Scene, brand: { brandId: string; fonts: BrandFont[] }) {
  const root = document.createElementNS(SVG_NS, "svg");
  root.setAttribute("xmlns", SVG_NS);
  root.setAttribute("width", String(scene.width));
  root.setAttribute("height", String(scene.height));
  root.setAttribute("viewBox", `0 0 ${scene.width} ${scene.height}`);

  const copy = content.cloneNode(true) as SVGGElement;
  copy.removeAttribute("clip-path");
  copy.removeAttribute("id");
  copy.querySelectorAll("[data-hit]").forEach((el) => el.remove());
  copy.querySelectorAll("[data-node-id]").forEach((el) => el.removeAttribute("data-node-id"));
  copy.querySelectorAll("[style]").forEach((el) => {
    // The node being edited is hidden on the canvas; the file shows it.
    if ((el as SVGElement).style.opacity === "0") el.removeAttribute("style");
  });

  await Promise.all(
    [...copy.querySelectorAll("image")].map(async (image) => {
      const href = image.getAttribute("href");
      if (href && !href.startsWith("data:")) image.setAttribute("href", await toDataUrl(href));
    }),
  );

  if (copy.querySelector("text")) {
    const style = document.createElementNS(SVG_NS, "style");
    const font = await toDataUrl(FONT_URL);
    const rules = [`@font-face{font-family:"Geist Design";src:url(${font}) format("woff2");font-weight:100 900}`];
    // Only the brand families the texts use, so the file does not carry fonts it never shows.
    const used = new Set(scene.nodes.flatMap((n) => (n.type === "text" && typeof n.brandFont === "string" ? [familyKey(n.brandFont)] : [])));
    const faces = fontFamilies(brand.fonts)
      .filter((family) => used.has(familyKey(family.name)))
      .flatMap((family) => family.faces);
    const embedded = await Promise.all(
      faces.map(async (face) => {
        try {
          const data = await toDataUrl(`/dashboard/brands/${brand.brandId}/files/${face.resource_id}`);
          return `@font-face{font-family:"${fontKey(face.name)}";src:url(${data}) format("${fontFormat(face.content_type)}");font-weight:${weightDescriptor(face.weight)}}`;
        } catch {
          // A file that cannot be loaded leaves the text in its fallback font, as on the canvas.
          return "";
        }
      }),
    );
    rules.push(...embedded.filter(Boolean));
    style.textContent = rules.join("");
    root.appendChild(style);
  }
  root.appendChild(copy);
  return new XMLSerializer().serializeToString(root);
}

/** Draws the SVG onto a canvas at `scale` and returns a PNG. */
export async function buildPng(svg: string, scene: Pick<Scene, "width" | "height">, scale: number) {
  const limit = 16384;
  const factor = Math.min(scale, limit / scene.width, limit / scene.height);
  const url = URL.createObjectURL(new Blob([svg], { type: "image/svg+xml" }));
  try {
    const image = new Image();
    image.decoding = "async";
    image.src = url;
    await image.decode();
    const canvas = document.createElement("canvas");
    canvas.width = Math.round(scene.width * factor);
    canvas.height = Math.round(scene.height * factor);
    const context = canvas.getContext("2d");
    if (!context) throw new Error("This browser cannot draw the image");
    context.drawImage(image, 0, 0, canvas.width, canvas.height);
    return await new Promise<Blob>((resolve, reject) =>
      canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("The image could not be made"))), "image/png"),
    );
  } finally {
    URL.revokeObjectURL(url);
  }
}

export function download(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

/** A file name from the design name: letters, digits and dashes. */
export function fileName(name: string, extension: string) {
  const base = name
    .normalize("NFKD")
    .replace(/[^\w\s-]/g, "")
    .trim()
    .replace(/\s+/g, "-")
    .toLowerCase();
  return `${base || "design"}.${extension}`;
}
