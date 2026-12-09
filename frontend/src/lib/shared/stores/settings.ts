import { writable } from 'svelte/store';

export const settingsStore = writable({
    ppk_name: '',
    ppk_nip: '',
    bendahara_name: '',
    bendahara_nip: '',
    pembayar_name: '',
    pembayar_nip: '',
    dalkot_akun: '',
    // Surat Tugas Tata Naskah 2026 settings
    st_nomor_prefix: '1/',
    st_kode_klasifikasi: 'UM.06.02',
    st_tahun: '2026',
    st_isi_menimbang: 'di bidang keprotokolan dan pendampingan pimpinan',
    st_dasar_4: '',
    st_surat_undangan: '',
    st_dipa_pembebanan: 'Daftar Isian Pelaksanaan Anggaran (DIPA) Sekretariat Jenderal Kementerian Ketenagakerjaan Tahun Anggaran 2025 Nomor DIPA-026.01.1.450938/2026 tanggal 1 Desember 2025. Akun: 026.01.WA.2158.EBA.994.002.A.524111',
    st_penandatangan_atas_nama: 'a.n Menteri Ketenagakerjaan',
    st_penandatangan_jabatan: 'Sekretaris Jenderal',
    st_penandatangan_nama: 'Dr. Cris Kuntadi, S.E., M.M. Ak',
    st_tempat_penetapan: 'Jakarta',
    // Kurs Konversi USD -> IDR (Dinas Luar Negeri)
    usd_to_idr_mode: 'auto' as 'auto' | 'manual',
    usd_to_idr_rate: '',
    usd_to_idr_updated_at: '',
    usd_to_idr_updated_by: '',
    isLoaded: false
});
