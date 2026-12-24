"use client";

// Makes the PNG files the loyalty service takes from the pictures a brand
// picks. The browser does it so the service never has to read other formats.

import type { PictureKind } from "@/lib/loyalty/card";
import { pixelColors } from "@/lib/loyalty/contrast";

export const PICTURE_TYPES = ["image/png", "image/jpeg", "image/webp", "image/svg+xml"];

/** The longest side of a logo or a stamp. Google asks for logos of at least this size. */
const MARK = 660;
/** The Loyalty card format of the Design app: as wide as the widest band and as high as the highest. */
const BAND = { width: 1125, height: 885 };
/** The proportions of the lowest band, Apple's. */
const WIDEST = 1125 / 432;

export type Picture = {
  png: Blob;
  /** The colors of a cut-out, such as most logos. Empty for a picture that hides everything behind it. */
  cutout: string[];
};
/** The card's pictures while it is edited. */
export type Pictures = Record<PictureKind, Picture | null>;

/** Makes a PNG no larger than the card can use. Throws when the file is not a picture. */
export async function readPicture(file: Blob, kind: PictureKind): Promise<Picture> {
  const image = await decode(file);
  let { naturalWidth: width, naturalHeight: height } = image;
  let scale = MARK / Math.max(width, height);
  if (kind === "background") {
    // The bands show the middle of a picture, so what sticks out of all of them stays here.
    width = Math.min(width, height * WIDEST);
    height = Math.min(height, (width * BAND.height) / BAND.width);
    scale = Math.max(BAND.width / width, BAND.height / height);
  }
  // Only a drawing gets larger without getting blurry.
  if (file.type !== "image/svg+xml") scale = Math.min(scale, 1);

  const { canvas, context } = newCanvas(width * scale, height * scale);
  context.drawImage(
    image,
    (image.naturalWidth - width) / 2,
    (image.naturalHeight - height) / 2,
    width,
    height,
    0,
    0,
    canvas.width,
    canvas.height,
  );
  const png = await new Promise<Blob>((resolve, reject) =>
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("The picture could not be made"))), "image/png"),
  );
  const { data } = sample(canvas);
  const opaque = data.every((value, i) => i % 4 !== 3 || value === 255);
  return { png, cutout: opaque ? [] : pixelColors(data) };
}

/** The colors stamps have to stand out from when a picture is behind them. */
export async function bandColors(png: Blob, card: string, overlay: string, opacity: number): Promise<string[]> {
  const image = await decode(png);
  const { data } = sample(image, (context, width, height) => {
    context.globalCompositeOperation = "destination-over";
    context.fillStyle = card;
    context.fillRect(0, 0, width, height);
    context.globalCompositeOperation = "source-over";
    context.globalAlpha = opacity / 100;
    context.fillStyle = overlay;
    context.fillRect(0, 0, width, height);
  });
  return pixelColors(data);
}

/** The pixels of a small copy, which tells light from dark well enough. */
function sample(picture: CanvasImageSource, then?: (context: CanvasRenderingContext2D, width: number, height: number) => void) {
  const { canvas, context } = newCanvas(64, 48);
  context.drawImage(picture, 0, 0, canvas.width, canvas.height);
  then?.(context, canvas.width, canvas.height);
  return context.getImageData(0, 0, canvas.width, canvas.height);
}

async function decode(file: Blob) {
  const url = URL.createObjectURL(file);
  try {
    const image = new Image();
    image.src = url;
    await image.decode();
    // A drawing without a size of its own has none to go by.
    if (!image.naturalWidth || !image.naturalHeight) throw new Error("The picture has no size");
    return image;
  } finally {
    URL.revokeObjectURL(url);
  }
}

function newCanvas(width: number, height: number) {
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(1, Math.round(width));
  canvas.height = Math.max(1, Math.round(height));
  const context = canvas.getContext("2d");
  if (!context) throw new Error("This browser cannot draw the picture");
  return { canvas, context };
}
