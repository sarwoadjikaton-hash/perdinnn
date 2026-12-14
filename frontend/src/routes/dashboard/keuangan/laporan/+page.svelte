<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import {
        Download,
        FileSpreadsheet,
        Pencil,
        RefreshCcw,
        Search,
        X
    } from 'lucide-svelte';
    import { api } from '$lib/shared/api';
    import type {
        FinanceReportMetaPayload,
        FinanceReportResponse,
        FinanceReportRow,
        FinanceSource
    } from '$lib/shared/api/types';
    import { userStore } from '$lib/features/auth/store';
    import { toast } from '$lib/shared/stores/toast';
    import SkeletonTable from '$lib/shared/ui/loader/SkeletonTable.svelte';
    import TravelDatePicker from '$lib/shared/ui/date-picker/TravelDatePicker.svelte';

    const monthOptions = [
        { value: 0, label: 'Semua Bulan' },
        { value: 1, label: 'Januari' },
        { value: 2, label: 'Februari' },
        { value: 3, label: 'Maret' },
        { value: 4, label: 'April' },
        { value: 5, label: 'Mei' },
        { value: 6, label: 'Juni' },
        { value: 7, label: 'Juli' },
        { value: 8, label: 'Agustus' },
        { value: 9, label: 'September' },
        { value: 10, label: 'Oktober' },
        { value: 11, label: 'November' },
        { value: 12, label: 'Desember' }
    ];

    const statusOptions = [
        { value: 'all', label: 'Semua Status' },
        { value: 'Approved', label: 'Disetujui' },
        { value: 'Submitted', label: 'Menunggu Persetujuan' },
        { value: 'Draft', label: 'Draf' }
    ];

    let loading = true;
    let exporting = false;
    let savingMeta = false;
    let loadError = '';

    // Filter state
    let searchQuery = '';
    let selectedMonth = 0;
    let selectedYear = 0;
    let selectedFinanceSourceId = '';
    let selectedStatus = 'all';

    // Export config state
    let exportLayout: 'single' | 'split' = 'single';
    let satkerName = 'Sekretariat Jenderal Kementerian Ketenagakerjaan RI';
    let kodeSatker = '';

    // Active preview tab
    let activeTab: 'lampiran1' | 'lampiran2' = 'lampiran1';

    let report: FinanceReportResponse = {
        rows: [],
        summary: {
            totalRows: 0,
            totalTaxi: 0,
            totalTicket: 0,
            totalHotel: 0,
            totalHotel30: 0,
            totalDailyAllowance: 0,
            totalRepresentation: 0,
            totalOtherCost: 0,
            totalAccounted: 0,
            totalReceived: 0,
            totalRefund: 0,
            completedMetaCount: 0
        },
        availableYears: [new Date().getFullYear()]
    };

    let financeSources: FinanceSource[] = [];

    $: isFinanceRole =
        $userStore.role === 'super_admin' ||
        $userStore.role === 'tim_keuangan' ||
        $userStore.role === 'kasubag';

    // Meta modal state
    let editingRow: FinanceReportRow | null = null;
    let metaForm: FinanceReportMetaPayload = {
        spmNumber: '',
        spmDate: '',
        drppNumber: '',
        originCity: 'Jakarta',
        transportCarrier: '',
        hotelName: '',
        ticketGoNumber: '',
        ticketBackNumber: '',
        hotel30Nights: 0,
        hotel30BaseRate: 0,
        representationRate: 0,
        representationDays: 0,
        receivedAmount: 0,
        refundDate: '',
        refundAmount: 0,
        updateCosts: true,
        taxiAmount: 0,
        ticketGoPrice: 0,
        ticketBackPrice: 0,
        hotelRate: 0,
        hotelNights: 0,
        dailyAllowanceRate: 0,
        otherCostDesc: '',
        otherCostAmount: 0
    };

    let searchTimer: ReturnType<typeof setTimeout> | null = null;

    const formatIDR = (val: number) =>
        new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            minimumFractionDigits: 0,
            maximumFractionDigits: 0
        }).format(val || 0);

    const formatNumber = (val: number) => {
        if (!val) return '-';
        return new Intl.NumberFormat('id-ID', {
            minimumFractionDigits: 0,
            maximumFractionDigits: 0
        }).format(val);
    };

    const formatDateID = (iso?: string) => {
        if (!iso) return '-';
        const d = new Date(iso);
        if (Number.isNaN(d.getTime())) return '-';
        return d.toLocaleDateString('id-ID', {
            day: 'numeric',
            month: 'short',
            year: 'numeric'
        });
    };

    async function loadFinanceSources() {
        try {
            const year = selectedYear || new Date().getFullYear();
            const res = await api.getFinanceSources(year);
            financeSources = res?.sources || [];
        } catch {
            financeSources = [];
        }
    }

    async function loadReport() {
        loading = true;
        loadError = '';
        try {
            report = await api.getFinanceReport({
                month: selectedMonth || undefined,
                year: selectedYear || undefined,
                financeSourceId: selectedFinanceSourceId || undefined,
                status: selectedStatus !== 'all' ? selectedStatus : undefined,
                search: searchQuery.trim() || undefined
            });
        } catch (err) {
            loadError = err instanceof Error ? err.message : 'Gagal memuat laporan keuangan';
            toast.error(loadError);
        } finally {
            loading = false;
        }
    }

    function handleSearchInput() {
        if (searchTimer) clearTimeout(searchTimer);
        searchTimer = setTimeout(() => {
            loadReport();
        }, 300);
    }

    function handleFilterChange() {
        loadReport();
    }

    function handleYearChange() {
        loadFinanceSources();
        loadReport();
    }

    function openMetaModal(row: FinanceReportRow) {
        editingRow = row;
        metaForm = {
            spmNumber: row.spmNumber || '',
            spmDate: row.spmDateStr || '',
            drppNumber: row.drppNumber || '',
            originCity: row.originCity || 'Jakarta',
            transportCarrier: row.transportCarrier || '',
            hotelName: row.hotelName || '',
            ticketGoNumber: row.ticketGoNumber || '',
            ticketBackNumber: row.ticketBackNumber || '',
            hotel30Nights: row.hotel30Nights || 0,
            hotel30BaseRate: row.hotel30BaseRate || 0,
            representationRate: row.representationRate || 0,
            representationDays: row.representationDays || 0,
            receivedAmount: row.receivedAmount || 0,
            refundDate: row.refundDateStr || '',
            refundAmount: row.refundAmount || 0,
            updateCosts: true,
            taxiAmount: row.taxiAmount || 0,
            ticketGoPrice: row.ticketGoPrice || 0,
            ticketBackPrice: row.ticketBackPrice || 0,
            hotelRate: row.hotelRate || 0,
            hotelNights: row.hotelNights || 0,
            dailyAllowanceRate: row.dailyAllowanceRate || 0,
            otherCostDesc: row.otherCostDesc || '',
            otherCostAmount: row.otherCostAmount || 0
        };
    }

    function closeMetaModal() {
        editingRow = null;
    }

    async function saveMeta() {
        if (!editingRow) return;
        savingMeta = true;
        try {
            await api.updateFinanceReportMeta(editingRow.recordId, {
                ...metaForm,
                hotel30Nights: Number(metaForm.hotel30Nights) || 0,
                hotel30BaseRate: Number(metaForm.hotel30BaseRate) || 0,
                representationRate: Number(metaForm.representationRate) || 0,
                representationDays: Number(metaForm.representationDays) || 0,
                receivedAmount: Number(metaForm.receivedAmount) || 0,
                refundAmount: Number(metaForm.refundAmount) || 0,
                updateCosts: true,
                taxiAmount: Number(metaForm.taxiAmount) || 0,
                ticketGoPrice: Number(metaForm.ticketGoPrice) || 0,
                ticketBackPrice: Number(metaForm.ticketBackPrice) || 0,
                hotelRate: Number(metaForm.hotelRate) || 0,
                hotelNights: Number(metaForm.hotelNights) || 0,
                dailyAllowanceRate: Number(metaForm.dailyAllowanceRate) || 0,
                otherCostDesc: metaForm.otherCostDesc || '',
                otherCostAmount: Number(metaForm.otherCostAmount) || 0
            });
            toast.success('Rincian perjalanan dinas berhasil disimpan');
            editingRow = null;
            await loadReport();
        } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menyimpan rincian perjalanan dinas');
        } finally {
            savingMeta = false;
        }
    }

    async function handleExportExcel() {
        exporting = true;
        try {
            const { blob, filename } = await api.exportFinanceReportExcel({
                layout: exportLayout,
                month: selectedMonth || undefined,
                year: selectedYear || undefined,
                financeSourceId: selectedFinanceSourceId || undefined,
                status: selectedStatus !== 'all' ? selectedStatus : undefined,
                search: searchQuery.trim() || undefined,
                satker: satkerName,
                kodeSatker
            });

            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = filename;
            document.body.appendChild(a);
            a.click();
            a.remove();
            URL.revokeObjectURL(url);
            toast.success(`Berhasil mengunduh ${filename}`);
        } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal mengekspor file Excel');
        } finally {
            exporting = false;
        }
    }

    $: previewHotelTotal = (Number(metaForm.hotelRate) || 0) * (Number(metaForm.hotelNights) || 0);
    $: previewHotel30 = Math.round((Number(metaForm.hotel30Nights) || 0) * (Number(metaForm.hotel30BaseRate) || 0) * 0.3);
    $: previewDailyTotal = (Number(metaForm.dailyAllowanceRate) || 0) * (editingRow?.durationDays || 1);
    $: previewRepDays = (Number(metaForm.representationDays) || 0) > 0
        ? Number(metaForm.representationDays)
        : (editingRow?.durationDays || 0);
    $: previewRepTotal = (Number(metaForm.representationRate) || 0) * previewRepDays;
    $: previewTicketSum = (Number(metaForm.ticketGoPrice) || 0) + (Number(metaForm.ticketBackPrice) || 0);
    $: previewGrandTotal =
        (previewTicketSum > 0 ? (Number(metaForm.taxiAmount) || 0) + previewTicketSum : (Number(metaForm.taxiAmount) || 0)) +
        previewHotelTotal +
        previewHotel30 +
        previewDailyTotal +
        previewRepTotal +
        (Number(metaForm.otherCostAmount) || 0);

    onMount(() => {
        if (!$userStore.loggedIn) {
            goto('/login');
            return;
        }
        if (isFinanceRole) {
            loadFinanceSources();
        }
        loadReport();
    });
