-- Create features table for feature flag management
CREATE TABLE IF NOT EXISTS features (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    status BOOLEAN DEFAULT false,
    allowed_users TEXT[],
    percentage INTEGER DEFAULT 0 CHECK (percentage >= 0 AND percentage <= 100),
    created_at TIMESTAMP DEFAULT NOW()
);