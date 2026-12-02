DROP TABLE IF EXISTS resource_tags;
DROP INDEX IF EXISTS resources_uploaded_by_idx;
DROP INDEX IF EXISTS resources_folder_id_idx;
ALTER TABLE resources DROP COLUMN IF EXISTS folder_id;
DROP TABLE IF EXISTS folders;
