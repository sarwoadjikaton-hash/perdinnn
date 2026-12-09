import { type ClassValue, clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';

export function cn(...inputs: ClassValue[]) {
	return twMerge(clsx(inputs));
}

// [ANTI-OOM & SOTA 60FPS]: Blob Virtualization Engine untuk mendinginkan Main Thread DOM dari lag rendering Base64
const blobUrlCache = new Map<string, string>();
export function getBlobUrl(fileOrBase64: any): string {
    if (!fileOrBase64) return '';
    if (typeof fileOrBase64 === 'object' && fileOrBase64.path) {
        return '/uploads/' + fileOrBase64.path.replace(/^\/?uploads\//, '');
    }
    const dataStr = typeof fileOrBase64 === 'string' ? fileOrBase64 : fileOrBase64.data;
    if (!dataStr) return '';
    if (!dataStr.startsWith('data:') || dataStr.length < 500) return dataStr;
    
    if (blobUrlCache.has(dataStr)) return blobUrlCache.get(dataStr)!;
    
    try {
        const parts = dataStr.split(',');
        const mime = parts[0].match(/:(.*?);/)[1];
        const bstr = atob(parts[1]);
        let n = bstr.length;
        const u8arr = new Uint8Array(n);
        while (n--) u8arr[n] = bstr.charCodeAt(n);
        
        const blob = new Blob([u8arr], { type: mime });
        const url = URL.createObjectURL(blob);
        blobUrlCache.set(dataStr, url);
        return url;
    } catch(e) {
        return dataStr;
    }
}

// [ANTI-VRAM EXHAUSTION]: Client-Side Canvas Thumbnail Engine (Downsampling to 250px)
export async function generateThumbnailUrl(fileOrBase64: any): Promise<string> {
    const fullUrl = getBlobUrl(fileOrBase64);
    if (!fullUrl) return '';
    
    const type = typeof fileOrBase64 === 'object' ? (fileOrBase64.type || fileOrBase64.name || '') : '';
    if (type && !type.toLowerCase().match(/image|jpg|jpeg|png/i)) {
         return fullUrl;
    }

    try {
        const response = await fetch(fullUrl);
        const blob = await response.blob();
        
        // SOTA: Off-main-thread decoding (Zero UI Blocking)
        if (typeof createImageBitmap !== 'undefined') {
            const bitmap = await createImageBitmap(blob);
            const MAX_SIZE = 250;
            let width = bitmap.width;
            let height = bitmap.height;
            
            if (width <= MAX_SIZE && height <= MAX_SIZE) {
                bitmap.close();
                return fullUrl;
            }

            if (width > height) {
                height = Math.round(height * (MAX_SIZE / width));
                width = MAX_SIZE;
            } else {
                width = Math.round(width * (MAX_SIZE / height));
                height = MAX_SIZE;
            }

            const canvas = document.createElement('canvas');
            canvas.width = Math.max(1, width);
            canvas.height = Math.max(1, height);
            const ctx = canvas.getContext('2d');
            
            if (ctx) {
                ctx.drawImage(bitmap, 0, 0, width, height);
                bitmap.close(); // Instantly free the massive 48MB VRAM texture!
                
                return new Promise((resolve) => {
                    canvas.toBlob((thumbBlob) => {
                        if (thumbBlob) resolve(URL.createObjectURL(thumbBlob));
                        else resolve(fullUrl);
                    }, 'image/jpeg', 0.6);
                });
            }
        }
    } catch (e) {
        // Fallback silently if fetch or decode fails
    }
    
    return fullUrl;
}

export function getInitials(name: string) {
    if (!name) return '';
    const parts = name.split(' ').filter(Boolean);
    if (parts.length === 0) return '';
    if (parts.length === 1) return parts[0].substring(0, 2).toUpperCase();
    return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

// Cache the NumberFormat instance to prevent severe memory leaks and GC pauses in rendering loops
export const idrFormatter = new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
});

export function formatCurrency(amount: number) {
    if (typeof amount !== 'number') return idrFormatter.format(0);
    return idrFormatter.format(amount);
}

export function toTitleCase(str: string) {
    if (!str) return '';
    return str.replace(/\w\S*/g, (txt) => {
        const upper = txt.toUpperCase();
        if (upper === 'DKI' || upper === 'DI' || upper === 'NTB' || upper === 'NTT' || upper === 'RI') return upper;
        return txt.charAt(0).toUpperCase() + txt.slice(1).toLowerCase();
    });
}

export function formatLocations(record: any) {
    if (!record) return '-';
    if (record.locations && record.locations.length > 0) {
        return record.locations
            .map((loc: any) => {
                const city = toTitleCase(loc.location || '');
                const prov = toTitleCase(loc.province || '');
                if (city && prov) return `${city}, ${prov}`;
                return prov || city;
            })
            .filter(Boolean)
            .join(' & ');
    }
    const city = toTitleCase(record.location || '');
    const prov = toTitleCase(record.province || '');
    if (city && prov) return `${city}, ${prov}`;
    return prov || city || '-';
}

export function findProvinceRate(provinces: any[], provinceName: string): number {
    if (!provinceName || !Array.isArray(provinces)) return 0;
    const norm = provinceName.trim().toLowerCase();
    const found = provinces.find((p: any) => (p?.name || '').trim().toLowerCase() === norm);
    return found ? Number(found.luarKota || 0) : 0;
}

export function summarizeLocations(locations: any[]): {
    locationSummary: string;
    provinceSummary: string;
    uniqueProvinces: string[];
} {
    const locs: string[] = [];
    const provs: string[] = [];
    const seenLocs = new Set<string>();
    const seenProvs = new Set<string>();

    for (const item of Array.isArray(locations) ? locations : []) {
        const city = (item?.location || '').trim();
        const prov = (item?.province || '').trim();
        const locLabel = city || prov;
        if (locLabel && !seenLocs.has(locLabel.toLowerCase())) {
            seenLocs.add(locLabel.toLowerCase());
            locs.push(locLabel);
        }
        if (prov && !seenProvs.has(prov.toLowerCase())) {
            seenProvs.add(prov.toLowerCase());
            provs.push(prov);
        }
    }

    return {
        locationSummary: locs.join(' & '),
        provinceSummary: provs.join(' & '),
        uniqueProvinces: provs
    };
}

function parseCalendarUTC(input: any): number | null {
    if (!input) return null;
    if (typeof input === 'string') {
        const m = input.trim().match(/^(\d{4})-(\d{2})-(\d{2})/);
        if (m) {
            return Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
        }
    }
    const d = new Date(input);
    if (isNaN(d.getTime())) return null;
    return Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate());
}

