-- Rollback V3: Comments table

DROP TABLE IF EXISTS comments;

-- Note: Cannot remove enum values from history_entry_type in PostgreSQL
-- The 'comment' and 'comment_reply' values will remain in the enum
