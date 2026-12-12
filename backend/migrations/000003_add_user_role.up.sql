ALTER TABLE users
    ADD COLUMN IF NOT EXISTS role VARCHAR(20) NOT NULL DEFAULT 'CUSTOMER';

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS chk_users_role;

ALTER TABLE users
    ADD CONSTRAINT chk_users_role CHECK (role IN ('ADMIN', 'CUSTOMER'));

UPDATE users
SET name = 'admin',
    email = 'admin@example',
    role = 'ADMIN'
WHERE email = 'admin@example.com'
  AND NOT EXISTS (SELECT 1 FROM users WHERE email = 'admin@example');

UPDATE users
SET name = 'customer',
    email = 'customer@example',
    role = 'CUSTOMER'
WHERE email = 'admin2@example.com'
  AND NOT EXISTS (SELECT 1 FROM users WHERE email = 'customer@example');

INSERT INTO users (name, email, role)
VALUES
    ('admin', 'admin@example', 'ADMIN'),
    ('customer', 'customer@example', 'CUSTOMER')
ON CONFLICT (email) DO UPDATE
SET name = EXCLUDED.name,
    role = EXCLUDED.role;
