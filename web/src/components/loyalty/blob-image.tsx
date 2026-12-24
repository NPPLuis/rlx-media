"use client";

import { useCallback } from "react";

/**
 * Shows an image that only exists in the page. Its address is made when the
 * element appears and freed when it goes, also when Next.js hides the page and
 * shows it again.
 */
export function BlobImage({ blob, className }: { blob: Blob; className?: string }) {
  const attach = useCallback(
    (image: HTMLImageElement) => {
      const url = URL.createObjectURL(blob);
      image.src = url;
      return () => URL.revokeObjectURL(url);
    },
    [blob],
  );
  // eslint-disable-next-line @next/next/no-img-element -- there is no address the image optimizer could load
  return <img ref={attach} alt="" className={className} />;
}
