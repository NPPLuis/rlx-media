export { cn } from "cn"

/** Keeps a size or a date on one line where the text around it wraps. */
export const unbroken = (text: string) => text.replaceAll(" ", "\u00a0")
