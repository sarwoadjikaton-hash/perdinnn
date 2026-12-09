import { get, writable } from 'svelte/store';
import { api } from '$lib/shared/api';
import { settingsStore } from '$lib/shared/stores/settings';

export type LuarNegeriGolongan = 'A' | 'B' | 'C' | 'D';

export interface LuarNegeriCountryRate {
	no: number;
	region: string;
	country: string;
	unit: 'OH';
	rates: Record<LuarNegeriGolongan, number>; // in US$ per Orang Hari (OH)
}

export const LUAR_NEGERI_GOLONGAN_META: Record<
	LuarNegeriGolongan,
	{ label: string; desc: string }
> = {
	A: { label: 'Golongan A', desc: 'Menteri / Wakil Menteri / Eselon I (Sekjen, Dirjen, Irjen) / setara' },
	B: { label: 'Golongan B', desc: 'Eselon II (Karo, Direktur, Staf Ahli/Khusus) / PNS Gol. IV/c–IV/e' },
	C: { label: 'Golongan C', desc: 'PNS Gol. III/c–IV/b / PPPK Gol. XI–XIV / Eselon III' },
	D: { label: 'Golongan D', desc: 'PNS Gol. III/b ke bawah / PPPK Gol. I–X / Non-PNS / Pelaksana' }
};

