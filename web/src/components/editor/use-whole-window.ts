import { useEffect } from "react";

/** Lets an editor have the strip that other pages keep free for a scrollbar. */
export function useWholeWindow() {
  useEffect(() => {
    const { style } = document.documentElement;
    style.scrollbarGutter = "auto";
    return () => {
      style.scrollbarGutter = "";
    };
  }, []);
}
