// Geographic coordinates [lat, lon] for Indonesian provinces, major cities, Jabodetabek, and international countries.
// Origin hub: Kementerian Ketenagakerjaan RI, Jl. Jend. Gatot Subroto Kav. 51, Jakarta Selatan.

export const JAKARTA_ORIGIN: [number, number] = [-6.2349, 106.8266];

const INDONESIA_COORDS: Record<string, [number, number]> = {
    // Jabodetabek / Dalam Kota
    'dki jakarta': [-6.2088, 106.8456],
    'jakarta': [-6.2088, 106.8456],
    'jakarta pusat': [-6.1862, 106.8341],
    'jakarta selatan': [-6.2615, 106.8106],
    'jakarta utara': [-6.1384, 106.8639],
    'jakarta barat': [-6.1674, 106.7637],
    'jakarta timur': [-6.225, 106.9004],
    'kepulauan seribu': [-5.6122, 106.565],
    'bogor': [-6.5971, 106.806],
    'depok': [-6.4025, 106.7942],
    'tangerang': [-6.1783, 106.6319],
    'tangerang selatan': [-6.2886, 106.7179],
    'bekasi': [-6.2383, 106.9756],

    // 38 Provinces of Indonesia
    'aceh': [5.5483, 95.3238],
    'banda aceh': [5.5483, 95.3238],
    'sumatera utara': [3.5952, 98.6722],
    'medan': [3.5952, 98.6722],
    'sumatera barat': [-0.9471, 100.4172],
    'padang': [-0.9471, 100.4172],
    'riau': [0.5071, 101.4478],
    'pekanbaru': [0.5071, 101.4478],
    'kepulauan riau': [1.0456, 104.0305],
    'batam': [1.0456, 104.0305],
    'tanjungpinang': [0.9188, 104.4554],
    'jambi': [-1.6101, 103.6131],
    'sumatera selatan': [-2.9761, 104.7754],
    'palembang': [-2.9761, 104.7754],
    'kepulauan bangka belitung': [-2.1316, 106.1169],
    'bangka belitung': [-2.1316, 106.1169],
    'pangkalpinang': [-2.1316, 106.1169],
    'bengkulu': [-3.7928, 102.2608],
    'lampung': [-5.4292, 105.261],
    'bandar lampung': [-5.4292, 105.261],
    'banten': [-6.12, 106.1503],
    'serang': [-6.12, 106.1503],
    'cilegon': [-6.0025, 106.0111],
    'jawa barat': [-6.9175, 107.6191],
    'bandung': [-6.9175, 107.6191],
    'cirebon': [-6.732, 108.5523],
    'tasikmalaya': [-7.3274, 108.2207],
    'karawang': [-6.3227, 107.3376],
    'purwakarta': [-6.5569, 107.4433],
    'jawa tengah': [-6.9667, 110.4167],
    'semarang': [-6.9667, 110.4167],
    'solo': [-7.5755, 110.8243],
    'surakarta': [-7.5755, 110.8243],
    'magelang': [-7.4797, 110.2177],
    'purwokerto': [-7.4243, 109.2302],
    'tegal': [-6.8797, 109.1256],
    'cilacap': [-7.7279, 109.0059],
    'di yogyakarta': [-7.7956, 110.3695],
    'd.i. yogyakarta': [-7.7956, 110.3695],
    'yogyakarta': [-7.7956, 110.3695],
    'sleman': [-7.7156, 110.3556],
    'bantul': [-7.8897, 110.3289],
    'jawa timur': [-7.2575, 112.7521],
    'surabaya': [-7.2575, 112.7521],
    'malang': [-7.9666, 112.6326],
    'sidoarjo': [-7.4478, 112.7183],
    'banyuwangi': [-8.2192, 114.3691],
    'kediri': [-7.848, 112.0178],
    'madiun': [-7.6298, 111.5239],
    'gresik': [-7.1566, 112.6555],
    'bali': [-8.6705, 115.2126],
    'denpasar': [-8.6705, 115.2126],
    'badung': [-8.5819, 115.1771],
    'nusa tenggara barat': [-8.5833, 116.1167],
    'mataram': [-8.5833, 116.1167],
    'lombok': [-8.65, 116.3249],
    'nusa tenggara timur': [-10.1772, 123.607],
    'kupang': [-10.1772, 123.607],
    'labuan bajo': [-8.4964, 119.8877],
    'kalimantan barat': [-0.0263, 109.3425],
    'pontianak': [-0.0263, 109.3425],
    'kalimantan tengah': [-2.2136, 113.9108],
    'palangkaraya': [-2.2136, 113.9108],
    'palangka raya': [-2.2136, 113.9108],
    'kalimantan selatan': [-3.3194, 114.5908],
    'banjarmasin': [-3.3194, 114.5908],
    'banjarbaru': [-3.4408, 114.8318],
    'kalimantan timur': [-0.5022, 117.1536],
    'samarinda': [-0.5022, 117.1536],
    'balikpapan': [-1.2379, 116.8529],
    'ikn': [-0.973, 116.709],
    'nusantara': [-0.973, 116.709],
    'kalimantan utara': [2.8375, 117.3653],
    'tarakan': [3.3274, 117.5785],
    'tanjung selor': [2.8375, 117.3653],
    'sulawesi utara': [1.4748, 124.8421],
    'manado': [1.4748, 124.8421],
    'gorontalo': [0.5435, 123.0568],
    'sulawesi tengah': [-0.8917, 119.8707],
    'palu': [-0.8917, 119.8707],
    'sulawesi barat': [-2.6748, 118.8885],
    'mamuju': [-2.6748, 118.8885],
    'sulawesi selatan': [-5.1477, 119.4327],
    'makassar': [-5.1477, 119.4327],
    'sulawesi tenggara': [-3.9985, 122.5129],
    'kendari': [-3.9985, 122.5129],
    'maluku': [-3.6954, 128.1814],
    'ambon': [-3.6954, 128.1814],
    'maluku utara': [0.7893, 127.3878],
    'ternate': [0.7893, 127.3878],
    'sofifi': [0.7373, 127.5588],
    'papua': [-2.5916, 140.669],
    'jayapura': [-2.5916, 140.669],
    'papua barat': [-0.8615, 134.062],
    'manokwari': [-0.8615, 134.062],
    'papua barat daya': [-0.8762, 131.2558],
    'sorong': [-0.8762, 131.2558],
    'papua selatan': [-8.4932, 140.4018],
    'merauke': [-8.4932, 140.4018],
    'papua tengah': [-3.3667, 135.5],
    'nabire': [-3.3667, 135.5],
    'timika': [-4.5468, 136.8834],
    'papua pegunungan': [-4.0833, 138.95],
    'wamena': [-4.0833, 138.95]
};

