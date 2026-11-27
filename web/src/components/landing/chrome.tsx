import Link from "next/link";

const sections = [
  { href: "#features", label: "Features" },
  { href: "#how-it-works", label: "How it works" },
  { href: "#formats", label: "Formats" },
  { href: "#access", label: "Access" },
];

const quietLink = "text-sm text-fg-2 transition-colors duration-150 ease-soft hover:text-fg";

function Wordmark() {
  return (
    <Link href="/" className="text-[17px] leading-none font-semibold text-fg">
      rlx media
    </Link>
  );
}

export function Nav() {
  return (
    <header className="fixed inset-x-0 top-0 z-50 border-b border-line bg-page/90 backdrop-blur-md">
      <div className="mx-auto flex h-16 max-w-[1200px] items-center justify-between gap-6 px-6 lg:px-8">
        <div className="flex items-center gap-10">
          <Wordmark />
          <nav aria-label="Sections" className="hidden gap-7 md:flex">
            {sections.map((link) => (
              <a key={link.href} href={link.href} className={quietLink}>
                {link.label}
              </a>
            ))}
          </nav>
        </div>

        <div className="flex items-center gap-5">
          <Link href="/login" className={`hidden sm:block ${quietLink}`}>
            Sign in
          </Link>
          <Link
            href="/register"
            className="inline-flex h-9 items-center rounded-lg bg-fg px-4 text-sm font-medium text-deep transition-[background-color,transform] duration-150 ease-soft hover:bg-white active:scale-[0.98]"
          >
            Create account
          </Link>

          {/* Small screens: the section links collapse into one menu. */}
          <details className="group relative md:hidden">
            <summary className="flex size-9 cursor-pointer list-none items-center justify-center rounded-lg border border-line-strong bg-raised text-fg [&::-webkit-details-marker]:hidden">
              <span className="sr-only">Menu</span>
              <svg viewBox="0 0 16 16" className="size-4" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" aria-hidden="true">
                <path d="M2.5 5h11M2.5 11h11" />
              </svg>
            </summary>
            <nav
              aria-label="Sections"
              className="absolute top-full right-0 mt-2 w-48 rounded-xl border border-line-strong bg-card p-2 shadow-[0_16px_40px_rgb(0_0_0/0.4)]"
            >
              {[...sections, { href: "/login", label: "Sign in" }].map((link) => (
                <Link
                  key={link.href}
                  href={link.href}
                  className="flex h-9 items-center rounded-lg px-3 text-sm text-fg-2 transition-colors duration-150 ease-soft hover:bg-raised hover:text-fg"
                >
                  {link.label}
                </Link>
              ))}
            </nav>
          </details>
        </div>
      </div>
    </header>
  );
}

const footerColumns = [
  {
    title: "Product",
    links: [
      { href: "#features", label: "Features" },
      { href: "#how-it-works", label: "How it works" },
      { href: "#formats", label: "Formats" },
      { href: "#access", label: "Access" },
    ],
  },
  {
    title: "Account",
    links: [
      { href: "/login", label: "Sign in" },
      { href: "/register", label: "Create account" },
    ],
  },
];

export function Footer() {
  return (
    <footer className="border-t border-line">
      <div className="mx-auto grid max-w-[1200px] gap-10 px-6 py-16 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)] lg:px-8">
        <div>
          <Wordmark />
          <p className="mt-4 max-w-xs text-sm leading-6 text-fg-3">
            Video, illustration and generative AI in one web app, built around your brand
          </p>
        </div>
        {footerColumns.map((column) => (
          <nav key={column.title} aria-label={column.title}>
            <h2 className="text-sm text-fg-3">{column.title}</h2>
            <ul className="mt-3 space-y-2">
              {column.links.map((link) => (
                <li key={link.label}>
                  <Link href={link.href} className={quietLink}>
                    {link.label}
                  </Link>
                </li>
              ))}
            </ul>
          </nav>
        ))}
      </div>
    </footer>
  );
}
