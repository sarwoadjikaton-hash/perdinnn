-- Migration 000030: Seed akun pendamping pimpinan dan petugas pendamping biro umum
INSERT INTO users (id, name, email, password, role, demo_password, telegram_id, nip, pangkat, golongan, jabatan, tingkat_biaya, created_at, updated_at)
VALUES
  -- 9 Akun Pendamping Pimpinan (terintegrasi Telegram pimpinan)
  (gen_random_uuid(), 'Pendamping Cris Kuntadi (Sekjen)', 'pendamping.criskuntadi', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-003', '198501012010121001', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Firmanuddin (Stafsus)', 'pendamping.firmanuddin', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-004', '198602022011011002', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Indra (Stafsus)', 'pendamping.indra', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-005', '198703032012021003', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Arfian (Stafsus)', 'pendamping.arfian', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-006', '198804042013031004', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Herry (Stafsus)', 'pendamping.herry', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-007', '198905052014041005', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Sukro Wahab (Stafsus)', 'pendamping.sukrowahab', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-008', '199006062015051006', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Agung (Staf Ahli)', 'pendamping.agung', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-009', '199107072016061007', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Esty (Staf Ahli)', 'pendamping.esty', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-010', '199208082017072008', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Pendamping Agus (Staf Ahli)', 'pendamping.agus', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-011', '199309092018081009', 'Penata Muda Tk. I', 'III/b', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),

  -- Petugas Pendamping (Pelaksana Biro Umum)
  -- Pendamping Cris Kuntadi:
  (gen_random_uuid(), 'Naufal', 'naufal', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-012', '199403152020121001', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Haidar', 'haidar', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-013', '199505202021011002', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Rahmat', 'rahmat', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-014', '199308102019031003', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),

  -- Pendamping Firmanuddin:
  (gen_random_uuid(), 'Fadhil', 'fadhil', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-015', '199602142022021004', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Ridho', 'ridho', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-016', '199511252021011005', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Didit', 'didit', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-017', '199407192020121006', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),

  -- Pendamping Indra:
  (gen_random_uuid(), 'Rizki', 'rizki', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-018', '199701052022031007', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Sahmon', 'sahmon', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-019', '199309122019031008', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),

  -- Pendamping Arfian:
  (gen_random_uuid(), 'Ibrahim', 'ibrahim', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-020', '199412082020121009', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Cecep', 'cecep', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-021', '199504172021011010', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Dewo', 'dewo', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-022', '199606222022021011', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),

  -- Pendamping Herry:
  (gen_random_uuid(), 'Fadhilsyah', 'fadhilsyah', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-023', '199508302021011012', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Yana', 'yana', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-024', '199402112020121013', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),

  -- Pendamping Sukro Wahab:
  (gen_random_uuid(), 'Karlina', 'karlina', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-025', '199610052022032014', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Nizar', 'nizar', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-026', '199311282019031015', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Badri', 'badri', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-027', '199503142021011016', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),

  -- Pendamping Agung:
  (gen_random_uuid(), 'Fulanah', 'fulanah', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-028', '199704192022032017', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Toyib', 'toyib', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-029', '199409022020121018', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),

  -- Pendamping Esty:
  (gen_random_uuid(), 'Dayuh', 'dayuh', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-030', '199506112021011019', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Anjasmara', 'anjasmara', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-031', '199601242022021020', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),

  -- Pendamping Agus:
  (gen_random_uuid(), 'Adi', 'adi', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-032', '199408152020121021', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW()),
  (gen_random_uuid(), 'Adit', 'adit', '$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq', 'protokol', '12345678', 'TUS-033', '199512032021011022', 'Pengatur', 'II/c', 'Pelaksana Biro Umum', 'C', NOW(), NOW())
ON CONFLICT (email) DO UPDATE SET
  name = EXCLUDED.name,
  role = EXCLUDED.role,
  telegram_id = EXCLUDED.telegram_id,
  nip = EXCLUDED.nip,
  pangkat = EXCLUDED.pangkat,
  golongan = EXCLUDED.golongan,
  jabatan = EXCLUDED.jabatan,
  tingkat_biaya = EXCLUDED.tingkat_biaya;