const WORLD_COORDS: Record<string, [number, number]> = {
    'singapura': [1.3521, 103.8198],
    'singapore': [1.3521, 103.8198],
    'malaysia': [3.139, 101.6869],
    'kuala lumpur': [3.139, 101.6869],
    'thailand': [13.7563, 100.5018],
    'bangkok': [13.7563, 100.5018],
    'vietnam': [21.0285, 105.8542],
    'hanoi': [21.0285, 105.8542],
    'filipina': [14.5995, 120.9842],
    'manila': [14.5995, 120.9842],
    'brunei': [4.9031, 114.9398],
    'brunei darussalam': [4.9031, 114.9398],
    'kamboja': [11.5564, 104.9282],
    'laos': [17.9757, 102.6331],
    'myanmar': [16.8409, 96.1735],
    'timor leste': [-8.5569, 125.5603],
    'jepang': [35.6762, 139.6503],
    'japan': [35.6762, 139.6503],
    'tokyo': [35.6762, 139.6503],
    'osaka': [34.6937, 135.5023],
    'korea selatan': [37.5665, 126.978],
    'seoul': [37.5665, 126.978],
    'tiongkok': [39.9042, 116.4074],
    'china': [39.9042, 116.4074],
    'beijing': [39.9042, 116.4074],
    'shanghai': [31.2304, 121.4737],
    'hong kong': [22.3193, 114.1694],
    'taiwan': [25.033, 121.5654],
    'taipei': [25.033, 121.5654],
    'india': [28.6139, 77.209],
    'australia': [-33.8688, 151.2093],
    'sydney': [-33.8688, 151.2093],
    'canberra': [-35.2809, 149.13],
    'melbourne': [-37.8136, 144.9631],
    'selandia baru': [-41.2865, 174.7762],
    'new zealand': [-41.2865, 174.7762],
    'swiss': [46.2044, 6.1432],
    'switzerland': [46.2044, 6.1432],
    'jenewa': [46.2044, 6.1432],
    'geneva': [46.2044, 6.1432],
    'belanda': [52.3676, 4.9041],
    'netherlands': [52.3676, 4.9041],
    'amsterdam': [52.3676, 4.9041],
    'jerman': [52.52, 13.405],
    'germany': [52.52, 13.405],
    'berlin': [52.52, 13.405],
    'inggris': [51.5072, -0.1276],
    'united kingdom': [51.5072, -0.1276],
    'london': [51.5072, -0.1276],
    'prancis': [48.8566, 2.3522],
    'france': [48.8566, 2.3522],
    'paris': [48.8566, 2.3522],
    'italia': [41.9028, 12.4964],
    'italy': [41.9028, 12.4964],
    'roma': [41.9028, 12.4964],
    'spanyol': [40.4168, -3.7038],
    'belgia': [50.8503, 4.3517],
    'brussels': [50.8503, 4.3517],
    'austria': [48.2082, 16.3738],
    'wina': [48.2082, 16.3738],
    'swedia': [59.3293, 18.0686],
    'norwegia': [59.9139, 10.7522],
    'denmark': [55.6761, 12.5683],
    'polandia': [52.2297, 21.0122],
    'turki': [39.9334, 32.8597],
    'istanbul': [41.0082, 28.9784],
    'rusia': [55.7558, 37.6173],
    'arab saudi': [24.7136, 46.6753],
    'riyadh': [24.7136, 46.6753],
    'jeddah': [21.4858, 39.1925],
    'uni emirat arab': [24.4539, 54.3773],
    'dubai': [25.2048, 55.2708],
    'abu dhabi': [24.4539, 54.3773],
    'qatar': [25.2854, 51.531],
    'doha': [25.2854, 51.531],
    'kuwait': [29.3759, 47.9774],
    'oman': [23.588, 58.3829],
    'bahrain': [26.0667, 50.5577],
    'yordania': [31.9454, 35.9284],
    'mesir': [30.0444, 31.2357],
    'kairo': [30.0444, 31.2357],
    'maroko': [34.0209, -6.8416],
    'afrika selatan': [-25.7479, 28.2293],
    'amerika serikat': [38.9072, -77.0369],
    'united states': [38.9072, -77.0369],
    'usa': [38.9072, -77.0369],
    'new york': [40.7128, -74.006],
    'washington': [38.9072, -77.0369],
    'kanada': [45.4215, -75.6972],
    'canada': [45.4215, -75.6972],
    'meksiko': [19.4326, -99.1332],
    'brasil': [-15.8267, -47.9218],
    'brazil': [-15.8267, -47.9218],
    'argentina': [-34.6037, -58.3816],
    'chili': [-33.4489, -70.6693]
};

