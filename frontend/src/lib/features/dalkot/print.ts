import { get } from 'svelte/store';
import { api } from '$lib/shared/api';
import type { DalkotRecord } from '$lib/shared/api/types';
import { settingsStore } from '$lib/shared/stores/settings';
import { inferUangRepresentasi, isPimpinanRecord } from '$lib/shared/stores/master-data';
import { toast } from '$lib/shared/stores/toast';
import { terbilang } from '$lib/shared/utils/terbilang';

export type DalkotSignatories = {
    ppkName: string;
    ppkNip: string;
    bendaharaName: string;
    bendaharaNip: string;
    pembayarName: string;
    pembayarNip: string;
    akun: string;
};

export type AggregatedPrintOfficer = {
    key: string;
    employeeId: string;
    name: string;
    nip: string;
    position: string;
    grade: string;
    transport: number;
    harian: number;
    hotelDays: number;
    hotelRate: number;
    primaryHotel: number;
    hotelExtends: { hotelDays: number; hotelRate: number; amount: number }[];
    hotel: number;
    total: number;
    isPimpinan: boolean;
    repLabel: string;
    repRate: number;
    grandTotal: number;
};

export const DEFAULT_DALKOT_SIGNATORIES: DalkotSignatories = {
    ppkName: 'Arief Hafidiyanto, S.S., M.Si.',
    ppkNip: '19720827 200312 1 002',
    bendaharaName: 'Ardimas Perdana Putra',
    bendaharaNip: '19970722 201812 1 002',
    pembayarName: 'Dhiky Pudya Gilangjati',
    pembayarNip: '19940411 201902 1 005',
    akun: '026.2158.EBA.994.002.I.524113'
};

let preloadPromise: Promise<void> | null = null;

/**
 * Preload global signatory settings so synchronous print click handlers
 * already have the latest PPK, Bendahara, Yang Membayarkan, and Akun values.
 */
export async function preloadDalkotSettings(): Promise<void> {
    if (get(settingsStore).isLoaded) return;
    if (preloadPromise) return preloadPromise;

    preloadPromise = api
        .getSettings()
        .then((data) => {
            if (!data) return;
            settingsStore.update((prev) => ({
                ...prev,
                ppk_name: data.ppk_name || prev.ppk_name || '',
                ppk_nip: data.ppk_nip || prev.ppk_nip || '',
                bendahara_name: data.bendahara_name || prev.bendahara_name || '',
                bendahara_nip: data.bendahara_nip || prev.bendahara_nip || '',
                pembayar_name: data.pembayar_name || prev.pembayar_name || '',
                pembayar_nip: data.pembayar_nip || prev.pembayar_nip || '',
                dalkot_akun: data.dalkot_akun || prev.dalkot_akun || '',
                isLoaded: true
            }));
        })
        .catch(() => {
            // Silently fall back to DEFAULT_DALKOT_SIGNATORIES if offline or unauthorized
        })
        .finally(() => {
            preloadPromise = null;
        });

    return preloadPromise;
}

function cleanNip(value: string | undefined, fallback: string): string {
    const raw = (value || '').trim().replace(/^NIP\.?\s*/i, '');
    return raw || fallback;
}

export function resolveDalkotSignatories(
    overrides?: Partial<DalkotSignatories>
): DalkotSignatories {
    const st = get(settingsStore);
    return {
        ppkName: (overrides?.ppkName || st.ppk_name || '').trim() || DEFAULT_DALKOT_SIGNATORIES.ppkName,
        ppkNip: cleanNip(overrides?.ppkNip || st.ppk_nip, DEFAULT_DALKOT_SIGNATORIES.ppkNip),
        bendaharaName:
            (overrides?.bendaharaName || st.bendahara_name || '').trim() ||
            DEFAULT_DALKOT_SIGNATORIES.bendaharaName,
        bendaharaNip: cleanNip(
            overrides?.bendaharaNip || st.bendahara_nip,
            DEFAULT_DALKOT_SIGNATORIES.bendaharaNip
        ),
        pembayarName:
            (overrides?.pembayarName || st.pembayar_name || '').trim() ||
            DEFAULT_DALKOT_SIGNATORIES.pembayarName,
        pembayarNip: cleanNip(
            overrides?.pembayarNip || st.pembayar_nip,
            DEFAULT_DALKOT_SIGNATORIES.pembayarNip
        ),
        akun: (overrides?.akun || st.dalkot_akun || '').trim() || DEFAULT_DALKOT_SIGNATORIES.akun
    };
}

export function aggregateDalkotOfficers(row: DalkotRecord): AggregatedPrintOfficer[] {
    const rawCat = String(row.category || '');
    const categoryHasUH =
        rawCat === 'Uang Harian' ||
        rawCat === 'Uang Harian + Transport' ||
        rawCat === 'RIIL';
    const map = new Map<string, AggregatedPrintOfficer>();
    for (const off of row.officers || []) {
        const key = String(off.employeeId || off.name || off.id);
        const existing = map.get(key) || {
            key,
            employeeId: String(off.employeeId || ''),
            name: off.name || '-',
            nip: off.nip && off.nip !== '-' ? off.nip : '',
            position: off.position && off.position !== '-' ? off.position : '',
            grade: off.grade && off.grade !== '-' ? off.grade : '',
            transport: 0,
            harian: 0,
            hotelDays: 0,
            hotelRate: 0,
            primaryHotel: 0,
            hotelExtends: [],
            hotel: 0,
            total: 0,
            isPimpinan: false,
            repLabel: '',
            repRate: 0,
            grandTotal: 0
        };

        if (!existing.nip && off.nip && off.nip !== '-') existing.nip = off.nip;
        if (!existing.position && off.position && off.position !== '-') existing.position = off.position;
        if (!existing.grade && off.grade && off.grade !== '-') existing.grade = off.grade;

        const amt = Number(off.amount || 0);
        if (off.officerGroup === 'SPJ') {
            existing.transport += amt;
        } else {
            existing.harian += amt;
        }
        existing.total = existing.transport + existing.harian;
        map.set(key, existing);
    }

    return Array.from(map.values()).map((item) => {
        const pim = isPimpinanRecord({
            stakeholder: row.accompaniedOfficial,
            employee: { name: item.name, jabatan: item.position }
        });
        let jabForRep = item.position && item.position !== '-' ? item.position : '';
        if (!jabForRep && pim && row.accompaniedOfficial) {
            const match = row.accompaniedOfficial.match(/\(([^)]+)\)/);
            if (match && match[1]) jabForRep = match[1].trim();
        }
        const rep =
            categoryHasUH || item.harian > 0
                ? inferUangRepresentasi({ jabatan: jabForRep }, 'dalam_kota')
                : null;
        const repRate = rep?.rate || 0;
        const extraInfo = resolveDalkotDocExtra(row, item);
        const hotelDays = Math.max(0, Number(extraInfo?.hotelDays || 0));
        const hotelRate = Math.max(0, Number(extraInfo?.hotelRate || 0));
        const primaryHotel = hotelDays * hotelRate;
        const hotelExtends = Array.isArray(extraInfo?.hotelExtends)
            ? extraInfo.hotelExtends.map((ext: any) => {
                  const extDays = Math.max(0, Number(ext?.hotelDays || 0));
                  const extRate = Math.max(0, Number(ext?.hotelRate || 0));
                  return {
                      hotelDays: extDays,
                      hotelRate: extRate,
                      amount: extDays * extRate
                  };
              })
            : [];
        const extendHotelTotal = hotelExtends.reduce((s: number, e: { amount: number }) => s + e.amount, 0);
        const hotel = primaryHotel + extendHotelTotal;
        const total = item.transport + item.harian + hotel;
        return {
            ...item,
            hotelDays,
            hotelRate,
            primaryHotel,
            hotelExtends,
            hotel,
            total,
            isPimpinan: pim,
            repLabel: rep?.label || '',
            repRate,
            grandTotal: total + repRate
        };
    });
}

