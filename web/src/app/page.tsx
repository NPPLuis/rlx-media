import { Footer, Nav } from "@/components/landing/chrome";
import { Hero } from "@/components/landing/hero";
import { Access, ClosingCall, Features, Formats, HowItWorks } from "@/components/landing/sections";

export default function Home() {
  return (
    <div className="relative flex-1 overflow-x-clip">
      {/* Dot grid, fading out towards the bottom of the first screens. */}
      <div
        aria-hidden="true"
        className="bg-dots pointer-events-none absolute inset-x-0 top-0 h-[1400px] [mask-image:linear-gradient(to_bottom,black_55%,transparent)]"
      />
      <Nav />
      <main className="relative">
        <Hero />
        <Features />
        <HowItWorks />
        <Formats />
        <Access />
        <ClosingCall />
      </main>
      <Footer />
    </div>
  );
}
