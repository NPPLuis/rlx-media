import { GalleryHighlights } from "@/components/landing/gallery-highlights";
import { Footer, Header, Hero, SampleBrand, WhatABrandHolds, WhatYouMake } from "@/components/landing/landing";

export default function Home() {
  return (
    <>
      <Header />
      <main className="flex-1">
        <Hero />
        <SampleBrand />
        <GalleryHighlights />
        <WhatABrandHolds />
        <WhatYouMake />
      </main>
      <Footer />
    </>
  );
}
