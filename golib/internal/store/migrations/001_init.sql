-- 001_init.sql: bảng sách, bạn đọc, phiếu mượn
CREATE TABLE books (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    isbn      TEXT     NOT NULL UNIQUE,
    title     TEXT     NOT NULL,
    author    TEXT     NOT NULL DEFAULT '',
    year      INT,                      -- NULL: chưa rõ năm
    genre     SMALLINT NOT NULL DEFAULT 0,
    copies    INT      NOT NULL CHECK (copies >= 0),
    available INT      NOT NULL CHECK (available BETWEEN 0 AND copies)
);
CREATE TABLE members (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name      TEXT NOT NULL,
    email     TEXT NOT NULL UNIQUE,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE loans (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    book_id     BIGINT NOT NULL REFERENCES books(id),
    member_id   BIGINT NOT NULL REFERENCES members(id),
    borrowed_at TIMESTAMPTZ NOT NULL,
    due_at      TIMESTAMPTZ NOT NULL,
    returned_at TIMESTAMPTZ              -- NULL: chưa trả
);
CREATE INDEX loans_active_member ON loans (member_id)
    WHERE returned_at IS NULL;
