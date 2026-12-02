-- Folders group a brand's files. A folder sits at the top of the library
-- (parent_id NULL) or inside another folder of the same brand.
CREATE TABLE folders (
    id         uuid PRIMARY KEY,
    brand_id   uuid        NOT NULL REFERENCES brands (id) ON DELETE CASCADE,
    parent_id  uuid        REFERENCES folders (id) ON DELETE CASCADE,
    name       text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    created_by uuid        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (parent_id IS NULL OR parent_id <> id)
);

-- Sibling folders have distinct names, ignoring case.
CREATE UNIQUE INDEX folders_sibling_name_idx
    ON folders (brand_id, coalesce(parent_id, '00000000-0000-0000-0000-000000000000'::uuid), lower(name));
CREATE INDEX folders_parent_id_idx ON folders (parent_id);

-- A file without a folder sits at the top of the library.
ALTER TABLE resources
    ADD COLUMN folder_id uuid REFERENCES folders (id) ON DELETE SET NULL;
CREATE INDEX resources_folder_id_idx ON resources (folder_id);
CREATE INDEX resources_uploaded_by_idx ON resources (brand_id, uploaded_by);

-- Tags are free labels on files, stored lowercase. brand_id is repeated so
-- the tags of a brand can be listed without a join.
CREATE TABLE resource_tags (
    resource_id uuid        NOT NULL REFERENCES resources (id) ON DELETE CASCADE,
    brand_id    uuid        NOT NULL REFERENCES brands (id) ON DELETE CASCADE,
    tag         text        NOT NULL CHECK (char_length(tag) BETWEEN 1 AND 40 AND tag = lower(tag)),
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (resource_id, tag)
);

CREATE INDEX resource_tags_brand_tag_idx ON resource_tags (brand_id, tag);
