"use client"

import { useEffect, useRef } from "react"
import Link from "next/link"
import { cn } from "cn"

type LinkTab = { href: string; label: string; count?: number; current: boolean }

/** Places next to each other, one of which is open. On a phone the row scrolls, up to the edges of the screen, and starts at the open one. */
export function LinkTabs({ label, links, className }: { label: string; links: LinkTab[]; className?: string }) {
  const bar = useRef<HTMLElement>(null)
  const open = links.find((link) => link.current)?.href

  useEffect(() => {
    const link = bar.current?.querySelector<HTMLElement>("[aria-current]")
    if (link && bar.current) bar.current.scrollLeft = link.offsetLeft - (bar.current.clientWidth - link.offsetWidth) / 2
  }, [open])

  return (
    <nav ref={bar} aria-label={label} className={cn("relative -mx-5 flex gap-1 overflow-x-auto px-5 py-0.5 [scrollbar-width:none] sm:mx-0 sm:px-0", className)}>
      {links.map((link) => (
        <Link
          key={link.href}
          href={link.href}
          aria-current={link.current ? "page" : undefined}
          className={cn(
            "flex h-8 shrink-0 items-center gap-1.5 rounded-lg px-3 text-sm font-medium transition-colors pointer-coarse:h-11",
            link.current ? "bg-muted" : "text-muted-foreground hover:text-foreground"
          )}
        >
          {link.label}
          {link.count !== undefined && <span className="font-normal text-muted-foreground tabular-nums">{link.count.toLocaleString("en-GB")}</span>}
        </Link>
      ))}
    </nav>
  )
}
