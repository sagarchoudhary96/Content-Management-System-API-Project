-- This migration creates the posts table and the post_media junction table

CREATE TABLE posts (
    -- id is the primary key for the table
    id SERIAL PRIMARY KEY,
    -- title is the title of the post
    title VARCHAR(255) NOT NULL,
    -- content is the body content of the post
    content TEXT NOT NULL,
    -- author is the optional author of the post
    author VARCHAR(100),
    -- created_at is the timestamp when the post was created
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    -- updated_at is the timestamp when the post was last updated
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for frequently queried columns on posts
CREATE INDEX idx_posts_title ON posts(title);
CREATE INDEX idx_posts_author ON posts(author);

-- Junction table for many-to-many relationship between posts and media
CREATE TABLE post_media (
    post_id INTEGER NOT NULL,
    media_id INTEGER NOT NULL,
    PRIMARY KEY (post_id, media_id),
    CONSTRAINT fk_post_media_post
        FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    CONSTRAINT fk_post_media_media
        FOREIGN KEY (media_id) REFERENCES media(id) ON DELETE CASCADE
);

-- Index for reverse lookups by media_id
CREATE INDEX idx_post_media_media_id ON post_media(media_id);
