import { ComingLater, Footer, Header, Hero, SampleBrand, WhatABrandHolds } from "@/components/landing/landing";

export default function Home() {
  return (
    <>
      <Header />
      <main className="flex-1">
        <Hero />
        <SampleBrand />
        <WhatABrandHolds />
        <ComingLater />
      </main>
      <Footer />
    </>
  );
}