export const SBM_LUAR_NEGERI_RATES: LuarNegeriCountryRate[] = [
	// AMERIKA UTARA
	{ no: 1, region: 'AMERIKA UTARA', country: 'Amerika Serikat', unit: 'OH', rates: { A: 659, B: 563, C: 505, D: 447 } },
	{ no: 2, region: 'AMERIKA UTARA', country: 'Kanada', unit: 'OH', rates: { A: 552, B: 467, C: 416, D: 365 } },

	// AMERIKA SELATAN
	{ no: 3, region: 'AMERIKA SELATAN', country: 'Argentina', unit: 'OH', rates: { A: 534, B: 402, C: 351, D: 349 } },
	{ no: 4, region: 'AMERIKA SELATAN', country: 'Venezuela', unit: 'OH', rates: { A: 557, B: 388, C: 344, D: 343 } },
	{ no: 5, region: 'AMERIKA SELATAN', country: 'Brasil', unit: 'OH', rates: { A: 436, B: 396, C: 378, D: 351 } },
	{ no: 6, region: 'AMERIKA SELATAN', country: 'Chili', unit: 'OH', rates: { A: 434, B: 370, C: 332, D: 294 } },
	{ no: 7, region: 'AMERIKA SELATAN', country: 'Kolombia', unit: 'OH', rates: { A: 466, B: 413, C: 405, D: 365 } },
	{ no: 8, region: 'AMERIKA SELATAN', country: 'Peru', unit: 'OH', rates: { A: 459, B: 352, C: 320, D: 280 } },
	{ no: 9, region: 'AMERIKA SELATAN', country: 'Suriname', unit: 'OH', rates: { A: 460, B: 375, C: 312, D: 288 } },
	{ no: 10, region: 'AMERIKA SELATAN', country: 'Ekuador', unit: 'OH', rates: { A: 416, B: 355, C: 319, D: 283 } },

	// AMERIKA TENGAH
	{ no: 11, region: 'AMERIKA TENGAH', country: 'Meksiko', unit: 'OH', rates: { A: 553, B: 468, C: 417, D: 366 } },
	{ no: 12, region: 'AMERIKA TENGAH', country: 'Kuba', unit: 'OH', rates: { A: 453, B: 385, C: 345, D: 305 } },
	{ no: 13, region: 'AMERIKA TENGAH', country: 'Panama', unit: 'OH', rates: { A: 418, B: 357, C: 320, D: 283 } },

	// EROPA BARAT
	{ no: 14, region: 'EROPA BARAT', country: 'Austria', unit: 'OH', rates: { A: 504, B: 453, C: 347, D: 317 } },
	{ no: 15, region: 'EROPA BARAT', country: 'Belgia', unit: 'OH', rates: { A: 538, B: 456, C: 406, D: 357 } },
	{ no: 16, region: 'EROPA BARAT', country: 'Perancis', unit: 'OH', rates: { A: 548, B: 464, C: 413, D: 381 } },
	{ no: 17, region: 'EROPA BARAT', country: 'Jerman', unit: 'OH', rates: { A: 485, B: 415, C: 368, D: 324 } },
	{ no: 18, region: 'EROPA BARAT', country: 'Belanda', unit: 'OH', rates: { A: 485, B: 416, C: 368, D: 324 } },
	{ no: 19, region: 'EROPA BARAT', country: 'Swiss', unit: 'OH', rates: { A: 636, B: 570, C: 444, D: 401 } },

	// EROPA UTARA
	{ no: 20, region: 'EROPA UTARA', country: 'Denmark', unit: 'OH', rates: { A: 569, B: 491, C: 428, D: 375 } },
	{ no: 21, region: 'EROPA UTARA', country: 'Finlandia', unit: 'OH', rates: { A: 521, B: 442, C: 394, D: 346 } },
	{ no: 22, region: 'EROPA UTARA', country: 'Norwegia', unit: 'OH', rates: { A: 621, B: 559, C: 389, D: 386 } },
	{ no: 23, region: 'EROPA UTARA', country: 'Swedia', unit: 'OH', rates: { A: 615, B: 519, C: 461, D: 403 } },
	{ no: 24, region: 'EROPA UTARA', country: 'Inggris', unit: 'OH', rates: { A: 792, B: 774, C: 583, D: 582 } },

	// EROPA SELATAN
	{ no: 25, region: 'EROPA SELATAN', country: 'Bosnia dan Herzegovina', unit: 'OH', rates: { A: 456, B: 420, C: 334, D: 333 } },
	{ no: 26, region: 'EROPA SELATAN', country: 'Kroasia', unit: 'OH', rates: { A: 555, B: 506, C: 406, D: 405 } },
	{ no: 27, region: 'EROPA SELATAN', country: 'Spanyol', unit: 'OH', rates: { A: 457, B: 413, C: 335, D: 296 } },
	{ no: 28, region: 'EROPA SELATAN', country: 'Yunani', unit: 'OH', rates: { A: 427, B: 379, C: 327, D: 289 } },
	{ no: 29, region: 'EROPA SELATAN', country: 'Italia', unit: 'OH', rates: { A: 702, B: 637, C: 446, D: 427 } },
	{ no: 30, region: 'EROPA SELATAN', country: 'Portugal', unit: 'OH', rates: { A: 462, B: 405, C: 333, D: 302 } },
	{ no: 31, region: 'EROPA SELATAN', country: 'Serbia', unit: 'OH', rates: { A: 417, B: 375, C: 326, D: 288 } },

	// EROPA TIMUR
	{ no: 32, region: 'EROPA TIMUR', country: 'Bulgaria', unit: 'OH', rates: { A: 406, B: 367, C: 320, D: 284 } },
	{ no: 33, region: 'EROPA TIMUR', country: 'Ceko', unit: 'OH', rates: { A: 618, B: 526, C: 447, D: 367 } },
	{ no: 34, region: 'EROPA TIMUR', country: 'Hongaria', unit: 'OH', rates: { A: 485, B: 438, C: 390, D: 345 } },
	{ no: 35, region: 'EROPA TIMUR', country: 'Polandia', unit: 'OH', rates: { A: 478, B: 415, C: 363, D: 320 } },
	{ no: 36, region: 'EROPA TIMUR', country: 'Rumania', unit: 'OH', rates: { A: 416, B: 381, C: 313, D: 277 } },
	{ no: 37, region: 'EROPA TIMUR', country: 'Rusia', unit: 'OH', rates: { A: 556, B: 512, C: 407, D: 406 } },
	{ no: 38, region: 'EROPA TIMUR', country: 'Slovakia', unit: 'OH', rates: { A: 437, B: 394, C: 341, D: 303 } },
	{ no: 39, region: 'EROPA TIMUR', country: 'Ukraina', unit: 'OH', rates: { A: 485, B: 436, C: 375, D: 331 } },

	// AFRIKA BARAT
	{ no: 40, region: 'AFRIKA BARAT', country: 'Nigeria', unit: 'OH', rates: { A: 468, B: 428, C: 405, D: 370 } },
	{ no: 41, region: 'AFRIKA BARAT', country: 'Senegal', unit: 'OH', rates: { A: 461, B: 393, C: 336, D: 311 } },
	{ no: 42, region: 'AFRIKA BARAT', country: 'Kamerun', unit: 'OH', rates: { A: 468, B: 428, C: 405, D: 370 } },

	// AFRIKA TIMUR
	{ no: 43, region: 'AFRIKA TIMUR', country: 'Etiopia', unit: 'OH', rates: { A: 420, B: 374, C: 330, D: 285 } },
	{ no: 44, region: 'AFRIKA TIMUR', country: 'Kenya', unit: 'OH', rates: { A: 457, B: 418, C: 344, D: 308 } },
	{ no: 45, region: 'AFRIKA TIMUR', country: 'Madagaskar', unit: 'OH', rates: { A: 543, B: 366, C: 330, D: 295 } },
	{ no: 46, region: 'AFRIKA TIMUR', country: 'Tanzania', unit: 'OH', rates: { A: 458, B: 386, C: 357, D: 303 } },
	{ no: 47, region: 'AFRIKA TIMUR', country: 'Zimbabwe', unit: 'OH', rates: { A: 430, B: 400, C: 330, D: 316 } },
	{ no: 48, region: 'AFRIKA TIMUR', country: 'Mozambik', unit: 'OH', rates: { A: 472, B: 436, C: 356, D: 319 } },

	// AFRIKA SELATAN
	{ no: 49, region: 'AFRIKA SELATAN', country: 'Namibia', unit: 'OH', rates: { A: 442, B: 376, C: 312, D: 269 } },
	{ no: 50, region: 'AFRIKA SELATAN', country: 'Afrika Selatan', unit: 'OH', rates: { A: 440, B: 400, C: 363, D: 317 } },

	// AFRIKA UTARA
	{ no: 51, region: 'AFRIKA UTARA', country: 'Aljazair', unit: 'OH', rates: { A: 394, B: 361, C: 319, D: 290 } },
	{ no: 52, region: 'AFRIKA UTARA', country: 'Mesir', unit: 'OH', rates: { A: 481, B: 426, C: 405, D: 361 } },
	{ no: 53, region: 'AFRIKA UTARA', country: 'Maroko', unit: 'OH', rates: { A: 442, B: 373, C: 320, D: 298 } },
	{ no: 54, region: 'AFRIKA UTARA', country: 'Tunisia', unit: 'OH', rates: { A: 413, B: 320, C: 283, D: 252 } },
	{ no: 55, region: 'AFRIKA UTARA', country: 'Sudan', unit: 'OH', rates: { A: 443, B: 408, C: 358, D: 280 } },
	{ no: 56, region: 'AFRIKA UTARA', country: 'Libya', unit: 'OH', rates: { A: 456, B: 393, C: 340, D: 320 } },

	// ASIA BARAT
	{ no: 57, region: 'ASIA BARAT', country: 'Azerbaijan', unit: 'OH', rates: { A: 498, B: 459, C: 365, D: 364 } },
	{ no: 58, region: 'ASIA BARAT', country: 'Bahrain', unit: 'OH', rates: { A: 483, B: 455, C: 330, D: 257 } },
	{ no: 59, region: 'ASIA BARAT', country: 'Irak', unit: 'OH', rates: { A: 461, B: 392, C: 351, D: 310 } },
	{ no: 60, region: 'ASIA BARAT', country: 'Yordania', unit: 'OH', rates: { A: 504, B: 428, C: 382, D: 336 } },
	{ no: 61, region: 'ASIA BARAT', country: 'Kuwait', unit: 'OH', rates: { A: 581, B: 491, C: 437, D: 383 } },
	{ no: 62, region: 'ASIA BARAT', country: 'Libanon', unit: 'OH', rates: { A: 457, B: 389, C: 348, D: 307 } },
	{ no: 63, region: 'ASIA BARAT', country: 'Qatar', unit: 'OH', rates: { A: 506, B: 448, C: 349, D: 290 } },
	{ no: 64, region: 'ASIA BARAT', country: 'Suriah', unit: 'OH', rates: { A: 358, B: 301, C: 272, D: 243 } },
	{ no: 65, region: 'ASIA BARAT', country: 'Turki', unit: 'OH', rates: { A: 456, B: 364, C: 311, D: 276 } },
	{ no: 66, region: 'ASIA BARAT', country: 'Uni Emirat Arab', unit: 'OH', rates: { A: 594, B: 502, C: 446, D: 391 } },
	{ no: 67, region: 'ASIA BARAT', country: 'Yaman', unit: 'OH', rates: { A: 353, B: 249, C: 226, D: 204 } },
	{ no: 68, region: 'ASIA BARAT', country: 'Saudi Arabia', unit: 'OH', rates: { A: 468, B: 398, C: 356, D: 314 } },
	{ no: 69, region: 'ASIA BARAT', country: 'Kesultanan Oman', unit: 'OH', rates: { A: 516, B: 437, C: 390, D: 343 } },

	// ASIA TIMUR
	{ no: 70, region: 'ASIA TIMUR', country: 'Republik Rakyat Tiongkok', unit: 'OH', rates: { A: 411, B: 351, C: 315, D: 279 } },
	{ no: 71, region: 'ASIA TIMUR', country: 'Hongkong', unit: 'OH', rates: { A: 601, B: 507, C: 451, D: 395 } },
	{ no: 72, region: 'ASIA TIMUR', country: 'Jepang', unit: 'OH', rates: { A: 519, B: 428, C: 382, D: 336 } },
	{ no: 73, region: 'ASIA TIMUR', country: 'Korea Selatan', unit: 'OH', rates: { A: 515, B: 467, C: 425, D: 421 } },
	{ no: 74, region: 'ASIA TIMUR', country: 'Korea Utara', unit: 'OH', rates: { A: 494, B: 321, C: 300, D: 278 } },

	// ASIA SELATAN
	{ no: 75, region: 'ASIA SELATAN', country: 'Afganistan', unit: 'OH', rates: { A: 585, B: 503, C: 283, D: 250 } },
	{ no: 76, region: 'ASIA SELATAN', country: 'Bangladesh', unit: 'OH', rates: { A: 390, B: 347, C: 287, D: 257 } },
	{ no: 77, region: 'ASIA SELATAN', country: 'India', unit: 'OH', rates: { A: 422, B: 329, C: 327, D: 325 } },
	{ no: 78, region: 'ASIA SELATAN', country: 'Pakistan', unit: 'OH', rates: { A: 480, B: 408, C: 305, D: 263 } },
	{ no: 79, region: 'ASIA SELATAN', country: 'Srilanka', unit: 'OH', rates: { A: 457, B: 362, C: 337, D: 280 } },
	{ no: 80, region: 'ASIA SELATAN', country: 'Iran', unit: 'OH', rates: { A: 421, B: 332, C: 299, D: 266 } },

	// ASIA TENGAH
	{ no: 81, region: 'ASIA TENGAH', country: 'Uzbekistan', unit: 'OH', rates: { A: 458, B: 395, C: 317, D: 282 } },
	{ no: 82, region: 'ASIA TENGAH', country: 'Kazakhstan', unit: 'OH', rates: { A: 456, B: 420, C: 334, D: 333 } },

	// ASIA TENGGARA
	{ no: 83, region: 'ASIA TENGGARA', country: 'Filipina', unit: 'OH', rates: { A: 450, B: 380, C: 287, D: 265 } },
	{ no: 84, region: 'ASIA TENGGARA', country: 'Singapura', unit: 'OH', rates: { A: 615, B: 519, C: 461, D: 403 } },
	{ no: 85, region: 'ASIA TENGGARA', country: 'Malaysia', unit: 'OH', rates: { A: 435, B: 347, C: 308, D: 268 } },
	{ no: 86, region: 'ASIA TENGGARA', country: 'Thailand', unit: 'OH', rates: { A: 420, B: 358, C: 318, D: 278 } },
	{ no: 87, region: 'ASIA TENGGARA', country: 'Myanmar', unit: 'OH', rates: { A: 382, B: 283, C: 273, D: 245 } },
	{ no: 88, region: 'ASIA TENGGARA', country: 'Laos', unit: 'OH', rates: { A: 380, B: 277, C: 251, D: 225 } },
	{ no: 89, region: 'ASIA TENGGARA', country: 'Vietnam', unit: 'OH', rates: { A: 407, B: 343, C: 297, D: 253 } },
	{ no: 90, region: 'ASIA TENGGARA', country: 'Brunei Darussalam', unit: 'OH', rates: { A: 374, B: 278, C: 252, D: 226 } },
	{ no: 91, region: 'ASIA TENGGARA', country: 'Kamboja', unit: 'OH', rates: { A: 347, B: 282, C: 277, D: 250 } },
	{ no: 92, region: 'ASIA TENGGARA', country: 'Timor Leste', unit: 'OH', rates: { A: 392, B: 354, C: 236, D: 212 } },

	// ASIA PASIFIK
	{ no: 93, region: 'ASIA PASIFIK', country: 'Australia', unit: 'OH', rates: { A: 636, B: 585, C: 424, D: 393 } },
	{ no: 94, region: 'ASIA PASIFIK', country: 'Selandia Baru', unit: 'OH', rates: { A: 545, B: 461, C: 411, D: 361 } },
	{ no: 95, region: 'ASIA PASIFIK', country: 'Kaledonia Baru', unit: 'OH', rates: { A: 445, B: 400, C: 368, D: 280 } },
	{ no: 96, region: 'ASIA PASIFIK', country: 'Papua Nugini', unit: 'OH', rates: { A: 520, B: 476, C: 429, D: 376 } },
	{ no: 97, region: 'ASIA PASIFIK', country: 'Fiji', unit: 'OH', rates: { A: 427, B: 365, C: 327, D: 289 } }
];

