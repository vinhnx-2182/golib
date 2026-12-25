-- Schema ban đầu của GoLib.

CREATE TABLE books (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    isbn      TEXT     NOT NULL UNIQUE,
    title     TEXT     NOT NULL,
    author    TEXT     NOT NULL DEFAULT '',
    year      INTEGER  NOT NULL DEFAULT 0,
    genre     SMALLINT NOT NULL DEFAULT 0 CHECK (genre BETWEEN 0 AND 3), -- 0 fiction, 1 science, 2 history, 3 tech
    copies    INTEGER  NOT NULL CHECK (copies >= 1),
    available INTEGER  NOT NULL CHECK (available BETWEEN 0 AND copies)
);

CREATE TABLE members (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name      TEXT        NOT NULL,
    email     TEXT        NOT NULL UNIQUE,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE loans (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    book_id     BIGINT      NOT NULL REFERENCES books (id),
    member_id   BIGINT      NOT NULL REFERENCES members (id),
    borrowed_at TIMESTAMPTZ NOT NULL,
    due_at      TIMESTAMPTZ NOT NULL,
    returned_at TIMESTAMPTZ -- NULL = chưa trả
);

CREATE INDEX loans_book_id_idx ON loans (book_id);
-- Đếm số cuốn một bạn đọc đang mượn.
CREATE INDEX loans_active_member_idx ON loans (member_id) WHERE returned_at IS NULL;
