// The things made from an example brand, drawn. Every shape takes its color
// from the brand, so another brand recolors them all. What changes with the
// brand itself, its words and its picture, fades in instead.

import type { ReactNode } from "react";

import { stampIcons } from "@/components/loyalty/stamp-icon";
import { qrPath } from "@/lib/loyalty/qr";

import type { Example } from "./examples";

type Drawn = { of: Example };

const serif = 'Georgia, "Times New Roman", serif';
const lettering = (of: Example) => (of.serif ? { fontFamily: serif, fontWeight: 400, letterSpacing: "-0.01em" } : { fontWeight: 600, letterSpacing: "-0.03em" });

/** Words and pictures that belong to one brand only. */
function Own({ of, children }: Drawn & { children: ReactNode }) {
  return (
    <g key={of.id} className="animate-in duration-350 fade-in-0">
      {children}
    </g>
  );
}

function Sheet({ width, height, fill, children }: { width: number; height: number; fill: string; children: ReactNode }) {
  return (
    <svg viewBox={`0 0 ${width} ${height}`} aria-hidden="true" className="block size-full [&_*]:transition-[fill,stroke] [&_*]:duration-350">
      <rect width={width} height={height} fill={fill} />
      {children}
    </svg>
  );
}

/** A cup of coffee from above. */
function Cup({ x, y, r, of, saucer }: Drawn & { x: number; y: number; r: number; saucer: string }) {
  return (
    <g>
      <circle cx={x} cy={y} r={r} fill={saucer} />
      <circle cx={x} cy={y} r={r * 0.84} fill="none" stroke={of.dark} strokeOpacity={0.14} strokeWidth={r * 0.012} />
      <rect x={x - r * 1.02} y={y - r * 0.085} width={r * 0.5} height={r * 0.17} rx={r * 0.085} fill="#ffffff" transform={`rotate(38 ${x} ${y})`} />
      <circle cx={x} cy={y} r={r * 0.62} fill="#ffffff" />
      <circle cx={x} cy={y} r={r * 0.53} fill={of.accent} />
      <circle cx={x} cy={y} r={r * 0.485} fill={of.dark} />
      <path d={`M ${x - r * 0.3} ${y + r * 0.08} a ${r * 0.31} ${r * 0.31} 0 0 1 ${r * 0.46} ${-r * 0.36}`} fill="none" stroke={of.accent} strokeWidth={r * 0.035} strokeLinecap="round" />
    </g>
  );
}

/** A bicycle wheel from the side. */
function Wheel({ x, y, r, rim, tyre }: { x: number; y: number; r: number; rim: string; tyre: string }) {
  return (
    <g fill="none">
      <circle cx={x} cy={y} r={r * 0.94} stroke={tyre} strokeWidth={r * 0.12} />
      <circle cx={x} cy={y} r={r * 0.83} stroke={rim} strokeWidth={r * 0.035} />
      {Array.from({ length: 20 }, (_, i) => {
        const angle = (i * Math.PI) / 10;
        const hub = angle + (i % 2 ? 0.9 : -0.9);
        const at = (a: number, d: number) => `${(x + Math.cos(a) * d).toFixed(2)} ${(y + Math.sin(a) * d).toFixed(2)}`;
        return <path key={i} d={`M ${at(hub, r * 0.09)} L ${at(angle, r * 0.82)}`} stroke={rim} strokeWidth={r * 0.012} />;
      })}
      <circle cx={x} cy={y} r={r * 0.1} fill={rim} />
      <circle cx={x} cy={y} r={r * 0.04} fill={tyre} />
    </g>
  );
}

/** A lighthouse with its beam. `h` is its height, and (x, y) the middle of its foot. */
function Lighthouse({ x, y, h, of, tower, reach }: Drawn & { x: number; y: number; h: number; tower: string; reach: number }) {
  const lamp = y - h * 0.86;
  const w = h * 0.17;
  return (
    <g>
      <path d={`M ${x} ${lamp} L ${x + reach} ${lamp - reach * 0.34} L ${x + reach} ${lamp + reach * 0.2} Z`} fill={of.accent} />
      <path d={`M ${x - w} ${y} L ${x - w * 0.62} ${y - h * 0.74} L ${x + w * 0.62} ${y - h * 0.74} L ${x + w} ${y} Z`} fill={tower} />
      <path d={`M ${x - w * 0.87} ${y - h * 0.25} L ${x - w * 0.75} ${y - h * 0.48} L ${x + w * 0.75} ${y - h * 0.48} L ${x + w * 0.87} ${y - h * 0.25} Z`} fill={of.extra} />
      <rect x={x - w * 0.8} y={y - h * 0.78} width={w * 1.6} height={h * 0.045} rx={h * 0.01} fill={tower} />
      <rect x={x - w * 0.42} y={lamp - h * 0.05} width={w * 0.84} height={h * 0.13} fill={of.accent} />
      <path d={`M ${x - w * 0.62} ${lamp - h * 0.045} Q ${x} ${lamp - h * 0.17} ${x + w * 0.62} ${lamp - h * 0.045} Z`} fill={tower} />
    </g>
  );
}

