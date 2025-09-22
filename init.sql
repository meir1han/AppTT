CREATE TABLE IF NOT EXISTS employees (
    id SERIAL PRIMARY KEY, name VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    city VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

CREATE INDEX IF NOT EXISTS idx_employees_city ON employees(city);

CREATE INDEX IF NOT EXISTS idx_employees_name ON employees(name);

INSERT INTO employees (name, phone, city) VALUES
('Габит Габитович', '+7 777 777 77 01', 'Алматы'),
('Арман Канатович', '+7 777 666 88 01', 'Астана'),
('Акимбек Сейтбекович', '+7 747 555 33 11', 'Шымкент')
ON CONFLICT DO NOTHING;