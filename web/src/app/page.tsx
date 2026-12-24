import { Chapters } from "@/components/landing/chapters";
import { ExampleBrand } from "@/components/landing/example";
import { GalleryHighlights } from "@/components/landing/gallery-highlights";
import { AlsoInside, Closing, Footer, Header, Hero, WhatABrandHolds } from "@/components/landing/landing";

export default function Home() {
  return (
    <>
      <Header />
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
