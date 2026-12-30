-- What is known of the speech models on this computer. Which of them are here is up to
-- the files, so a row can outlive its model. At most one is chosen.
CREATE TABLE speech_models (
    id                  TEXT PRIMARY KEY,
    phrase_milliseconds INTEGER NOT NULL DEFAULT 0 CHECK (phrase_milliseconds >= 0),
    is_chosen           INTEGER NOT NULL DEFAULT 0 CHECK (is_chosen IN (0, 1))
);
