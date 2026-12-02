import { GalleryHighlights } from "@/components/landing/gallery-highlights";
import { ComingLater, Footer, Header, Hero, SampleBrand, WhatABrandHolds } from "@/components/landing/landing";

export default function Home() {
  return (
    <>
      <Header />
      <main className="flex-1">
        <Hero />
        <SampleBrand />
        <GalleryHighlights />
        <WhatABrandHolds />
        <ComingLater />
      </main>
      <Footer />
    </>
  );
}