export function formatTerbilangRupiah(amount: number): string {
    const rounded = Math.round(Number(amount || 0));
    if (rounded <= 0) return 'Nol Rupiah';
    const words = terbilang(rounded).replace(/\s+/g, ' ').trim();
    return words ? `${words} Rupiah` : 'Nol Rupiah';
}

function escapeHtml(value: unknown): string {
    return String(value ?? '')
        .replaceAll('&', '&amp;')
        .replaceAll('<', '&lt;')
        .replaceAll('>', '&gt;')
        .replaceAll('"', '&quot;')
        .replaceAll("'", '&#039;');
}

function formatDateIndo(value?: string | null): string {
    if (!value) return '-';
    const date = new Date(`${value.slice(0, 10)}T00:00:00`);
    if (Number.isNaN(date.getTime())) return value;
    return new Intl.DateTimeFormat('id-ID', {
        day: '2-digit',
        month: 'long',
        year: 'numeric'
    }).format(date);
}

function formatMonthYearIndo(value?: string | null): string {
    const date = value ? new Date(`${value.slice(0, 10)}T00:00:00`) : new Date();
    if (Number.isNaN(date.getTime())) return '';
    return new Intl.DateTimeFormat('id-ID', {
        month: 'long',
        year: 'numeric'
    }).format(date);
}

function resolveOfficerAssignmentLetter(row: DalkotRecord, officer: AggregatedPrintOfficer) {
    const list = Array.isArray(row.assignmentLetters) ? row.assignmentLetters : [];
    const empId = String(officer.employeeId || '').trim();
    const matched = list.find((item) =>
        (item.employeeIds || []).some(
            (id) => (empId && String(id) === empId) || String(id) === officer.key
        )
    );
    const docsMap = row.reportMeta?.officerDocs || {};
    const docMeta =
        docsMap[officer.key] ||
        (empId ? docsMap[empId] : undefined) ||
        docsMap[officer.name];

    return {
        number: (docMeta?.suratTugasNumber || matched?.number || row.assignmentLetterNumber || '').trim(),
        date: (docMeta?.suratTugasDate || matched?.date || row.assignmentLetterDate || '').trim(),
        purpose: (matched?.purpose || row.activityName || '').trim()
    };
}

function parseDalkotReportMeta(row: DalkotRecord) {
    if (!row?.reportMeta) return {};
    if (typeof row.reportMeta === 'string') {
        try {
            return JSON.parse(row.reportMeta) || {};
        } catch {
            return {};
        }
    }
    return row.reportMeta;
}

function resolveDalkotDocExtra(row: DalkotRecord, officer: AggregatedPrintOfficer) {
    const meta = parseDalkotReportMeta(row);
    const extrasMap = meta?.officerCostExtras || {};
    return (
        extrasMap[officer.key] ||
        (officer.employeeId ? extrasMap[officer.employeeId] : undefined) ||
        extrasMap[officer.name]
    );
}

