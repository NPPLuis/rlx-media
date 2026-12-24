import type { ReactNode } from "react";

import { Shell } from "@/components/shell/shell";

/** Every signed-in page but the full-screen editors. The navigation is here so that it stays in place while the pages change. */
export default function AppLayout({ children }: { children: ReactNode }) {
  return <Shell>{children}</Shell>;
}