/** A story from the Design app, 9 to 16. */
export function Story({ of }: Drawn) {
  const { story } = of;
  const ground = { northwind: of.light, lumen: of.accent, harbor: of.dark }[of.id];
  const ink = of.id === "northwind" ? of.dark : of.light;
  return (
    <Sheet width={270} height={480} fill={ground}>
      <Own of={of}>
        {of.id === "northwind" && <Cup x={196} y={128} r={150} of={of} saucer={of.accent} />}
        {of.id === "lumen" && <Wheel x={156} y={122} r={166} rim={of.light} tyre={of.dark} />}
        {of.id === "harbor" && <Lighthouse x={78} y={282} h={214} of={of} tower={of.light} reach={230} />}
        <text fill={ink} style={{ ...lettering(of), fontSize: 46 }}>
          <tspan x="24" y="344">
            {story.title[0]}
          </tspan>
          <tspan x="24" dy="46">
            {story.title[1]}
          </tspan>
        </text>
        <text fill={ink} style={{ fontSize: 12.5 }}>
          {story.lines.map((line, i) => (
            <tspan key={line} x="24" y={417 + i * 17}>
              {line}
            </tspan>
          ))}
        </text>
      </Own>
    </Sheet>
  );
}

/** A square post. */
export function Post({ of }: Drawn) {
  const ground = { northwind: of.dark, lumen: of.light, harbor: of.accent }[of.id];
  const ink = of.id === "northwind" ? of.light : of.dark;
  return (
    <Sheet width={300} height={300} fill={ground}>
      <Own of={of}>
        {of.id === "northwind" && <circle cx="262" cy="34" r="92" fill={of.accent} />}
        {of.id === "lumen" && <Wheel x={262} y={272} r={126} rim={of.accent} tyre={of.dark} />}
        {of.id === "harbor" &&
          [
            [28, 82, of.dark],
            [22, 96, of.light],
            [34, 74, of.extra],
            [18, 90, of.dark],
            [26, 68, of.light],
            [30, 88, of.dark],
            [20, 78, of.extra],
            [36, 94, of.dark],
          ].map(([w, h, fill], i, all) => {
            const x = 28 + all.slice(0, i).reduce((sum, [width]) => sum + Number(width) + 3, 0);
            return <rect key={i} x={x} y={300 - Number(h)} width={Number(w)} height={Number(h)} fill={String(fill)} />;
          })}
        <text fill={ink} style={{ ...lettering(of), fontSize: 40 }}>
          <tspan x="28" y={of.id === "northwind" ? 184 : 66}>
            {of.post.title[0]}
          </tspan>
          <tspan x="28" dy="41">
            {of.post.title[1]}
          </tspan>
        </text>
        <text x="28" y={of.id === "northwind" ? 262 : 138} fill={ink} style={{ fontSize: 12.5 }}>
          {of.post.line}
        </text>
      </Own>
    </Sheet>
  );
}

/** A frame of a video, 16 to 9. */
export function Film({ of }: Drawn) {
  return (
    <Sheet width={480} height={270} fill={of.extra}>
      <Own of={of}>
        {of.id === "northwind" && <Cup x={322} y={126} r={148} of={of} saucer={of.light} />}
        {of.id === "lumen" && <Wheel x={388} y={122} r={152} rim={of.light} tyre={of.dark} />}
        {of.id === "harbor" && (
          <>
            <path d="M 0 214 Q 120 192 240 210 T 480 204 V 270 H 0 Z" fill={of.dark} />
            <Lighthouse x={232} y={222} h={186} of={of} tower={of.light} reach={270} />
          </>
        )}
        <text x="26" y="244" fill={of.light} style={{ ...lettering(of), fontSize: 27 }}>
          {of.film}
        </text>
      </Own>
    </Sheet>
  );
}

/** The brand's logo, as the sample brands draw it. */
export function Logo({ of }: Drawn) {
  return (
    <Sheet width={120} height={120} fill={of.light}>
      <circle cx="60" cy="60" r="42" fill={of.dark} />
      <circle cx="60" cy="60" r="35.5" fill="none" stroke={of.accent} strokeWidth="2.2" />
      <Own of={of}>
        <text x="60" y="74" textAnchor="middle" fill={of.light} style={{ ...lettering(of), fontSize: 40 }}>
          {of.initial}
        </text>
      </Own>
    </Sheet>
  );
}

/** How the places of a card stand in rows: one row up to five of them, then two. */
const rowsOf = (stamps: number) => (stamps <= 5 ? [stamps] : [Math.ceil(stamps / 2), Math.floor(stamps / 2)]);

