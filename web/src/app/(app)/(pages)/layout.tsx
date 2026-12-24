import type { ReactNode } from "react";

/** Pages that are a column beside the sidebar. */
export default function PagesLayout({ children }: { children: ReactNode }) {
  return <main className="mx-auto w-full max-w-280 flex-1 px-5 pt-4 pb-32 lg:px-12 lg:pt-14 lg:pb-20">{children}</main>;
}
