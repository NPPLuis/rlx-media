import type { CSSProperties } from "react";
import Link from "next/link";

import { EditorPreview } from "./editor-preview";
import { primaryButton, secondaryButton } from "./ui";

const delay = (ms: number) => ({ "--d": `${ms}ms` }) as CSSProperties;

export function Hero() {
  return (
    <section className="mx-auto max-w-[1200px] px-6 pt-32 pb-16 lg:px-8 lg:pt-40 lg:pb-24">
      <div className="grid gap-8 lg:grid-cols-12 lg:items-end lg:gap-x-8">
        <h1 className="enter font-display text-[40px] leading-[1.04] tracking-[-0.03em] text-balance sm:text-[56px] lg:col-span-8 lg:text-[68px]">
          Save your brand once and make everything from it
        </h1>
        <div className="enter lg:col-span-4 lg:col-start-9 lg:pb-2" style={delay(60)}>
          <p className="max-w-[36rem] text-lg leading-7 text-fg-2">
            rlx media is a video editor, an illustration editor and generative AI in one web app. All three already
            know your logos, colors, fonts and tone.
          </p>
          <div className="mt-6 flex flex-wrap gap-3">
            <Link href="/register" className={primaryButton}>
              Create account
            </Link>
            <a href="#features" className={secondaryButton}>
              See the features
            </a>
          </div>
        </div>
      </div>

      <div className="enter mt-16 lg:mt-20" style={delay(120)}>
        <EditorPreview />
      </div>
    </section>
  );
}
