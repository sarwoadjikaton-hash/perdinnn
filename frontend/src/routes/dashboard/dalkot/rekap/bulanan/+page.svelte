<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import {
        ArrowLeft,
        Filter,
        LoaderCircle,
        Printer,
        RefreshCcw
    } from 'lucide-svelte';
    import { api } from '$lib/shared/api';
    import SkeletonTable from '$lib/shared/ui/loader/SkeletonTable.svelte';
    import type {
        DalkotMonthlySPJRecapResponse,
        DalkotMonthlySPJRecapRow
    } from '$lib/shared/api/types';
    import { toast } from '$lib/shared/stores/toast';

    const monthNames = [
        'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
        'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
    ];

    const now = new Date();

    const emptyRecap = (): DalkotMonthlySPJRecapResponse => ({
        month: now.getMonth() + 1,
        year: now.getFullYear(),
        account: '026.01.WA.2158.EBA.994.002.S.524113',
        title: 'Penerimaan biaya perjalanan dinas dalam kota protokol yang telah melaksanakan persiapan kegiatan Menteri Ketenagakerjaan dan Wakil Menteri Ketenagakerjaan RI',
        rows: [],
        summary: { totalOfficers: 0, totalDays: 0, totalAmount: 0 }
    });

    let selectedMonth = now.getMonth() + 1;
    let selectedYear = now.getFullYear();
    let recap = emptyRecap();
    let loading = true;
    let loadError = '';

    $: activePeriod = `${monthNames[(recap.month || 1) - 1]} ${recap.year}`;

    onMount(async () => {
        readFiltersFromURL();
        await loadRecap();
    });

    function readFiltersFromURL() {
        const params = new URLSearchParams(window.location.search);
        const month = Number(params.get('month'));
        const year = Number(params.get('year'));
        if (month >= 1 && month <= 12) selectedMonth = month;
        if (year >= 2020 && year <= 2100) selectedYear = year;
    }

    async function loadRecap() {
        if (selectedMonth < 1 || selectedMonth > 12) {
            toast.error('Bulan rekap tidak valid.');
            return;
        }
        if (selectedYear < 2020 || selectedYear > 2100) {
            toast.error('Tahun rekap harus berada antara 2020 dan 2100.');
            return;
        }

        loading = true;
        loadError = '';
        try {
            recap = await api.getDalkotMonthlySPJRecap({
                month: selectedMonth,
                year: selectedYear
            });
            const params = new URLSearchParams({
                month: String(selectedMonth),
                year: String(selectedYear)
            });
            window.history.replaceState({}, '', `${window.location.pathname}?${params.toString()}`);
        } catch (error) {
            loadError = error instanceof Error ? error.message : 'Rekap bulanan SPJ gagal dimuat.';
            toast.error(loadError);
        } finally {
            loading = false;
        }
    }

    async function resetFilters() {
        selectedMonth = now.getMonth() + 1;
        selectedYear = now.getFullYear();
        await loadRecap();
    }

    function formatRupiah(value: number): string {
        return new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            maximumFractionDigits: 0
        }).format(Number(value || 0));
    }

    function formatRupiahCompact(value: number): string {
        return `Rp${new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 }).format(Number(value || 0))}`;
    }

    function formatMonthlyDates(dates: string[]): string {
        const days = Array.from(new Set(dates.map((date) => Number(date.slice(8, 10))).filter(Boolean))).sort((a, b) => a - b);
        return days.length ? `${days.join(', ')} ${activePeriod}` : '-';
    }

    function formatDate(value?: string | null): string {
        if (!value) return '-';
        const date = new Date(`${value.slice(0, 10)}T00:00:00`);
        if (Number.isNaN(date.getTime())) return value;
        return new Intl.DateTimeFormat('id-ID', {
            day: '2-digit',
            month: 'long',
            year: 'numeric'
        }).format(date);
    }

    function formatShortDate(value?: string | null): string {
        if (!value) return '-';
        const date = new Date(`${value.slice(0, 10)}T00:00:00`);
        if (Number.isNaN(date.getTime())) return value;
        return new Intl.DateTimeFormat('id-ID', {
            day: '2-digit', month: '2-digit', year: 'numeric'
        }).format(date);
    }

    function escapeHtml(value: unknown): string {
        return String(value ?? '')
            .replaceAll('&', '&amp;')
            .replaceAll('<', '&lt;')
            .replaceAll('>', '&gt;')
            .replaceAll('"', '&quot;')
            .replaceAll("'", '&#039;');
    }

    function printOfficialFormat() {
        const printWindow = window.open('', '_blank', 'width=1300,height=850');
        if (!printWindow) {
            toast.error('Pop-up cetak diblokir oleh browser.');
            return;
        }

        const rowsHtml = recap.rows.length
            ? recap.rows.map((row, index) => printRow(row, index)).join('')
            : `<tr class="empty"><td colspan="14">Tidak ada data petugas SPJ untuk periode ${escapeHtml(activePeriod)}.</td></tr>`;

        printWindow.document.open();
        printWindow.document.write(`<!doctype html>
<html lang="id">
<head>
    <meta charset="utf-8">
    <title>Rekap Bulanan SPJ Dalkot - ${escapeHtml(activePeriod)}</title>
    <style>
        @page { size: A4 landscape; margin: 8mm 7mm; }
        * { box-sizing: border-box; }
        body { margin: 0; background: #fff; color: #000; font-family: Arial, Helvetica, sans-serif; font-size: 9px; }
        .sheet { width: 100%; margin: 0 auto; }
        .heading { display: grid; grid-template-columns: 18% 64% 18%; align-items: start; min-height: 42px; margin-bottom: 3px; }
        .period { padding-top: 1px; font-size: 9px; font-weight: 400; text-align: center; }
        .title { padding: 0 6px; font-size: 10px; font-weight: 700; line-height: 1.25; text-align: center; }
        .account { margin: 2px 0 1px; font-size: 10px; font-weight: 700; }
        table { width: 100%; border-collapse: collapse; table-layout: fixed; }
        th, td { padding: 4px 3px; border: 1px solid #000; vertical-align: middle; }
        th { font-weight: 700; line-height: 1.15; text-align: center; }
        tbody td { height: 38px; }
        .c-no { width: 3.2%; } .c-name { width: 18.5%; } .c-gol { width: 5%; } .c-date { width: 17%; }
        .c-tarif { width: 8%; } .c-symbol { width: 3%; } .c-count { width: 3.5%; } .c-unit { width: 4.5%; }
        .c-equal { width: 2.5%; } .c-subtotal { width: 7%; } .c-received { width: 7%; } .c-sign { width: 12%; }
        .c-st { width: 5.5%; } .c-st-date { width: 5.5%; }
        .center { text-align: center; } .right { text-align: right; white-space: nowrap; }
        .name, .dates { line-height: 1.25; text-align: center; } .signature { padding: 4px 6px; }
        .signature span { display: block; } .signature .even { text-align: right; }
        .small { font-size: 8px; line-height: 1.2; word-break: break-word; }
        .total td { height: auto; min-height: 24px; font-weight: 700; }
        .empty td { height: 50px; text-align: center; }
        @media print { body { -webkit-print-color-adjust: exact; print-color-adjust: exact; } }
    </style>
</head>
<body onload="window.print()">
<main class="sheet">
    <div class="heading"><div class="period">${escapeHtml(activePeriod)}</div><div class="title">Daftar: ${escapeHtml(recap.title)}</div><div></div></div>
    <div class="account">Akun: ${escapeHtml(recap.account)}</div>
    <table>
        <colgroup><col class="c-no"><col class="c-name"><col class="c-gol"><col class="c-date"><col class="c-tarif"><col class="c-symbol"><col class="c-count"><col class="c-unit"><col class="c-equal"><col class="c-subtotal"><col class="c-received"><col class="c-sign"><col class="c-st"><col class="c-st-date"></colgroup>
        <thead><tr><th rowspan="2">NO.</th><th rowspan="2">NAMA</th><th rowspan="2">GOL</th><th rowspan="2">TANGGAL</th><th colspan="6">TRANSPORT DALAM KOTA</th><th rowspan="2">JUMLAH YANG<br>DITERIMA</th><th rowspan="2">TANDA TANGAN</th><th rowspan="2">NO ST</th><th rowspan="2">TGL ST</th></tr><tr><th></th><th></th><th></th><th></th><th></th><th></th></tr></thead>
        <tbody>${rowsHtml}${recap.rows.length ? `<tr class="total"><td colspan="6" class="right">TOTAL</td><td class="center">${recap.summary.totalDays}</td><td colspan="2"></td><td class="right">${escapeHtml(formatRupiahCompact(recap.summary.totalAmount))}</td><td class="right">${escapeHtml(formatRupiahCompact(recap.summary.totalAmount))}</td><td colspan="3"></td></tr>` : ''}</tbody>
    </table>
</main>
</body>
</html>`);
        printWindow.document.close();
        printWindow.focus();
    }

    function printRow(row: DalkotMonthlySPJRecapRow, index: number): string {
        const letters = row.assignmentLetterNumbers.length
            ? row.assignmentLetterNumbers.map(escapeHtml).join('<br>')
            : '-';
        const letterDates = row.assignmentLetterDates.length
            ? row.assignmentLetterDates.map((date) => escapeHtml(formatShortDate(date))).join('<br>')
            : '-';
        return `<tr>
            <td class="center">${index + 1}</td>
            <td class="name">${escapeHtml(row.name)}</td>
            <td class="center">${escapeHtml(row.grade || '-')}</td>
            <td class="dates">${escapeHtml(formatMonthlyDates(row.dates))}</td>
            <td class="right">${escapeHtml(formatRupiahCompact(row.rate))}</td>
            <td class="center">x</td>
            <td class="center">${row.totalDays}</td>
            <td class="center">Hari</td>
            <td class="center">=</td>
            <td class="right">${escapeHtml(formatRupiahCompact(row.totalAmount))}</td>
            <td class="right">${escapeHtml(formatRupiahCompact(row.totalAmount))}</td>
            <td class="signature"><span class="${(index + 1) % 2 === 0 ? 'even' : ''}">${index + 1}</span></td>
            <td class="center small">${letters}</td>
            <td class="center small">${letterDates}</td>
        </tr>`;
    }
