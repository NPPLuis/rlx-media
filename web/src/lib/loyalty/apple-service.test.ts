import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { appleBody, appleRequest } from "./apple-service.ts";

const card = ["v1", "devices", "abc123", "registrations", "pass.com.example.cards", "01a2a7d9-34a2-7272-a228-d0166b170deb"];
const signed = new Headers({ authorization: "ApplePass secret", cookie: "rlx_access=x", "content-type": "application/json", "x-forwarded-for": "203.0.113.7" });
const none = new URLSearchParams();

describe("appleRequest", () => {
  it("passes on Apple's requests with what they need and nothing else", () => {
    assert.deepEqual(appleRequest("POST", card, none, signed), {
      path: "/apple/v1/devices/abc123/registrations/pass.com.example.cards/01a2a7d9-34a2-7272-a228-d0166b170deb",
      headers: { authorization: "ApplePass secret", "content-type": "application/json" },
    });
    assert.deepEqual(appleRequest("GET", card.slice(0, 5), new URLSearchParams({ passesUpdatedSince: "17 5", other: "x" }), signed), {
      path: "/apple/v1/devices/abc123/registrations/pass.com.example.cards?passesUpdatedSince=17%205",
      headers: { "content-type": "application/json" },
    });
    assert.deepEqual(appleRequest("GET", ["v1", "passes", card[4], card[5]], none, new Headers({ authorization: "ApplePass s", "if-modified-since": "Thu, 24 Dec 2026 10:00:00 GMT" })), {
      path: `/apple/v1/passes/${card[4]}/${card[5]}`,
      headers: { authorization: "ApplePass s", "if-modified-since": "Thu, 24 Dec 2026 10:00:00 GMT" },
    });
    assert.deepEqual(appleRequest("POST", ["v1", "log"], none, new Headers()), { path: "/apple/v1/log", headers: {} });
  });

  it("asks a card to prove itself", () => {
    for (const headers of [new Headers(), new Headers({ authorization: "Bearer secret" })]) {
      assert.equal(appleRequest("POST", card, none, headers), 401);
      assert.equal(appleRequest("DELETE", card, none, headers), 401);
      assert.equal(appleRequest("GET", ["v1", "passes", card[4], card[5]], none, headers), 401);
    }
  });

  it("knows no other addresses", () => {
    const others: [string, string[]][] = [
      ["GET", card],
      ["PUT", card],
      ["GET", ["v1", "log"]],
      ["GET", ["v2", "passes", card[4], card[5]]],
      ["GET", ["v1", "passes", card[4], ".."]],
      ["GET", ["v1", "passes", card[4], "a/b"]],
      ["GET", ["brands"]],
      ["GET", []],
    ];
    for (const [method, segments] of others) assert.equal(appleRequest(method, segments, none, signed), 404, `${method} ${segments.join("/")}`);
  });
});

describe("appleBody", () => {
  const stream = (chunks: number, bytes: number, read = { chunks: 0 }) =>
    new ReadableStream<Uint8Array>(
      {
        pull(controller) {
          if (read.chunks === chunks) return controller.close();
          read.chunks++;
          controller.enqueue(new TextEncoder().encode("ș".repeat(bytes / 2)));
        },
      },
      { highWaterMark: 0 },
    );

  it("reads what a phone sends", async () => {
    assert.equal(await appleBody(new Response('{"pushToken":"ab12"}').body), '{"pushToken":"ab12"}');
    assert.equal(await appleBody(stream(64, 1024)), "ș".repeat(32 * 1024));
    assert.equal(await appleBody(null), "");
  });

  it("stops at more than that", async () => {
    const read = { chunks: 0 };
    assert.equal(await appleBody(stream(1000, 1024, read)), null);
    assert.equal(read.chunks, 65);
  });
});
