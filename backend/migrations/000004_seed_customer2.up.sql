INSERT INTO users (name, email, role)
VALUES ('customer2', 'customer2@example.com', 'CUSTOMER')
ON CONFLICT (email) DO UPDATE
SET name = EXCLUDED.name,
    role = EXCLUDED.role;
