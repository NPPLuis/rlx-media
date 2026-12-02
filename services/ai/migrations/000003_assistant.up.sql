-- Assistant conversations: one person's chat with Claude about a brand,
-- usually from inside the design or video editor. They are private to the
-- person who started them.
CREATE TABLE conversations (
    id            uuid PRIMARY KEY,
    brand_id      uuid        NOT NULL,
    user_id       uuid        NOT NULL,
    -- Empty until the first message names it.
    title         text        NOT NULL DEFAULT '' CHECK (char_length(title) <= 120),
    -- The editor the conversation belongs to and the design or video
    -- project open in it, when there is one.
    editor        text        CHECK (editor IN ('design', 'video')),
    subject_id    uuid,
    -- idle: waiting for the person; running: Claude is answering; waiting:
    -- Claude asked the editor to run tools and waits for their results;
    -- failed: the last turn could not finish (see error).
    status        text        NOT NULL CHECK (status IN ('idle', 'running', 'waiting', 'failed')),
    error         text,
    -- The tools the editor offered with the last message:
    -- [{"name", "description", "input_schema"}, ...]
    tools         jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(tools) = 'array'),
    message_count integer     NOT NULL DEFAULT 0 CHECK (message_count >= 0),
    created_at    timestamptz NOT NULL,
    updated_at    timestamptz NOT NULL,
    CHECK (subject_id IS NULL OR editor IS NOT NULL)
);

CREATE INDEX conversations_owner_idx ON conversations (brand_id, user_id, updated_at);
CREATE INDEX conversations_running_idx ON conversations (id) WHERE status = 'running';

-- The messages of a conversation, in order, each exactly as it was sent to
-- or received from Claude, so a conversation can be continued as it was.
CREATE TABLE conversation_messages (
    id              uuid PRIMARY KEY,
    conversation_id uuid        NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    seq             integer     NOT NULL CHECK (seq >= 1),
    role            text        NOT NULL CHECK (role IN ('user', 'assistant')),
    -- text: the person wrote; tool_results: the editor answered tool calls;
    -- reply: Claude answered.
    kind            text        NOT NULL CHECK (kind IN ('text', 'tool_results', 'reply')),
    -- What the person wrote, without the editor context sent alongside.
    text            text,
    -- The message in the Messages API shape: {"role", "content": [...]}.
    content         jsonb       NOT NULL CHECK (jsonb_typeof(content) = 'object'),
    -- Why Claude stopped, for replies.
    stop_reason     text,
    created_at      timestamptz NOT NULL,
    UNIQUE (conversation_id, seq),
    CHECK ((role = 'assistant') = (kind = 'reply')),
    CHECK ((kind = 'text') = (text IS NOT NULL))
);
