-- Phones of a brand's team that scan cards without an rlx media account. The
-- owner makes one with a link that works once; the phone that opens it gets a
-- token of its own.
CREATE TABLE team_devices (
    id                uuid PRIMARY KEY,
    brand_id          uuid        NOT NULL,
    -- Who has it, such as "Ana" or "Counter". The history of a card shows it.
    name              text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 40),
    -- SHA-256 of the code in the link, until it is used, and of the phone's
    -- token after that. Neither can be read back.
    invite_hash       bytea UNIQUE,
    invite_expires_at timestamptz,
    token_hash        bytea UNIQUE,
    created_by        uuid        NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    -- When the phone opened the link, and when it last did something.
    joined_at         timestamptz,
    last_used_at      timestamptz,
    -- A removed phone stays, without its token, so that the history still
    -- knows its name.
    revoked_at        timestamptz,
    CHECK ((invite_hash IS NULL) = (invite_expires_at IS NULL)),
    CHECK ((token_hash IS NOT NULL) = (joined_at IS NOT NULL AND revoked_at IS NULL))
);

CREATE INDEX team_devices_brand_id_idx ON team_devices (brand_id, created_at);
