import { Footer, Nav } from "@/components/landing/chrome";
import { Hero } from "@/components/landing/hero";
import { Access, ClosingCall, Features, Formats, HowItWorks } from "@/components/landing/sections";

export default function Home() {
  return (
    <div className="flex-1 overflow-x-clip">
      <Nav />
      <main>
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
