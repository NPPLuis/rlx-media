import Link from "next/link";

const sections = [
  { href: "#features", label: "Features" },
  { href: "#how-it-works", label: "How it works" },
  { href: "#formats", label: "Formats" },
  { href: "#access", label: "Access" },
];

function Logo({ className = "" }: { className?: string }) {
  return (
    <Link href="/" className={`font-display text-2xl font-bold italic tracking-tight ${className}`}>
      rlx media
    </Link>
  );
}

export function Nav() {
  return (
    <header className="fixed inset-x-0 top-0 z-50 border-b border-white/5 bg-ink/70 backdrop-blur-[10px]">
      <div className="flex h-18 items-center justify-between gap-6 px-6 lg:px-12">
        <Logo />
        <nav aria-label="Sections" className="absolute left-1/2 hidden -translate-x-1/2 gap-9 lg:flex">
          {sections.map((link) => (
            <a
              key={link.href}
              href={link.href}
              className="text-[11px] font-medium tracking-[0.220em] text-gray-400 uppercase transition-colors duration-300 ease-smooth hover:text-gold-pale"
            >
              {link.label}
            </a>
          ))}
        </nav>
        <div className="flex items-center gap-5">
          <Link
            href="/login"
            className="hidden text-sm text-gray-300 transition-colors duration-300 ease-smooth hover:text-white sm:block"
          >
            Sign in
          </Link>
          <Link
            href="/register"
            className="rounded-full bg-white px-5 py-2.5 text-sm font-semibold text-black transition-colors duration-300 ease-smooth hover:bg-gold-pale"
          >
            Create account
          </Link>
        </div>
      </div>
    </header>
  );
}

const footerColumns = [
  {
    title: "Product",
    links: [
      { href: "#features", label: "Video editor" },
      { href: "#features", label: "Illustration editor" },
      { href: "#features", label: "Generative AI" },
      { href: "#features", label: "Brands" },
    ],
  },
  {
    title: "Explore",
    links: [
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
    <footer className="border-t border-white/10 px-6 py-16 lg:px-12">
      <div className="mx-auto grid max-w-6xl gap-12 sm:grid-cols-2 lg:grid-cols-[2fr_1fr_1fr_1fr]">
        <div>
          <Logo />
          <p className="mt-4 max-w-xs text-sm leading-relaxed text-gray-400">
            Video, illustration and generative AI in one web app, built around your brand.
          </p>
        </div>
        {footerColumns.map((column) => (
          <nav key={column.title} aria-label={column.title}>
            <h2 className="text-[11px] font-medium tracking-[0.250em] text-gold uppercase">{column.title}</h2>
            <ul className="mt-5 space-y-3">
              {column.links.map((link) => (
                <li key={link.label}>
                  <Link
                    href={link.href}
                    className="text-sm text-gray-400 transition-colors duration-300 ease-smooth hover:text-white"
                  >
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
