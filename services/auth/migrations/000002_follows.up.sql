-- A follow from one member to another. Following a private profile starts as
-- a pending request that the followed member accepts or declines.
CREATE TABLE follows (
    id          uuid PRIMARY KEY,
    follower_id uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    followee_id uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status      text        NOT NULL CHECK (status IN ('pending', 'accepted')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    accepted_at timestamptz,
    UNIQUE (follower_id, followee_id),
    CHECK (follower_id <> followee_id),
    CHECK ((status = 'accepted') = (accepted_at IS NOT NULL))
);

CREATE INDEX follows_followee_idx ON follows (followee_id, status);
CREATE INDEX follows_follower_idx ON follows (follower_id, status);
