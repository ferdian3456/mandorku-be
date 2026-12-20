-- Demo data for MandorKu. Loaded by: go run ./cmd/seed
-- Safe to run more than once. Every account uses the password: demo12345
-- Photos live in seeds/images and are uploaded to the S3 bucket under the same key.

INSERT INTO users (public_id, role, fullname, email, password, created_at, updated_at, created_by, updated_by)
VALUES
    ('7b8f2a10-1c4e-4d2a-9a51-0f3c6d1e0a01', 'owner', 'Budi Santoso', 'owner.demo@mandorku.test', '$2a$10$az2K12CVhBEmLFhgHJFwOui.6NHxPioVZGl/hyVkcTMA6Tlf/R2LC', now(), now(), '7b8f2a10-1c4e-4d2a-9a51-0f3c6d1e0a01', '7b8f2a10-1c4e-4d2a-9a51-0f3c6d1e0a01'),
    ('3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01', 'foreman', 'Ahmad Fauzi', 'ahmad.mandor@mandorku.test', '$2a$10$az2K12CVhBEmLFhgHJFwOui.6NHxPioVZGl/hyVkcTMA6Tlf/R2LC', now(), now(), '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01', '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01'),
    ('3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e02', 'foreman', 'Dedi Supriyadi', 'dedi.mandor@mandorku.test', '$2a$10$az2K12CVhBEmLFhgHJFwOui.6NHxPioVZGl/hyVkcTMA6Tlf/R2LC', now(), now(), '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e02', '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e02'),
    ('3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e03', 'foreman', 'Slamet Riyadi', 'slamet.mandor@mandorku.test', '$2a$10$az2K12CVhBEmLFhgHJFwOui.6NHxPioVZGl/hyVkcTMA6Tlf/R2LC', now(), now(), '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e03', '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e03'),
    ('3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e04', 'foreman', 'Agus Hermawan', 'agus.mandor@mandorku.test', '$2a$10$az2K12CVhBEmLFhgHJFwOui.6NHxPioVZGl/hyVkcTMA6Tlf/R2LC', now(), now(), '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e04', '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e04')
ON CONFLICT DO NOTHING;

INSERT INTO foreman_profiles (user_id, headline, location_name, avatar_key, years_experience, rating_avg, rating_count,
    projects_done, on_time_rate, is_verified, price_per_m2_min, price_per_m2_max, available_from, created_at, updated_at)
SELECT u.id, v.headline, v.location_name, v.avatar_key, v.years_experience, v.rating_avg, v.rating_count,
    v.projects_done, v.on_time_rate, v.is_verified, v.price_min, v.price_max, current_date + v.available_in_days, now(), now()
FROM (VALUES
    ('3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01'::uuid, 'Renovasi dan bangun rumah', 'Pasar Minggu', 'foremen/3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01/avatar.jpg', 12, 4.9, 128, 42, 96, true, 1195000::bigint, 1390000::bigint, 10),
    ('3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e02'::uuid, 'Struktur dan tambah lantai', 'Beji, Depok', 'foremen/3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e02/avatar.jpg', 9, 4.8, 86, 31, 93, true, 1250000::bigint, 1450000::bigint, 20),
    ('3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e03'::uuid, 'Atap, plafon, dan renovasi hemat', 'Ciputat, Tangerang Selatan', 'foremen/3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e03/avatar.jpg', 15, 4.6, 41, 28, 90, true, 1100000::bigint, 1300000::bigint, 45),
    ('3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e04'::uuid, 'Interior, dapur, dan kamar mandi', 'Bekasi Timur', NULL, 4, 4.3, 11, 9, 85, false, 1000000::bigint, 1200000::bigint, 7)
) AS v(public_id, headline, location_name, avatar_key, years_experience, rating_avg, rating_count, projects_done,
    on_time_rate, is_verified, price_min, price_max, available_in_days)
JOIN users u ON u.public_id = v.public_id
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO foreman_portfolios (public_id, foreman_id, title, area_m2, cost, photo_key, created_at, updated_at)
SELECT v.public_id, u.id, v.title, v.area_m2, v.cost, v.photo_key, v.created_at, v.created_at
FROM (VALUES
    ('5c1d0e00-0000-4000-8000-000000000101'::uuid, '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01'::uuid, 'Renovasi rumah 2 lantai', 180, 236000000::bigint, 'foremen/3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01/portfolios/a1.jpg', '2026-11-10T00:00:00Z'::timestamptz),
    ('5c1d0e00-0000-4000-8000-000000000102'::uuid, '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01'::uuid, 'Pengecoran lantai 2', 190, 238000000::bigint, 'foremen/3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01/portfolios/a2.jpg', '2026-09-01T00:00:00Z'::timestamptz),
    ('5c1d0e00-0000-4000-8000-000000000103'::uuid, '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01'::uuid, 'Renovasi teras', 120, 146000000::bigint, 'foremen/3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01/portfolios/a3.jpg', '2026-06-15T00:00:00Z'::timestamptz),
    ('5c1d0e00-0000-4000-8000-000000000201'::uuid, '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e02'::uuid, 'Pembesian dak lantai 2', 150, 205000000::bigint, 'foremen/3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e02/portfolios/d1.jpg', '2026-10-20T00:00:00Z'::timestamptz),
    ('5c1d0e00-0000-4000-8000-000000000202'::uuid, '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e02'::uuid, 'Renovasi rumah tua di Bintaro', 160, 210000000::bigint, 'foremen/3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e02/portfolios/d2.jpg', '2026-07-12T00:00:00Z'::timestamptz),
    ('5c1d0e00-0000-4000-8000-000000000301'::uuid, '3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e03'::uuid, 'Perbaikan atap dan ganti plafon', 60, 52000000::bigint, 'foremen/3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e03/portfolios/s1.jpg', '2026-09-05T00:00:00Z'::timestamptz)
) AS v(public_id, foreman_public_id, title, area_m2, cost, photo_key, created_at)
JOIN users u ON u.public_id = v.foreman_public_id
ON CONFLICT DO NOTHING;
