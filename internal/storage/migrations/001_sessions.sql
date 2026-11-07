CREATE TABLE sessions (
    harness TEXT NOT NULL,
    session_id TEXT NOT NULL,
    supports_resume INTEGER NOT NULL CHECK (supports_resume IN (0, 1)),
    recorded_at TEXT NOT NULL,
    PRIMARY KEY (harness, session_id)
);