</script>

<svelte:head>
    <title>Laporan Keuangan Perjadin (.xlsx) | SIPERDIN</title>
</svelte:head>

<div class="space-y-6 w-full">
    <!-- Institutional Light Header -->
    <section class="rounded-xl border border-[#DDE1EA] bg-white p-6 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <div class="flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
            <div class="max-w-2xl">
                <p class="text-xs font-medium text-slate-500">
                    {isFinanceRole ? 'Format Laporan Tim Keuangan (42 Kolom)' : 'Input Rincian Perjalanan Dinas (42 Kolom)'}
                </p>
                <h1 class="mt-1 text-2xl font-semibold tracking-tight text-slate-900">
                    {isFinanceRole ? 'Laporan Pertanggungjawaban Perjadin (.xlsx)' : 'Rincian Perjalanan Dinas (.xlsx)'}
                </h1>
                <p class="mt-1.5 text-sm text-slate-500">
                    {isFinanceRole
                        ? 'Rekapitulasi Lampiran 1 (Rincian Pelaksanaan) dan Lampiran 2 (Rincian SPPD yang Dibayarkan) dengan rumus Excel otomatis'
                        : 'Lengkapi rincian transportasi, tiket, hotel, dan biaya perjalanan dinas untuk laporan Tim Keuangan'}
                </p>
            </div>

            <div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2.5 shrink-0">
                <!-- Mode Sheet Selector -->
                <div class="inline-flex rounded-lg bg-slate-100 p-1 border border-slate-200/80">
                    <button
                        type="button"
                        on:click={() => (exportLayout = 'single')}
                        class={`px-3 py-1.5 rounded-md text-xs font-medium transition-colors ${
                            exportLayout === 'single'
                                ? 'bg-white text-slate-900 shadow-[0_1px_2px_rgba(0,0,0,0.06)]'
                                : 'text-slate-600 hover:text-slate-900'
                        }`}
                    >
                        1 Sheet Penuh
                    </button>
                    <button
                        type="button"
                        on:click={() => (exportLayout = 'split')}
                        class={`px-3 py-1.5 rounded-md text-xs font-medium transition-colors ${
                            exportLayout === 'split'
                                ? 'bg-white text-slate-900 shadow-[0_1px_2px_rgba(0,0,0,0.06)]'
                                : 'text-slate-600 hover:text-slate-900'
                        }`}
                    >
                        2 Sheet (Lamp. 1 &amp; 2)
                    </button>
                </div>

                <button
                    type="button"
                    on:click={handleExportExcel}
                    disabled={exporting || loading}
                    class="inline-flex items-center justify-center gap-2 rounded-lg bg-[#1F3FBF] hover:bg-[#173199] px-4 py-2 text-sm font-medium text-white transition-colors disabled:opacity-60"
                >
                    <Download size={16} />
                    {exporting ? 'Menyiapkan .xlsx...' : 'Unduh Excel (.xlsx)'}
                </button>
            </div>
        </div>

        <!-- Satker Metadata Bar -->
        <div class="mt-5 pt-4 border-t border-slate-100 grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
                <label for="satker-input" class="block text-xs font-medium text-slate-500 mb-1.5">
                    Satker (Header Excel)
                </label>
                <input
                    id="satker-input"
                    type="text"
                    bind:value={satkerName}
                    placeholder="Sekretariat Jenderal Kementerian Ketenagakerjaan RI"
                    class="w-full rounded-lg bg-slate-50/70 border border-slate-200 px-3.5 py-2 text-sm text-slate-900 placeholder-slate-400 outline-none focus:bg-white focus:border-[#1F3FBF]"
                />
            </div>
            <div>
                <label for="kode-satker-input" class="block text-xs font-medium text-slate-500 mb-1.5">
                    Kode Satker (Header Excel)
                </label>
                <input
                    id="kode-satker-input"
                    type="text"
                    bind:value={kodeSatker}
                    placeholder="451001"
                    class="w-full rounded-lg bg-slate-50/70 border border-slate-200 px-3.5 py-2 text-sm font-mono text-slate-900 placeholder-slate-400 outline-none focus:bg-white focus:border-[#1F3FBF]"
                />
            </div>
        </div>
    </section>

    <!-- Summary KPI Cards -->
    <section class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        <article class="rounded-xl border border-[#DDE1EA] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-slate-500">Total Data Perjadin</p>
            <p class="mt-2 font-mono text-2xl font-semibold text-slate-900 tabular-nums">{report.summary.totalRows}</p>
            <p class="mt-1 text-xs text-slate-500">
                <span class="font-semibold text-[#111827]">{report.summary.completedMetaCount}</span> baris dilengkapi detail keuangan
            </p>
        </article>

        <article class="rounded-xl border border-[#DDE1EA] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-slate-500">Total Transportasi</p>
            <p class="mt-2 font-mono text-xl font-semibold text-slate-900 tabular-nums">
                {formatIDR(report.summary.totalTaxi + report.summary.totalTicket)}
            </p>
            <p class="mt-1 text-xs text-slate-500">Taksi PP + Tiket Berangkat &amp; Pulang</p>
        </article>

        <article class="rounded-xl border border-[#DDE1EA] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-slate-500">Penginapan &amp; Uang Harian</p>
            <p class="mt-2 font-mono text-xl font-semibold text-slate-900 tabular-nums">
                {formatIDR(report.summary.totalHotel + report.summary.totalHotel30 + report.summary.totalDailyAllowance)}
            </p>
            <p class="mt-1 text-xs text-slate-500">Hotel + Tarif 30% + Uang Harian</p>
        </article>

        <article class="rounded-xl border border-[#DDE1EA] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-slate-500">Total Dipertanggungjawabkan</p>
            <p class="mt-2 font-mono text-xl font-semibold text-emerald-700 tabular-nums">
                {formatIDR(report.summary.totalAccounted)}
            </p>
            <p class="mt-1 text-xs text-slate-500">
                Pengembalian: <span class="font-mono font-medium text-slate-700">{formatIDR(report.summary.totalRefund)}</span>
            </p>
        </article>
    </section>

    <!-- Filters & Preview Table -->
    <section class="rounded-xl border border-slate-200 bg-white shadow-xs overflow-hidden">
        <!-- Filters -->
        <div class="p-5 border-b border-slate-200 space-y-4">
            <div class="grid grid-cols-1 sm:grid-cols-2 {isFinanceRole ? 'lg:grid-cols-6' : 'lg:grid-cols-5'} gap-3">
                <div class="relative lg:col-span-2">
                    <Search size={16} class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
                    <input
                        type="search"
                        bind:value={searchQuery}
                        on:input={handleSearchInput}
                        placeholder="Cari nama, NIP, No. ST, SPM, DRPP, tujuan..."
                        class="h-10 w-full rounded-lg border border-slate-200 bg-white pl-9 pr-3 text-sm text-slate-700 placeholder-slate-400 outline-none transition-colors focus:border-[#1F3FBF] focus:ring-2 focus:ring-blue-100"
                    />
                </div>

                <select
                    bind:value={selectedMonth}
                    on:change={handleFilterChange}
                    class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none transition-colors focus:border-[#1F3FBF] focus:ring-2 focus:ring-blue-100"
                >
                    {#each monthOptions as opt}
                        <option value={opt.value}>{opt.label}</option>
                    {/each}
                </select>

                <select
                    bind:value={selectedYear}
                    on:change={handleYearChange}
                    class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none transition-colors focus:border-[#1F3FBF] focus:ring-2 focus:ring-blue-100"
                >
                    <option value={0}>Semua Tahun</option>
                    {#each report.availableYears as y}
                        <option value={y}>{y}</option>
                    {/each}
                </select>

                {#if isFinanceRole}
                    <select
                        bind:value={selectedFinanceSourceId}
                        on:change={handleFilterChange}
                        class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none transition-colors focus:border-[#1F3FBF] focus:ring-2 focus:ring-blue-100"
                    >
                        <option value="">Semua Sumber Dana</option>
                        {#each financeSources as src}
                            <option value={src.id}>{src.code} - {src.name}</option>
                        {/each}
                    </select>
                {/if}

                <select
                    bind:value={selectedStatus}
                    on:change={handleFilterChange}
                    class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none transition-colors focus:border-[#1F3FBF] focus:ring-2 focus:ring-blue-100"
                >
                    {#each statusOptions as opt}
                        <option value={opt.value}>{opt.label}</option>
                    {/each}
                </select>
            </div>

            <!-- Tab Bar + Refresh -->
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-1">
                <div class="inline-flex rounded-lg bg-slate-100 p-1 border border-slate-200 self-start">
                    <button
                        type="button"
                        on:click={() => (activeTab = 'lampiran1')}
                        class={`px-3.5 py-1.5 rounded-md text-xs font-semibold transition-colors ${
                            activeTab === 'lampiran1'
                                ? 'bg-white text-blue-700 shadow-xs'
                                : 'text-slate-600 hover:text-slate-900'
                        }`}
                    >
                        Lampiran 1 — Pelaksanaan (Kol. 1–18)
                    </button>
                    <button
                        type="button"
                        on:click={() => (activeTab = 'lampiran2')}
                        class={`px-3.5 py-1.5 rounded-md text-xs font-semibold transition-colors ${
                            activeTab === 'lampiran2'
                                ? 'bg-white text-blue-700 shadow-xs'
                                : 'text-slate-600 hover:text-slate-900'
                        }`}
                    >
                        Lampiran 2 — Rincian SPPD (Kol. 19–42)
                    </button>
                </div>

                <button
                    type="button"
                    on:click={loadReport}
                    class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-600 hover:bg-slate-50 self-start sm:self-auto"
                >
                    <RefreshCcw size={14} class={loading ? 'animate-spin' : ''} />
                    Muat Ulang
                </button>
            </div>
        </div>

        <!-- Table Content -->
        <div class="overflow-x-auto">
            {#if loading}
                <SkeletonTable rows={6} />
            {:else if loadError}
                <div class="p-12 text-center text-sm text-red-600">{loadError}</div>
            {:else if report.rows.length === 0}
                <div class="p-12 text-center text-sm text-slate-500">
                    Tidak ada data perjalanan dinas yang cocok dengan filter saat ini.
                </div>
            {:else if activeTab === 'lampiran1'}
                <table class="min-w-[1350px] w-full text-xs text-left border-collapse">
                    <thead class="bg-slate-50 border-b border-slate-200 text-[11px]  text-slate-500">
                        <tr>
                            <th class="px-3 py-3 font-semibold text-center w-10">No</th>
                            <th class="px-3 py-3 font-semibold">SPM / DRPP</th>
                            <th class="px-3 py-3 font-semibold">Nomor & Tgl ST</th>
                            <th class="px-3 py-3 font-semibold min-w-[220px]">Uraian Tugas (ST)</th>
                            <th class="px-3 py-3 font-semibold min-w-[180px]">Nama / NIP / Gol</th>
                            <th class="px-3 py-3 font-semibold min-w-[150px]">Jabatan</th>
                            <th class="px-3 py-3 font-semibold">Tujuan (Dari → Ke)</th>
                            <th class="px-3 py-3 font-semibold">Jadwal & Hari</th>
                            <th class="px-3 py-3 font-semibold">Transportasi & Hotel</th>
                            <th class="px-3 py-3 font-semibold text-center sticky right-0 bg-slate-50 border-l border-slate-200">Aksi</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-100">
                        {#each report.rows as row (row.recordId)}
                            <tr class="hover:bg-slate-50/80 transition-colors">
                                <td class="px-3 py-3 text-center font-mono text-slate-500">{row.no}</td>
                                <td class="px-3 py-3">
                                    <div class="font-mono font-semibold text-slate-800">{row.spmNumber || '-'}</div>
                                    <div class="text-[11px] text-slate-500">{row.spmDateStr ? formatDateID(row.spmDateStr) : 'Tgl SPM belum diisi'}</div>
                                    {#if row.drppNumber}
                                        <div class="text-[10px] font-mono text-blue-700 bg-blue-50 px-1.5 py-0.5 rounded w-fit mt-1">
                                            DRPP: {row.drppNumber}
                                        </div>
                                    {/if}
                                </td>
                                <td class="px-3 py-3">
                                    <div class="font-mono font-semibold text-slate-800">{row.stNumber || '-'}</div>
                                    <div class="text-[11px] text-slate-500">{row.stDateStr ? formatDateID(row.stDateStr) : '-'}</div>
                                    <div class="text-[10px] font-mono text-slate-400 mt-0.5">{row.spd}</div>
                                </td>
                                <td class="px-3 py-3 text-slate-700 leading-relaxed max-w-[260px]">
                                    <p class="line-clamp-2" title={row.taskDescription}>{row.taskDescription || '-'}</p>
                                </td>
                                <td class="px-3 py-3">
                                    <div class="font-semibold text-slate-900">{row.employeeName || '-'}</div>
                                    <div class="font-mono text-[11px] text-slate-500">{row.employeeNip || '-'}</div>
                                    <span class="inline-block mt-0.5 text-[10px] font-semibold px-1.5 py-0.5 rounded bg-slate-100 text-slate-600">
                                        Gol: {row.employeeGol || '-'}
                                    </span>
                                </td>
                                <td class="px-3 py-3 text-slate-700">{row.employeePosition || '-'}</td>
                                <td class="px-3 py-3">
                                    <div class="font-medium text-slate-800">{row.originCity} → {row.destinationCity}</div>
                                </td>
                                <td class="px-3 py-3 whitespace-nowrap">
                                    <div class="text-slate-700">{formatDateID(row.startDate)}</div>
                                    <div class="text-[11px] text-slate-400">s/d {formatDateID(row.endDate)}</div>
                                    <span class="inline-block mt-1 font-mono text-[10px] font-bold text-blue-700 bg-blue-50 px-1.5 py-0.5 rounded">
                                        {row.durationDays} hari
                                    </span>
                                </td>
                                <td class="px-3 py-3">
                                    <div class="text-slate-800 font-medium">{row.transportCarrier || '-'}</div>
                                    <div class="text-[11px] text-slate-500 mt-0.5">Hotel: {row.hotelName || '-'}</div>
                                </td>
                                <td class="px-3 py-3 text-center sticky right-0 bg-white border-l border-slate-100">
                                    <button
                                        type="button"
                                        on:click={() => openMetaModal(row)}
                                        class="inline-flex items-center gap-1 rounded-lg bg-blue-50 hover:bg-blue-100 px-2.5 py-1.5 text-[11px] font-semibold text-blue-700 transition-colors"
                                    >
                                        <Pencil size={12} />
                                        Detail
                                    </button>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            {:else}
                <table class="min-w-[1400px] w-full text-xs text-left border-collapse">
                    <thead class="bg-slate-50 border-b border-slate-200 text-[11px]  text-slate-500">
                        <tr>
                            <th class="px-3 py-3 font-semibold text-center w-10">No</th>
                            <th class="px-3 py-3 font-semibold min-w-[160px]">Pegawai</th>
                            <th class="px-3 py-3 font-semibold text-right">Taksi (PP)</th>
                            <th class="px-3 py-3 font-semibold">Tiket Berangkat</th>
                            <th class="px-3 py-3 font-semibold">Tiket Pulang</th>
                            <th class="px-3 py-3 font-semibold text-right">Jml Transport</th>
                            <th class="px-3 py-3 font-semibold text-right">Penginapan</th>
                            <th class="px-3 py-3 font-semibold text-right">Tarif 30%</th>
                            <th class="px-3 py-3 font-semibold text-right">Uang Harian</th>
                            <th class="px-3 py-3 font-semibold text-right">Representasi</th>
                            <th class="px-3 py-3 font-semibold text-right">Biaya Lain</th>
                            <th class="px-3 py-3 font-semibold text-right">Total SPPD</th>
                            <th class="px-3 py-3 font-semibold text-right">Diterima / Kembali</th>
                            <th class="px-3 py-3 font-semibold text-center sticky right-0 bg-slate-50 border-l border-slate-200">Aksi</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-100 font-mono tabular-nums">
                        {#each report.rows as row (row.recordId)}
                            <tr class="hover:bg-slate-50/80 transition-colors">
                                <td class="px-3 py-3 text-center text-slate-500">{row.no}</td>
                                <td class="px-3 py-3 font-sans">
                                    <div class="font-semibold text-slate-900">{row.employeeName}</div>
                                    <div class="text-[11px] text-slate-400 font-mono">{row.spd}</div>
                                </td>
                                <td class="px-3 py-3 text-right text-slate-700">{formatNumber(row.taxiAmount)}</td>
                                <td class="px-3 py-3">
                                    <div class="text-slate-800">{formatNumber(row.ticketGoPrice)}</div>
                                    <div class="text-[10px] text-slate-400">{row.ticketGoNumber || '-'}</div>
                                </td>
                                <td class="px-3 py-3">
                                    <div class="text-slate-800">{formatNumber(row.ticketBackPrice)}</div>
                                    <div class="text-[10px] text-slate-400">{row.ticketBackNumber || '-'}</div>
                                </td>
                                <td class="px-3 py-3 text-right font-semibold text-slate-900">{formatNumber(row.transportTotal)}</td>
                                <td class="px-3 py-3 text-right">
                                    <div class="text-slate-800">{formatNumber(row.hotelTotal)}</div>
                                    {#if row.hotelNights > 0}
                                        <div class="text-[10px] text-slate-400">{row.hotelNights} mlm × {formatNumber(row.hotelRate)}</div>
                                    {/if}
                                </td>
                                <td class="px-3 py-3 text-right">
                                    <div class="text-slate-800">{formatNumber(row.hotel30Total)}</div>
                                    {#if row.hotel30Nights > 0}
                                        <div class="text-[10px] text-slate-400">{row.hotel30Nights} mlm × 30%</div>
                                    {/if}
                                </td>
                                <td class="px-3 py-3 text-right">
                                    <div class="text-slate-800">{formatNumber(row.dailyAllowanceTotal)}</div>
                                    <div class="text-[10px] text-slate-400">{row.durationDays} hr × {formatNumber(row.dailyAllowanceRate)}</div>
                                </td>
                                <td class="px-3 py-3 text-right text-slate-800">{formatNumber(row.representationTotal)}</td>
                                <td class="px-3 py-3 text-right text-slate-800">{formatNumber(row.otherCostAmount)}</td>
                                <td class="px-3 py-3 text-right font-bold text-emerald-700">{formatNumber(row.totalAccountedAmount)}</td>
                                <td class="px-3 py-3 text-right">
                                    <div class="text-slate-700">{formatNumber(row.receivedAmount)}</div>
                                    {#if row.refundAmount > 0}
                                        <div class="text-[10px] text-amber-700">Kembali: {formatNumber(row.refundAmount)}</div>
                                    {/if}
                                </td>
                                <td class="px-3 py-3 text-center font-sans sticky right-0 bg-white border-l border-slate-100">
                                    <button
                                        type="button"
                                        on:click={() => openMetaModal(row)}
                                        class="inline-flex items-center gap-1 rounded-lg bg-blue-50 hover:bg-blue-100 px-2.5 py-1.5 text-[11px] font-semibold text-blue-700 transition-colors"
                                    >
                                        <Pencil size={12} />
                                        Detail
                                    </button>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            {/if}
        </div>
    </section>
</div>

<!-- Modal Edit Detail Laporan Keuangan -->
{#if editingRow}
    <div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4 ">
        <div
            class="w-full max-w-3xl max-h-[90vh] overflow-y-auto rounded-xl bg-white border border-slate-200 shadow-[0_8px_24px_rgba(28,25,23,0.10)]"
            role="dialog"
            aria-modal="true"
            aria-label="Edit Detail Laporan Keuangan"
        >
            <div class="sticky top-0 z-10 flex items-center justify-between border-b border-slate-200 bg-white px-6 py-4">
                <div>
                    <h2 class="text-lg font-bold text-slate-900">Lengkapi Detail Laporan Keuangan</h2>
                    <p class="text-xs text-slate-500 mt-0.5">
                        {editingRow.employeeName} — <span class="font-mono">{editingRow.spd}</span> ({editingRow.destinationCity})
                    </p>
                </div>
                <button
                    type="button"
                    on:click={closeMetaModal}
                    class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
                    aria-label="Tutup modal"
                >
                    <X size={18} />
                </button>
            </div>

            <form on:submit|preventDefault={saveMeta} class="p-6 space-y-6">
                <!-- 1. Transportasi & Hotel -->
                <div class="space-y-3">
                    <h3 class="text-xs font-bold  text-blue-700">1. Rincian Pelaksanaan, Transportasi & Hotel (Kolom 12, 17–18, 22, 25)</h3>
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Kota Asal (Dari)</label>
                            <input
                                type="text"
                                bind:value={metaForm.originCity}
                                placeholder="Jakarta"
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Sarana Transportasi (Maskapai/KA/Mobil)</label>
                            <input
                                type="text"
                                bind:value={metaForm.transportCarrier}
                                placeholder="Contoh: Garuda - Batik Air"
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Nama Hotel / Penginapan</label>
                            <input
                                type="text"
                                bind:value={metaForm.hotelName}
                                placeholder="Contoh: Mercure / Oakwood"
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Nomor Tiket Berangkat</label>
                            <input
                                type="text"
                                bind:value={metaForm.ticketGoNumber}
                                placeholder="Contoh: 9902155771440"
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div class="sm:col-span-2">
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Nomor Tiket Pulang</label>
                            <input
                                type="text"
                                bind:value={metaForm.ticketBackNumber}
                                placeholder="Contoh: 3003827397"
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                    </div>
                </div>

                <!-- 2. Rincian Biaya SPPD Utama -->
                <div class="space-y-3 pt-4 border-t border-slate-100">
                    <h3 class="text-xs font-bold  text-blue-700">2. Rincian Biaya Transportasi, Penginapan & Uang Harian (Kolom 19–29, 33–34, 37–38)</h3>
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Taksi (PP) (Rp)</label>
                            <input
                                type="number"
                                min="0"
                                bind:value={metaForm.taxiAmount}
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Harga Tiket Berangkat (Rp)</label>
                            <input
                                type="number"
                                min="0"
                                bind:value={metaForm.ticketGoPrice}
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Harga Tiket Pulang (Rp)</label>
                            <input
                                type="number"
                                min="0"
                                bind:value={metaForm.ticketBackPrice}
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Tarif Hotel / Malam (Rp)</label>
                            <input
                                type="number"
                                min="0"
                                bind:value={metaForm.hotelRate}
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Jumlah Malam Menginap</label>
                            <input
                                type="number"
                                min="0"
                                bind:value={metaForm.hotelNights}
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                            <p class="text-[11px] text-slate-500 mt-1">Subtotal: <span class="font-mono font-semibold text-slate-700">{formatIDR(previewHotelTotal)}</span></p>
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Uang Harian Satuan (Rp)</label>
                            <input
                                type="number"
                                min="0"
                                bind:value={metaForm.dailyAllowanceRate}
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                            <p class="text-[11px] text-slate-500 mt-1">{editingRow.durationDays} hari = <span class="font-mono font-semibold text-slate-700">{formatIDR(previewDailyTotal)}</span></p>
                        </div>
                        <div class="sm:col-span-2">
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Keterangan Biaya Lainnya (bila ada)</label>
                            <input
                                type="text"
                                bind:value={metaForm.otherCostDesc}
                                placeholder="Contoh: Bagasi / Tol / BBM"
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Jumlah Biaya Lainnya (Rp)</label>
                            <input
                                type="number"
                                min="0"
                                bind:value={metaForm.otherCostAmount}
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                    </div>
                </div>

                <!-- 3. Penginapan 30% & Representasi -->
                <div class="space-y-3 pt-4 border-t border-slate-100">
                    <h3 class="text-xs font-bold  text-blue-700">3. Tarif Penginapan 30% & Uang Representasi (Kolom 30–32, 35–36)</h3>
                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                        <div class="rounded-lg bg-slate-50 border border-slate-200 p-4 space-y-3">
                            <div class="text-xs font-bold text-slate-800">Penginapan Tarif 30% (Tanpa Bill Hotel)</div>
                            <div class="grid grid-cols-2 gap-3">
                                <div>
                                    <label class="block text-[11px] font-semibold text-slate-600 mb-1">Jumlah Malam</label>
                                    <input
                                        type="number"
                                        min="0"
                                        bind:value={metaForm.hotel30Nights}
                                        class="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                                    />
                                </div>
                                <div>
                                    <label class="block text-[11px] font-semibold text-slate-600 mb-1">Tarif Dasar SBM (Rp)</label>
                                    <input
                                        type="number"
                                        min="0"
                                        bind:value={metaForm.hotel30BaseRate}
                                        class="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                                    />
                                </div>
                            </div>
                            <div class="text-xs text-slate-600">
                                Biaya 30% Otomatis: <span class="font-mono font-bold text-blue-700">{formatIDR(previewHotel30)}</span>
                            </div>
                        </div>

                        <div class="rounded-lg bg-slate-50 border border-slate-200 p-4 space-y-3">
                            <div class="flex flex-wrap items-center justify-between gap-2">
                                <div class="text-xs font-bold text-slate-800">Uang Representasi (SBM 28.2)</div>
                                <div class="flex flex-wrap gap-1">
                                    <button
                                        type="button"
                                        on:click={() => (metaForm.representationRate = 250000)}
                                        class="px-2 py-0.5 rounded text-[10px] font-semibold border border-slate-200 bg-white text-slate-700 hover:border-blue-500 hover:text-blue-700 cursor-pointer"
                                        title="Pejabat Negara / Wakil Menteri (Luar Kota)"
                                    >Pej. Negara 250rb</button>
                                    <button
                                        type="button"
                                        on:click={() => (metaForm.representationRate = 200000)}
                                        class="px-2 py-0.5 rounded text-[10px] font-semibold border border-slate-200 bg-white text-slate-700 hover:border-blue-500 hover:text-blue-700 cursor-pointer"
                                        title="Pejabat Eselon I (Luar Kota)"
                                    >Eselon I 200rb</button>
                                    <button
                                        type="button"
                                        on:click={() => (metaForm.representationRate = 150000)}
                                        class="px-2 py-0.5 rounded text-[10px] font-semibold border border-slate-200 bg-white text-slate-700 hover:border-blue-500 hover:text-blue-700 cursor-pointer"
                                        title="Pejabat Eselon II (Luar Kota)"
                                    >Eselon II 150rb</button>
                                </div>
                            </div>
                            <div class="grid grid-cols-2 gap-3">
                                <div>
                                    <label class="block text-[11px] font-semibold text-slate-600 mb-1">Satuan / Hari (Rp)</label>
                                    <input
                                        type="number"
                                        min="0"
                                        bind:value={metaForm.representationRate}
                                        class="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                                    />
                                </div>
                                <div>
                                    <label class="block text-[11px] font-semibold text-slate-600 mb-1">Jml Hari (0 = otomatis)</label>
                                    <input
                                        type="number"
                                        min="0"
                                        bind:value={metaForm.representationDays}
                                        class="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                                    />
                                </div>
                            </div>
                            <div class="text-xs text-slate-600">
                                Total Representasi ({previewRepDays} hr): <span class="font-mono font-bold text-blue-700">{formatIDR(previewRepTotal)}</span>
                            </div>
                        </div>
                    </div>
                </div>

                <!-- 4. SPM, DRPP, Dana Diterima & Pengembalian -->
                <div class="space-y-3 pt-4 border-t border-slate-100">
                    <h3 class="text-xs font-bold  text-blue-700">
                        4. Administrasi SPM, DRPP & Pengembalian (Kolom 2–4, 40–42)
                        {#if !isFinanceRole}
                            <span class="ml-1 text-[10px] font-normal normal-case text-slate-400">(Opsional — dapat dilengkapi Tim Keuangan)</span>
                        {/if}
                    </h3>
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Nomor SPM</label>
                            <input
                                type="text"
                                bind:value={metaForm.spmNumber}
                                placeholder="Contoh: 011/878"
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Tanggal SPM</label>
                            <TravelDatePicker
                                mode="single"
                                label="Tanggal SPM"
                                placeholder="Pilih tanggal SPM"
                                bind:value={metaForm.spmDate}
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Nomor DRPP</label>
                            <input
                                type="text"
                                bind:value={metaForm.drppNumber}
                                placeholder="Contoh: DRPP-001"
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Total Dana Diterima (Rp)</label>
                            <input
                                type="number"
                                min="0"
                                bind:value={metaForm.receivedAmount}
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Tanggal Setor Pengembalian</label>
                            <TravelDatePicker
                                mode="single"
                                label="Tanggal Setor Pengembalian"
                                placeholder="Pilih tanggal setor"
                                bind:value={metaForm.refundDate}
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-semibold text-slate-700 mb-1">Jumlah Pengembalian (Rp)</label>
                            <input
                                type="number"
                                min="0"
                                bind:value={metaForm.refundAmount}
                                class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono outline-none focus:border-[#1F3FBF]"
                            />
                        </div>
                    </div>
                </div>

                <!-- Live Summary Footer -->
                <div class="rounded-lg bg-emerald-50 border border-emerald-200 px-4 py-3 flex items-center justify-between">
                    <span class="text-xs font-semibold text-emerald-900">Estimasi Total Dana yang Dipertanggungjawabkan</span>
                    <span class="font-mono text-base font-bold text-emerald-700 tabular-nums">{formatIDR(previewGrandTotal)}</span>
                </div>

                <div class="flex items-center justify-end gap-2.5 pt-2 border-t border-slate-200">
                    <button
                        type="button"
                        on:click={closeMetaModal}
                        class="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50"
                    >
                        Batal
                    </button>
                    <button
                        type="submit"
                        disabled={savingMeta}
                        class="rounded-lg bg-[#1F3FBF] hover:bg-[#173199] px-5 py-2 text-sm font-semibold text-white transition-colors disabled:opacity-60"
                    >
                        {savingMeta ? 'Menyimpan...' : 'Simpan Rincian'}
                    </button>
                </div>
            </form>
        </div>
    </div>
{/if}
