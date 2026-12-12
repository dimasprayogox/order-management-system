DELETE FROM products
WHERE name IN ('Keyboard', 'Mouse', 'Monitor', 'USB Hub', 'Headset')
  AND id NOT IN (SELECT product_id FROM order_items);

DELETE FROM users
WHERE email IN ('admin@example', 'customer@example', 'admin@example.com', 'admin2@example.com')
  AND id NOT IN (SELECT user_id FROM orders);
