"use client";

import { useState, useTransition } from "react";

import { uploadResource } from "@/app/dashboard/brands/library-actions";
import { FileButton } from "@/components/forms/file-button";
import { UploadIcon } from "@/components/icons";
import { Button } from "@/components/ui/button";
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";

/** Uploads files into the folder being browsed, one after the other, and says which ones did not make it. */
export function UploadFile({ brandId, folderId, label = "Upload" }: { brandId: string; folderId: string | null; label?: string }) {
  const [problems, setProblems] = useState<string[]>([]);
  const [step, setStep] = useState("");
  const [pending, start] = useTransition();

  const upload = (files: File[]) =>
    start(async () => {
      const failed: string[] = [];
      for (const [i, file] of files.entries()) {
        setStep(files.length > 1 ? `Uploading ${i + 1} of ${files.length}` : "Uploading");
        const form = new FormData();
        form.set("file", file);
        const result = await uploadResource(brandId, folderId, {}, form).catch(() => ({ message: "it did not reach the server" }));
        const problem = ("fields" in result ? result.fields?.file : undefined) ?? result.message;
        if (problem) failed.push(`${file.name}: ${problem}`);
      }
      setProblems(failed);
    });

  return (
    <>
      <FileButton multiple disabled={pending} aria-busy={pending} onFiles={upload}>
        <UploadIcon data-icon="inline-start" />
        {pending ? step : label}
      </FileButton>
      <Dialog open={problems.length > 0} onOpenChange={(open) => !open && setProblems([])}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>{problems.length > 1 ? "Some files were not uploaded" : "The file was not uploaded"}</DialogTitle>
            <DialogDescription render={<div className="flex flex-col gap-1.5" />}>
              {problems.map((problem) => (
                <span key={problem} className="break-words">
                  {problem}
                </span>
              ))}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter className="mt-6">
            <DialogClose render={<Button />}>OK</DialogClose>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
