-- drop index "catalog_source_links_source_synced_at_idx" from table: "catalog_source_links"
DROP INDEX "catalog_source_links_source_synced_at_idx";
-- modify "catalog_sync_cursors" table
ALTER TABLE "catalog_sync_cursors" ADD COLUMN "snapshot_at" timestamp(3) NULL, ADD COLUMN "snapshot_changes" integer NOT NULL DEFAULT 0;
