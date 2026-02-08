CREATE TABLE IF NOT EXISTS local_secrets (
    id UUID PRIMARY KEY,
    type VARCHAR(20) NOT NULL,
    title TEXT,
    username TEXT,
    password TEXT,
    url TEXT,
    content TEXT,
    card_number TEXT,
    card_holder TEXT,
    card_expiry TEXT,
    card_cvv TEXT,
    filename TEXT,
    metadata JSONB DEFAULT '{}',
    version INTEGER DEFAULT 1,
    is_deleted BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);