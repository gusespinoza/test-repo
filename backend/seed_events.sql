-- Insertar eventos de prueba
INSERT INTO events (title, description, venue, starts_at, capacity, price, sold) VALUES
('Neon Nights: Synthwave Fest', 'Una noche épica con los mejores DJs de synthwave. Luces neón, sintetizadores y mucha energía.', 'Club Cyberia', NOW() + INTERVAL '15 days', 500, 18000, 120),
('Tech Summit 2026', 'Conferencia sobre el futuro de la Inteligencia Artificial y el desarrollo de software.', 'Centro de Convenciones', NOW() + INTERVAL '30 days', 1000, 45000, 850),
('Underground Techno', 'Sesión de techno industrial en un almacén secreto. Lineup sorpresa.', 'Galpón 42', NOW() + INTERVAL '5 days', 200, 12000, 200),
('Festival Indie Rock', 'Banda local presentando su nuevo álbum. Ambiente íntimo y acústico.', 'Teatro Central', NOW() + INTERVAL '10 days', 150, 22000, 45),
('Cyber Security Workshop', 'Taller práctico de hacking ético y protección de APIs. Trae tu laptop.', 'Hub de Innovación', NOW() + INTERVAL '20 days', 50, 30000, 10);

INSERT INTO ticket_types (event_id, name, price, capacity, sold)
SELECT e.id, 'General', ROUND(e.price)::INTEGER, e.capacity, e.sold
FROM events AS e
WHERE NOT EXISTS (
    SELECT 1
    FROM ticket_types AS tt
    WHERE tt.event_id = e.id AND tt.name = 'General'
);