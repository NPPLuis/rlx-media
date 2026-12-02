"use client";

import type { ReactElement, ReactNode } from "react";

import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { Table, TableBody, TableCell, TableRow } from "@/components/ui/table";

const viewing: [string, string][] = [
  ["Space", "Play or pause"],
  ["Home, End", "Go to the start or the end"],
  ["← →", "Move the playhead by a frame"],
  ["Shift ← →", "Move the playhead by a second"],
  ["+ −", "Zoom the timeline in or out"],
  ["Esc", "Clear the selection"],
];

const editing: [string, string][] = [
  ["S", "Cut the selected clip at the playhead, or every clip under it"],
  ["J", "Join the selected clip with the next part of the same file"],
  ["T", "Add a text at the playhead"],
  ["Alt ← →", "Move the selected clip or text by a frame"],
  ["Alt Shift ← →", "Move the selected clip or text by a second"],
  ["Alt ↑ ↓", "Move the selected clip or text to the track above or below"],
  ["Delete", "Delete the selected clip or text"],
  ["⌘Z, ⇧⌘Z", "Undo, redo"],
];

/** The editor's keyboard shortcuts in a dialog. */
export function Shortcuts({ readOnly, trigger, children }: { readOnly: boolean; trigger: ReactElement; children: ReactNode }) {
  const rows = readOnly ? viewing : [...viewing, ...editing];
  return (
    <Dialog>
      <DialogTrigger render={trigger}>{children}</DialogTrigger>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Keyboard shortcuts</DialogTitle>
        </DialogHeader>
        <Table>
          <TableBody>
            {rows.map(([keys, action]) => (
              <TableRow key={keys}>
                <TableCell className="w-32 align-top font-medium whitespace-nowrap">{keys}</TableCell>
                <TableCell className="whitespace-normal text-muted-foreground">{action}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </DialogContent>
    </Dialog>
  );
}
