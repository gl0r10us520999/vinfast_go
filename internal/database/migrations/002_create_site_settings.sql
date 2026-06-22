CREATE TABLE site_settings (
    id SERIAL PRIMARY KEY,
    site_name VARCHAR(255),
    phone VARCHAR(255),
    email VARCHAR(255),
    address TEXT,
    facebook TEXT,
    zalo TEXT,
    logo_url TEXT,
    updated_at TIMESTAMP DEFAULT now()
);
-- Insert data into 'site_settings'
INSERT INTO
    site_settings (
        site_name,
        phone,
        email,
        address,
        facebook,
        logo_url
    )
VALUES (
        'VinFast Tố Hữu Hà Nội',
        '0977723553',
        'Dachung.vinfast@gmail.com',
        'Khu Galaxy, 69 P. Tố Hữu, Hà Đông, Hà Nội',
        'https://www.facebook.com/hebansung',
        'assets/images/logo.jpg'
    );