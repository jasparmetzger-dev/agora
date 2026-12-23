-- For the feed, and for the posts of one user.
CREATE INDEX posts_created_at_idx ON posts (created_at DESC, id);
CREATE INDEX posts_user_id_created_at_idx ON posts (user_id, created_at DESC);