export const SBM_LUAR_NEGERI_REGIONS: { region: string; items: LuarNegeriCountryRate[] }[] = (() => {
	const map = new Map<string, LuarNegeriCountryRate[]>();
	for (const item of SBM_LUAR_NEGERI_RATES) {
		const list = map.get(item.region) || [];
		list.push(item);
		map.set(item.region, list);
	}
	return Array.from(map.entries()).map(([region, items]) => ({ region, items }));
})();

export function findLuarNegeriRate(countryName: string): LuarNegeriCountryRate | null {
	const target = (countryName || '').trim().toLowerCase();
	if (!target) return null;
	const exact = SBM_LUAR_NEGERI_RATES.find((c) => c.country.toLowerCase() === target);
	if (exact) return exact;
	return SBM_LUAR_NEGERI_RATES.find((c) => c.country.toLowerCase().includes(target)) || null;
}

export const DEFAULT_USD_TO_IDR_RATE = 18417;
export const DEFAULT_USD_RATE_SOURCE = 'Acuan BI JISDOR';

const LIVE_KURS_CACHE_KEY = 'siperdin_live_usd_idr_v1';
const LIVE_KURS_TTL_MS = 15 * 60 * 1000; // 15 menit

export interface UsdExchangeRateResult {
	rate: number;
	source: string;
	isLive: boolean;
	mode: 'auto' | 'manual';
	updatedAt?: string;
	updatedBy?: string;
}

