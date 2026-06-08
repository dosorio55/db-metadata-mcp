CREATE SCHEMA IF NOT EXISTS app;

CREATE TABLE IF NOT EXISTS app.authors (
  id integer PRIMARY KEY,
  name text NOT NULL,
  country text
);

CREATE TABLE IF NOT EXISTS app.books (
  id integer PRIMARY KEY,
  author_id integer NOT NULL REFERENCES app.authors(id),
  title text NOT NULL,
  published_year integer,
  isbn text UNIQUE
);

CREATE INDEX IF NOT EXISTS books_title_idx ON app.books(title);

CREATE TABLE IF NOT EXISTS app.reviews (
  id integer PRIMARY KEY,
  book_id integer NOT NULL REFERENCES app.books(id),
  reviewer text NOT NULL,
  rating integer NOT NULL CHECK (rating BETWEEN 1 AND 5),
  body text
);

CREATE INDEX IF NOT EXISTS reviews_book_id_idx ON app.reviews(book_id);

INSERT INTO app.authors (id, name, country)
VALUES
  (1, 'Ursula Le Guin', 'US'),
  (2, 'Octavia Butler', 'US'),
  (3, 'Jorge Luis Borges', 'AR')
ON CONFLICT (id) DO NOTHING;

INSERT INTO app.books (id, author_id, title, published_year, isbn)
VALUES
  (1, 1, 'A Wizard of Earthsea', 1968, '9780547773742'),
  (2, 2, 'Parable of the Sower', 1993, '9780446675505'),
  (3, 3, 'Ficciones', 1944, '9780802130303')
ON CONFLICT (id) DO NOTHING;

INSERT INTO app.reviews (id, book_id, reviewer, rating, body)
VALUES
  (1, 1, 'demo-user', 5, 'Classic coming-of-age fantasy.'),
  (2, 2, 'demo-user', 5, 'Bleak and excellent.'),
  (3, 3, 'demo-user', 4, 'Short, dense, and strange.')
ON CONFLICT (id) DO NOTHING;
