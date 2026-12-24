import { Chapters } from "@/components/landing/chapters";
import { ExampleBrand } from "@/components/landing/example";
import { GalleryHighlights } from "@/components/landing/gallery-highlights";
import { AlsoInside, Closing, Footer, Hero, WhatABrandHolds } from "@/components/landing/landing";
import { SiteBar, VisitorLinks } from "@/components/site/site-header";

export default function Home() {
  return (
    <>
      <SiteBar>
        <VisitorLinks createAccount={false} />
      </SiteBar>
      <main className="flex-1">
        <ExampleBrand>
          <Hero />
          <Chapters />
        </ExampleBrand>
        <AlsoInside />
        <GalleryHighlights />
        <WhatABrandHolds />
        <Closing />
      </main>
      <Footer />
    </>
  );
}