export const usdExchangeRateStore = writable<UsdExchangeRateResult>({
	rate: DEFAULT_USD_TO_IDR_RATE,
	source: DEFAULT_USD_RATE_SOURCE,
	isLive: false,
	mode: 'auto',
	updatedAt: '',
	updatedBy: ''
});

/**
 * Mengembalikan kurs USD -> IDR aktif (prioritas: store terkini -> manual override -> fallback default).
 */
export function getEffectiveUsdToIdrRate(): number {
	const current = get(usdExchangeRateStore);
	if (current && typeof current.rate === 'number' && current.rate >= 5000 && current.rate <= 100000) {
		return current.rate;
	}
	const st = get(settingsStore);
	if (st?.usd_to_idr_mode === 'manual') {
		const manualRate = Math.round(Number(st.usd_to_idr_rate || 0));
		if (manualRate >= 5000 && manualRate <= 100000) {
			return manualRate;
		}
	}
	return DEFAULT_USD_TO_IDR_RATE;
}

export function clearLiveKursCache() {
	if (typeof window === 'undefined') return;
	try {
		sessionStorage.removeItem(LIVE_KURS_CACHE_KEY);
	} catch {
		// abaikan
	}
}

/**
 * Mengambil kurs USD -> IDR aktif:
 * 1) Cek apakah Admin / Tim Keuangan menetapkan mode 'manual' di pengaturan sistem.
 * 2) Jika mode 'auto', ambil kurs live dari provider kurs (dengan cache 15 menit) atau fallback aman.
 */