</script>

<svelte:head>
    <title>Rekap Bulanan SPJ Dalkot | SIPERDIN</title>
</svelte:head>

<main class="space-y-6 pb-20">
    <!-- Header -->
    <section class="bg-white border border-[#E4DCCE] border-l-[3px] border-l-[#1B2856] rounded-xl px-6 py-5 flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div class="space-y-1">
            <p class="text-xs font-medium text-[#6E7894]">Dinas Dalam Kota · Rekap bulanan SPJ</p>
            <h1 class="text-2xl font-semibold tracking-tight text-[#1B2856]">Rekap Bulanan Dalkot</h1>
            <p class="text-sm text-[#4A5575] max-w-2xl">
                Petugas SPJ dikelompokkan per nama dalam satu bulan, lalu total harinya dikalikan tarif transport dalam kota.
            </p>
        </div>
        <div class="no-print flex flex-wrap items-center gap-2.5 shrink-0">
            <button
                class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-[#1B2856] bg-white border border-[#E4DCCE] rounded-lg hover:bg-[#EFE9DE] transition-colors cursor-pointer"
                type="button"
                on:click={() => goto(`/dashboard/dalkot/rekap?month=${recap.month}&year=${recap.year}`)}
            >
                <ArrowLeft size={15} /> Rekap Riil
            </button>
            <button
                class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-white bg-[#1B2856] hover:bg-[#131D42] rounded-lg transition-colors cursor-pointer"
                type="button"
                on:click={printOfficialFormat}
            >
                <Printer size={15} /> Cetak Format Resmi
            </button>
        </div>
    </section>

    <!-- Filter periode -->
    <section class="bg-white border border-[#E4DCCE] rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-[#E4DCCE]">
            <h2 class="text-base font-semibold text-[#1B2856]">Periode rekap</h2>
            <p class="text-xs text-[#4A5575] mt-0.5">
                Satu petugas tampil satu baris; seluruh tanggal tugas pada bulan terpilih digabung otomatis.
            </p>
        </div>
        <form class="p-6 grid grid-cols-1 md:grid-cols-3 gap-4 items-end" on:submit|preventDefault={loadRecap}>
            <div>
                <label class="block text-xs font-medium text-[#4A5575] mb-1.5" for="bulanan-bulan">Bulan</label>
                <select
                    class="w-full h-10 px-3 text-sm text-[#1B2856] bg-white border border-[#E4DCCE] rounded-lg focus:outline-none focus:border-[#1B2856]"
                    id="bulanan-bulan"
                    bind:value={selectedMonth}
                    disabled={loading}
                >
                    {#each monthNames as month, index}<option value={index + 1}>{month}</option>{/each}
                </select>
            </div>
            <div>
                <label class="block text-xs font-medium text-[#4A5575] mb-1.5" for="bulanan-tahun">Tahun</label>
                <input
                    class="w-full h-10 px-3 text-sm font-mono tabular-nums text-[#1B2856] bg-white border border-[#E4DCCE] rounded-lg focus:outline-none focus:border-[#1B2856]"
                    id="bulanan-tahun"
                    type="number"
                    min="2020"
                    max="2100"
                    bind:value={selectedYear}
                    disabled={loading}
                />
            </div>
            <div class="flex items-center gap-2">
                <button
                    class="flex-1 inline-flex items-center justify-center gap-2 h-10 px-4 text-sm font-medium text-white bg-[#1B2856] hover:bg-[#131D42] rounded-lg transition-colors disabled:opacity-60 cursor-pointer"
                    type="submit"
                    disabled={loading}
                >
                    {#if loading}<LoaderCircle class="animate-spin" size={15} />{:else}<Filter size={15} />{/if} Tampilkan
                </button>
                <button
                    class="inline-flex items-center justify-center gap-1.5 h-10 px-3.5 text-sm font-medium text-[#4A5575] bg-[#EFE9DE] hover:bg-[#E4DCCE] rounded-lg transition-colors disabled:opacity-60 cursor-pointer"
                    type="button"
                    on:click={resetFilters}
                    disabled={loading}
                >
                    <RefreshCcw size={14} /> Reset
                </button>
            </div>
        </form>
    </section>

    {#if loadError}
        <section class="px-4 py-3 text-sm text-[#991b1b] bg-[#fef2f2] border border-[#fecaca] rounded-xl" role="alert">
            {loadError}
        </section>
    {/if}

    <!-- Ringkasan -->
    <section class="grid grid-cols-1 gap-4 md:grid-cols-3">
        <div class="bg-white border border-[#E4DCCE] rounded-xl p-5">
            <p class="text-xs font-medium text-[#4A5575]">Jumlah petugas</p>
            <p class="text-2xl font-mono font-semibold tabular-nums text-[#1B2856] mt-1.5">{recap.summary.totalOfficers}</p>
            <p class="text-xs text-[#6E7894] mt-1">Petugas SPJ pada periode aktif</p>
        </div>
        <div class="bg-white border border-[#E4DCCE] rounded-xl p-5">
            <p class="text-xs font-medium text-[#4A5575]">Total hari</p>
            <p class="text-2xl font-mono font-semibold tabular-nums text-[#1B2856] mt-1.5">{recap.summary.totalDays}</p>
            <p class="text-xs text-[#6E7894] mt-1">Akumulasi hari penugasan</p>
        </div>
        <div class="bg-white border border-[#E4DCCE] rounded-xl p-5">
            <p class="text-xs font-medium text-[#4A5575]">Total pembayaran</p>
            <p class="text-2xl font-mono font-semibold tabular-nums text-[#1B2856] mt-1.5">{formatRupiah(recap.summary.totalAmount)}</p>
            <p class="text-xs text-[#6E7894] mt-1">Tarif SPJ {formatRupiah(170000)} per hari</p>
        </div>
    </section>

    <!-- Pratinjau format resmi -->
    <section class="bg-white border border-[#E4DCCE] rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-[#E4DCCE]">
            <h2 class="text-base font-semibold text-[#1B2856]">Daftar Penerimaan Biaya Perjalanan Dinas</h2>
            <p class="text-xs text-[#4A5575] mt-0.5">
                Rekap ini hanya mengambil daftar <strong class="font-semibold text-[#1B2856]">Petugas SPJ</strong> dari pengajuan berjenis SPJ RILL.
            </p>
        </div>
        <div class="p-6">
            <div class="monthly-report-heading">
                <div class="monthly-report-heading__period text-sm text-[#1B2856]">{activePeriod}</div>
                <div class="monthly-report-heading__title text-sm text-[#1B2856]">Daftar: {recap.title}</div>
                <div></div>
            </div>
            <div class="monthly-report-account font-mono text-xs text-[#4A5575]">Akun: {recap.account}</div>
            <div class="overflow-x-auto">
                <table class="monthly-spj-table min-w-[1450px]">
                    <thead>
                        <tr><th rowspan="2">NO.</th><th rowspan="2">NAMA</th><th rowspan="2">GOL</th><th rowspan="2">TANGGAL</th><th colspan="6">TRANSPORT DALAM KOTA</th><th rowspan="2">JUMLAH YANG<br />DITERIMA</th><th rowspan="2">TANDA TANGAN</th><th rowspan="2">NO ST</th><th rowspan="2">TGL ST</th></tr>
                        <tr><th>Tarif</th><th></th><th>Jumlah</th><th>Satuan</th><th></th><th>Total</th></tr>
                    </thead>
                    <tbody>
                        {#if loading}
                            <tr><td colspan="14" class="p-0"><SkeletonTable rows={6} /></td></tr>
                        {:else if recap.rows.length === 0}
                            <tr><td colspan="14" class="dalkot-empty">Belum ada petugas SPJ untuk periode {activePeriod}.</td></tr>
                        {:else}
                            {#each recap.rows as row, index}
                                <tr>
                                    <td class="num font-mono">{index + 1}</td>
                                    <td class="name">{row.name}</td>
                                    <td class="num font-mono">{row.grade || '-'}</td>
                                    <td class="dates">{formatMonthlyDates(row.dates)}</td>
                                    <td class="money font-mono">{formatRupiahCompact(row.rate)}</td>
                                    <td class="num">x</td>
                                    <td class="num font-mono">{row.totalDays}</td>
                                    <td class="num">Hari</td>
                                    <td class="num">=</td>
                                    <td class="money font-mono">{formatRupiahCompact(row.totalAmount)}</td>
                                    <td class="money font-mono">{formatRupiahCompact(row.totalAmount)}</td>
                                    <td class="signature-cell"><span class:even={(index + 1) % 2 === 0} class="signature-no font-mono">{index + 1}</span></td>
                                    <td class="num font-mono text-xs">{#if row.assignmentLetterNumbers.length}{#each row.assignmentLetterNumbers as letter}{letter}<br />{/each}{:else}-{/if}</td>
                                    <td class="num text-xs">{#if row.assignmentLetterDates.length}{#each row.assignmentLetterDates as date}{formatDate(date)}<br />{/each}{:else}-{/if}</td>
                                </tr>
                            {/each}
                            <tr class="total-row"><td colspan="6" class="text-right">TOTAL</td><td class="num font-mono">{recap.summary.totalDays}</td><td colspan="2"></td><td class="money font-mono">{formatRupiahCompact(recap.summary.totalAmount)}</td><td class="money font-mono">{formatRupiahCompact(recap.summary.totalAmount)}</td><td colspan="3"></td></tr>
                        {/if}
                    </tbody>
                </table>
            </div>
        </div>
    </section>
</main>

<style>
    .monthly-report-heading { display: grid; grid-template-columns: minmax(130px,.45fr) minmax(420px,1.7fr) minmax(130px,.45fr); align-items: start; gap: 18px; padding: 0 2px 14px; }
    .monthly-report-heading__period { font-weight: 600; text-align: center; }
    .monthly-report-heading__title { font-weight: 600; line-height: 1.4; text-align: center; }
    .monthly-report-account { padding: 0 2px 10px; font-weight: 500; }
    .monthly-spj-table { width: 100%; border-collapse: collapse; color: #1B2856; font-size: 12px; }
    .monthly-spj-table th, .monthly-spj-table td { padding: 9px 7px; border: 1px solid #D5CBB8; vertical-align: middle; }
    .monthly-spj-table thead th { color: #1B2856; background: #F7F3EB; font-size: 11px; font-weight: 600; line-height: 1.25; text-align: center; }
    .monthly-spj-table tbody td { background: #fff; }
    .monthly-spj-table .num { text-align: center; white-space: nowrap; }
    .monthly-spj-table .money { text-align: right; white-space: nowrap; font-variant-numeric: tabular-nums; }
    .monthly-spj-table .dates { min-width: 220px; line-height: 1.45; text-align: center; }
    .monthly-spj-table .name { min-width: 180px; font-weight: 500; text-align: center; }
    .monthly-spj-table .signature-cell { min-width: 120px; }
    .signature-no { display: block; font-weight: 500; }
    .signature-no.even { text-align: right; }
    .total-row td { font-weight: 600; background: #EFE9DE; }
    .dalkot-empty { padding: 40px 20px !important; color: #6E7894 !important; text-align: center; }
    @media (max-width: 900px) { .monthly-report-heading { grid-template-columns: 1fr; } .monthly-report-heading__period { text-align: left; } }
</style>
