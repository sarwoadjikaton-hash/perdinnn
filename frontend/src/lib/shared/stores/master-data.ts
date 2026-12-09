import { writable } from 'svelte/store';
import { api } from '$lib/shared/api';
import { browser } from '$app/environment';
import { toTitleCase } from '$lib/shared/utils/utils';

export const PROVINCES = [
    { name: "Aceh", luarKota: 360000, dalamKota: 140000, diklat: 110000 },
    { name: "Sumatra Utara", luarKota: 370000, dalamKota: 150000, diklat: 110000 },
    { name: "Riau", luarKota: 370000, dalamKota: 150000, diklat: 110000 },
    { name: "Kepulauan Riau", luarKota: 370000, dalamKota: 150000, diklat: 110000 },
    { name: "Jambi", luarKota: 370000, dalamKota: 150000, diklat: 110000 },
    { name: "Sumatra Barat", luarKota: 380000, dalamKota: 150000, diklat: 110000 },
    { name: "Sumatra Selatan", luarKota: 380000, dalamKota: 150000, diklat: 110000 },
    { name: "Lampung", luarKota: 380000, dalamKota: 150000, diklat: 110000 },
    { name: "Bengkulu", luarKota: 380000, dalamKota: 150000, diklat: 110000 },
    { name: "Bangka Belitung", luarKota: 410000, dalamKota: 160000, diklat: 120000 },
    { name: "Banten", luarKota: 370000, dalamKota: 150000, diklat: 110000 },
    { name: "Jawa Barat", luarKota: 430000, dalamKota: 170000, diklat: 130000 },
    { name: "DKI Jakarta", luarKota: 530000, dalamKota: 210000, diklat: 160000 },
    { name: "Jawa Tengah", luarKota: 370000, dalamKota: 150000, diklat: 110000 },
    { name: "DI Yogyakarta", luarKota: 420000, dalamKota: 170000, diklat: 130000 },
    { name: "Jawa Timur", luarKota: 410000, dalamKota: 160000, diklat: 120000 },
    { name: "Bali", luarKota: 480000, dalamKota: 190000, diklat: 140000 },
    { name: "Nusa Tenggara Barat", luarKota: 440000, dalamKota: 180000, diklat: 130000 },
    { name: "Nusa Tenggara Timur", luarKota: 430000, dalamKota: 170000, diklat: 130000 },
    { name: "Kalimantan Barat", luarKota: 380000, dalamKota: 150000, diklat: 110000 },
    { name: "Kalimantan Tengah", luarKota: 360000, dalamKota: 140000, diklat: 110000 },
    { name: "Kalimantan Selatan", luarKota: 380000, dalamKota: 150000, diklat: 110000 },
    { name: "Kalimantan Timur", luarKota: 430000, dalamKota: 170000, diklat: 130000 },
    { name: "Kalimantan Utara", luarKota: 430000, dalamKota: 170000, diklat: 130000 },
    { name: "Sulawesi Utara", luarKota: 370000, dalamKota: 150000, diklat: 110000 },
    { name: "Gorontalo", luarKota: 370000, dalamKota: 150000, diklat: 110000 },
    { name: "Sulawesi Barat", luarKota: 410000, dalamKota: 160000, diklat: 120000 },
    { name: "Sulawesi Selatan", luarKota: 430000, dalamKota: 170000, diklat: 130000 },
    { name: "Sulawesi Tengah", luarKota: 370000, dalamKota: 150000, diklat: 110000 },
    { name: "Sulawesi Tenggara", luarKota: 380000, dalamKota: 150000, diklat: 110000 },
    { name: "Maluku", luarKota: 380000, dalamKota: 150000, diklat: 110000 },
    { name: "Maluku Utara", luarKota: 430000, dalamKota: 170000, diklat: 130000 },
    { name: "Papua", luarKota: 580000, dalamKota: 230000, diklat: 170000 },
    { name: "Papua Barat", luarKota: 480000, dalamKota: 190000, diklat: 140000 },
    { name: "Papua Barat Daya", luarKota: 480000, dalamKota: 190000, diklat: 140000 },
    { name: "Papua Tengah", luarKota: 580000, dalamKota: 230000, diklat: 170000 },
    { name: "Papua Selatan", luarKota: 580000, dalamKota: 230000, diklat: 170000 },
    { name: "Papua Pegunungan", luarKota: 580000, dalamKota: 230000, diklat: 170000 }
];

