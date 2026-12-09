-- Data master GUP untuk tahun 2026.
-- Migration ini aman dijalankan berulang karena memakai ON CONFLICT.

INSERT INTO account_codes (code, mak)
VALUES
    ('S.521119', '2158.01.WA.2158.EBA.994.002.S.521119'),
    ('S.523121', '2158.01.WA.2158.EBA.994.002.S.523121'),
    ('S.522141', '2158.01.WA.2158.EBA.994.002.S.522141'),
    ('S.524111', '2158.01.WA.2158.EBA.994.002.S.524111'),
    ('S.524113', '2158.01.WA.2158.EBA.994.002.S.524113'),
    ('S.524211', '2158.01.WA.2158.EBA.994.002.S.524211')
ON CONFLICT (code) DO UPDATE
SET mak = EXCLUDED.mak;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'VIP Halim', TRUE
FROM account_codes
WHERE code = 'S.521119'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Pass Bandara', TRUE
FROM account_codes
WHERE code = 'S.521119'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Langganan AI', TRUE
FROM account_codes
WHERE code = 'S.521119'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Pemeliharaan PC', TRUE
FROM account_codes
WHERE code = 'S.523121'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Pemeliharaan Printer', TRUE
FROM account_codes
WHERE code = 'S.523121'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Pemeliharaan Notebook', TRUE
FROM account_codes
WHERE code = 'S.523121'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Pemeliharaan Mobil Operasional Protokol', TRUE
FROM account_codes
WHERE code = 'S.523121'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Sewa Mobil Menaker', TRUE
FROM account_codes
WHERE code = 'S.522141'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Sewa Kendaraan Protokol', TRUE
FROM account_codes
WHERE code = 'S.522141'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Perjalanan Dinas Dalam Negeri', TRUE
FROM account_codes
WHERE code = 'S.524111'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Perjalanan Dinas Dalam Kota', TRUE
FROM account_codes
WHERE code = 'S.524113'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO procurement_types (account_code_id, name, is_active)
SELECT id, 'Luar Negeri', TRUE
FROM account_codes
WHERE code = 'S.524211'
ON CONFLICT (name) DO UPDATE
SET account_code_id = EXCLUDED.account_code_id,
    is_active = TRUE;

INSERT INTO funding_sources (year, month_number, month_name, gup_label)
VALUES
    (2026, 1, 'Januari', 'GUP 1'),
    (2026, 2, 'Februari', 'GUP 2'),
    (2026, 3, 'Maret', 'GUP 3'),
    (2026, 4, 'April', 'GUP 4'),
    (2026, 5, 'Mei', 'GUP 5'),
    (2026, 6, 'Juni', 'GUP 6'),
    (2026, 7, 'Juli', 'GUP 7'),
    (2026, 8, 'Agustus', 'GUP 8'),
    (2026, 9, 'September', 'GUP 9'),
    (2026, 10, 'Oktober', 'GUP 10'),
    (2026, 11, 'November', 'GUP 11'),
    (2026, 12, 'Desember', 'GUP 12')
ON CONFLICT (year, month_number) DO UPDATE
SET month_name = EXCLUDED.month_name,
    gup_label = EXCLUDED.gup_label;

-- Pagu awal per jenis pengadaan dimulai dari 0 (diatur sendiri oleh Admin/Tim Keuangan; tidak menimpa data yang sudah ada).
INSERT INTO budgets (year, procurement_type_id, amount)
SELECT 2026, id, 0
FROM procurement_types
ON CONFLICT (year, procurement_type_id) DO NOTHING;

-- LS bulanan dimulai dari 0 (diatur sendiri oleh Admin/Tim Keuangan; tidak menimpa data yang sudah ada).
INSERT INTO monthly_ls (funding_source_id, amount)
SELECT id, 0
FROM funding_sources
WHERE year = 2026
ON CONFLICT (funding_source_id) DO NOTHING;