export async function fetchCurrentUsdToIdrRate(options?: {
	forceRefresh?: boolean;
	skipSettings?: boolean;
}): Promise<UsdExchangeRateResult> {
	if (!options?.skipSettings && typeof window !== 'undefined' && localStorage.getItem('auth_token')) {
		try {
			const data = await api.getSettings();
			if (data && typeof data === 'object') {
				const mode: 'auto' | 'manual' = data.usd_to_idr_mode === 'manual' ? 'manual' : 'auto';
				const storedRate = data.usd_to_idr_rate ? String(data.usd_to_idr_rate) : '';
				const updatedAt = data.usd_to_idr_updated_at || '';
				const updatedBy = data.usd_to_idr_updated_by || '';

				settingsStore.update((prev) => ({
					...prev,
					ppk_name: data.ppk_name ?? prev.ppk_name,
					ppk_nip: data.ppk_nip ?? prev.ppk_nip,
					bendahara_name: data.bendahara_name ?? prev.bendahara_name,
					bendahara_nip: data.bendahara_nip ?? prev.bendahara_nip,
					pembayar_name: data.pembayar_name ?? prev.pembayar_name,
					pembayar_nip: data.pembayar_nip ?? prev.pembayar_nip,
					dalkot_akun: data.dalkot_akun ?? prev.dalkot_akun,
					usd_to_idr_mode: mode,
					usd_to_idr_rate: storedRate,
					usd_to_idr_updated_at: updatedAt,
					usd_to_idr_updated_by: updatedBy,
					isLoaded: true
				}));

				const parsedManual = Math.round(Number(storedRate || 0));
				if (mode === 'manual' && parsedManual >= 5000 && parsedManual <= 100000) {
					const manualRes: UsdExchangeRateResult = {
						rate: parsedManual,
						source: 'Kurs Manual (Admin / Tim Keuangan)',
						isLive: false,
						mode: 'manual',
						updatedAt,
						updatedBy
					};
					usdExchangeRateStore.set(manualRes);
					return manualRes;
				}
			}
		} catch {
			// Abaikan kegagalan mengambil settings; lanjutkan ke kurs otomatis
		}
	}

	if (!options?.forceRefresh && typeof window !== 'undefined') {
		try {
			const cachedRaw = sessionStorage.getItem(LIVE_KURS_CACHE_KEY);
			if (cachedRaw) {
				const cached = JSON.parse(cachedRaw);
				if (
					cached &&
					typeof cached.rate === 'number' &&
					cached.rate >= 5000 &&
					cached.rate <= 100000 &&
					Date.now() - Number(cached.ts || 0) < LIVE_KURS_TTL_MS
				) {
					const cachedRes: UsdExchangeRateResult = {
						rate: cached.rate,
						source: cached.source || 'Kurs Otomatis (ExchangeRate-API)',
						isLive: Boolean(cached.isLive),
						mode: 'auto',
						updatedAt: cached.updatedAt || ''
					};
					if (!options?.skipSettings) {
						usdExchangeRateStore.set(cachedRes);
					}
					return cachedRes;
				}
			}
		} catch {
			// Abaikan cache korup
		}
	}

	const endpoints = [
		{
			url: 'https://open.er-api.com/v6/latest/USD',
			parse: (data: any) => Number(data?.rates?.IDR || 0),
			source: 'Kurs Otomatis (ExchangeRate-API)'
		},
		{
			url: 'https://cdn.jsdelivr.net/npm/@fawazahmed0/currency-api@latest/v1/currencies/usd.json',
			parse: (data: any) => Number(data?.usd?.idr || 0),
			source: 'Kurs Otomatis (Currency-API)'
		},
		{
			url: 'https://api.frankfurter.app/latest?from=USD&to=IDR',
			parse: (data: any) => Number(data?.rates?.IDR || 0),
			source: 'Kurs Otomatis (Frankfurter / ECB)'
		}
	];

	for (const ep of endpoints) {
		const controller = new AbortController();
		const timer = setTimeout(() => controller.abort(), 3500);
		try {
			const res = await fetch(ep.url, { signal: controller.signal });
			clearTimeout(timer);
			if (!res.ok) continue;
			const data = await res.json();
			const parsed = Math.round(ep.parse(data));
			if (parsed >= 5000 && parsed <= 100000) {
				const updatedAt = new Date().toISOString();
				const result: UsdExchangeRateResult = {
					rate: parsed,
					source: ep.source,
					isLive: true,
					mode: 'auto',
					updatedAt
				};
				if (typeof window !== 'undefined') {
					try {
						sessionStorage.setItem(
							LIVE_KURS_CACHE_KEY,
							JSON.stringify({ ...result, ts: Date.now() })
						);
					} catch {
						// ignore storage quota errors
					}
				}
				if (!options?.skipSettings) {
					usdExchangeRateStore.set(result);
				}
				return result;
			}
		} catch {
			clearTimeout(timer);
		}
	}

	const fallbackRes: UsdExchangeRateResult = {
		rate: DEFAULT_USD_TO_IDR_RATE,
		source: DEFAULT_USD_RATE_SOURCE,
		isLive: false,
		mode: 'auto'
	};
	if (!options?.skipSettings) {
		usdExchangeRateStore.set(fallbackRes);
	}
	return fallbackRes;
}