// SBM 28.2: Uang Representasi Perjalanan Dinas Dalam Negeri (OH)
export const SBM_UANG_REPRESENTASI = [
    { key: 'pejabat_negara', label: 'Pejabat Negara / Wakil Menteri', luarKota: 250000, dalamKota: 125000 },
    { key: 'eselon_1', label: 'Pejabat Eselon I', luarKota: 200000, dalamKota: 100000 },
    { key: 'eselon_2', label: 'Pejabat Eselon II', luarKota: 150000, dalamKota: 75000 }
] as const;

export function inferUangRepresentasi(
    user: { tingkatBiaya?: string; jabatan?: string; role?: string } | null | undefined,
    mode: 'luar_kota' | 'dalam_kota' = 'luar_kota'
): { label: string; rate: number } | null {
    if (!user) return null;
    const jab = (user.jabatan || '').trim().toLowerCase();
    const tb = (user.tingkatBiaya || '').trim().toUpperCase();

    // 1. Pejabat Negara / Wakil Menteri
    if (jab === 'menteri' || jab.startsWith('menteri ') || jab.startsWith('wakil menteri')) {
        const entry = SBM_UANG_REPRESENTASI[0];
        return { label: entry.label, rate: mode === 'dalam_kota' ? entry.dalamKota : entry.luarKota };
    }
    // 2. Pejabat Eselon I
    if (
        tb === 'A' ||
        jab === 'sekretaris jenderal' ||
        jab.startsWith('sekretaris jenderal ') ||
        jab === 'sekjen' ||
        jab.startsWith('direktur jenderal') ||
        jab.startsWith('inspektur jenderal') ||
        jab.startsWith('kepala badan') ||
        /^eselon\s*i(\b|\.)/.test(jab)
    ) {
        const entry = SBM_UANG_REPRESENTASI[1];
        return { label: entry.label, rate: mode === 'dalam_kota' ? entry.dalamKota : entry.luarKota };
    }
    // 3. Pejabat Eselon II
    if (
        tb === 'B' ||
        jab.startsWith('staf ahli') ||
        jab.startsWith('staf khusus') ||
        jab.startsWith('kepala biro') ||
        jab.startsWith('direktur') ||
        jab.startsWith('inspektur') ||
        jab.startsWith('sekretaris ditjen') ||
        /^eselon\s*ii(\b|\.)/.test(jab)
    ) {
        const entry = SBM_UANG_REPRESENTASI[2];
        return { label: entry.label, rate: mode === 'dalam_kota' ? entry.dalamKota : entry.luarKota };
    }
    return null;
}

export const STAKEHOLDERS = [
    "Dr. Cris Kuntadi, S.E., M.M. (Sekretaris Jenderal)",
    "Drs. Aris Wahyudi (Staf Ahli Menteri Bidang Ekonomi Ketenagakerjaan)",
    "Estiarty Haryani, S.Pt., M.T. (Staf Ahli Menteri Bidang Hubungan Antar Lembaga)",
    "Agung Nur Rohmad, S.T., M.M. (Staf Ahli Menteri Bidang Hubungan Internasional)",
    "Dr. Agus Triyono, S.Si., M.Kes. (Staf Ahli Menteri Bidang Sosial, Politik, dan Kebijakan Publik)",
    "Dr. Ir. Herry Nugraha, S.Si., M.M., MPP (Staf Khusus Menteri)",
    "Prof. Dr. Sukro Wahab, M.Si (Staf Khusus Menteri)",
    "Firmanuddin, SE., Ak., CA., CGCAE., IIAP. (Staf Khusus Menteri)",
    "Muhammad Arfian, MBA. (Staf Khusus Menteri)",
    "Indra, S.H., M.H. (Staf Khusus Menteri)"
];

