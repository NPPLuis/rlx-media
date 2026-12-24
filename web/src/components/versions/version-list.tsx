import Link from "next/link";

import { CheckIcon } from "@/components/icons";
import { List, ListGroup, ListItem } from "@/components/ui/list";
import { cn } from "@/lib/utils";

type Item = { id: string; href: string; who: string; details: string[]; current: boolean };

/** The saved states of a design or a video. The one that is shown next to the list has the check. */
export function VersionList({ versions, shown }: { versions: Item[]; shown: string | undefined }) {
  return (
    <ListGroup title={versions.length === 1 ? "1 version" : `${versions.length} versions`}>
      <List>
        {versions.map((version) => {
          const selected = version.id === shown;
          return (
            <ListItem key={version.id}>
              <Link
                href={version.href}
                scroll={false}
                aria-current={selected ? "page" : undefined}
                className="flex min-h-13 items-center gap-3 px-4 py-2.5 transition-colors hover:bg-muted focus-visible:outline-offset-[-2px] active:bg-muted"
              >
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className={cn("truncate text-sm", selected && "font-medium")}>
                    {version.who}
                    {version.current && <span className="font-normal text-muted-foreground">, current</span>}
                  </span>
                  {version.details.map((detail) => (
                    <span key={detail} className="text-xs text-pretty text-muted-foreground tabular-nums">
                      {detail}
                    </span>
                  ))}
                </span>
                {selected && <CheckIcon className="text-link" />}
              </Link>
            </ListItem>
          );
        })}
      </List>
    </ListGroup>
  );
}
