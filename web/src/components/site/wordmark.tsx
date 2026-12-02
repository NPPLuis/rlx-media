import Link from "next/link";

export function Wordmark({ href = "/" }: { href?: string }) {
  return (
    <Link href={href} className="text-base font-semibold tracking-tight">
      rlx media
    </Link>
  );
}