export const STAKEHOLDER_PENDAMPING_MAP: Record<string, string[]> = {
    "Dr. Cris Kuntadi, S.E., M.M. (Sekretaris Jenderal)": ["Muhammad Naufal Zul Hazmi", "Haidar Ma'ruf Azis", "Rahmat Hidayat"],
    "Drs. Aris Wahyudi (Staf Ahli Menteri Bidang Ekonomi Ketenagakerjaan)": ["Denny Kurniawan", "Rabbani D.M. Saragih"],
    "Estiarty Haryani, S.Pt., M.T. (Staf Ahli Menteri Bidang Hubungan Antar Lembaga)": ["Ida Ayu Ketut Setianingsih", "Anjani Listyaningsih"],
    "Agung Nur Rohmad, S.T., M.M. (Staf Ahli Menteri Bidang Hubungan Internasional)": ["Rifqotur Rohmah"],
    "Dr. Agus Triyono, S.Si., M.Kes. (Staf Ahli Menteri Bidang Sosial, Politik, dan Kebijakan Publik)": ["Adhi Ardiansyah"],
    "Dr. Ir. Herry Nugraha, S.Si., M.M., MPP (Staf Khusus Menteri)": ["Muhammad Farras Fadhillah", "Achmad Suryana"],
    "Prof. Dr. Sukro Wahab, M.Si (Staf Khusus Menteri)": ["Nizar", "Karlina Nur Azizah", "Cecep Rahman Hakim", "El Badri"],
    "Firmanuddin, SE., Ak., CA., CGCAE., IIAP. (Staf Khusus Menteri)": ["Fadhil Mustaqim", "Ridho Fisabilillah", "Sukaryadi"],
    "Muhammad Arfian, MBA. (Staf Khusus Menteri)": ["Ibrahim Muhammad Dhiyaulhaq", "Dewo Yigisworo"],
    "Indra, S.H., M.H. (Staf Khusus Menteri)": ["Rizki Alif Ramadhan", "Sahmon"]
};

export const provincesStore = writable(PROVINCES);
export const sbmRatesStore = writable<any[]>([]);
export const stakeholdersStore = writable(STAKEHOLDERS);
export const pimpinanStore = writable<import('$lib/shared/api/types').Pimpinan[]>([]);
export const stakeholderPendampingMapStore = writable<Record<string, string[]>>(STAKEHOLDER_PENDAMPING_MAP);

/**
 * Mengenali akun bersama/operator tim seperti "Pendamping Sekjen",
 * "Pendamping Stafsus 1 (Herry Nugraha)", "Pendamping Sahli 1 (Aris Wahyudi)".
 * Akun ini berfungsi sebagai pengaju (creator_id), bukan pegawai riil yang berangkat.
 */
export function isTeamOperatorAccount(user: { name?: string; email?: string } | null | undefined): boolean {
    if (!user) return false;
    const name = (user.name || '').trim().toLowerCase();
    const email = (user.email || '').trim().toLowerCase();
    return name.startsWith('pendamping ') || email.startsWith('pendamping');
}

/**
 * Menebak Pimpinan default berdasarkan akun operator tim yang sedang login
 * (misal "Pendamping Sekjen" -> "Dr. Cris Kuntadi... (Sekretaris Jenderal)").
 */
export function inferDefaultStakeholderForUser(
    user: { name?: string; email?: string } | null | undefined,
    stakeholders: string[]
): string {
    if (!isTeamOperatorAccount(user) || !stakeholders?.length) return '';
    const name = (user?.name || '').trim();
    const lower = name.toLowerCase();

    // 1. Cek nama di dalam tanda kurung, mis. "Pendamping Stafsus 3 (Firmanuddin)"
    const parenMatch = name.match(/\(([^)]+)\)/);
    if (parenMatch && parenMatch[1]) {
        const keyword = parenMatch[1].trim().toLowerCase();
        const found = stakeholders.find((s) => s.toLowerCase().includes(keyword));
        if (found) return found;
    }

    // 2. Cek kata kunci jabatan umum, mis. "Pendamping Sekjen" -> "Sekretaris Jenderal"
    if (lower.includes('sekjen') || lower.includes('sekretaris jenderal')) {
        const found = stakeholders.find((s) => s.toLowerCase().includes('sekretaris jenderal') || s.toLowerCase().includes('kuntadi'));
        if (found) return found;
    }

    return '';
}

/**
 * Mencocokkan user yang sedang login ke daftar petugas riil yang dapat dipilih
 * (mencocokkan ID, email/username, maupun nama lengkap; mengecualikan akun operator tim).
 */
export function findLoggedInOfficer<T extends { id?: any; email?: string; name?: string }>(
    currentUser: { id?: any; email?: string; name?: string; role?: string } | null | undefined,
    officers: T[]
): T | null {
    if (!currentUser || !officers?.length || isTeamOperatorAccount(currentUser)) return null;
    const currentId = currentUser.id != null ? String(currentUser.id).trim() : '';
    const currentEmail = (currentUser.email || '').trim().toLowerCase();
    const currentName = (currentUser.name || '').trim().toLowerCase();

    return (
        officers.find((o) => currentId && o.id != null && String(o.id).trim() === currentId) ||
        officers.find((o) => currentEmail && (o.email || '').trim().toLowerCase() === currentEmail) ||
        officers.find((o) => currentName && (o.name || '').trim().toLowerCase() === currentName) ||
        null
    );
}

