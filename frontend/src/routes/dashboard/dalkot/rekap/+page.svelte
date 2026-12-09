<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import {
        ArrowLeft,
        CalendarDays,
        Filter,
        LoaderCircle,
        Printer,
        RefreshCcw
    } from 'lucide-svelte';
    import { api } from '$lib/shared/api';
    import type {
        DalkotMasterData,
        DalkotRecapResponse,
        DalkotRecapRow,
        DalkotRecapSummary
    } from '$lib/shared/api/types';
    import { toast } from '$lib/shared/stores/toast';

    const monthNames = [
        'Januari',
        'Februari',
        'Maret',
        'April',
        'Mei',
        'Juni',
        'Juli',
        'Agustus',
        'September',
        'Oktober',
        'November',
        'Desember'
    ];

    const now = new Date();

    const emptySummary = (): DalkotRecapSummary => ({
        totalRows: 0,
        totalNominal: 0,
        totalSPJAmount: 0,
        totalRiilAmount: 0,
        balance: 0,
        balanceMinus: false
    });

    const emptyRecap = (): DalkotRecapResponse => ({
        month: now.getMonth() + 1,
        year: now.getFullYear(),
        officerName: '',
        rows: [],
        summary: emptySummary()
    });

    let master: DalkotMasterData | null = null;
    let recap = emptyRecap();
    let selectedMonth = now.getMonth() + 1;
    let selectedYear = now.getFullYear();
    let selectedOfficerId = '';
    let loading = true;
    let loadError = '';

    $: selectedOfficerLabel = recap.officerName || 'Seluruh Petugas Dalkot';
    $: activePeriod = `${monthNames[(recap.month || 1) - 1]} ${recap.year}`;
    $: totalBiayaDalkot = Number(recap.summary.totalSPJAmount || 0) + Number(recap.summary.totalRiilAmount || 0);

    onMount(async () => {
        readFiltersFromURL();
        await loadInitialData();
    });

    function readFiltersFromURL() {
        const params = new URLSearchParams(window.location.search);
        const month = Number(params.get('month'));
        const year = Number(params.get('year'));
        if (month >= 1 && month <= 12) selectedMonth = month;
        if (year >= 2020 && year <= 2100) selectedYear = year;
        selectedOfficerId = params.get('officerId') ?? '';
    }

    async function loadInitialData() {
        loading = true;
        loadError = '';
        try {
            const [masterResult, recapResult] = await Promise.all([
                api.getDalkotMaster(),
                api.getDalkotRecap({
                    month: selectedMonth,
                    year: selectedYear,
                    officerId: selectedOfficerId || undefined
                })
            ]);
            master = masterResult;
            recap = recapResult;
        } catch (error) {
            handleLoadError(error);
        } finally {
            loading = false;
        }
    }

    async function applyFilters() {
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
            recap = await api.getDalkotRecap({
                month: selectedMonth,
                year: selectedYear,
                officerId: selectedOfficerId || undefined
            });
            updateURL();
        } catch (error) {
            handleLoadError(error);
        } finally {
            loading = false;
        }
    }

    async function resetFilters() {
        selectedMonth = now.getMonth() + 1;
        selectedYear = now.getFullYear();
        selectedOfficerId = '';
        await applyFilters();
    }

    function updateURL() {
        const params = new URLSearchParams({
            month: String(selectedMonth),
            year: String(selectedYear)
        });
        if (selectedOfficerId) params.set('officerId', selectedOfficerId);
        window.history.replaceState({}, '', `${window.location.pathname}?${params.toString()}`);
    }

    function handleLoadError(error: unknown) {
        loadError =
            error instanceof Error
                ? error.message
                : 'Rekapitulasi Dalkot gagal dimuat.';
        toast.error(loadError);
    }

    function formatRupiah(value: number): string {
        return new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            maximumFractionDigits: 0
        }).format(Number(value || 0));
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

    function formatDalkotType(value: string): string {
        return value === 'SPJ_RILL' ? 'SPJ RILL' : 'Kebijakan Protokol';
    }

    function escapeHtml(value: unknown): string {
        return String(value ?? '')
            .replaceAll('&', '&amp;')
            .replaceAll('<', '&lt;')
            .replaceAll('>', '&gt;')
            .replaceAll('"', '&quot;')
            .replaceAll("'", '&#039;');
    }

    function openMonthlyRecap() {
        goto(`/dashboard/dalkot/rekap/bulanan?month=${recap.month}&year=${recap.year}`);
    }

    function printRecap() {
        const printWindow = window.open('', '_blank', 'width=1180,height=820');
        if (!printWindow) {
            toast.error('Pop-up cetak diblokir oleh browser.');
            return;
        }

        const rowsHtml = recap.rows.length
            ? recap.rows.map(printRow).join('')
            : '<tr><td colspan="6" class="empty">Tidak ada data untuk filter yang dipilih.</td></tr>';

        printWindow.document.open();
        printWindow.document.write(`<!doctype html>
<html lang="id">
<head>
    <meta charset="utf-8">
    <title>Tanda Terima Pembayaran Dalkot</title>
    <style>
        @page { size: A4 landscape; margin: 12mm; }
        * { box-sizing: border-box; }
        body { margin: 0; color: #111; background: #fff; font-family: Arial, Helvetica, sans-serif; font-size: 10px; }
        .paper { width: 100%; margin: 0 auto; }
        .title h1 { margin: 0 0 14px; font-size: 16px; text-align: left; }
        .receipt { width: 48%; margin-bottom: 15px; padding: 9px 12px; border: 1px solid #000; }
        .receipt p { margin: 3px 0; }
        .receipt span { display: inline-block; width: 90px; }
        table { width: 100%; border-collapse: collapse; table-layout: fixed; }
        th, td { border: 1px solid #000; padding: 7px 6px; vertical-align: middle; }
        th { text-align: center; font-size: 9px; }
        td:last-child { text-align: right; white-space: nowrap; }
        .total td { font-weight: 700; }
        .total td:first-child { text-align: right; }
        .empty { padding: 28px; text-align: center !important; }
        .signature { display: flex; justify-content: flex-end; margin-top: 22px; text-align: center; }
        .signature > div { width: 240px; }
        .signature-space { height: 58px; }
        @media print { body { -webkit-print-color-adjust: exact; print-color-adjust: exact; } }
    </style>
</head>
<body onload="window.print()">
    <main class="paper">
        <div class="title"><h1>TANDA TERIMA PEMBAYARAN DALAM KOTA PROTOKOL</h1></div>
        <div class="receipt">
            <p><span>Nama Petugas</span>: ${escapeHtml(selectedOfficerLabel)}</p>
            <p><span>Periode</span>: ${escapeHtml(activePeriod)}</p>
            <p><span>Tanggal Cetak</span>: ${escapeHtml(formatDate(new Date().toISOString().slice(0, 10)))}</p>
        </div>
        <table>
            <thead><tr><th>Tanggal Pelaksanaan</th><th>Pejabat yang Didampingi</th><th>Kegiatan</th><th>Nama Petugas</th><th>Kategori Dalkot</th><th>Nominal</th></tr></thead>
            <tbody>
                ${rowsHtml}
                <tr class="total"><td colspan="5">TOTAL</td><td>${escapeHtml(formatRupiah(recap.summary.totalNominal))}</td></tr>
            </tbody>
        </table>
        <section class="signature"><div><div class="signature-space"></div><strong contenteditable="true">____________________________</strong><br><small contenteditable="true">Petugas Dalkot</small></div></section>
    </main>
</body>
</html>`);
        printWindow.document.close();
        printWindow.focus();
    }

    function printRow(row: DalkotRecapRow): string {
        return `<tr>
            <td>${escapeHtml(formatDate(row.serviceDate))}</td>
            <td>${escapeHtml(row.accompaniedOfficial)}</td>
            <td>${escapeHtml(row.activityName)}</td>
            <td>${escapeHtml(row.officerName)}</td>
            <td>${escapeHtml(row.category)}</td>
            <td>${escapeHtml(formatRupiah(row.nominal))}</td>
        </tr>`;
    }
