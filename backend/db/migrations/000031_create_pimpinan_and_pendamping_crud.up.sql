-- Migration 000031: Create tables for Pimpinan & Pendamping CRUD and seed accounts from Stakeholder dan Pendamping.docx

CREATE TABLE IF NOT EXISTS pimpinan (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nama VARCHAR(255) NOT NULL,
    jabatan VARCHAR(255) NOT NULL,
    username VARCHAR(100),
    jabatan_pendamping VARCHAR(255) DEFAULT 'Pelaksana Biro Umum',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pimpinan_pendamping (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pimpinan_id UUID NOT NULL REFERENCES pimpinan(id) ON DELETE CASCADE,
    nama VARCHAR(255) NOT NULL,
    jabatan VARCHAR(255) DEFAULT 'Pelaksana Biro Umum',
    nip VARCHAR(100) DEFAULT '-',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pimpinan_nama ON pimpinan(nama);
CREATE INDEX IF NOT EXISTS idx_pimpinan_pendamping_pimpinan_id ON pimpinan_pendamping(pimpinan_id);

-- 1. Insert/Update the 9 Pendamping Application User Accounts (terintegrasi Telegram)
INSERT INTO users (id, name, email, password, role, demo_password, telegram_id, nip, pangkat, golongan, jabatan, tingkat_biaya, created_at, updated_at)
VALUES
  (gen_random_uuid(), 'Pendamping Sekjen', 'pendampingsekjen', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-003', '198501012010121001', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Stafsus 1', 'pendampingstafsus1', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-004', '198602022011011002', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Stafsus 2', 'pendampingstafsus2', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-005', '198703032012021003', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Stafsus 3', 'pendampingstafsus3', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-006', '198804042013031004', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Stafsus 4', 'pendampingstafsus4', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-007', '198905052014041005', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Stafsus 5', 'pendampingstafsus5', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-008', '199006062015051006', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Sahli 1', 'pendampingsahli1', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-009', '199107072016061007', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Sahli 2', 'pendampingsahli2', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-010', '199208082017072008', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Sahli 3', 'pendampingsahli3', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-011', '199309092018081009', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW())
ON CONFLICT (email) DO UPDATE SET
  name = EXCLUDED.name,
  role = EXCLUDED.role,
  telegram_id = EXCLUDED.telegram_id,
  jabatan = EXCLUDED.jabatan;

-- 2. Insert/Update Petugas Pendamping (Pelaksana Biro Umum) with official names
INSERT INTO users (id, name, email, password, role, demo_password, telegram_id, nip, pangkat, golongan, jabatan, tingkat_biaya, created_at, updated_at)
VALUES
  -- Cris Kuntadi: Naufal, Haidar, Rahmat
  (gen_random_uuid(), 'Naufal', 'naufal', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-012', '199403152020121001', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Haidar', 'haidar', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-013', '199505202021011002', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Rahmat', 'rahmat', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-014', '199308102019031003', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  -- Firmanuddin: Fadhil Nurmustaqiim, Ridho Fisabilillah, Sukaryadi
  (gen_random_uuid(), 'Fadhil Nurmustaqiim', 'fadhil.nurmustaqiim', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-015', '199602142022021004', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Ridho Fisabilillah', 'ridho.fisabilillah', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-016', '199511252021011005', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Sukaryadi', 'sukaryadi', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-017', '199407192020121006', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  -- Indra: Rizki, Sahmon
  (gen_random_uuid(), 'Rizki', 'rizki', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-018', '199701052022031007', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Sahmon', 'sahmon', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-019', '199309122019031008', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  -- Arfian: Ibrahim, Cecep, Dewo
  (gen_random_uuid(), 'Ibrahim', 'ibrahim', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-020', '199412082020121009', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Cecep', 'cecep', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-021', '199504172021011010', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Dewo', 'dewo', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-022', '199606222022021011', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  -- Herry: Fadhilsyah, Yana
  (gen_random_uuid(), 'Fadhilsyah', 'fadhilsyah', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-023', '199508302021011012', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Yana', 'yana', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-024', '199402112020121013', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  -- Sukro Wahab: Karlina, Nizar, Badri
  (gen_random_uuid(), 'Karlina', 'karlina', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-025', '199610052022032014', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Nizar', 'nizar', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-026', '199311282019031015', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Badri', 'badri', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-027', '199503142021011016', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  -- Agung: Rifqotur, Fulan
  (gen_random_uuid(), 'Rifqotur', 'rifqotur', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-028', '199704192022032017', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Fulan', 'fulan', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-029', '199409022020121018', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  -- Esty: Dayuh, Anjasmara
  (gen_random_uuid(), 'Dayuh', 'dayuh', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-030', '199506112021011019', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Anjasmara', 'anjasmara', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-031', '199601242022021020', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  -- Agus: Adi, Adit
  (gen_random_uuid(), 'Adi', 'adi', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-032', '199408152020121021', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Adit', 'adit', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-033', '199512032021011022', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW())
ON CONFLICT (email) DO UPDATE SET
  name = EXCLUDED.name,
  role = EXCLUDED.role,
  telegram_id = EXCLUDED.telegram_id,
  jabatan = EXCLUDED.jabatan;

-- 3. Seed Pimpinan table with the 9 official pimpinan
INSERT INTO pimpinan (id, nama, jabatan, username, jabatan_pendamping)
VALUES
  ('11111111-1111-1111-1111-111111111101', 'Cris Kuntadi', 'Sekretaris Jenderal', 'pendampingsekjen', 'Pelaksana Biro Umum'),
  ('11111111-1111-1111-1111-111111111102', 'Firmanuddin', 'Staf Khusus Menteri', 'pendampingstafsus1', 'Pelaksana Biro Umum'),
  ('11111111-1111-1111-1111-111111111103', 'Indra', 'Staf Khusus Menteri', 'pendampingstafsus2', 'Pelaksana Biro Umum'),
  ('11111111-1111-1111-1111-111111111104', 'Arfian', 'Staf Khusus Menteri', 'pendampingstafsus3', 'Pelaksana Biro Umum'),
  ('11111111-1111-1111-1111-111111111105', 'Herry', 'Staf Khusus Menteri', 'pendampingstafsus4', 'Pelaksana Biro Umum'),
  ('11111111-1111-1111-1111-111111111106', 'Sukro Wahab', 'Staf Khusus Menteri', 'pendampingstafsus5', 'Pelaksana Biro Umum'),
  ('11111111-1111-1111-1111-111111111107', 'Agung', 'Staf Ahli', 'pendampingsahli1', 'Pelaksana Biro Umum'),
  ('11111111-1111-1111-1111-111111111108', 'Esty', 'Staf Ahli', 'pendampingsahli2', 'Pelaksana Biro Umum'),
  ('11111111-1111-1111-1111-111111111109', 'Agus', 'Staf Ahli', 'pendampingsahli3', 'Pelaksana Biro Umum')
ON CONFLICT (id) DO UPDATE SET
  nama = EXCLUDED.nama,
  jabatan = EXCLUDED.jabatan,
  username = EXCLUDED.username,
  jabatan_pendamping = EXCLUDED.jabatan_pendamping;

-- 4. Seed Pimpinan Pendamping table
DELETE FROM pimpinan_pendamping WHERE pimpinan_id IN (
  '11111111-1111-1111-1111-111111111101', '11111111-1111-1111-1111-111111111102',
  '11111111-1111-1111-1111-111111111103', '11111111-1111-1111-1111-111111111104',
  '11111111-1111-1111-1111-111111111105', '11111111-1111-1111-1111-111111111106',
  '11111111-1111-1111-1111-111111111107', '11111111-1111-1111-1111-111111111108',
  '11111111-1111-1111-1111-111111111109'
);

INSERT INTO pimpinan_pendamping (pimpinan_id, nama, jabatan, nip)
VALUES
  -- Cris Kuntadi: Naufal, Haidar, Rahmat
  ('11111111-1111-1111-1111-111111111101', 'Naufal', 'Pelaksana Biro Umum', '199403152020121001'),
  ('11111111-1111-1111-1111-111111111101', 'Haidar', 'Pelaksana Biro Umum', '199505202021011002'),
  ('11111111-1111-1111-1111-111111111101', 'Rahmat', 'Pelaksana Biro Umum', '199308102019031003'),

  -- Firmanuddin: Fadhil Nurmustaqiim, Ridho Fisabilillah, Sukaryadi
  ('11111111-1111-1111-1111-111111111102', 'Fadhil Nurmustaqiim', 'Pelaksana Biro Umum', '199602142022021004'),
  ('11111111-1111-1111-1111-111111111102', 'Ridho Fisabilillah', 'Pelaksana Biro Umum', '199511252021011005'),
  ('11111111-1111-1111-1111-111111111102', 'Sukaryadi', 'Pelaksana Biro Umum', '199407192020121006'),

  -- Indra: Rizki, Sahmon
  ('11111111-1111-1111-1111-111111111103', 'Rizki', 'Pelaksana Biro Umum', '199701052022031007'),
  ('11111111-1111-1111-1111-111111111103', 'Sahmon', 'Pelaksana Biro Umum', '199309122019031008'),

  -- Arfian: Ibrahim, Cecep, Dewo
  ('11111111-1111-1111-1111-111111111104', 'Ibrahim', 'Pelaksana Biro Umum', '199412082020121009'),
  ('11111111-1111-1111-1111-111111111104', 'Cecep', 'Pelaksana Biro Umum', '199504172021011010'),
  ('11111111-1111-1111-1111-111111111104', 'Dewo', 'Pelaksana Biro Umum', '199606222022021011'),

  -- Herry: Fadhilsyah, Yana
  ('11111111-1111-1111-1111-111111111105', 'Fadhilsyah', 'Pelaksana Biro Umum', '199508302021011012'),
  ('11111111-1111-1111-1111-111111111105', 'Yana', 'Pelaksana Biro Umum', '199402112020121013'),

  -- Sukro Wahab: Karlina, Nizar, Badri
  ('11111111-1111-1111-1111-111111111106', 'Karlina', 'Pelaksana Biro Umum', '199610052022032014'),
  ('11111111-1111-1111-1111-111111111106', 'Nizar', 'Pelaksana Biro Umum', '199311282019031015'),
  ('11111111-1111-1111-1111-111111111106', 'Badri', 'Pelaksana Biro Umum', '199503142021011016'),

  -- Agung: Rifqotur, Fulan
  ('11111111-1111-1111-1111-111111111107', 'Rifqotur', 'Pelaksana Biro Umum', '199704192022032017'),
  ('11111111-1111-1111-1111-111111111107', 'Fulan', 'Pelaksana Biro Umum', '199409022020121018'),

  -- Esty: Dayuh, Anjasmara
  ('11111111-1111-1111-1111-111111111108', 'Dayuh', 'Pelaksana Biro Umum', '199506112021011019'),
  ('11111111-1111-1111-1111-111111111108', 'Anjasmara', 'Pelaksana Biro Umum', '199601242022021020'),

  -- Agus: Adi, Adit
  ('11111111-1111-1111-1111-111111111109', 'Adi', 'Pelaksana Biro Umum', '199408152020121021'),
  ('11111111-1111-1111-1111-111111111109', 'Adit', 'Pelaksana Biro Umum', '199512032021011022');
