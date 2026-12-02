-- The answers to the MCP tool calls the service ran itself while the
-- conversation waits for the editor to run the rest of the same reply's
-- tool calls: [{"tool_use_id", "content", "is_error"}, ...]. They are sent
-- to Claude together with the editor's results, then cleared.
ALTER TABLE conversations
    ADD COLUMN tool_results jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(tool_results) = 'array');
