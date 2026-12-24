"use client";

import { useEffect, useState } from "react";
import Link from "next/link";

import { listBrandImages, type BrandImage } from "@/app/design/actions";
import { buttonVariants } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";

import { imageUrl } from "./node-view";

/** Chooses one of the brand's image files, such as to place on the artboard. */
export function ImagePicker({
  brandId,
  open,
  onOpenChange,
  onPick,
  title = "Place an image",
}: {
  brandId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onPick: (image: BrandImage, size: { width: number; height: number }) => void;
  title?: string;
}) {
  const [images, setImages] = useState<BrandImage[] | null | undefined>(undefined);

  useEffect(() => {
    if (!open) return;
    let live = true;
    listBrandImages(brandId).then((result) => live && setImages(result));
    return () => {
      live = false;
    };
  }, [open, brandId]);

  const pick = (image: BrandImage) => {
    // The natural size decides the proportions of the placed image.
    const element = new Image();
    element.onload = () => onPick(image, { width: element.naturalWidth || 400, height: element.naturalHeight || 400 });
    element.onerror = () => onPick(image, { width: 400, height: 400 });
    element.src = imageUrl(brandId, image.id);
    onOpenChange(false);
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>Images come from the brand&apos;s files</DialogDescription>
        </DialogHeader>
        {images === undefined ? (
          <div className="grid grid-cols-3 gap-3 sm:grid-cols-4">
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className="aspect-square w-full" />
            ))}
          </div>
        ) : images === null ? (
          <p role="alert" className="text-sm text-destructive">
            The brand&apos;s files could not be loaded. Try again in a moment
          </p>
        ) : images.length === 0 ? (
          <div className="flex flex-col items-start gap-3">
            <p className="text-sm text-muted-foreground">This brand has no image files yet</p>
            <Link href={`/dashboard/brands/${brandId}/files`} className={buttonVariants({ variant: "outline" })}>
              Upload images to Files
            </Link>
          </div>
        ) : (
          <ul className="grid max-h-[60vh] grid-cols-3 gap-3 overflow-y-auto sm:grid-cols-4">
            {images.map((image) => (
              <li key={image.id}>
                <button
                  type="button"
                  onClick={() => pick(image)}
                  className="flex w-full flex-col gap-1.5 rounded-lg p-1 text-left transition-colors outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
                >
                  {/* eslint-disable-next-line @next/next/no-img-element -- brand files come through our own route, not the image optimizer */}
                  <img
                    src={imageUrl(brandId, image.id)}
                    alt=""
                    className="aspect-square w-full rounded-md bg-muted object-contain"
                    loading="lazy"
                  />
                  <span className="truncate text-xs text-muted-foreground">{image.name}</span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </DialogContent>
    </Dialog>
  );
}
