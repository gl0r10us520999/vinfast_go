CREATE TABLE
    admins (
        id SERIAL PRIMARY KEY,
        username VARCHAR(255) NOT NULL UNIQUE,
        password_hash VARCHAR(255) NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );
INSERT INTO
    admins (username, password_hash)
VALUES
    (
        'admin',
        '$2a$10$OBPdfRaPGUAvYB/RQ74odOTqk30Cbratb2Spxu.aun1JFY0gy2uWi'
    );
-- password: Admin@123