/**
 * Menempatkan petugas yang sedang login di urutan paling atas daftar agar langsung terlihat
 * sudah tercentang saat mengajukan perjalanan dinas.
 */
export function prioritizeLoggedInOfficer<T extends { id?: any }>(
    officers: T[],
    loggedInOfficer: T | null
): T[] {
    if (!loggedInOfficer) return officers;
    const targetId = String(loggedInOfficer.id ?? '');
    const rest = officers.filter((o) => String(o.id ?? '') !== targetId);
    return [loggedInOfficer, ...rest];
}

/**
 * Mengambil nama Pimpinan dari string stakeholder (bagian sebelum tanda kurung jabatan).
 * Contoh: "Dr. Cris Kuntadi, S.E., M.M. (Sekretaris Jenderal)" -> "Dr. Cris Kuntadi, S.E., M.M."
 */
export function extractPimpinanName(stakeholder: string | null | undefined): string {
    const raw = (stakeholder || '').trim();
    if (!raw || raw.toLowerCase() === 'tanpa pimpinan') return '';
    const idx = raw.indexOf('(');
    return (idx > 0 ? raw.slice(0, idx) : raw).trim();
}

function normalizePersonBaseName(name: string | null | undefined): string {
    return (name || '')
        .toLowerCase()
        .split(',')[0]
        .replace(/\b(prof|dr|drs|dra|ir|h|hj)\.?\s*/g, '')
        .replace(/\s+/g, ' ')
        .trim();
}

/**
 * Mencari akun pegawai Pimpinan riil di daftar users/officers berdasarkan label Pimpinan yang Didampingi.
 */
export function findPimpinanOfficer<T extends { id?: any; name?: string; role?: string; jabatan?: string }>(
    stakeholder: string | null | undefined,
    officers: T[]
): T | null {
    const targetName = extractPimpinanName(stakeholder);
    if (!targetName || !officers?.length) return null;

    const targetLower = targetName.toLowerCase();
    const targetBase = normalizePersonBaseName(targetName);

    // 1. Exact full-name match
    const exact = officers.find((o) => (o.name || '').trim().toLowerCase() === targetLower);
    if (exact) return exact;

    // 2. Match base name (prioritaskan yang role === 'pimpinan')
    const byBasePimpinan = officers.find(
        (o) =>
            (o.role || '').toLowerCase() === 'pimpinan' &&
            targetBase &&
            normalizePersonBaseName(o.name) === targetBase
    );
    if (byBasePimpinan) return byBasePimpinan;

    const byBaseAny = officers.find(
        (o) => targetBase && normalizePersonBaseName(o.name) === targetBase
    );
    if (byBaseAny) return byBaseAny;

    // 3. Substring fallback pada user ber-role pimpinan
    return (
        officers.find(
            (o) =>
                (o.role || '').toLowerCase() === 'pimpinan' &&
                targetBase &&
                (o.name || '').toLowerCase().includes(targetBase)
        ) || null
    );
}

/**
 * Menentukan apakah sebuah TravelRecord adalah milik Pimpinan (bukan Staf/Pendamping).
 */
export function isPimpinanRecord(record: {
    stakeholder?: string;
    employee?: { name?: string; role?: string; jabatan?: string; tingkatBiaya?: string } | null;
} | null | undefined): boolean {
    if (!record || !record.employee) return false;
    if ((record.employee.role || '').trim().toLowerCase() === 'pimpinan') return true;
    const stakeholderName = extractPimpinanName(record.stakeholder);
    if (!stakeholderName) return false;
    const empBase = normalizePersonBaseName(record.employee.name);
    const pimBase = normalizePersonBaseName(stakeholderName);
    return Boolean(empBase && pimBase && (empBase === pimBase || empBase.includes(pimBase) || pimBase.includes(empBase)));
}

/**
 * Memformat jumlah peserta perjalanan dinas agar Pimpinan tidak digabung ke jumlah Petugas/Pendamping.
 * Contoh: "1 Pimpinan & 3 Petugas", "1 Pimpinan", atau "2 Petugas".
 */
