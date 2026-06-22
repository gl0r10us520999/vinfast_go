CREATE TABLE articles (
    id SERIAL PRIMARY KEY,
    title VARCHAR(500),
    slug VARCHAR(500) UNIQUE,
    excerpt TEXT,
    content TEXT,
    thumbnail TEXT,
    published BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
INSERT INTO
    articles (
        title,
        slug,
        excerpt,
        thumbnail,
        content
    )
VALUES (
        'VinFast VF 8 2026 chính thức ra mắt',
        'vinfast-vf8-2026-ra-mat',
        'Mẫu SUV điện nâng cấp mới nhất của VinFast.',
        '/assets/images/vf-8-2026.jpg',
        '<p>Nội dung bài viết...</p>'
    ),
    (
        'Ưu đãi VinFast tháng này',
        'uu-dai-vinfast-thang-nay',
        'Nhiều ưu đãi hấp dẫn dành cho khách hàng.',
        '/assets/images/banner-vinfast-250721-t01.jpg',
        '<p>Nội dung bài viết...</p>'
    ),
    (
        'Mạng lưới trạm sạc tiếp tục mở rộng',
        'tram-sac-mo-rong',
        'VinFast tiếp tục phát triển hệ sinh thái sạc.',
        '/assets/images/pin-sac-05.jpg',
        '<p>Nội dung bài viết...</p>'
    );