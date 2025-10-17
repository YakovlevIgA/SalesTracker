CREATE TABLE transactions (
                              id SERIAL PRIMARY KEY,
                              type VARCHAR(10) NOT NULL CHECK (type IN ('income', 'expense')),
                              category VARCHAR(100) NOT NULL,
                              amount NUMERIC(12,2) NOT NULL CHECK (amount >= 0),
                              date DATE NOT NULL,
                              note TEXT,
                              created_at TIMESTAMP NOT NULL DEFAULT NOW(),
                              updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

INSERT INTO transactions (type, category, amount, date, note, created_at, updated_at) VALUES
                                                                                          ('income', 'salary', 5000, '2025-10-01', 'October salary', NOW(), NOW()),
                                                                                          ('income', 'freelance', 1200, '2025-10-05', 'Project X', NOW(), NOW()),
                                                                                          ('expense', 'groceries', 300, '2025-10-03', 'Weekly groceries', NOW(), NOW()),
                                                                                          ('expense', 'entertainment', 150, '2025-10-07', 'Movies', NOW(), NOW()),
                                                                                          ('income', 'investment', 800, '2025-10-10', 'Dividends', NOW(), NOW()),
                                                                                          ('expense', 'transport', 60, '2025-10-02', 'Bus pass', NOW(), NOW()),
                                                                                          ('expense', 'groceries', 200, '2025-10-10', 'Extra groceries', NOW(), NOW()),
                                                                                          ('income', 'freelance', 500, '2025-10-12', 'Project Y', NOW(), NOW());
