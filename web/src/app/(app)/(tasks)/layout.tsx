import type { ReactNode } from "react";

/** Pages for one task, such as an editor. They arrange all of their room themselves and bring their own bar, the only one a phone shows. */
export default function TasksLayout({ children }: { children: ReactNode }) {
  return <main className="w-full flex-1 px-5 pb-5 lg:p-3">{children}</main>;
}