</script>

<svelte:head>
    <title>Rekapitulasi Dalkot | SIPERDIN</title>
</svelte:head>

<main class="space-y-6 pb-20">
    <section class="rounded-xl border border-[#e6e3dc] bg-white p-6 shadow-[0_1px_2px_rgba(28,25,23,0.04)] flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div>
            <p class="text-xs text-[#78716c]">Dinas dalam kota • Rekap pembayaran</p>
            <h1 class="mt-1 text-2xl font-medium tracking-[-0.015em] text-[#1c1917]">Tanda terima pembayaran dalam kota</h1>
            <p class="mt-1 text-sm text-[#57534e]">Pilih bulan dan petugas untuk melihat rincian biaya lalu cetak tanda terima</p>
        </div>
        <button class="inline-flex h-9 items-center justify-center gap-2 rounded-lg border border-[#e6e3dc] bg-white px-3.5 text-xs font-medium text-[#1c1917] hover:bg-[#f2f0eb] transition-colors shrink-0" type="button" on:click={() => goto('/dashboard/dalkot')}>
            <ArrowLeft size={16} /> Kembali ke daftar
        </button>
    </section>

    <section class="rounded-xl border border-[#e6e3dc] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)] space-y-4">
        <div>
            <h2 class="text-[15px] font-medium text-[#1c1917]">Filter rekap bulanan</h2>
            <p class="text-xs text-[#78716c] mt-0.5">Ringkasan biaya dan daftar pembayaran menyesuaikan periode serta petugas yang dipilih</p>
        </div>

        <form class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4 items-end" on:submit|preventDefault={applyFilters}>
            <div>
                <label class="block text-xs font-medium text-[#57534e] mb-1.5" for="rekap-bulan">Bulan</label>
                <select class="w-full h-9 rounded-lg border border-[#e6e3dc] bg-white px-3 text-sm text-[#1c1917] outline-none focus:border-[#14378c]" id="rekap-bulan" bind:value={selectedMonth} disabled={loading}>
                    {#each monthNames as month, index}
                        <option value={index + 1}>{month}</option>
                    {/each}
                </select>
            </div>

            <div>
                <label class="block text-xs font-medium text-[#57534e] mb-1.5" for="rekap-tahun">Tahun</label>
                <input class="w-full h-9 rounded-lg border border-[#e6e3dc] bg-white px-3 font-mono text-sm text-[#1c1917] outline-none focus:border-[#14378c]" id="rekap-tahun" type="number" min="2020" max="2100" bind:value={selectedYear} disabled={loading} />
            </div>

            <div>
                <label class="block text-xs font-medium text-[#57534e] mb-1.5" for="rekap-petugas">Nama petugas</label>
                <select class="w-full h-9 rounded-lg border border-[#e6e3dc] bg-white px-3 text-sm text-[#1c1917] outline-none focus:border-[#14378c]" id="rekap-petugas" bind:value={selectedOfficerId} disabled={loading || !master}>
                    <option value="">Seluruh petugas</option>
                    {#each master?.users ?? [] as officer}
                        <option value={officer.id}>{officer.name}</option>
                    {/each}
                </select>
            </div>

            <div class="flex items-center gap-2">
                <button class="inline-flex h-9 flex-1 items-center justify-center gap-1.5 rounded-lg bg-[#14378c] hover:bg-[#0f2b70] px-4 text-xs font-medium text-white transition-colors disabled:opacity-60" type="submit" disabled={loading}>
                    {#if loading}<LoaderCircle class="animate-spin" size={15} />{:else}<Filter size={15} />{/if}
                    Tampilkan
                </button>
                <button class="inline-flex h-9 items-center justify-center gap-1.5 rounded-lg border border-[#e6e3dc] bg-white hover:bg-[#f2f0eb] px-3.5 text-xs font-medium text-[#57534e] transition-colors disabled:opacity-60" type="button" on:click={resetFilters} disabled={loading}>
                    <RefreshCcw size={14} /> Reset
                </button>
            </div>
        </form>
    </section>

    {#if loadError}
        <section class="rounded-xl border border-red-200 bg-red-50/70 p-4 text-sm text-red-700" role="alert">{loadError}</section>
    {/if}

    <section class="grid grid-cols-1 gap-4 md:grid-cols-3" aria-label="Ringkasan keuangan Dalkot">
        <div class="rounded-xl border border-[#e6e3dc] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-[#57534e]">Total transport (SPJ)</p>
            <h2 class="mt-2 font-mono text-2xl font-medium text-[#1c1917] tabular-nums">{formatRupiah(recap.summary.totalSPJAmount)}</h2>
            <p class="mt-1.5 text-xs text-[#78716c]">Tarif Rp 170.000 per orang • {activePeriod}</p>
        </div>

        <div class="rounded-xl border border-[#e6e3dc] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-[#57534e]">Total uang harian (Riil)</p>
            <h2 class="mt-2 font-mono text-2xl font-medium text-[#1c1917] tabular-nums">{formatRupiah(recap.summary.totalRiilAmount)}</h2>
            <p class="mt-1.5 text-xs text-[#78716c]">Tarif Rp 210.000 per orang • {activePeriod}</p>
        </div>

        <div class="rounded-xl border border-[#e6e3dc] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-[#57534e]">Total biaya dalam kota</p>
            <h2 class="mt-2 font-mono text-2xl font-medium text-[#14378c] tabular-nums">{formatRupiah(totalBiayaDalkot)}</h2>
            <p class="mt-1.5 text-xs text-[#78716c]">Transport + uang harian • {recap.summary.totalRows} rincian petugas</p>
        </div>
    </section>

    <section class="rounded-xl border border-[#e6e3dc] bg-white shadow-[0_1px_2px_rgba(28,25,23,0.04)] overflow-hidden">
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 px-6 py-4 border-b border-[#f2f0eb]">
            <div>
                <h2 class="text-[15px] font-medium text-[#1c1917]">Rincian pembayaran</h2>
                <p class="text-xs text-[#78716c] mt-0.5">Periode {activePeriod} • {selectedOfficerLabel}</p>
            </div>
            <div class="no-print flex flex-wrap gap-2">
                <button class="inline-flex h-9 items-center gap-1.5 rounded-lg border border-[#e6e3dc] bg-white hover:bg-[#f2f0eb] px-3.5 text-xs font-medium text-[#1c1917] transition-colors" type="button" on:click={openMonthlyRecap}>
                    <CalendarDays size={15} /> Rekap bulanan SPJ
                </button>
                <button class="inline-flex h-9 items-center gap-1.5 rounded-lg bg-[#14378c] hover:bg-[#0f2b70] px-3.5 text-xs font-medium text-white transition-colors" type="button" on:click={printRecap}>
                    <Printer size={15} /> Cetak tanda terima
                </button>
            </div>
        </div>

        <div class="px-6 py-3 bg-[#fdfcfa] border-b border-[#f2f0eb] grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs">
            <div><span class="text-[#78716c]">Nama petugas: </span><strong class="font-medium text-[#1c1917]">{selectedOfficerLabel}</strong></div>
            <div><span class="text-[#78716c]">Periode: </span><strong class="font-medium text-[#1c1917]">{activePeriod}</strong></div>
            <div><span class="text-[#78716c]">Tanggal cetak: </span><strong class="font-mono font-medium text-[#1c1917]">{formatDate(new Date().toISOString().slice(0, 10))}</strong></div>
        </div>

        <div class="overflow-x-auto">
            <table class="w-full min-w-[900px] text-left text-xs border-collapse">
                <thead class="bg-[#f8f7f4] border-b border-[#e6e3dc] text-[#57534e]">
                    <tr>
                        <th class="px-5 py-3 font-medium">Tanggal</th>
                        <th class="px-4 py-3 font-medium">Pejabat didampingi</th>
                        <th class="px-4 py-3 font-medium">Kegiatan</th>
                        <th class="px-4 py-3 font-medium">Nama petugas</th>
                        <th class="px-4 py-3 font-medium">Kategori</th>
                        <th class="px-4 py-3 font-medium">Jenis</th>
                        <th class="px-5 py-3 text-right font-medium">Nominal</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-[#f2f0eb]">
                    {#if loading}
                        <tr><td colspan="7" class="px-6 py-10 text-center text-[#78716c]"><LoaderCircle class="mx-auto mb-2 animate-spin" size={20} />Memuat data rekap...</td></tr>
                    {:else if recap.rows.length === 0}
                        <tr><td colspan="7" class="px-6 py-10 text-center text-[#78716c]">Belum ada data pembayaran pada periode ini</td></tr>
                    {:else}
                        {#each recap.rows as row}
                            <tr class="hover:bg-[#f8f7f4]/70 transition-colors">
                                <td class="px-5 py-3.5 font-mono text-[#57534e] whitespace-nowrap">{formatDate(row.serviceDate)}</td>
                                <td class="px-4 py-3.5 text-[#1c1917]">{row.accompaniedOfficial || 'Tanpa pimpinan'}</td>
                                <td class="px-4 py-3.5 font-medium text-[#1c1917]">{row.activityName}</td>
                                <td class="px-4 py-3.5 text-[#57534e]">{row.officerName}</td>
                                <td class="px-4 py-3.5"><span class="inline-flex rounded bg-[#f2f0eb] px-2 py-0.5 text-[11px] font-medium text-[#57534e]">{row.category}</span></td>
                                <td class="px-4 py-3.5 text-[#78716c]">{formatDalkotType(row.dalkotType)}</td>
                                <td class="px-5 py-3.5 text-right font-mono font-medium text-[#1c1917] tabular-nums whitespace-nowrap">{formatRupiah(row.nominal)}</td>
                            </tr>
                        {/each}
                        <tr class="bg-[#f8f7f4] border-t border-[#e6e3dc]">
                            <td colspan="6" class="px-5 py-3.5 text-right font-medium text-[#1c1917]">Total</td>
                            <td class="px-5 py-3.5 text-right font-mono font-semibold text-[#14378c] tabular-nums">{formatRupiah(recap.summary.totalNominal)}</td>
                        </tr>
                    {/if}
                </tbody>
            </table>
        </div>
    </section>
</main>