function normalizeGeoKey(raw: string): string {
    return String(raw || '')
        .toLowerCase()
        .replace(/^(kota|kab\.?|kabupaten|prov\.?|provinsi)\s+/g, '')
        .replace(/[.,()]/g, ' ')
        .replace(/\s+/g, ' ')
        .trim();
}

export function resolveGeoCoordinate(
    locationText: string,
    provinceText: string,
    travelKind: 'luar_kota' | 'luar_negeri' | 'dalkot'
): [number, number] {
    const candidates = [
        normalizeGeoKey(locationText),
        normalizeGeoKey(provinceText),
        ...String(locationText || '')
            .split(/[,/–-]/)
            .map(normalizeGeoKey),
        ...String(provinceText || '')
            .split(/[,/–-]/)
            .map(normalizeGeoKey)
    ].filter(Boolean);

    const primaryTable = travelKind === 'luar_negeri' ? WORLD_COORDS : INDONESIA_COORDS;
    const secondaryTable = travelKind === 'luar_negeri' ? INDONESIA_COORDS : WORLD_COORDS;

    // 1. Exact key match
    for (const c of candidates) {
        if (primaryTable[c]) return primaryTable[c];
    }
    // 2. Partial substring match
    for (const c of candidates) {
        for (const [k, coords] of Object.entries(primaryTable)) {
            if (c.includes(k) || k.includes(c)) return coords;
        }
    }
    // 3. Fallback table match
    for (const c of candidates) {
        if (secondaryTable[c]) return secondaryTable[c];
        for (const [k, coords] of Object.entries(secondaryTable)) {
            if (c.includes(k) || k.includes(c)) return coords;
        }
    }

    // Safe deterministic fallback near Jakarta (for Indonesia) or Singapore (for LN)
    return travelKind === 'luar_negeri' ? [1.3521, 103.8198] : JAKARTA_ORIGIN;
}

// Exact Web Mercator projections matching our static map images:
// - /map-indonesia.jpg (1600x700): Z=6, x=[48.2..57.8], y=[30.3..34.5]
// - /map-world.jpg     (1600x860): Z=3, x=[0.0..8.0],   y=[1.35..5.65]

function latLonToMercatorTile(lat: number, lon: number, zoom: number): { tx: number; ty: number } {
    const n = Math.pow(2, zoom);
    const clampedLat = Math.max(-85.0511, Math.min(85.0511, lat));
    const latRad = (clampedLat * Math.PI) / 180;
    const tx = ((lon + 180) / 360) * n;
    const ty = ((1 - Math.log(Math.tan(latRad) + 1 / Math.cos(latRad)) / Math.PI) / 2) * n;
    return { tx, ty };
}

export function projectIndonesiaPercent(lat: number, lon: number): { xPct: number; yPct: number } {
    const { tx, ty } = latLonToMercatorTile(lat, lon, 6);
    const xPct = ((tx - 48.2) / (57.8 - 48.2)) * 100;
    const yPct = ((ty - 30.3) / (34.5 - 30.3)) * 100;
    return {
        xPct: Math.max(2, Math.min(98, xPct)),
        yPct: Math.max(4, Math.min(96, yPct))
    };
}

export function projectWorldPercent(lat: number, lon: number): { xPct: number; yPct: number } {
    const { tx, ty } = latLonToMercatorTile(lat, lon, 3);
    const xPct = ((tx - 0.0) / (8.0 - 0.0)) * 100;
    const yPct = ((ty - 1.35) / (5.65 - 1.35)) * 100;
    return {
        xPct: Math.max(2, Math.min(98, xPct)),
        yPct: Math.max(4, Math.min(96, yPct))
    };
}
