-- This migration drops the post_media junction table, posts table, and related indexes

DROP INDEX IF EXISTS idx_post_media_media_id;
DROP TABLE IF EXISTS post_media;

DROP INDEX IF EXISTS idx_posts_author;
DROP INDEX IF EXISTS idx_posts_title;
DROP TABLE IF EXISTS posts;

