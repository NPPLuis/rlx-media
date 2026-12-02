"use client";

import { useState, type FormEvent } from "react";
import {
  AudioLinesIcon,
  EllipsisIcon,
  EyeIcon,
  EyeOffIcon,
  FilmIcon,
  PencilIcon,
  Trash2Icon,
  TypeIcon,
  Volume2Icon,
  VolumeOffIcon,
  type LucideIcon,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { canHide, canMute, MAX_TRACK_NAME, type Track, type TrackKind } from "@/lib/video/timeline";

const kindIcons: Record<TrackKind, LucideIcon> = { video: FilmIcon, audio: AudioLinesIcon, text: TypeIcon };
const kindNames: Record<TrackKind, string> = { video: "Video track", audio: "Audio track", text: "Text track" };

export type TrackChange = { type: "rename"; name: string } | { type: "muted" | "hidden"; on: boolean } | { type: "remove" };

/** A track's name and state, with its menu when the timeline can be edited. */
export function TrackHeader({
  track,
  editable,
  onChange,
}: {
  track: Track;
  editable: boolean;
  onChange: (id: string, change: TrackChange) => void;
}) {
  const [renaming, setRenaming] = useState(false);
  const Icon = kindIcons[track.kind];
  const state = [track.muted && "muted", track.hidden && "hidden"].filter(Boolean).join(", ");

  return (
    <>
      {/* A muted or hidden track shows that instead of its kind, to leave room for the name. */}
      {!track.muted && !track.hidden && <Icon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />}
      {track.hidden && <EyeOffIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />}
      {track.muted && <VolumeOffIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />}
      <span className="min-w-0 flex-1 truncate text-xs font-medium" title={`${kindNames[track.kind]}: ${track.name}`}>
        {track.name}
        {state && <span className="sr-only">, {state}</span>}
      </span>
      {editable && (
        <DropdownMenu>
          <DropdownMenuTrigger
            render={<Button variant="ghost" size="icon-xs" className="-mr-2" aria-label={`Track options for ${track.name}`} title="Track options" />}
          >
            <EllipsisIcon />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start" className="w-44">
            <DropdownMenuGroup>
              <DropdownMenuItem onClick={() => setRenaming(true)}>
                <PencilIcon />
                Rename
              </DropdownMenuItem>
              {canMute(track.kind) && (
                <DropdownMenuItem onClick={() => onChange(track.id, { type: "muted", on: !track.muted })}>
                  {track.muted ? <Volume2Icon /> : <VolumeOffIcon />}
                  {track.muted ? "Turn the sound on" : "Mute"}
                </DropdownMenuItem>
              )}
              {canHide(track.kind) && (
                <DropdownMenuItem onClick={() => onChange(track.id, { type: "hidden", on: !track.hidden })}>
                  {track.hidden ? <EyeIcon /> : <EyeOffIcon />}
                  {track.hidden ? "Show" : "Hide"}
                </DropdownMenuItem>
              )}
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem variant="destructive" onClick={() => onChange(track.id, { type: "remove" })}>
              <Trash2Icon />
              Remove the track
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      )}
      {renaming && (
        <RenameTrack
          name={track.name}
          onClose={() => setRenaming(false)}
          onRename={(name) => {
            onChange(track.id, { type: "rename", name });
            setRenaming(false);
          }}
        />
      )}
    </>
  );
}

function RenameTrack({ name, onClose, onRename }: { name: string; onClose: () => void; onRename: (name: string) => void }) {
  const [value, setValue] = useState(name);
  const [error, setError] = useState("");

  const submit = (event: FormEvent) => {
    event.preventDefault();
    const trimmed = value.trim();
    if (!trimmed) return setError("Enter a name");
    if ([...trimmed].length > MAX_TRACK_NAME) return setError(`Use at most ${MAX_TRACK_NAME} characters`);
    onRename(trimmed);
  };

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-sm">
        <form onSubmit={submit} noValidate className="flex flex-col gap-4">
          <DialogHeader>
            <DialogTitle>Rename the track</DialogTitle>
          </DialogHeader>
          <div className="flex flex-col gap-2">
            <Label htmlFor="track-name">Name</Label>
            <Input
              id="track-name"
              value={value}
              autoFocus
              aria-invalid={error ? true : undefined}
              aria-describedby={error ? "track-name-error" : undefined}
              onChange={(e) => {
                setValue(e.target.value);
                setError("");
              }}
            />
            {error && (
              <p id="track-name-error" className="text-sm text-destructive">
                {error}
              </p>
            )}
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit">Rename</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
