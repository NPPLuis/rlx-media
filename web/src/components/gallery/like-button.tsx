"use client";

import { useActionState } from "react";
import { HeartIcon } from "@/components/icons";

import { setTemplateLike } from "@/app/gallery/actions";
import { Button } from "@/components/ui/button";

/** Likes a template or takes the like back. The page refreshes with the new count. */
export function LikeButton({ templateId, liked }: { templateId: string; liked: boolean }) {
  const [state, run, pending] = useActionState(async () => setTemplateLike(templateId, !liked), {});
  return (
    <form action={run} className="flex flex-col items-start gap-1">
      <Button type="submit" variant={liked ? "default" : "outline"} disabled={pending} aria-busy={pending} aria-pressed={liked}>
        <HeartIcon aria-hidden="true" className={liked ? "fill-current" : undefined} />
        {liked ? "Liked" : "Like"}
      </Button>
      {state.message && (
        <p role="alert" className="text-xs text-destructive">
          {state.message}
        </p>
      )}
    </form>
  );
}