/**
 * Mengambil kurs USD -> IDR live dari internet tanpa menimpa mode/store aktif (untuk pratinjau editor).
 */
export async function fetchLiveUsdToIdrOnly(): Promise<UsdExchangeRateResult> {
	return fetchCurrentUsdToIdrRate({ forceRefresh: true, skipSettings: true });
}

/**
 * Menyimpan mode & nilai kurs USD -> IDR ke pengaturan sistem (khusus Admin / Tim Keuangan).
 */
export async function saveUsdToIdrSettings(params: {
	mode: 'auto' | 'manual';
	rate?: number;
	updatedBy?: string;
}): Promise<UsdExchangeRateResult> {
	const cleanRate = Math.round(Number(params.rate || 0));
	if (params.mode === 'manual' && (cleanRate < 5000 || cleanRate > 100000)) {
		throw new Error('Nominal kurs manual harus berada di antara Rp 5.000 hingga Rp 100.000 per US$.');
	}

	const nowIso = new Date().toISOString();
	const rateStr = params.mode === 'manual' ? String(cleanRate) : '';
	const updatedBy = params.updatedBy || '';

	await api.updateSettings({
		usd_to_idr_mode: params.mode,
		usd_to_idr_rate: rateStr,
		usd_to_idr_updated_at: nowIso,
		usd_to_idr_updated_by: updatedBy
	});

	clearLiveKursCache();

	settingsStore.update((prev) => ({
		...prev,
		usd_to_idr_mode: params.mode,
		usd_to_idr_rate: rateStr,
		usd_to_idr_updated_at: nowIso,
		usd_to_idr_updated_by: updatedBy,
		isLoaded: true
	}));

	if (params.mode === 'manual') {
		const manualRes: UsdExchangeRateResult = {
			rate: cleanRate,
			source: 'Kurs Manual (Admin / Tim Keuangan)',
			isLive: false,
			mode: 'manual',
			updatedAt: nowIso,
			updatedBy
		};
		usdExchangeRateStore.set(manualRes);
		return manualRes;
	}

	const liveRes = await fetchCurrentUsdToIdrRate({ forceRefresh: true, skipSettings: true });
	usdExchangeRateStore.set(liveRes);
	return liveRes;
}