export interface LocationBreakdownItem {
    index: number;
    province: string;
    location: string;
    startDate: string;
    endDate: string;
    rawDays: number;
    effectiveDays: number;
    rate: number;
    subtotal: number;
}

/**
 * Menghitung jumlah hari & SBM Uang Harian untuk 1 atau lebih lokasi/provinsi.
 * Aturan anti-double-counting (PMK Perjadin):
 * - Setiap tanggal kalender hanya dihitung 1x Uang Harian.
 * - Jika tanggal perpindahan antar provinsi sama (mis. Prov A: 10-11, Prov B: 11-13),
 *   tanggal 11 dihitung mengikuti provinsi tujuan baru (Prov B), sehingga total tetap 4 hari.
 */
export function calculateMultiLocationBreakdown(locations: any[], provinces: any[]): {
    perLocation: LocationBreakdownItem[];
    byProvince: Array<{ id: string; province: string; days: number; rate: number }>;
    totalDays: number;
    totalSbm: number;
    hasTransitionOverlap: boolean;
} {
    const list = Array.isArray(locations) ? locations : [];
    const ONE_DAY_MS = 24 * 60 * 60 * 1000;
    const dateOwner = new Map<number, number>();
    let hasTransitionOverlap = false;

    const rawCounts = list.map((loc, idx) => {
        const startMs = parseCalendarUTC(loc?.startDate);
        const endMs = parseCalendarUTC(loc?.endDate);
        if (startMs === null || endMs === null || endMs < startMs) return 0;

        const span = Math.min(Math.round((endMs - startMs) / ONE_DAY_MS) + 1, 366);
        for (let d = 0; d < span; d++) {
            const dayMs = startMs + d * ONE_DAY_MS;
            if (dateOwner.has(dayMs)) {
                hasTransitionOverlap = true;
            }
            // Lokasi tujuan terbaru mengambil hak uang harian pada tanggal transisi
            dateOwner.set(dayMs, idx);
        }
        return span;
    });

    const effectiveCounts = new Array(list.length).fill(0);
    for (const ownerIdx of dateOwner.values()) {
        effectiveCounts[ownerIdx] += 1;
    }

    const perLocation: LocationBreakdownItem[] = list.map((loc, idx) => {
        const rate = findProvinceRate(provinces, loc?.province || '');
        const effectiveDays = effectiveCounts[idx] || 0;
        return {
            index: idx,
            province: loc?.province || '',
            location: loc?.location || '',
            startDate: loc?.startDate || '',
            endDate: loc?.endDate || '',
            rawDays: rawCounts[idx] || 0,
            effectiveDays,
            rate,
            subtotal: effectiveDays * rate
        };
    });

    const provMap = new Map<string, { id: string; province: string; days: number; rate: number }>();
    for (const item of perLocation) {
        if (!item.province || item.effectiveDays <= 0) continue;
        const key = item.province.trim().toLowerCase();
        const existing = provMap.get(key);
        if (existing) {
            existing.days += item.effectiveDays;
        } else {
            provMap.set(key, {
                id: item.province,
                province: item.province,
                days: item.effectiveDays,
                rate: item.rate
            });
        }
    }

    const totalDays = perLocation.reduce((sum, item) => sum + item.effectiveDays, 0);
    const totalSbm = perLocation.reduce((sum, item) => sum + item.subtotal, 0);

    return {
        perLocation,
        byProvince: Array.from(provMap.values()),
        totalDays,
        totalSbm,
        hasTransitionOverlap
    };
}

