import type { ReactNode } from "react";

import { Wordmark } from "@/components/site/wordmark";

export default function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col">
      <header className="mx-auto flex h-16 w-full max-w-5xl items-center px-6">
        <Wordmark />
      </header>
      <main className="flex flex-1 items-center justify-center px-6 pt-8 pb-24">
        <div className="w-full max-w-sm">{children}</div>
      </main>
    </div>
  );
}
