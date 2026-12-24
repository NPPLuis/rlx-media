import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { newCard } from "./card.ts";
import { POSTER, posterSvg, type PosterParts } from "./poster.ts";
import { qrPath } from "./qr.ts";

const card = { ...newCard({ colors: [{ name: "Roast", hex: "#3b2417" }], has_logo: false }), reward: "O cafea gratuită" };
// Every letter as wide as it is roughly in Geist.
const measure = (text: string, font: string) => text.length * Number(/(\d+)px/.exec(font)![1]) * 0.55;
const parts: PosterParts = { card, brandName: "Northwind Coffee", address: "https://cards.example.com/join/northwind", logo: null, font: "data:font/woff2;base64,AAAA", measure };
const texts = (svg: string) => [...svg.matchAll(/<text x="\d+" y="([\d.]+)" font-size="(\d+)"[^>]*>([^<]*)<\/text>/g)].map(([, y, size, text]) => ({ y: Number(y), size: Number(size), text }));

describe("posterSvg", () => {
  it("says what a full card earns and how to get one", () => {
    const svg = posterSvg(parts);
    assert.deepEqual(texts(svg).map((t) => t.text), [
      "Northwind Coffee",
      "O cafea gratuită",
      "la 8 ștampile",
      "Scanează codul și ia-ți cardul",
      "Se deschide în browser, fără aplicație",
      "cards.example.com/join/northwind",
    ]);
    assert.ok(svg.includes(qrPath(parts.address).path));
    assert.ok(svg.includes(`fill="${card.style.colors.background}"`));
  });

  it("speaks the card's language", () => {
    assert.ok(texts(posterSvg({ ...parts, card: { ...card, locale: "en" } })).some((t) => t.text === "Scan the code and take your card"));
  });

  it("keeps a long reward above the QR code, with and without a logo", () => {
    for (const logo of [null, { url: "data:image/png;base64,AAAA", framed: true }]) {
      for (const reward of ["Un ceai", "O cafea gratuită și un croissant cu unt, oricare din vitrină, de luni până vineri", "ștampilă ".repeat(9).trim()]) {
        const rows = texts(posterSvg({ ...parts, logo, card: { ...card, reward } })).slice(0, -3);
        assert.ok(rows[0].y - rows[0].size > 100, `${reward}: starts at ${rows[0].y}`);
        assert.ok(rows.at(-1)!.y < 1250, `${reward}: ends at ${rows.at(-1)!.y}`);
        for (const [i, row] of rows.entries()) {
          assert.ok(measure(row.text, `${row.size}px`) <= POSTER.width, `${row.text} is too wide`);
          if (i > 0) assert.ok(row.y - rows[i - 1].y >= row.size * 0.8, `${row.text} touches the line above`);
        }
      }
    }
  });

  it("makes a long brand name smaller instead of cutting it", () => {
    const brandName = "Cafeneaua și Prăjitoria Boabă de Aur din Brașov, Centrul Vechi";
    const [name] = texts(posterSvg({ ...parts, brandName }));
    assert.equal(name.text, brandName);
    assert.ok(name.size < 72 && measure(name.text, `${name.size}px`) <= 1740, `${name.size}px`);
    assert.equal(texts(posterSvg(parts))[0].size, 72);
  });

  it("writes names as text, whatever is in them", () => {
    const svg = posterSvg({ ...parts, brandName: 'Tom & "Jerry" <b>' });
    assert.ok(svg.includes("Tom &amp; &quot;Jerry&quot; &lt;b&gt;"));
    assert.ok(!svg.includes("<b>"));
  });
});
