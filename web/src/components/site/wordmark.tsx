import Link from "next/link";

export function Wordmark({ href = "/" }: { href?: string }) {
  return (
    <Link href={href} className="inline-flex items-center text-base font-semibold pointer-coarse:h-11">
      rlx media
    </Link>
  );
}