export function getStatusBadge(record: any) {
    if (!record) return { label: 'Ditugaskan', class: 'bg-yellow-50 text-yellow-700 border-yellow-200' };

    // Group evaluation (if the record has employeesList, it represents the whole SPD group)
    if (record.employeesList && Array.isArray(record.employeesList) && record.employeesList.length > 0) {
        // Only Completed if ALL employees are Paid
        const allPaid = record.employeesList.every((emp: any) => emp.paymentStatus === 'Paid');
        if (allPaid) {
            return {
                label: 'Selesai',
                class: 'bg-emerald-50 text-emerald-700 border-emerald-200'
            };
        }

        // Check if any is Rejected
        const anyRejected = record.employeesList.some((emp: any) => emp.status === 'Rejected');
        if (anyRejected) {
             return {
                 label: 'Perlu Revisi',
                 class: 'bg-red-50 text-red-700 border-red-200'
             };
        }

        const allApproved = record.employeesList.every((emp: any) => emp.status === 'Approved' || emp.paymentStatus === 'Paid');
        if (allApproved) {
            return {
                label: 'Terverifikasi',
                class: 'bg-blue-50 text-blue-700 border-blue-200'
            };
        }

        // Otherwise it's Submitted / Waiting verification
        const anyInProgress = record.employeesList.some((emp: any) => emp.status === 'Submitted' || emp.status === 'Approved' || emp.paymentStatus === 'Paid');
        if (anyInProgress) {
            return {
                label: 'Menunggu Verifikasi',
                class: 'bg-amber-50 text-amber-700 border-amber-200'
            };
        }

        // Default to Assigned
        return { label: 'Menunggu Verifikasi', class: 'bg-amber-50 text-amber-700 border-amber-200' };
    }

    // Individual evaluation
    if (record.paymentStatus === 'Paid') {
        return {
            label: 'Selesai',
            class: 'bg-emerald-50 text-emerald-700 border-emerald-200'
        };
    }

    if (record.status === 'Rejected') {
        return {
            label: 'Perlu Revisi',
            class: 'bg-red-50 text-red-700 border-red-200'
        };
    }

    if (record.status === 'Approved') {
        return {
            label: 'Terverifikasi',
            class: 'bg-blue-50 text-blue-700 border-blue-200'
        };
    }

    if (record.status === 'Submitted') {
        return {
            label: 'Menunggu Verifikasi',
            class: 'bg-amber-50 text-amber-700 border-amber-200'
        };
    }

    return { label: 'Draf', class: 'bg-slate-100 text-slate-700 border-slate-200' };
}

export interface TripChecklistResult {
    isTripEnded: boolean;
    completedCount: number;
    totalCount: number;
    percent: number;
    missingSteps: string[];
    missingFiles: string[];
    items: Array<{ key: string; label: string; done: boolean; category: 'step' | 'file'; detail: string }>;
}

