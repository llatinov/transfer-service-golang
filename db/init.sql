CREATE TABLE IF NOT EXISTS accounts (
    id SERIAL PRIMARY KEY,
    owner VARCHAR(100) NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS transfers (
    id SERIAL PRIMARY KEY,
    from_account_id INT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    to_account_id INT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    amount BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Insert sample accounts
INSERT INTO accounts (owner, balance) VALUES
('Alice', 1000),
('Bob', 500),
('Charlie', 2000)
ON CONFLICT DO NOTHING;