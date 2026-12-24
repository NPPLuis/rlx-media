import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { walletsFor } from "./wallets.ts";

const both = { google: true, apple: true };
const agents = {
  iphone: "Mozilla/5.0 (iPhone; CPU iPhone OS 26_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.1 Mobile/15E148 Safari/604.1",
  chromeOnIphone: "Mozilla/5.0 (iPhone; CPU iPhone OS 26_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/142.0 Mobile/15E148 Safari/604.1",
  android: "Mozilla/5.0 (Linux; Android 16; Pixel 10) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Mobile Safari/537.36",
  mac: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.1 Safari/605.1.15",
};

describe("walletsFor", () => {
  it("offers each phone its own wallet and a computer both", () => {
    assert.deepEqual(walletsFor(agents.iphone, both), { google: false, apple: true });
    assert.deepEqual(walletsFor(agents.chromeOnIphone, both), { google: false, apple: true });
    assert.deepEqual(walletsFor(agents.android, both), { google: true, apple: false });
    assert.deepEqual(walletsFor(agents.mac, both), both);
    assert.deepEqual(walletsFor(null, both), both);
  });
  it("offers none that is not configured", () => {
    for (const agent of Object.values(agents)) assert.deepEqual(walletsFor(agent, { google: false, apple: false }), { google: false, apple: false });
  });
});