export function formatParticipantCount(records: Array<any> = []): string {
    const list = Array.isArray(records) ? records.filter(Boolean) : [];
    if (list.length === 0) return '0 Petugas';

    const pimpinanCount = list.filter((r) => isPimpinanRecord(r)).length;
    if (pimpinanCount > 0) {
        const staffCount = list.length - pimpinanCount;
        return staffCount > 0
            ? `${pimpinanCount} Pimpinan & ${staffCount} Petugas`
            : `${pimpinanCount} Pimpinan`;
    }

    const stakeholderName = extractPimpinanName(list[0]?.stakeholder);
    if (stakeholderName) {
        return `${list.length > 0 ? `1 Pimpinan & ${list.length} Petugas` : '1 Pimpinan'}`;
    }

    return `${list.length} Petugas`;
}

/**
 * Versi khusus Dalkot (officers dapat muncul di grup SPJ & Riil sehingga perlu dideduplikasi dulu).
 */
export function formatDalkotParticipantCount(
    officers: Array<{ id?: string; employeeId?: string; name?: string; position?: string }> = [],
    accompaniedOfficial?: string
): string {
    const uniqueMap = new Map<string, { id?: string; employeeId?: string; name?: string; position?: string }>();
    for (const o of Array.isArray(officers) ? officers : []) {
        if (!o) continue;
        const key = String(o.employeeId || o.name || o.id || '').trim().toLowerCase();
        if (!key) continue;
        if (!uniqueMap.has(key)) {
            uniqueMap.set(key, o);
        }
    }
    const list = Array.from(uniqueMap.values());
    if (list.length === 0) {
        return extractPimpinanName(accompaniedOfficial) ? '1 Pimpinan' : '0 Petugas';
    }

    const pimpinanCount = list.filter((o) =>
        isPimpinanRecord({
            stakeholder: accompaniedOfficial,
            employee: { name: o.name, jabatan: o.position }
        })
    ).length;

    if (pimpinanCount > 0) {
        const staffCount = list.length - pimpinanCount;
        return staffCount > 0
            ? `${pimpinanCount} Pimpinan & ${staffCount} Petugas`
            : `${pimpinanCount} Pimpinan`;
    }

    if (extractPimpinanName(accompaniedOfficial)) {
        return `1 Pimpinan & ${list.length} Petugas`;
    }

    return `${list.length} Petugas`;
}

export async function loadMasterData() {
    if (typeof window === 'undefined' || !localStorage.getItem('auth_token')) return;
    try {
        const [provinces, rates, pimpinanList] = await Promise.all([
            api.getProvinces().catch(() => []),
            api.getSBMRates().catch(() => []),
            api.getPimpinan().catch(() => [])
        ]);

        if (provinces && provinces.length > 0) {
            // Map backend Province to frontend format
            const mappedProvinces = provinces.map(p => {
                const rate = rates.find(r => r.province_id === p.id);
                const fallback = PROVINCES.find(fp => fp.name.toLowerCase() === (p.name || '').toLowerCase());
                return {
                    id: p.id,
                    name: toTitleCase(p.name),
                    luarKota: (rate && rate.outside_city_rate && rate.outside_city_rate.Valid) ? rate.outside_city_rate.Float64 : (fallback?.luarKota ?? 0),
                    dalamKota: (rate && rate.inside_city_rate && rate.inside_city_rate.Valid) ? rate.inside_city_rate.Float64 : (fallback?.dalamKota ?? 0),
                    diklat: (rate && rate.diklat_rate && rate.diklat_rate.Valid) ? rate.diklat_rate.Float64 : (fallback?.diklat ?? 0)
                };
            });
            provincesStore.set(mappedProvinces);
        }
        sbmRatesStore.set(rates || []);

        if (pimpinanList && pimpinanList.length > 0) {
            pimpinanStore.set(pimpinanList);
            const dynamicStakeholders = pimpinanList.map(p => `${p.nama} (${p.jabatan})`);
            stakeholdersStore.set(dynamicStakeholders);

            const dynamicMap: Record<string, string[]> = {};
            for (const p of pimpinanList) {
                const key = `${p.nama} (${p.jabatan})`;
                const names = p.pendampingNames && p.pendampingNames.length > 0
                    ? p.pendampingNames
                    : (p.pendampingList ? p.pendampingList.map(item => item.nama) : []);
                dynamicMap[key] = names;
                STAKEHOLDER_PENDAMPING_MAP[key] = names;
            }
            stakeholderPendampingMapStore.set(dynamicMap);
        }
    } catch (e: any) {
        if (e.message === 'Unauthorized') {
             // Silence unauthorized errors during initial load, auth store will handle redirect
             return;
        }
        console.warn("Could not fetch master data from API (backend might be starting), using defaults.", e.message);
    }
}

