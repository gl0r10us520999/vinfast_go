CREATE TABLE leads (
    id SERIAL PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    phone VARCHAR(20) NOT NULL,
    car_model TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);