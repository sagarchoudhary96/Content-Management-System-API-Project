-- This migration drops the media table and its indexes

DROP INDEX IF EXISTS idx_media_type;

DROP TABLE IF EXISTS media;