/**
 * Menentukan golongan SBM Uang Harian Luar Negeri (A/B/C/D) secara otomatis
 * mengacu PMK 164/PMK.05/2015 jo. PMK 227/PMK.05/2016 berdasarkan profil pegawai
 * di Manajemen Pengguna (tingkatBiaya, jabatan, golongan, role).
 */
export function inferLuarNegeriGolongan(user: {
	tingkatBiaya?: string;
	golongan?: string;
	jabatan?: string;
	role?: string;
} | null | undefined): LuarNegeriGolongan {
	if (!user) return 'D';

	const tb = (user.tingkatBiaya || '').trim().toUpperCase();
	const jab = (user.jabatan || '').trim().toLowerCase();
	const gol = (user.golongan || '').trim().toUpperCase().replace(/\s+/g, '');

	// Golongan A: Menteri / Wakil Menteri / Pejabat Eselon I (Sekjen, Dirjen, Irjen) / tingkatBiaya A
	// Gunakan pencocokan awalan jabatan (startsWith) agar jabatan seperti
	// "Kasubag TU Sekjen...", "OB Sekjen", atau "Driver Sekjen" tidak keliru masuk Gol. A.
	if (
		tb === 'A' ||
		jab === 'menteri' ||
		jab.startsWith('menteri ') ||
		jab.startsWith('wakil menteri') ||
		jab === 'sekretaris jenderal' ||
		jab.startsWith('sekretaris jenderal ') ||
		jab === 'sekjen' ||
		jab.startsWith('direktur jenderal') ||
		jab.startsWith('inspektur jenderal') ||
		jab.startsWith('kepala badan') ||
		/^eselon\s*i(\b|\.)/.test(jab)
	) {
		return 'A';
	}

	// Golongan B: Pejabat Eselon II (Kepala Biro, Direktur, Staf Ahli/Khusus) / PNS Gol. IV/c–IV/e / tingkatBiaya B
	if (
		tb === 'B' ||
		jab.startsWith('staf ahli') ||
		jab.startsWith('staf khusus') ||
		jab.startsWith('kepala biro') ||
		jab.startsWith('direktur') ||
		jab.startsWith('inspektur') ||
		jab.startsWith('sekretaris ditjen') ||
		/^eselon\s*ii(\b|\.)/.test(jab) ||
		gol === 'IV/C' ||
		gol === 'IV/D' ||
		gol === 'IV/E' ||
		gol === 'IVC' ||
		gol === 'IVD' ||
		gol === 'IVE' ||
		gol === 'XV' ||
		gol === 'XVI' ||
		gol === 'XVII' ||
		user.role === 'pimpinan'
	) {
		return 'B';
	}

	// Eksplisit tingkatBiaya D
	if (tb === 'D') {
		return 'D';
	}

	// Golongan C: PNS Gol. III/c s.d. IV/b / PPPK Gol. XI–XIV / Eselon III (Kepala Bagian)
	if (
		gol === 'IV/A' ||
		gol === 'IV/B' ||
		gol === 'IVA' ||
		gol === 'IVB' ||
		gol === 'III/C' ||
		gol === 'III/D' ||
		gol === 'IIIC' ||
		gol === 'IIID' ||
		gol === 'XI' ||
		gol === 'XII' ||
		gol === 'XIII' ||
		gol === 'XIV' ||
		jab.startsWith('kepala bagian') ||
		jab.startsWith('kabag') ||
		/^eselon\s*iii(\b|\.)/.test(jab)
	) {
		return 'C';
	}

	// Golongan D: PNS Gol. III/b ke bawah (III/b, III/a, II/*, I/*), PPPK Gol. I–X, Non-PNS / Pelaksana
	return 'D';
}
