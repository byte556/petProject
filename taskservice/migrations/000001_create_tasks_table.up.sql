CREATE TABLE tasks (
                       id SERIAL PRIMARY KEY,
                       title text NOT NULL,
                       description TEXT NOT NULL,
                       is_complete BOOLEAN NOT NULL DEFAULT FALSE
);
