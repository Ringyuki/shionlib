-- reverse: modify "catalog_sync_cursors" table
ALTER TABLE "catalog_sync_cursors" DROP COLUMN "snapshot_changes", DROP COLUMN "snapshot_at";
-- reverse: drop index "catalog_source_links_source_synced_at_idx" from table: "catalog_source_links"
CREATE INDEX "catalog_source_links_source_synced_at_idx" ON "catalog_source_links" ("source", "synced_at");