function resolvePrintFileUrl(file: any): string {
    if (!file) return '';
    if (file.data) return String(file.data);
    const rawUrl = String(file.url || file.blobUrl || '');
    if (rawUrl) {
        if (/^(https?:|data:|blob:)/i.test(rawUrl)) return rawUrl;
        return rawUrl.startsWith('/') ? rawUrl : `/${rawUrl}`;
    }
    const rawPath = String(file.path || '').trim();
    if (!rawPath) return '';
    if (rawPath.startsWith('/')) return rawPath;
    return '/uploads/' + rawPath.replace(/^\/?uploads\//, '');
}

function sanitizeRichReportHtml(rawText: string): string {
    const trimmed = String(rawText || '').trim();
    if (!trimmed) return '<p>-</p>';
    const withoutScripts = trimmed
        .replace(/<script\b[^<]*(?:(?!<\/script>)<[^<]*)*<\/script>/gi, '')
        .replace(/\son\w+=(?:"[^"]*"|'[^']*'|[^\s>]+)/gi, '');
    if (/<[a-z][\s\S]*>/i.test(withoutScripts)) {
        return withoutScripts;
    }
    return `<p>${escapeHtml(withoutScripts).replaceAll('\n', '<br>')}</p>`;
}

function fmtNum(n: number): string {
    return n > 0 ? Math.round(n).toLocaleString('id-ID') : '';
}

function openDocumentPrintWindow(title: string, extraCss: string, bodyHtml: string) {
    const printWindow = window.open('', '_blank', 'width=1060,height=780');
    if (!printWindow) {
        toast.error('Pop-up cetak diblokir oleh browser. Izinkan pop-up untuk mencetak berkas.');
        return;
    }

    printWindow.document.open();
    printWindow.document.write(`<!doctype html>
<html lang="id">
<head>
    <meta charset="utf-8">
    <title>${escapeHtml(title)}</title>
    <style>
        * { box-sizing: border-box; }
        body { color: #000; background: #fff; margin: 0; }
        .actions {
            position: sticky;
            top: 0;
            z-index: 20;
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 12px;
            padding: 10px 16px;
            background: #f8fafc;
            border-bottom: 1px solid #cbd5e1;
            font-family: Arial, sans-serif;
            font-size: 13px;
        }
        .actions button {
            cursor: pointer;
            border: 1px solid #14378c;
            background: #14378c;
            color: #fff;
            padding: 6px 14px;
            border-radius: 6px;
            font-weight: 600;
            font-size: 12px;
        }
        .sheet-wrap { padding: 18px 24px; }
        @media print {
            .actions { display: none !important; }
            .sheet-wrap { padding: 0; }
        }
        ${extraCss}
    </style>
</head>
<body>
    <div class="actions">
        <span><strong>${escapeHtml(title)}</strong></span>
        <button type="button" onclick="window.print()">Cetak / Simpan PDF</button>
    </div>
    <div class="sheet-wrap">
        ${bodyHtml}
    </div>
</body>
</html>`);
    printWindow.document.close();
    printWindow.focus();
}

/**
 * Print Template 1 (A4 Landscape):
 * "Daftar Penerimaan transport/uang harian dalam kota..."
 */
export function printDaftarPenerimaan(
    row: DalkotRecord,
    overrides?: Partial<DalkotSignatories>
) {
    const entries = aggregateDalkotOfficers(row);
    if (entries.length === 0) {
        toast.error('Belum ada petugas pelaksana pada perjalanan dinas ini.');
        return;
    }

    const sig = resolveDalkotSignatories(overrides);
    const totalTransport = entries.reduce((sum, e) => sum + e.transport, 0);
    const totalHarian = entries.reduce((sum, e) => sum + e.harian, 0);
    const totalHotel = entries.reduce((sum, e) => sum + e.hotel, 0);
    const grandTotal = totalTransport + totalHarian + totalHotel;

    const activityText = (row.activityName || '-').trim();
    const activityPhrase = /^\s*dalam\s+rangka/i.test(activityText)
        ? activityText
        : `dalam rangka ${activityText}`;
    const subjectLabel =
        row.category === 'Uang Harian' ? 'uang harian' : 'transport';

    const rowsHtml = entries
        .map((e, idx) => {
            const no = idx + 1;
            const isEven = no % 2 === 0;
            const harianCell =
                e.harian > 0
                    ? `<div class="uh-grid">
                            <span>1 Hari</span>
                            <span>x</span>
                            <span class="num">${fmtNum(e.harian)}</span>
                            <span>=</span>
                            <span class="num">${fmtNum(e.harian)}</span>
                       </div>`
                    : '';
            const ttdHtml = isEven
                ? `<div class="ttd-even">${no} ………………….</div>`
                : `<div class="ttd-odd">${no} ………………….</div>`;

            return `
                <tr class="data-row">
                    <td class="c-no">${no}</td>
                    <td class="c-name">${escapeHtml(e.name)}</td>
                    <td class="c-num">${fmtNum(e.transport)}</td>
                    <td class="c-uh">${harianCell}</td>
                    <td class="c-hotel">${fmtNum(e.hotel)}</td>
                    <td class="c-num">${fmtNum(e.total)}</td>
                    <td class="c-ttd">${ttdHtml}</td>
                </tr>
            `;
        })
        .join('');

    const css = `
        @page { size: A4 landscape; margin: 12mm; }
        body { font-family: Tahoma, Arial, sans-serif; font-size: 11px; line-height: 1.35; }
        .top-meta { margin-left: 28%; margin-bottom: 12px; width: 68%; }
        .meta-table { width: 100%; border-collapse: collapse; }
        .meta-table td { border: none; padding: 2px 4px; vertical-align: top; font-weight: 700; }
        .meta-label { width: 72px; }
        .meta-colon { width: 14px; text-align: center; }
        .akun-line { font-weight: 700; margin: 10px 0 8px; font-size: 11px; }
        .dp-table { width: 100%; border-collapse: collapse; border: 2px solid #000; }
        .dp-table th, .dp-table td { border: 1px solid #000; padding: 5px 8px; vertical-align: middle; }
        .dp-table thead th { font-weight: 700; text-align: center; }
        .dp-table thead tr:last-child th { border-bottom: 3px double #000; }
        .spacer-row td { height: 15px; padding: 0; border-top: none; }
        .data-row td { padding: 10px 8px; }
        .c-no { text-align: center; width: 34px; }
        .c-name { text-align: left; width: 17%; }
        .c-num { text-align: right; font-variant-numeric: tabular-nums; width: 10%; }
        .c-uh { width: 22%; }
        .c-hotel { width: 9%; text-align: right; }
        .c-ttd { width: 22%; }
        .uh-grid {
            display: grid;
            grid-template-columns: 42px 14px 1fr 14px 1fr;
            gap: 4px;
            align-items: center;
            font-variant-numeric: tabular-nums;
        }
        .uh-grid .num { text-align: right; }
        .ttd-odd { text-align: right; padding-right: 10px; white-space: nowrap; }
        .ttd-even { text-align: left; padding-left: 4px; white-space: nowrap; }
        .total-row td {
            border-top: 3px double #000;
            font-weight: 700;
            padding: 8px;
        }
        .sig-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 24px;
            text-align: center;
            font-weight: 700;
            font-size: 11px;
            break-inside: avoid;
        }
        .sig-space { height: 64px; }
        .sig-name { text-decoration: underline; }
    `;

    const body = `
        <div class="top-meta">
            <table class="meta-table">
                <tr>
                    <td class="meta-label">Daftar</td>
                    <td class="meta-colon">:</td>
                    <td>Penerimaan ${escapeHtml(subjectLabel)} dalam kota ${escapeHtml(activityPhrase)}</td>
                </tr>
                <tr>
                    <td class="meta-label" style="padding-top:8px;">Tanggal</td>
                    <td class="meta-colon" style="padding-top:8px;">:</td>
                    <td style="padding-top:8px;">${escapeHtml(formatDateIndo(row.serviceDate))}</td>
                </tr>
            </table>
        </div>

        <div class="akun-line">AKUN : ${escapeHtml(sig.akun)}</div>

        <table class="dp-table">
            <thead>
                <tr>
                    <th rowspan="2">NO.</th>
                    <th rowspan="2">NAMA</th>
                    <th colspan="4">RINCIAN</th>
                    <th rowspan="2">TANDA TANGAN</th>
                </tr>
                <tr>
                    <th>TRANSPORT</th>
                    <th>UANG HARIAN</th>
                    <th>HOTEL</th>
                    <th>JUMLAH</th>
                </tr>
            </thead>
            <tbody>
                <tr class="spacer-row">
                    <td></td><td></td><td></td><td></td><td></td><td></td><td></td>
                </tr>
                ${rowsHtml}
                <tr class="total-row">
                    <td colspan="2"></td>
                    <td style="text-align:right;font-variant-numeric:tabular-nums;">${totalTransport > 0 ? fmtNum(totalTransport) : '-'}</td>
                    <td style="text-align:center;font-variant-numeric:tabular-nums;">${totalHarian > 0 ? fmtNum(totalHarian) : '-'}</td>
                    <td style="text-align:right;font-variant-numeric:tabular-nums;">${totalHotel > 0 ? fmtNum(totalHotel) : '-'}</td>
                    <td style="text-align:right;font-variant-numeric:tabular-nums;">${fmtNum(grandTotal)}</td>
                    <td style="text-align:center;">${escapeHtml(formatTerbilangRupiah(grandTotal))}</td>
                </tr>
            </tbody>
        </table>

        <div class="sig-grid">
            <div>
                <div>Setuju dibayar :</div>
                <div>Pejabat Pembuat Komitmen</div>
                <div>Biro Umum</div>
                <div>DIPA Setjen Kemnaker</div>
                <div class="sig-space"></div>
                <div class="sig-name">${escapeHtml(sig.ppkName)}</div>
                <div>NIP ${escapeHtml(sig.ppkNip)}</div>
            </div>
            <div>
                <div>Lunas dibayar,</div>
                <div>Bendahara Pengeluaran Pembantu</div>
                <div>Biro Umum</div>
                <div>DIPA Setjen Kemnaker</div>
                <div class="sig-space"></div>
                <div class="sig-name">${escapeHtml(sig.bendaharaName)}</div>
                <div>NIP. ${escapeHtml(sig.bendaharaNip)}</div>
            </div>
            <div>
                <div>Yang membayarkan,</div>
                <div>Biro Umum</div>
                <div>&nbsp;</div>
                <div>&nbsp;</div>
                <div class="sig-space"></div>
                <div class="sig-name">${escapeHtml(sig.pembayarName)}</div>
                <div>NIP. ${escapeHtml(sig.pembayarNip)}</div>
            </div>
        </div>
    `;

    openDocumentPrintWindow(`Daftar Penerimaan ${row.businessId}`, css, body);
}

/**
 * Print Template 2 (A4 Portrait):
 * "DAFTAR PENGELUARAN RIIL" — per pelaksana perjalanan dinas, with
 * Pejabat Yang Ditunjuk (PPK) on the left and Pelaksana SPD on the right.
 */
export function printDpr(
    row: DalkotRecord,
    targetEmployeeKeys?: string[],
    overrides?: Partial<DalkotSignatories>
) {
    const allOfficers = aggregateDalkotOfficers(row);
    if (allOfficers.length === 0) {
        toast.error('Belum ada petugas pelaksana pada perjalanan dinas ini.');
        return;
    }

    let selected = allOfficers;
    if (targetEmployeeKeys && targetEmployeeKeys.length > 0) {
        const keySet = new Set(targetEmployeeKeys.map((k) => String(k)));
        selected = allOfficers.filter(
            (o) =>
                keySet.has(o.key) ||
                (o.employeeId && keySet.has(o.employeeId)) ||
                keySet.has(o.name)
        );
    } else {
        const withTransport = allOfficers.filter((o) => o.transport > 0);
        if (withTransport.length > 0) {
            selected = withTransport;
        }
    }

    if (selected.length === 0) {
        toast.error('Petugas pelaksana yang dipilih tidak ditemukan.');
        return;
    }

    const sig = resolveDalkotSignatories(overrides);
    const monthYear = formatMonthYearIndo(row.serviceDate) || '…………';

    const sheetsHtml = selected
        .map((officer) => {
            const stInfo = resolveOfficerAssignmentLetter(row, officer);
            const spdNo = stInfo.number ? escapeHtml(stInfo.number) : '……….';
            const spdDate = stInfo.date ? escapeHtml(formatDateIndo(stInfo.date)) : '…………';
            const amount = officer.transport > 0 ? officer.transport : officer.total;
            const uraian =
                officer.transport > 0
                    ? 'Transport Dalam Kota'
                    : 'Uang Harian Dalam Kota';

            return `
                <section class="dpr-sheet">
                    <h1>DAFTAR PENGELUARAN RIIL</h1>

                    <p class="intro">Yang bertandatangan di bawah ini:</p>
                    <table class="bio-table">
                        <tr>
                            <td class="bio-label">Nama</td>
                            <td class="bio-colon">:</td>
                            <td>${escapeHtml(officer.name)}</td>
                        </tr>
                        <tr>
                            <td class="bio-label">NIP</td>
                            <td class="bio-colon">:</td>
                            <td>${escapeHtml(officer.nip || '-')}</td>
                        </tr>
                        <tr>
                            <td class="bio-label">Jabatan</td>
                            <td class="bio-colon">:</td>
                            <td>${escapeHtml(officer.position || '-')}</td>
                        </tr>
                    </table>

                    <p class="stmt">
                        berdasarkan Surat Perjalanan Dinas (SPD) Nomor ${spdNo} tanggal ${spdDate}, dengan ini kami
                        menyatakan dengan sesungguhnya bahwa:
                    </p>

                    <div class="point-row">
                        <span class="point-no">1,</span>
                        <span class="point-text">
                            Biaya transpor pegawai dan/atau biaya penginapan di bawah ini yang tidak dapat diperoleh bukti-bukti
                            pengeluarannya, meliputi:
                        </span>
                    </div>

                    <table class="exp-table">
                        <thead>
                            <tr>
                                <th style="width:46px;text-align:center;">No</th>
                                <th style="text-align:center;">Uraian</th>
                                <th style="width:190px;text-align:center;">Jumlah</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr class="exp-body">
                                <td style="text-align:center;">1</td>
                                <td>${escapeHtml(uraian)}</td>
                                <td>
                                    <div class="rp-flex">
                                        <span>Rp</span>
                                        <span>${amount > 0 ? `${fmtNum(amount)},00` : '-'}</span>
                                    </div>
                                </td>
                            </tr>
                        </tbody>
                        <tfoot>
                            <tr>
                                <td colspan="2" style="text-align:center;">Jumlah</td>
                                <td>
                                    <div class="rp-flex">
                                        <span>Rp</span>
                                        <span>${amount > 0 ? `${fmtNum(amount)},00` : '-'}</span>
                                    </div>
                                </td>
                            </tr>
                        </tfoot>
                    </table>

                    <div class="point-row">
                        <span class="point-no">2,</span>
                        <span class="point-text">
                            Jumlah uang tersebut pada angka 1 di atas benar-benar dikeluarkan untuk pelaksanaan Perjalanan
                            Dinas dimaksud dan apabila di kemudian hari terdapat kelebihan atas pembayaran, kami bersedia untuk
                            menyetorkan kelebihan tersebut ke Kas Negara.
                        </span>
                    </div>

                    <p class="closing">
                        Demikian pernyataan ini kami buat dengan sebenarnya, untuk dipergunakan sebagaimana mestinya.
                    </p>

                    <div class="sig-two">
                        <div>
                            <div>Mengetahui/Menyetujui:</div>
                            <div>Pejabat Yang ditunjuk untuk</div>
                            <div style="padding-left:82px;">Menandatangani</div>
                            <div class="sig-gap"></div>
                            <div style="padding-left:44px;">${escapeHtml(sig.ppkName)}</div>
                            <div style="padding-left:44px;">${escapeHtml(sig.ppkNip)}</div>
                        </div>
                        <div>
                            <div style="text-align:right;padding-right:18px;">${escapeHtml(monthYear)}</div>
                            <div style="padding-left:28px;">Pelaksana SPD,</div>
                            <div>&nbsp;</div>
                            <div class="sig-gap"></div>
                            <div>${escapeHtml(officer.name)}</div>
                            <div>${escapeHtml(officer.nip || '-')}</div>
                        </div>
                    </div>

                    <div class="bottom-rule"></div>
                </section>
            `;
        })
        .join('');

    const css = `
        @page { size: A4 portrait; margin: 20mm 18mm; }
        body { font-family: 'Times New Roman', Times, serif; font-size: 11.5pt; line-height: 1.4; }
        .dpr-sheet { break-after: page; page-break-after: always; }
        .dpr-sheet:last-child { break-after: auto; page-break-after: auto; }
        h1 { text-align: center; font-size: 12.5pt; font-weight: 400; letter-spacing: 0.3px; margin: 0 0 10px; }
        .intro { margin: 0 0 4px; }
        .bio-table { margin-left: 16px; border-collapse: collapse; margin-bottom: 6px; }
        .bio-table td { padding: 1px 4px; vertical-align: top; }
        .bio-label { width: 78px; }
        .bio-colon { width: 18px; text-align: center; }
        .stmt { margin: 4px 0 8px; }
        .point-row { display: flex; align-items: flex-start; gap: 8px; margin: 6px 0; }
        .point-no { width: 18px; flex-shrink: 0; }
        .point-text { flex: 1; }
        .exp-table { width: 100%; border-collapse: collapse; border: 1.5px solid #000; margin: 8px 0 10px; }
        .exp-table th, .exp-table td { border: 1px solid #000; padding: 5px 10px; font-weight: 400; }
        .exp-body td { height: 76px; vertical-align: top; padding-top: 6px; }
        .exp-table tfoot td { padding: 4px 10px; }
        .rp-flex { display: flex; justify-content: space-between; align-items: center; font-variant-numeric: tabular-nums; }
        .closing { margin: 8px 0 18px; }
        .sig-two {
            display: grid;
            grid-template-columns: 56% 44%;
            gap: 12px;
            margin-top: 18px;
            break-inside: avoid;
        }
        .sig-gap { height: 64px; }
        .bottom-rule { border-bottom: 1.5px solid #000; margin-top: 8px; }
    `;

    openDocumentPrintWindow(`Daftar Pengeluaran Riil ${row.businessId}`, css, sheetsHtml);
}

/**
 * Print Laporan Pelaksanaan Perjalanan Dinas Dalam Kota — format formal Kemnaker
 * (selaras dengan Cetak Laporan Dinas Luar Kota: Pimpinan atau Staf / Pendamping + foto dokumentasi).
 */
export function printLaporanDalkot(
    row: DalkotRecord,
    scope: 'pimpinan' | 'staff' = 'staff'
) {
    const allOfficers = aggregateDalkotOfficers(row);
    const pimpinanOfficers = allOfficers.filter((o) => o.isPimpinan);
    const staffOfficers = allOfficers.filter((o) => !o.isPimpinan);
    const hasSeparate = pimpinanOfficers.length > 0 && (row.accompaniedOfficial || '').trim().toLowerCase() !== 'tanpa pimpinan';

    const scopedOfficers = hasSeparate
        ? scope === 'pimpinan'
            ? pimpinanOfficers
            : staffOfficers
        : allOfficers;

    const rawReportText =
        scope === 'pimpinan'
            ? row.pimpinanReportContent || ''
            : row.reportContent || '';

    const scopeFiles =
        scope === 'pimpinan'
            ? row.reportMeta?.pimpinanDocumentationFiles || []
            : row.reportMeta?.documentationFiles || [];

    const firstOfficer = scopedOfficers[0] || allOfficers[0];
    const stInfo = firstOfficer
        ? resolveOfficerAssignmentLetter(row, firstOfficer)
        : {
              number: row.assignmentLetterNumber || '-',
              date: row.assignmentLetterDate || '',
              purpose: row.activityName || '-'
          };

    const subtitle = hasSeparate
        ? scope === 'pimpinan'
            ? 'LAPORAN PELAKSANAAN PERJALANAN DINAS DALAM KOTA (PIMPINAN)'
            : 'LAPORAN PELAKSANAAN PERJALANAN DINAS DALAM KOTA (STAF / PENDAMPING)'
        : 'LAPORAN PELAKSANAAN PERJALANAN DINAS DALAM KOTA';

    const photoItems = (scopeFiles || [])
        .filter((f) => String(f?.type || '').startsWith('image/') || /\.(jpg|jpeg|png|webp)$/i.test(String(f?.path || f?.name || '')))
        .map((f) => {
            const imgSrc = resolvePrintFileUrl(f);
            if (!imgSrc) return '';
            return `
                <div class="photo-card">
                    <img src="${escapeHtml(imgSrc)}" alt="${escapeHtml(f.name || 'Dokumentasi')}" />
                    <div class="photo-cap">${escapeHtml(f.name || 'Dokumentasi Kegiatan')}</div>
                </div>
            `;
        })
        .filter(Boolean)
        .join('');

    const css = `
        @page { size: A4 portrait; margin: 18mm; }
        body { font-family: 'Times New Roman', Times, serif; font-size: 11pt; line-height: 1.5; color: #000; }
        .kop { text-align: center; border-bottom: 3px double #000; padding-bottom: 8px; margin-bottom: 14px; }
        .kop .instansi { font-size: 11.5pt; font-weight: 700; letter-spacing: 0.3px; }
        .kop .unit { font-size: 12.5pt; font-weight: 700; }
        .kop .addr { font-size: 9pt; font-family: Arial, sans-serif; color: #334155; }
        h1 { text-align: center; font-size: 12pt; font-weight: 700; text-decoration: underline; margin: 10px 0 14px; }
        .meta { width: 100%; border-collapse: collapse; margin-bottom: 14px; font-size: 10.5pt; }
        .meta td { padding: 3px 6px; vertical-align: top; }
        .meta .m-lbl { width: 170px; font-weight: 700; }
        .meta .m-col { width: 14px; text-align: center; }
        .section-title { font-weight: 700; font-size: 11pt; margin: 14px 0 6px; border-bottom: 1px solid #cbd5e1; padding-bottom: 3px; }
        .pelaksana-list { margin: 4px 0 10px 18px; padding: 0; }
        .pelaksana-list li { margin-bottom: 3px; }
        .report-body { text-align: justify; margin: 6px 0 14px; }
        .report-body p { margin: 0 0 8px; }
        .photo-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 12px; margin-top: 8px; break-inside: avoid; }
        .photo-card { border: 1px solid #cbd5e1; padding: 6px; text-align: center; break-inside: avoid; }
        .photo-card img { width: 100%; max-height: 210px; object-fit: cover; display: block; }
        .photo-cap { font-size: 8.5pt; font-family: Arial, sans-serif; color: #475569; margin-top: 4px; word-break: break-all; }
        .sig-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 22px 28px; margin-top: 28px; break-inside: avoid; }
        .sig-box { text-align: center; font-size: 10.5pt; }
        .sig-space { height: 58px; }
    `;

    const pelaksanaHtml =
        scopedOfficers.length > 0
            ? `<ol class="pelaksana-list">${scopedOfficers
                  .map(
                      (o) =>
                          `<li><strong>${escapeHtml(o.name)}</strong>${o.nip ? ` (NIP. ${escapeHtml(o.nip)})` : ''}${o.position ? ` — ${escapeHtml(o.position)}` : ''}</li>`
                  )
                  .join('')}</ol>`
            : '<p>-</p>';

    const sigBlock =
        scopedOfficers.length > 0
            ? `
                <div class="sig-grid">
                    ${scopedOfficers
                        .map(
                            (o, idx) => `
                            <div class="sig-box">
                                <div>Pelaksana ${scopedOfficers.length > 1 ? idx + 1 : 'SPD'},</div>
                                <div class="sig-space"></div>
                                <div style="font-weight:700;text-decoration:underline;">${escapeHtml(o.name)}</div>
                                <div>${o.nip ? `NIP. ${escapeHtml(o.nip)}` : escapeHtml(o.position || '-')}</div>
                            </div>
                        `
                        )
                        .join('')}
                </div>
            `
            : '';

    const body = `
        <div class="kop">
            <div class="instansi">KEMENTERIAN KETENAGAKERJAAN REPUBLIK INDONESIA</div>
            <div class="unit">SEKRETARIAT JENDERAL</div>
            <div class="addr">Jl. Jend. Gatot Subroto Kav. 51 Jakarta Selatan 12950</div>
        </div>
        <h1>${escapeHtml(subtitle)}</h1>
        <table class="meta">
            <tr><td class="m-lbl">Nomor Surat Tugas</td><td class="m-col">:</td><td>${escapeHtml(stInfo.number || '-')}</td></tr>
            <tr><td class="m-lbl">Tanggal Surat Tugas</td><td class="m-col">:</td><td>${escapeHtml(formatDateIndo(stInfo.date || row.serviceDate))}</td></tr>
            <tr><td class="m-lbl">Kegiatan / Tujuan</td><td class="m-col">:</td><td>${escapeHtml(stInfo.purpose || row.activityName || '-')}</td></tr>
            ${row.accompaniedOfficial ? `<tr><td class="m-lbl">Pejabat Didampingi</td><td class="m-col">:</td><td>${escapeHtml(row.accompaniedOfficial)}</td></tr>` : ''}
            <tr><td class="m-lbl">Lokasi</td><td class="m-col">:</td><td>DKI Jakarta &middot; ${escapeHtml(row.location || '-')}</td></tr>
            <tr><td class="m-lbl">Tanggal Pelaksanaan</td><td class="m-col">:</td><td>${escapeHtml(formatDateIndo(row.serviceDate))}</td></tr>
        </table>
        <div class="section-title">I. Pelaksana Perjalanan Dinas</div>
        ${pelaksanaHtml}
        <div class="section-title">II. Hasil Pelaksanaan Kegiatan</div>
        <div class="report-body">${sanitizeRichReportHtml(rawReportText)}</div>
        ${
            photoItems
                ? `<div class="section-title">III. Dokumentasi Kegiatan</div><div class="photo-grid">${photoItems}</div>`
                : ''
        }
        ${sigBlock}
    `;

    openDocumentPrintWindow(`Laporan Dalkot ${row.businessId}`, css, body);
}

/**
 * Print Laporan Perjalanan Dinas Dalam Kota beserta blok tanda tangan setiap Pelaksana SPD.
 */
export function printTravelReport(row: DalkotRecord) {
    printLaporanDalkot(row, 'staff');
}

/**
 * Print Template 3 (A4 Portrait — disamakan formatnya dengan "Berkas Luar Kota - rincian pembayaran.docx"):
 * "RINCIAN BIAYA PERJALANAN DINAS" per pelaksana + "PERHITUNGAN SPPD RAMPUNG".
 */
export function printRincianBiaya(
    row: DalkotRecord,
    targetEmployeeKeys?: string[],
    overrides?: Partial<DalkotSignatories>
) {
    const allOfficers = aggregateDalkotOfficers(row);
    if (allOfficers.length === 0) {
        toast.error('Belum ada petugas pelaksana pada perjalanan dinas ini.');
        return;
    }

    let selected = allOfficers;
    if (targetEmployeeKeys && targetEmployeeKeys.length > 0) {
        const keySet = new Set(targetEmployeeKeys.map((k) => String(k)));
        selected = allOfficers.filter(
            (o) =>
                keySet.has(o.key) ||
                (o.employeeId && keySet.has(o.employeeId)) ||
                keySet.has(o.name)
        );
    }

    if (selected.length === 0) {
        toast.error('Petugas pelaksana yang dipilih tidak ditemukan.');
        return;
    }

    const sig = resolveDalkotSignatories(overrides);
    const serviceDateObj = row.serviceDate ? new Date(`${row.serviceDate.slice(0, 10)}T00:00:00`) : new Date();
    const validDateObj = Number.isNaN(serviceDateObj.getTime()) ? new Date() : serviceDateObj;
    const romanMonths = ['', 'I', 'II', 'III', 'IV', 'V', 'VI', 'VII', 'VIII', 'IX', 'X', 'XI', 'XII'];
    const romanMonth = romanMonths[validDateObj.getMonth() + 1] || 'XII';
    const yearStr = String(validDateObj.getFullYear());
    const issueDateIndo = formatDateIndo(row.serviceDate);

    const stakeholderTrimmed = (row.accompaniedOfficial || '').trim();
    const stakeholderPhrase =
        stakeholderTrimmed && stakeholderTrimmed.toLowerCase() !== 'tanpa pimpinan'
            ? ` mendampingi ${stakeholderTrimmed}`
            : '';

    const sheetsHtml = selected
        .map((officer) => {
            const stInfo = resolveOfficerAssignmentLetter(row, officer);
            const lampiranNo = stInfo.number
                ? stInfo.number
                : `1.5/${row.businessId}/UM.06.00/Prot/${romanMonth}/${yearStr}`;
            const lampiranTanggal = formatDateIndo(stInfo.date || row.serviceDate);
            const activityRaw = (stInfo.purpose || '-').trim();
            const activityPhrase = /^\s*dalam\s+rangka/i.test(activityRaw)
                ? activityRaw
                : `dalam rangka ${activityRaw}`;
            const keteranganText = `Biaya Perjalanan Dinas Dalam Kota ${activityPhrase}${stakeholderPhrase} di ${row.location || '-'} selama 1 (Satu) Hari pada tanggal ${issueDateIndo};`;

            const extraInfo = resolveDalkotDocExtra(row, officer);
            const extraCosts = Array.isArray(extraInfo?.additionalCosts)
                ? extraInfo.additionalCosts.filter((c) => Number(c?.amount || 0) > 0 || String(c?.name || '').trim() !== '')
                : [];
            const extraTotal = extraCosts.reduce((s, c) => s + Number(c?.amount || 0), 0);

            const validHotelExtends = (officer.hotelExtends || []).filter((e) => e.amount > 0);
            const totalAmt = officer.grandTotal + extraTotal;
            const totalFormatted = totalAmt > 0 ? fmtNum(totalAmt) : '-';
            const terbilangUpper = formatTerbilangRupiah(totalAmt).toUpperCase();
            const rowSpanCount =
                3 +
                (officer.primaryHotel > 0 ? 1 : 0) +
                validHotelExtends.length +
                (officer.repRate > 0 ? 1 : 0) +
                extraCosts.length;

            let nextItemNo = 3;
            const primaryHotelRowHtml =
                officer.primaryHotel > 0
                    ? `
                        <tr>
                            <td class="c-no">${nextItemNo++}</td>
                            <td>
                                <div>- Penginapan / Hotel</div>
                                <div class="sub-rate">${officer.hotelDays} malam &times; Rp ${fmtNum(officer.hotelRate)}</div>
                            </td>
                            <td class="c-amt">
                                <div class="rp-flex">
                                    <span>Rp</span>
                                    <span>${fmtNum(officer.primaryHotel)}</span>
                                </div>
                            </td>
                        </tr>
                    `
                    : '';

            const extendHotelRowsHtml = validHotelExtends
                .map(
                    (ext) => `
                        <tr>
                            <td class="c-no">${nextItemNo++}</td>
                            <td>
                                <div>- Extend Penginapan</div>
                                <div class="sub-rate">${ext.hotelDays} malam &times; Rp ${fmtNum(ext.hotelRate)}</div>
                            </td>
                            <td class="c-amt">
                                <div class="rp-flex">
                                    <span>Rp</span>
                                    <span>${fmtNum(ext.amount)}</span>
                                </div>
                            </td>
                        </tr>
                    `
                )
                .join('');

            const hotelRowHtml = `${primaryHotelRowHtml}${extendHotelRowsHtml}`;

            const repRowHtml =
                officer.repRate > 0
                    ? `
                        <tr>
                            <td class="c-no">${nextItemNo++}</td>
                            <td>
                                <div>- Uang Representasi (${escapeHtml(officer.repLabel || 'Pimpinan')})</div>
                                <div class="sub-rate">1 hari &times; Rp ${fmtNum(officer.repRate)}</div>
                            </td>
                            <td class="c-amt">
                                <div class="rp-flex">
                                    <span>Rp</span>
                                    <span>${fmtNum(officer.repRate)}</span>
                                </div>
                            </td>
                        </tr>
                    `
                    : '';

            const extraRowsHtml = extraCosts
                .map((ec) => {
                    const idxNo = nextItemNo++;
                    const ecAmt = Number(ec.amount || 0);
                    return `
                        <tr>
                            <td class="c-no">${idxNo}</td>
                            <td>- ${escapeHtml(ec.name || 'Biaya Tambahan')}</td>
                            <td class="c-amt">
                                <div class="rp-flex">
                                    <span>Rp</span>
                                    <span>${ecAmt > 0 ? fmtNum(ecAmt) : '-'}</span>
                                </div>
                            </td>
                        </tr>
                    `;
                })
                .join('');

            return `
                <section class="rincian-sheet">
                    <h1>RINCIAN BIAYA PERJALANAN DINAS</h1>

                    <table class="header-meta">
                        <tr>
                            <td class="hm-label">Lampiran SPPD Nomor</td>
                            <td class="hm-colon">:</td>
                            <td>${escapeHtml(lampiranNo)}</td>
                        </tr>
                        <tr>
                            <td class="hm-label">Tanggal</td>
                            <td class="hm-colon">:</td>
                            <td>${escapeHtml(lampiranTanggal)}</td>
                        </tr>
                    </table>

                    <table class="rb-table">
                        <thead>
                            <tr>
                                <th style="width:36px;">NO</th>
                                <th style="width:40%;">PERINCIAN BIAYA</th>
                                <th style="width:20%;">JUMLAH</th>
                                <th>KETERANGAN</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td class="c-no"><strong>A</strong></td>
                                <td><strong>Transport Dalam Kota</strong></td>
                                <td class="c-amt"></td>
                                <td rowspan="${rowSpanCount}" class="c-ket">${escapeHtml(keteranganText)}</td>
                            </tr>
                            <tr>
                                <td class="c-no">1</td>
                                <td>- Transport Dalam Kota (SPJ)</td>
                                <td class="c-amt">
                                    <div class="rp-flex">
                                        <span>Rp</span>
                                        <span>${officer.transport > 0 ? fmtNum(officer.transport) : '-'}</span>
                                    </div>
                                </td>
                            </tr>
                            <tr>
                                <td class="c-no">2</td>
                                <td>
                                    <div>- Uang Harian</div>
                                    ${
                                        officer.harian > 0
                                            ? `<div class="sub-rate">1 hari &times; Rp ${fmtNum(officer.harian)}</div>`
                                            : ''
                                    }
                                </td>
                                <td class="c-amt">
                                    <div class="rp-flex">
                                        <span>Rp</span>
                                        <span>${officer.harian > 0 ? fmtNum(officer.harian) : '-'}</span>
                                    </div>
                                </td>
                            </tr>
                            ${hotelRowHtml}
                            ${repRowHtml}
                            ${extraRowsHtml}
                        </tbody>
                        <tfoot>
                            <tr>
                                <td colspan="2" style="text-align:right;font-weight:700;">JUMLAH :</td>
                                <td class="c-amt" style="font-weight:700;">
                                    <div class="rp-flex">
                                        <span>Rp</span>
                                        <span>${totalFormatted}</span>
                                    </div>
                                </td>
                                <td></td>
                            </tr>
                            <tr>
                                <td colspan="4" class="terbilang-cell">
                                    Terbilang : ${escapeHtml(terbilangUpper)}
                                </td>
                            </tr>
                        </tfoot>
                    </table>

                    <div class="sig-date-right">Jakarta, ${escapeHtml(issueDateIndo)}</div>

                    <div class="sig-two-top">
                        <div>
                            <div>Telah dibayar sejumlah</div>
                            <div><strong>Rp. ${totalFormatted}</strong></div>
                            <div style="margin-top:4px;">Bendahara Pengeluaran Pembantu</div>
                            <div>Biro Umum Tahun ${escapeHtml(yearStr)}</div>
                            <div class="sig-space"></div>
                            <div class="sig-name">${escapeHtml(sig.bendaharaName)}</div>
                            <div>NIP. ${escapeHtml(sig.bendaharaNip)}</div>
                        </div>
                        <div>
                            <div>Telah menerima jumlah uang sebesar</div>
                            <div><strong>Rp. ${totalFormatted}</strong></div>
                            <div style="margin-top:4px;">Yang menerima,</div>
                            <div>&nbsp;</div>
                            <div class="sig-space"></div>
                            <div class="sig-name">${escapeHtml(officer.name)}</div>
                            <div>NIP. ${escapeHtml(officer.nip || '-')}</div>
                        </div>
                    </div>

                    <hr class="rampung-divider" />

                    <div class="rampung-section">
                        <h2>PERHITUNGAN SPPD RAMPUNG</h2>

                        <table class="rampung-table">
                            <tr>
                                <td class="r-label">Ditetapkan sejumlah</td>
                                <td class="r-colon">:</td>
                                <td class="r-rp">Rp</td>
                                <td class="r-val">${totalFormatted},-</td>
                            </tr>
                            <tr>
                                <td class="r-label">Yang telah dibayar semula</td>
                                <td class="r-colon">:</td>
                                <td class="r-rp">Rp</td>
                                <td class="r-val">${totalFormatted},-</td>
                            </tr>
                            <tr class="r-last">
                                <td class="r-label">Sisa kurang/lebih</td>
                                <td class="r-colon">:</td>
                                <td class="r-rp">Rp</td>
                                <td class="r-val">0,-</td>
                            </tr>
                        </table>

                        <div class="ppk-block">
                            <div>Pejabat Pembuat Komitmen</div>
                            <div>Biro Umum Sekretariat Jenderal</div>
                            <div class="sig-space"></div>
                            <div class="sig-name">${escapeHtml(sig.ppkName)}</div>
                            <div>NIP. ${escapeHtml(sig.ppkNip)}</div>
                        </div>
                    </div>
                </section>
            `;
        })
        .join('');

    const css = `
        @page { size: A4 portrait; margin: 15mm 16mm; }
        body { font-family: Arial, sans-serif; font-size: 10pt; line-height: 1.4; color: #000; }
        .rincian-sheet { break-after: page; page-break-after: always; }
        .rincian-sheet:last-child { break-after: auto; page-break-after: auto; }
        h1 {
            text-align: center;
            font-size: 12pt;
            font-weight: 700;
            text-decoration: underline;
            margin: 0 0 14px;
            letter-spacing: 0.4px;
        }
        .header-meta { border-collapse: collapse; margin-bottom: 12px; font-size: 9.5pt; }
        .header-meta td { border: none; padding: 2px 4px; vertical-align: top; }
        .hm-label { width: 155px; }
        .hm-colon { width: 14px; text-align: center; }
        .rb-table { width: 100%; border-collapse: collapse; border: 1.5px solid #000; font-size: 9.5pt; }
        .rb-table th, .rb-table td { border: 1px solid #000; padding: 6px 8px; vertical-align: top; }
        .rb-table thead th { text-align: center; font-weight: 700; background: #f8fafc; }
        .c-no { text-align: center; }
        .c-amt { white-space: nowrap; font-variant-numeric: tabular-nums; }
        .c-ket { vertical-align: top; text-align: left; line-height: 1.45; }
        .sub-rate { padding-left: 10px; font-size: 8.5pt; color: #1e293b; margin-top: 2px; }
        .rp-flex { display: flex; justify-content: space-between; align-items: center; gap: 6px; }
        .terbilang-cell { font-weight: 700; padding: 7px 8px; font-size: 9pt; }
        .sig-date-right { text-align: right; margin: 14px 48px 4px 0; font-size: 9.5pt; }
        .sig-two-top {
            display: grid;
            grid-template-columns: 52% 48%;
            gap: 12px;
            font-size: 9.5pt;
            break-inside: avoid;
        }
        .sig-space { height: 56px; }
        .sig-name { font-weight: 700; text-decoration: underline; }
        .rampung-divider { border: none; border-top: 1.5px solid #000; margin: 18px 0 14px; }
        .rampung-section { break-inside: avoid; }
        .rampung-section h2 {
            text-align: center;
            font-size: 11pt;
            font-weight: 700;
            margin: 0 0 12px;
            letter-spacing: 0.3px;
        }
        .rampung-table { border-collapse: collapse; margin-left: 24px; font-size: 9.5pt; }
        .rampung-table td { padding: 3px 6px; border: none; }
        .r-label { width: 190px; }
        .r-colon { width: 14px; text-align: center; }
        .r-rp { width: 28px; }
        .r-val { width: 110px; text-align: right; font-variant-numeric: tabular-nums; font-weight: 600; }
        .r-last td { border-top: 1px solid #000; padding-top: 5px; }
        .ppk-block { margin-left: 52%; margin-top: 18px; font-size: 9.5pt; }
    `;

    openDocumentPrintWindow(`Rincian Biaya ${row.businessId}`, css, sheetsHtml);
}
