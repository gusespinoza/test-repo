-- Insertar eventos de prueba
INSERT INTO events (title, description, venue, starts_at, capacity, sold) VALUES
('Neon Nights: Synthwave Fest', 'Una noche épica con los mejores DJs de synthwave. Luces neón, sintetizadores y mucha energía.', 'Club Cyberia', NOW() + INTERVAL '15 days', 500, 120),
('Tech Summit 2026', 'Conferencia sobre el futuro de la Inteligencia Artificial y el desarrollo de software.', 'Centro de Convenciones', NOW() + INTERVAL '30 days', 1000, 850),
('Underground Techno', 'Sesión de techno industrial en un almacén secreto. Lineup sorpresa.', 'Galpón 42', NOW() + INTERVAL '5 days', 200, 200),
('Festival Indie Rock', 'Banda local presentando su nuevo álbum. Ambiente íntimo y acústico.', 'Teatro Central', NOW() + INTERVAL '10 days', 150, 45),
('Cyber Security Workshop', 'Taller práctico de hacking ético y protección de APIs. Trae tu laptop.', 'Hub de Innovación', NOW() + INTERVAL '20 days', 50, 10);