"use client";

import type { ReactNode } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";

import { BrandsIcon, FilmIcon, PenToolIcon, UsersIcon } from "@/components/icons";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

type What = { icon: ReactNode; title: string; description: string; back: { href: (brandId: string) => string; label: string } };

// The place to go back to is the list that the missing thing would be in.
const missing = {
  brand: {
    icon: <BrandsIcon />,
    title: "This brand is not available",
    description: "It was deleted, or you are not one of the people who work on it",
    back: { href: () => "/dashboard", label: "All brands" },
  },
  design: {
    icon: <PenToolIcon />,
    title: "This design is not available",
    description: "It was deleted, or you are not one of the people who work on its brand",
    back: { href: (brandId) => `/design/${brandId}`, label: "All designs" },
  },
  video: {
    icon: <FilmIcon />,
    title: "This video is not available",
    description: "It was deleted, or you are not one of the people who work on its brand",
    back: { href: (brandId) => `/video/${brandId}`, label: "All videos" },
  },
  customer: {
    icon: <UsersIcon />,
    title: "This card is not available",
    description: "It was deleted, or its code is wrong",
    back: { href: (brandId) => `/loyalty/${brandId}/customers`, label: "All customers" },
  },
} satisfies Record<string, What>;

/** What a page shows when the thing it is about is gone, or is not for this account. */
export function NotAvailable({ what }: { what: keyof typeof missing }) {
  const { brandId } = useParams<{ brandId?: string }>();
  const { icon, title, description, back }: What = missing[what];
  return (
    <Empty className="py-24">
      <EmptyHeader>
        <EmptyMedia>{icon}</EmptyMedia>
        <EmptyTitle level={1}>{title}</EmptyTitle>
        <EmptyDescription>{description}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Link href={brandId ? back.href(encodeURIComponent(brandId)) : "/dashboard"} className={buttonVariants({ variant: "outline" })}>
          {brandId ? back.label : "All brands"}
        </Link>
      </EmptyContent>
    </Empty>
  );
}
