"use client";

import { useRef, type ComponentProps, type ReactNode } from "react";

import { Button } from "@/components/ui/button";
import { listButton } from "@/components/ui/list";
import { cn } from "@/lib/utils";

type FileButtonProps = {
  accept?: string;
  multiple?: boolean;
  onFiles: (files: File[]) => void;
  /** As a row of a list. */
  row?: boolean;
  disabled?: boolean;
  children: ReactNode;
} & Pick<ComponentProps<typeof Button>, "variant" | "size" | "className" | "aria-busy" | "aria-describedby">;

/** A button that opens the device's file chooser and hands over what was picked. */
export function FileButton({ accept, multiple = false, onFiles, row = false, className, variant, size, ...button }: FileButtonProps) {
  const picker = useRef<HTMLInputElement>(null);
  const open = () => picker.current?.click();
  return (
    <>
      {row ? (
        <button type="button" onClick={open} className={cn(listButton, "text-link disabled:opacity-50", className)} {...button} />
      ) : (
        <Button type="button" onClick={open} variant={variant} size={size} className={className} {...button} />
      )}
      {/* The button stands in for it, also for the keyboard. */}
      <input
        ref={picker}
        type="file"
        accept={accept}
        multiple={multiple}
        tabIndex={-1}
        aria-hidden="true"
        className="sr-only"
        onChange={(event) => {
          const files = [...(event.target.files ?? [])];
          // Lets the same file be picked again.
          event.target.value = "";
          if (files.length > 0) onFiles(files);
        }}
      />
    </>
  );
}
