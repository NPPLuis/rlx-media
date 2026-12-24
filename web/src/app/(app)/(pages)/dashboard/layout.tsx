import type { ReactNode } from "react";
import type { Metadata } from "next";

export const metadata: Metadata = { title: { default: "Brands, rlx media", template: "%s, rlx media" } };

export default function DashboardLayout({ children }: { children: ReactNode }) {
  return children;
}
