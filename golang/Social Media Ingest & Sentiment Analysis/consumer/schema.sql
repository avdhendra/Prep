CREATE TABLE IF NOT EXISTS posts (
    id SERIAL PRIMARY KEY,
    platform VARCHAR(16) NOT NULL,
    content TEXT NOT NULL,
    sentiment VARCHAR(16) NOT NULL,
    timestamp TIMESTAMP NOT NULL
); 