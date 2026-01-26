-- Standardize column naming: isread -> is_read
-- Note: in Postgres, unquoted identifiers are folded to lowercase, so `isRead` becomes `isread`.
ALTER TABLE books
    RENAME COLUMN isread TO is_read;