export function getTripChecklist(record: any): TripChecklistResult {
    if (!record) {
        return { isTripEnded: false, completedCount: 0, totalCount: 0, percent: 0, missingSteps: [], missingFiles: [], items: [] };
    }

    const today = new Date();
    today.setHours(0, 0, 0, 0);
    const end = record.endDate ? new Date(record.endDate) : null;
    const isTripEnded = end ? !isNaN(end.getTime()) && end <= today : false;

    const reportData = record.reportData || {};
    const costs = record.costs || {};
    const details = Array.isArray(costs.details) ? costs.details : [];

    const hasFileObj = (f: any) =>
        Boolean(f && typeof f === 'object' && !Array.isArray(f) && (f.path || f.url || f.blobUrl || f.data || f.name));

    const isVerified = record.status === 'Approved' || record.paymentStatus === 'Paid';
    const hasSuratTugasFile = Boolean(
        record.suratTugasPath ||
        reportData.hasSuratTugasFile ||
        hasFileObj(reportData.suratTugasFile)
    );
    const hasSppdFile = Boolean(
        reportData.hasSppdFile ||
        hasFileObj(reportData.sppdFile)
    );
    const hasReportText = Boolean(
        (reportData.text && String(reportData.text).trim().length > 0) ||
        record.reportStatus === 'Completed'
    );
    const hasDocumentationFiles = Boolean(
        reportData.hasFiles ||
        Number(reportData.filesCount || 0) > 0 ||
        (Array.isArray(reportData.files) && reportData.files.length > 0)
    );

    // Check supporting cost receipts when cost values > 0
    const needsHotelFile = details.some((d: any) => (Number(d.hotelDays) > 0 || Number(d.hotelRate) > 0) && !hasFileObj(d.hotelFile));
    const needsTicketFile = details.some((d: any) => {
        if (d.transportMode === 'Mobil') {
            const carCosts = Array.isArray(d.additionalCosts)
                ? d.additionalCosts.filter((c: any) => c?.category === 'mobil')
                : [];
            return carCosts.some((c: any) => Number(c.amount) > 0 && !hasFileObj(c.file));
        }
        return (
            (Number(d.ticketGo) > 0 && !hasFileObj(d.ticketGoFile)) ||
            (Number(d.ticketBack) > 0 && !hasFileObj(d.ticketBackFile))
        );
    });
    const needsTransportFile = details.some((d: any) => {
        if (d.regionalTransportType === 'at_cost' || d.regionalTransportType === 'add_cost') {
            const transportCosts = Array.isArray(d.additionalCosts)
                ? d.additionalCosts.filter((c: any) => c && c.name !== 'Extend Tiket' && c.name !== 'Extend Penginapan' && c.category !== 'mobil')
                : [];
            return transportCosts.some((c: any) => Number(c.amount) > 0 && !hasFileObj(c.file));
        }
        return false; // Lumpsum tidak mewajibkan bukti rinci
    });
    const hasAllCostFiles = !needsHotelFile && !needsTicketFile && !needsTransportFile;

    const items: TripChecklistResult['items'] = [
        {
            key: 'verified',
            label: 'Verifikasi Pengajuan (Tim Keuangan / Superadmin)',
            done: isVerified,
            category: 'step',
            detail: isVerified ? 'Pengajuan telah diverifikasi' : 'Menunggu verifikasi Tim Keuangan / Superadmin'
        },
        {
            key: 'surat_tugas',
            label: 'Unggah Berkas Surat Tugas',
            done: hasSuratTugasFile,
            category: 'file',
            detail: hasSuratTugasFile ? 'Berkas Surat Tugas tersedia' : 'Berkas Surat Tugas belum diunggah'
        },
        {
            key: 'sppd',
            label: 'Unggah Berkas SPPD / SPD Bertanda Tangan',
            done: hasSppdFile,
            category: 'file',
            detail: hasSppdFile ? 'Berkas SPPD tersedia' : 'Berkas SPPD belum diunggah'
        },
        {
            key: 'report_text',
            label: 'Isi Laporan Pelaksanaan Perjadin',
            done: hasReportText,
            category: 'step',
            detail: hasReportText ? 'Laporan pelaksanaan sudah diisi' : 'Laporan pelaksanaan belum diisi'
        },
        {
            key: 'documentation',
            label: 'Unggah Foto / Dokumentasi Kegiatan',
            done: hasDocumentationFiles,
            category: 'file',
            detail: hasDocumentationFiles ? 'Dokumentasi kegiatan tersedia' : 'Foto / dokumentasi kegiatan belum diunggah'
        }
    ];

    if (details.length > 0 && (needsHotelFile || needsTicketFile || needsTransportFile || costs.hotelRate > 0 || costs.ticketGo > 0 || costs.transportAmount > 0)) {
        const missingReceiptNames: string[] = [];
        if (needsHotelFile) missingReceiptNames.push('Bukti Penginapan/Hotel');
        if (needsTicketFile) {
            const hasCarMode = details.some((d: any) => d.transportMode === 'Mobil');
            missingReceiptNames.push(hasCarMode ? 'Bukti Operasional Mobil (Bensin/Tol/dll.)' : 'Bukti Tiket/Boarding Pass');
        }
        if (needsTransportFile) missingReceiptNames.push('Bukti Biaya At Cost');
        items.push({
            key: 'cost_files',
            label: 'Unggah Bukti Biaya Pendukung',
            done: hasAllCostFiles,
            category: 'file',
            detail: hasAllCostFiles ? 'Semua bukti biaya lengkap' : `Belum diunggah: ${missingReceiptNames.join(', ')}`
        });
    }

    const completedCount = items.filter((i) => i.done).length;
    const totalCount = items.length;
    const percent = totalCount > 0 ? Math.round((completedCount / totalCount) * 100) : 0;
    const missingSteps = items.filter((i) => !i.done && i.category === 'step').map((i) => i.label);
    const missingFiles = items.filter((i) => !i.done && i.category === 'file').map((i) => i.label);

    return { isTripEnded, completedCount, totalCount, percent, missingSteps, missingFiles, items };
}
import imageCompression from 'browser-image-compression';

