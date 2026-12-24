import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { phoneState, type TeamDevice } from "./team.ts";

const device: TeamDevice = { id: "d", name: "Ana", created_at: "2026-12-24T08:00:00Z", joined_at: null, invite_expires_at: "2026-12-24T08:15:00Z", last_used_at: null };

describe("phoneState", () => {
  it("says until when a link works and when a phone was used", () => {
    assert.equal(phoneState(device, "Europe/Bucharest"), "Its link can be opened until 24 Dec 2026, 10:15");
    const joined = { ...device, joined_at: "2026-12-24T08:05:00Z", invite_expires_at: null };
    assert.equal(phoneState({ ...joined, last_used_at: "2026-12-24T09:30:00Z" }, "Europe/Bucharest"), "Last used 24 Dec 2026, 11:30");
    assert.equal(phoneState(joined, "Europe/Bucharest"), "Not used yet");
  });
});
