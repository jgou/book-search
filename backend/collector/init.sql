CREATE TABLE IF NOT EXISTS books (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    authors TEXT NOT NULL,
    first_publish_year INTEGER,
    cover_url TEXT,
    isbn TEXT
);
