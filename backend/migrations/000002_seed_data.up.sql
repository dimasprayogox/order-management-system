INSERT INTO users (name, email)
VALUES
    ('admin', 'admin@example.com'),
    ('customer', 'customer@example.com')
ON CONFLICT (email) DO NOTHING;

INSERT INTO products (name, description, price, stock)
SELECT v.name, v.description, v.price, v.stock
FROM (
    VALUES
        ('Keyboard', 'Mechanical keyboard', 150000::BIGINT, 10::INTEGER),
        ('Mouse', 'Wireless optical mouse', 75000::BIGINT, 20::INTEGER),
        ('Monitor', '24-inch Full HD monitor', 1500000::BIGINT, 5::INTEGER),
        ('USB Hub', '4-port USB 3.0 hub', 120000::BIGINT, 12::INTEGER),
        ('Headset', 'Over-ear stereo headset', 250000::BIGINT, 8::INTEGER)
) AS v(name, description, price, stock)
WHERE NOT EXISTS (
    SELECT 1
    FROM products p
    WHERE p.name = v.name
);
