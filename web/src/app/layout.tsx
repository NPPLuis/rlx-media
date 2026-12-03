import type { Metadata } from "next";
import localFont from "next/font/local";

import "./globals.css";

// Geist (SIL Open Font License), shipped with the app so builds do not
// depend on reaching Google Fonts.
const geist = localFont({
  src: "./fonts/Geist-Variable.woff2",
  variable: "--font-sans",
  weight: "100 900",
  display: "swap",
});

export const metadata: Metadata = {
  title: "rlx media: a home for your brand",
  description:
    "Keep a brand's logo, colors and files in one place, make its designs and videos in the browser, and work on them with the people you invite.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={`${geist.variable} dark h-full antialiased`}>
      <body className="flex min-h-full flex-col">{children}</body>
    </html>
  );
}
