-- 002_seed_data.up.sql

-- Categories
INSERT INTO categories (name, slug, sort_order) VALUES
('Apparel', 'apparel', 1),
('Accessories', 'accessories', 2),
('Music', 'music', 3),
('Home Goods', 'home-goods', 4);

-- Top-level genres
INSERT INTO genres (id, name, slug, sort_order) VALUES
('a1b2c3d4-e5f6-7890-abcd-ef1234567890', 'J-Music', 'j-music', 1),
('b2c3d4e5-f6a7-8901-bcde-f12345678901', 'Anime', 'anime', 2),
('c3d4e5f6-a7b8-9012-cdef-123456789012', 'Electronic', 'electronic', 3),
('d4e5f6a7-b8c9-0123-def0-234567890123', 'Metal', 'metal', 4),
('e5f6a7b8-c9d0-1234-ef01-345678901234', 'Pop', 'pop', 5),
('f6a7b8c9-d0e1-2345-f012-456789012345', 'Rock', 'rock', 6);

-- Child genres
INSERT INTO genres (parent_id, name, slug, sort_order) VALUES
('a1b2c3d4-e5f6-7890-abcd-ef1234567890', 'J-Pop', 'j-pop', 1),
('a1b2c3d4-e5f6-7890-abcd-ef1234567890', 'J-Rock', 'j-rock', 2),
('a1b2c3d4-e5f6-7890-abcd-ef1234567890', 'J-Hip Hop', 'j-hip-hop', 3),
('b2c3d4e5-f6a7-8901-bcde-f12345678901', 'Anisong', 'anisong', 1),
('b2c3d4e5-f6a7-8901-bcde-f12345678901', 'Vocaloid', 'vocaloid', 2),
('b2c3d4e5-f6a7-8901-bcde-f12345678901', 'VTuber', 'vtuber', 3),
('c3d4e5f6-a7b8-9012-cdef-123456789012', 'EDM', 'edm', 1),
('c3d4e5f6-a7b8-9012-cdef-123456789012', 'Synthwave', 'synthwave', 2),
('d4e5f6a7-b8c9-0123-def0-234567890123', 'J-Metal', 'j-metal', 1),
('d4e5f6a7-b8c9-0123-def0-234567890123', 'Symphonic Metal', 'symphonic-metal', 2),
('f6a7b8c9-d0e1-2345-f012-456789012345', 'Indie Rock', 'indie-rock', 1),
('f6a7b8c9-d0e1-2345-f012-456789012345', 'Alternative', 'alternative', 2);

-- Seed manufacturers
INSERT INTO manufacturers (name, type, min_order_quantity, lead_time_days, status) VALUES
('Stadri Emblems', 'enamel_pins', 25, 21, 'active'),
('Ninja Patches', 'patches', 10, 7, 'active'),
('Ninja Patches', 'stickers', 50, 5, 'active'),
('Sticker Mule', 'stickers', 10, 4, 'active'),
('1&9 Apparel', 'apparel', 50, 42, 'active');