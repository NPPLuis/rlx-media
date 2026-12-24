"use client";

import Link from "next/link";

import { signOut } from "@/app/(auth)/actions";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { ADMIN_PATH } from "@/lib/auth/admin";
import type { Role } from "@/lib/auth/api";
import { profilePath } from "@/lib/auth/profiles";
import { initials } from "@/lib/initials";

export function AccountMenu({
  id,
  name,
  email,
  role,
  side = "bottom",
  className,
}: {
  id: string;
  name: string;
  email: string;
  role: Role;
  side?: "top" | "bottom";
  /** For the row of the sidebar, which also shows the name. */
  className?: string;
}) {
  const avatar = (
    <Avatar>
      <AvatarFallback aria-hidden="true">{initials(name)}</AvatarFallback>
    </Avatar>
  );
  return (
    <DropdownMenu>
      {className ? (
        <DropdownMenuTrigger className={className}>
          {avatar}
          <span className="truncate">{name}</span>
          <span className="sr-only">, account menu</span>
        </DropdownMenuTrigger>
      ) : (
        <DropdownMenuTrigger render={<Button variant="ghost" size="icon" className="rounded-full" />}>
          {avatar}
          <span className="sr-only">Account menu</span>
        </DropdownMenuTrigger>
      )}
      <DropdownMenuContent align={className ? "start" : "end"} side={side} className="w-60">
        <DropdownMenuGroup>
          <DropdownMenuLabel>
            <span className="block truncate text-sm font-medium text-foreground">{name}</span>
            <span className="block truncate text-xs font-normal">{email}</span>
          </DropdownMenuLabel>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuItem render={<Link href="/dashboard" />}>Brands</DropdownMenuItem>
        <DropdownMenuItem render={<Link href={profilePath(id)} />}>Profile</DropdownMenuItem>
        <DropdownMenuItem render={<Link href="/dashboard/account" />}>Account settings</DropdownMenuItem>
        {role === "admin" && <DropdownMenuItem render={<Link href={ADMIN_PATH} />}>Users</DropdownMenuItem>}
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={() => signOut()}>Sign out</DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
