import type { Metadata, Viewport } from "next";
import localFont from "next/font/local";

import "./globals.css";

// Inter (SIL Open Font License), cut down to Latin letters and the weights the
// app uses. Apple devices have a system font of their own and never load it,
// so it is not preloaded.
const inter = localFont({
  src: "./fonts/Inter-Variable.woff2",
  variable: "--font-inter",
  weight: "400 600",
  display: "swap",
  preload: false,
});

export const metadata: Metadata = {
  title: "rlx media: a home for your brand",
  description:
    "Keep a brand's logo, colors and files in one place, make its designs and videos in the browser, and work on them with the people you invite.",
};

export const viewport: Viewport = {
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#f5f5f7" },
    { media: "(prefers-color-scheme: dark)", color: "#000000" },
  ],
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={`${inter.variable} h-full antialiased`}>
      <body className="flex min-h-full flex-col">{children}</body>
    </html>
  );
}
