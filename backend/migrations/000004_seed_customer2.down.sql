DELETE FROM users
WHERE email = 'customer2@example.com'
  AND id NOT IN (SELECT user_id FROM orders);
