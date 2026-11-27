// Shared pieces of the landing page.

export const primaryButton =
  "inline-flex h-11 items-center justify-center rounded-[10px] bg-fg px-5 text-[15px] font-medium text-deep transition-[background-color,transform] duration-150 ease-soft hover:bg-white active:scale-[0.98]";

export const secondaryButton =
  "inline-flex h-11 items-center justify-center rounded-[10px] border border-line-strong bg-raised px-5 text-[15px] font-medium text-fg transition-[background-color,transform] duration-150 ease-soft hover:bg-[#2a2b2f] active:scale-[0.98]";

export const sectionTitle = "font-display text-[32px] leading-[1.1] tracking-[-0.02em] sm:text-[40px]";

/** The sample brand used in the product preview and the formats row. */
export const brand = {
  name: "Atelier Nord",
  colors: [
    { name: "Bone", hex: "#e8e6e1" },
    { name: "Champagne", hex: "#d2c3a5" },
    { name: "Aluminium", hex: "#b4b6b9" },
    { name: "Steel", hex: "#5d6166" },
    { name: "Graphite", hex: "#1c1d1f" },
  ],
};

/**
 * One sample design that lays itself out for whatever frame it is given.
 * Sizes are in container units, so the same markup works as a story, a
 * square post or a wide video frame.
 */
export function Poster({ className = "" }: { className?: string }) {
  return (
    <div className={`relative overflow-hidden bg-[#e8e6e1] text-[#1c1d1f] [container-type:size] ${className}`}>
      <span className="absolute -top-[14cqmin] -right-[14cqmin] size-[62cqmin] rounded-full bg-[#1c1d1f]" />
      <span className="absolute inset-x-0 bottom-0 h-[10cqh] bg-[#d2c3a5]" />
      <span className="absolute top-[7cqmin] left-[7cqmin] text-[4.2cqmin] font-semibold tracking-[0.02em]">
        Atelier Nord
      </span>
      <span className="absolute bottom-[calc(10cqh+6cqmin)] left-[7cqmin] block">
        <span className="block font-display text-[13cqmin] leading-[0.92] tracking-[-0.03em]">
          Autumn
          <br />
          roast
        </span>
        <span className="mt-[3cqmin] block text-[4.6cqmin] font-medium">Back on 3 October</span>
      </span>
    </div>
  );
}

export function Check({ className = "" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 16 16"
      className={`size-4 shrink-0 ${className}`}
      fill="none"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="m3.5 8.5 3 3 6-7" />
    </svg>
  );
}