export async function compressImage(file: File): Promise<File> {
    if (!file.type.startsWith('image/')) {
        return file;
    }
    const options = {
        maxSizeMB: 1,
        maxWidthOrHeight: 1920,
        useWebWorker: true,
        initialQuality: 0.8
    };
    try {
        const compressedBlob = await imageCompression(file, options);
        return new File([compressedBlob], file.name, {
            type: compressedBlob.type,
            lastModified: Date.now(),
        });
    } catch (error) {
        console.error('Error compressing image:', error);
        return file;
    }
}

export const ROMAN_MONTHS = ['', 'I', 'II', 'III', 'IV', 'V', 'VI', 'VII', 'VIII', 'IX', 'X', 'XI', 'XII'];

export function formatSuratTugasKemnaker(numOrFull: string | number, date?: Date | string): string {
    const clean = String(numOrFull || '').trim();
    if (!clean) return '';
    if (clean.includes('/UM.06.02/')) return clean;

    const d = date ? new Date(date) : new Date();
    const month = !isNaN(d.getTime()) ? d.getMonth() + 1 : (new Date().getMonth() + 1);
    const roman = ROMAN_MONTHS[month] || 'I';
    const year = !isNaN(d.getTime()) ? d.getFullYear() : 2026;

    let numPart = clean.replace(/^1\s*\/\s*/, '').replace(/\s*\/.*$/, '').trim();
    if (!numPart) numPart = clean;

    return `1/ ${numPart} /UM.06.02/${roman}/${year}`;
}

export function parseSuratTugasComponents(raw: string | number, date?: Date | string) {
    const d = date ? new Date(date) : new Date();
    const month = !isNaN(d.getTime()) ? d.getMonth() + 1 : (new Date().getMonth() + 1);
    const defaultRoman = ROMAN_MONTHS[month] || 'I';
    const defaultYear = !isNaN(d.getTime()) ? d.getFullYear() : 2026;

    const str = String(raw || '').trim();
    if (!str) {
        return { noST: '', bulanST: defaultRoman, tahunST: String(defaultYear), fullNumber: '' };
    }

    const parts = str.split('/');
    if (parts.length >= 4) {
        const noST = parts[1].trim();
        const bulanST = parts.length >= 5 ? parts[3].trim() : defaultRoman;
        const tahunST = parts.length >= 5 ? parts[4].trim() : String(defaultYear);
        return { noST, bulanST, tahunST, fullNumber: str };
    }

    return {
        noST: str,
        bulanST: defaultRoman,
        tahunST: String(defaultYear),
        fullNumber: `1/ ${str} /UM.06.02/${defaultRoman}/${defaultYear}`
    };
}