/** The stamps of a loyalty card in a box of 256 by 98. */
export function Stamps({ of, filled }: Drawn & { filled: number }) {
  const { icon: StampIcon } = stampIcons[of.card.icon];
  const rows = rowsOf(of.card.stamps);
  const size = Math.min(42, (256 - 32) / rows[0] - 6);
  return rows.flatMap((count, row) =>
    Array.from({ length: count }, (_, i) => {
      const n = i + (row ? rows[0] : 0);
      const x = 128 + (i - (rows[0] - 1) / 2) * (size + 6);
      const y = 49 + (row - (rows.length - 1) / 2) * (size + 6);
      const on = n < filled;
      return (
        <g key={`${of.id}-${n}`}>
          <circle cx={x} cy={y} r={size / 2 - 0.75} fill={on ? of.light : "transparent"} stroke={on ? of.light : of.accent} strokeWidth="1.5" />
          {on && (
            <StampIcon x={x - size * 0.3} y={y - size * 0.3} width={size * 0.6} height={size * 0.6} color={of.dark} strokeWidth={2} className="animate-in duration-280 fade-in-0" />
          )}
        </g>
      );
    }),
  );
}

const sampleCode = qrPath("RLX:K7MP3XQA");

/** A customer's phone with the brand's loyalty card on it. */
export function Phone({ of, filled = of.card.filled }: Drawn & { filled?: number }) {
  const { card } = of;
  return (
    <svg viewBox="0 0 300 620" aria-hidden="true" className="block size-full [&_*]:transition-[fill,stroke] [&_*]:duration-350">
      <rect width="300" height="620" rx="54" fill="#1d1d1f" />
      <rect x="1.5" y="1.5" width="297" height="617" rx="52.5" fill="none" stroke="#8e8e93" strokeOpacity="0.55" strokeWidth="1.5" />
      <rect x="10" y="10" width="280" height="600" rx="44" style={{ fill: "var(--background)" }} />
      <rect x="110" y="22" width="80" height="22" rx="11" fill="#1d1d1f" />
      <rect x="22" y="60" width="256" height="428" rx="26" fill={of.dark} />
      <g transform="translate(40 78)">
        <rect width="38" height="38" rx="9" fill={of.light} />
        <circle cx="19" cy="19" r="13" fill={of.dark} />
        <circle cx="19" cy="19" r="10.8" fill="none" stroke={of.accent} />
        <Own of={of}>
          <text x="19" y="23.6" textAnchor="middle" fill={of.light} style={{ ...lettering(of), fontSize: 13 }}>
            {of.initial}
          </text>
          <text x="50" y="15" fill={of.light} fillOpacity="0.8" style={{ fontSize: 12 }}>
            {of.name}
          </text>
          <text x="50" y="32" fill={of.light} style={{ fontSize: 14, fontWeight: 600 }}>
            {card.name}
          </text>
        </Own>
      </g>
      <g transform="translate(22 132)">
        <Stamps of={of} filled={filled} />
      </g>
      <Own of={of}>
        <g fill={of.light}>
          <text x="40" y="252" fillOpacity="0.8" style={{ fontSize: 10.5 }}>
            Stamps
          </text>
          <text x="40" y="272" style={{ fontSize: 17, fontWeight: 600 }}>
            {filled} of {card.stamps}
          </text>
          <text x="260" y="252" textAnchor="end" fillOpacity="0.8" style={{ fontSize: 10.5 }}>
            Rewards
          </text>
          <text x="260" y="272" textAnchor="end" style={{ fontSize: 17, fontWeight: 600 }}>
            {filled >= card.stamps ? 1 : 0}
          </text>
          <text x="150" y="304" textAnchor="middle" style={{ fontSize: 13, fontWeight: 600 }}>
            {card.reward}
          </text>
          <text x="150" y="473" textAnchor="middle" fillOpacity="0.8" style={{ fontSize: 11, letterSpacing: "0.12em" }}>
            K7MP 3XQA
          </text>
        </g>
      </Own>
      <rect x="83" y="318" width="134" height="134" rx="14" fill="#ffffff" />
      <svg x="83" y="318" width="134" height="134" viewBox={`0 0 ${sampleCode.side} ${sampleCode.side}`}>
        <path d={sampleCode.path} fill="#000000" />
      </svg>
      <text x="150" y="512" textAnchor="middle" style={{ fill: "var(--muted-foreground)", fontSize: 11.5 }}>
        Show the code at the counter
      </text>
      <rect x="22" y="530" width="256" height="80" rx="14" style={{ fill: "var(--card)" }} clipPath="inset(0 0 16px 0 round 14px)" />
      <text x="36" y="555" style={{ fill: "var(--foreground)", fontSize: 11.5 }}>
        One stamp at every visit
      </text>
      <rect x="105" y="598" width="90" height="4" rx="2" style={{ fill: "var(--foreground)" }} />
    </svg>
  );
}
