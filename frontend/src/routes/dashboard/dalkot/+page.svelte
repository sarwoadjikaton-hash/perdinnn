<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import {
        Check,
        ChevronDown,
        FileText,
        Pencil,
        Plus,
        Printer,
        ReceiptText,
        RefreshCcw,
        Search,
        Users,
        X
    } from 'lucide-svelte';
    import { api } from '$lib/shared/api';
    import { userStore } from '$lib/features/auth/store';
    import SkeletonTable from '$lib/shared/ui/loader/SkeletonTable.svelte';
    import type {
        DalkotCategory,
        DalkotListResponse,
        DalkotOfficer,
        DalkotRecord,
        DalkotStatus,
        DalkotSummary
    } from '$lib/shared/api/types';
    import { toast } from '$lib/shared/stores/toast';
    import {
        preloadDalkotSettings,
        printDaftarPenerimaan,
        printDpr,
        printRincianBiaya,
        printTravelReport
    } from '$lib/features/dalkot/print';

    const emptySummary = (): DalkotSummary => ({
        totalRecords: 0,
        totalOfficers: 0,
        totalSPJAmount: 0,
        totalRiilAmount: 0
    });

    const monthOptions = [
        ['01', 'Januari'],
        ['02', 'Februari'],
        ['03', 'Maret'],
        ['04', 'April'],
        ['05', 'Mei'],
        ['06', 'Juni'],
        ['07', 'Juli'],
        ['08', 'Agustus'],
        ['09', 'September'],
        ['10', 'Oktober'],
        ['11', 'November'],
        ['12', 'Desember']
    ];

    const categoryOptions: DalkotCategory[] = [
        'Uang Harian',
        'Transport',
        'Uang Harian + Transport',
        'Jam Kerja',
        'Overtime',
        'Hari Libur'
    ];

    const statusOptions: Array<{ value: DalkotStatus | ''; label: string }> = [
        { value: '', label: 'Semua Status' },
        { value: 'Pending', label: 'Menunggu Persetujuan' },
        { value: 'Sukses', label: 'Disetujui' },
        { value: 'Ditolak', label: 'Ditolak' },
        { value: 'Draft', label: 'Draf' }
    ];

    $: isVerifier = ['super_admin', 'tim_keuangan', 'kasubag'].includes(
        ($userStore.role || '').toLowerCase()
    );

    let rows: DalkotRecord[] = [];
    let summary = emptySummary();
    let loading = true;
    let loadError = '';

    let searchQuery = '';
    let categoryFilter = '';
    let statusFilter = '';
    let monthFilter = '';
    let yearFilter = '';

    let expandedIds = new Set<string>();
    let selectedDetail: DalkotRecord | null = null;

    $: availableYears = Array.from(
        new Set(rows.map((row) => row.serviceDate?.slice(0, 4)).filter(Boolean))
    ).sort((first, second) => Number(second) - Number(first));

    $: filteredRows = [...rows]
        .sort((first, second) => getTimestamp(second) - getTimestamp(first))
        .filter((row) => {
            const keyword = searchQuery.trim().toLowerCase();
            const matchesSearch =
                !keyword ||
                [
                    row.businessId,
                    row.activityName,
                    row.location,
                    row.accompaniedOfficial,
                    row.category,
                    row.assignmentLetterNumber
                ].some((value) => String(value ?? '').toLowerCase().includes(keyword)) ||
                row.officers.some((officer) =>
                    officer.name.toLowerCase().includes(keyword)
                );

            const matchesCategory = !categoryFilter || row.category === categoryFilter;
            const matchesStatus = !statusFilter || row.status === statusFilter;
            const matchesMonth = !monthFilter || row.serviceDate?.slice(5, 7) === monthFilter;
            const matchesYear = !yearFilter || row.serviceDate?.slice(0, 4) === yearFilter;

            return matchesSearch && matchesCategory && matchesStatus && matchesMonth && matchesYear;
        });

    onMount(() => {
        preloadDalkotSettings();
        loadDalkot();
    });

    async function loadDalkot() {
        loading = true;
        loadError = '';
        try {
            const result: DalkotListResponse = await api.getDalkotList();
            rows = result.rows ?? [];
            summary = result.summary ?? emptySummary();
        } catch (error) {
            loadError =
                error instanceof Error
                    ? error.message
                    : 'Daftar Dalkot gagal dimuat.';
            toast.error(loadError);
        } finally {
            loading = false;
        }
    }

    function getTimestamp(row: DalkotRecord): number {
        const value = row.createdAt || row.serviceDate || '';
        const normalized = value.length === 10 ? `${value}T00:00:00` : value;
        const timestamp = new Date(normalized).getTime();
        return Number.isNaN(timestamp) ? 0 : timestamp;
    }

    function resetFilters() {
        searchQuery = '';
        categoryFilter = '';
        statusFilter = '';
        monthFilter = '';
        yearFilter = '';
    }

    function statusLabel(status: DalkotStatus): string {
        switch (status) {
            case 'Sukses':
                return 'Disetujui';
            case 'Pending':
                return 'Menunggu Persetujuan';
            case 'Ditolak':
                return 'Ditolak';
            default:
                return 'Draf';
        }
    }

    function toggleDetail(id: string) {
        const next = new Set(expandedIds);
        if (next.has(id)) next.delete(id);
        else next.add(id);
        expandedIds = next;
    }

    function openDetailModal(row: DalkotRecord) {
        selectedDetail = row;
    }

    function closeDetailModal() {
        selectedDetail = null;
    }

    function handleWindowKeydown(event: KeyboardEvent) {
        if (event.key === 'Escape' && selectedDetail) {
            closeDetailModal();
        }
    }

    function getSPJOfficers(row: DalkotRecord): DalkotOfficer[] {
        return row.officers.filter((officer) => officer.officerGroup === 'SPJ');
    }

    function getRiilOfficers(row: DalkotRecord): DalkotOfficer[] {
        return row.officers.filter((officer) =>
            ['RIIL', 'RILL'].includes(String(officer.officerGroup).toUpperCase())
        );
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

    function statusClass(status: DalkotStatus): string {
        switch (status) {
            case 'Sukses':
                return 'border-emerald-200 bg-emerald-50 text-emerald-700';
            case 'Pending':
                return 'border-amber-200 bg-amber-50 text-amber-700';
            case 'Ditolak':
                return 'border-red-200 bg-red-50 text-red-700';
            default:
                return 'border-slate-200 bg-slate-100 text-slate-700';
        }
    }
</script>

<svelte:head>
    <title>Perjalanan Dalam Kota (Dalkot) | SIPERDIN</title>
</svelte:head>

<svelte:window on:keydown={handleWindowKeydown} />

<main class="space-y-6 pb-20">
    <section class="rounded-xl border border-[#E4DCCE] bg-white p-6 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
            <div class="max-w-2xl">
                <p class="text-xs font-medium text-slate-500">Perjalanan Dinas Dalam Kota</p>
                <h1 class="mt-1 text-2xl font-semibold tracking-tight text-slate-900">Daftar Dalkot</h1>
                <p class="mt-1.5 text-sm text-slate-500">
                    Daftar pengajuan perjalanan dinas dalam kota beserta rincian transport dan uang harian
                </p>
            </div>
        </div>
    </section>

    <section class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <article class="rounded-xl border border-[#E4DCCE] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-slate-500">Total Pengajuan</p>
            <p class="mt-2 font-mono text-2xl font-semibold text-slate-900 tabular-nums">{summary.totalRecords}</p>
            <p class="mt-1 text-xs text-slate-400">Data Dalkot tercatat</p>
        </article>
        <article class="rounded-xl border border-[#E4DCCE] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-slate-500">Petugas Ditugaskan</p>
            <p class="mt-2 font-mono text-2xl font-semibold text-slate-900 tabular-nums">{summary.totalOfficers}</p>
            <p class="mt-1 text-xs text-slate-400">Petugas unik per pengajuan</p>
        </article>
        <article class="rounded-xl border border-[#E4DCCE] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-slate-500">Total Transport (SPJ)</p>
            <p class="mt-2 font-mono text-2xl font-semibold text-slate-900 tabular-nums">{formatRupiah(summary.totalSPJAmount)}</p>
            <p class="mt-1 text-xs text-slate-400">Tarif transport Rp 170.000 / orang</p>
        </article>
        <article class="rounded-xl border border-[#E4DCCE] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <p class="text-xs font-medium text-slate-500">Total Uang Harian (Riil)</p>
            <p class="mt-2 font-mono text-2xl font-semibold text-slate-900 tabular-nums">{formatRupiah(summary.totalRiilAmount)}</p>
            <p class="mt-1 text-xs text-slate-400">Tarif uang harian Rp 210.000 / orang</p>
        </article>
    </section>

    <section class="rounded-xl border border-[#E4DCCE] bg-white shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <div class="flex flex-col gap-4 p-5 xl:flex-row xl:items-end xl:justify-between">
            <div>
                <h2 class="text-base font-semibold text-slate-900">Filter Daftar Dalkot</h2>
                <p class="mt-0.5 text-xs text-slate-500">Cari berdasarkan kegiatan, lokasi, kategori, status persetujuan, bulan, atau tahun</p>
            </div>

            <div class="grid w-full grid-cols-1 gap-2.5 sm:grid-cols-2 xl:w-auto xl:grid-cols-6">
                <div class="relative sm:col-span-2 xl:col-span-1">
                    <Search size={15} class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
                    <input bind:value={searchQuery} type="search" placeholder="Cari" class="h-10 w-full rounded-lg border border-slate-200 bg-white pl-9 pr-3 text-sm text-slate-700 outline-none focus:border-[#1B2856]" />
                </div>
                <select bind:value={categoryFilter} class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none focus:border-[#1B2856]">
                    <option value="">Semua Kategori</option>
                    {#each categoryOptions as category}
                        <option value={category}>{category}</option>
                    {/each}
                </select>
                <select bind:value={statusFilter} class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none focus:border-[#1B2856]">
                    {#each statusOptions as opt}
                        <option value={opt.value}>{opt.label}</option>
                    {/each}
                </select>
                <select bind:value={monthFilter} class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none focus:border-[#1B2856]">
                    <option value="">Semua Bulan</option>
                    {#each monthOptions as month}
                        <option value={month[0]}>{month[1]}</option>
                    {/each}
                </select>
                <select bind:value={yearFilter} class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none focus:border-[#1B2856]">
                    <option value="">Semua Tahun</option>
                    {#each availableYears as year}
                        <option value={year}>{year}</option>
                    {/each}
                </select>
                <button type="button" class="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-slate-200 bg-white px-4 text-sm font-medium text-slate-700 transition-colors hover:bg-slate-50" on:click={resetFilters}>
                    <RefreshCcw size={15} /> Atur Ulang
                </button>
            </div>
        </div>
    </section>

    {#if loadError}
        <section class="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">{loadError}</section>
    {/if}

    <section class="overflow-hidden rounded-xl border border-[#E4DCCE] bg-white shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <div class="flex flex-col gap-3 border-b border-slate-100 p-5 lg:flex-row lg:items-center lg:justify-between">
            <div>
                <h2 class="text-base font-semibold text-slate-900">Tabel Dalam Kota</h2>
                <p class="mt-0.5 text-xs text-slate-500">Klik kode Dalkot untuk membuka rincian Petugas SPJ dan Petugas Riil</p>
            </div>
        </div>

        <div class="overflow-x-auto">
            <table class="w-full min-w-[1040px] border-collapse text-left text-xs">
                <thead>
                    <tr class="bg-slate-50/80 text-slate-500 border-b border-slate-200/80">
                        <th class="whitespace-nowrap px-4 py-3 font-medium">Kode Dalkot</th>
                        <th class="whitespace-nowrap px-4 py-3 font-medium">Tanggal</th>
                        <th class="min-w-[240px] px-4 py-3 font-medium">Nama Kegiatan</th>
                        <th class="whitespace-nowrap px-4 py-3 font-medium">Kategori</th>
                        <th class="whitespace-nowrap px-4 py-3 text-right font-medium">Biaya SPJ</th>
                        <th class="whitespace-nowrap px-4 py-3 text-right font-medium">Biaya Riil</th>
                        <th class="whitespace-nowrap px-4 py-3 font-medium">Status</th>
                        <th class="whitespace-nowrap px-4 py-3 text-center font-medium">Aksi</th>
                    </tr>
                </thead>

                <tbody class="bg-white divide-y divide-slate-100">
                    {#if loading}
                        <tr>
                            <td colspan="8" class="p-0">
                                <SkeletonTable rows={6} />
                            </td>
                        </tr>
                    {:else if filteredRows.length === 0}
                        <tr>
                            <td colspan="8" class="px-6 py-14 text-center text-slate-500">
                                <FileText size={28} class="mx-auto text-slate-300" />
                                <strong class="mt-3 block text-sm font-medium text-slate-800">Belum ada pengajuan Dalkot</strong>
                                <span class="mt-1 block text-xs text-slate-400">Tambahkan pengajuan baru atau ubah filter pencarian</span>
                            </td>
                        </tr>
                    {:else}
                        {#each filteredRows as row (row.id)}
                            <tr class={`transition-colors ${expandedIds.has(row.id) ? 'bg-slate-50/90' : 'hover:bg-slate-50/60'}`}>
                                <td class="px-4 py-3.5 align-middle">
                                    <button
                                        type="button"
                                        class={`inline-flex min-w-[88px] items-center justify-between gap-2 rounded-lg border px-2.5 py-1.5 font-mono text-xs font-medium leading-none transition-colors ${expandedIds.has(row.id) ? 'border-[#1B2856] bg-[#1B2856] text-white' : 'border-slate-200 bg-white text-slate-800 hover:border-slate-300 hover:bg-slate-50'}`}
                                        title={`${expandedIds.has(row.id) ? 'Tutup' : 'Buka'} rincian petugas ${row.businessId}`}
                                        aria-label={`${expandedIds.has(row.id) ? 'Tutup' : 'Buka'} rincian petugas ${row.businessId}`}
                                        aria-expanded={expandedIds.has(row.id)}
                                        on:click={() => toggleDetail(row.id)}
                                    >
                                        <span>{row.businessId}</span>
                                        <ChevronDown size={12} class={`shrink-0 transition-transform duration-150 ${expandedIds.has(row.id) ? 'rotate-180' : ''}`} />
                                    </button>
                                </td>
                                <td class="whitespace-nowrap px-4 py-3.5 align-middle font-medium text-slate-700">{formatDate(row.serviceDate)}</td>
                                <td class="px-4 py-3.5 align-middle">
                                    <div class="max-w-[280px] font-medium leading-snug text-slate-900">{row.activityName}</div>
                                    <div class="mt-0.5 text-xs text-slate-400">{row.location}{row.accompaniedOfficial ? ` • ${row.accompaniedOfficial}` : ' • Tanpa Pimpinan'}</div>
                                </td>
                                <td class="whitespace-nowrap px-4 py-3.5 align-middle text-slate-700">
                                    {row.category}
                                </td>
                                <td class="whitespace-nowrap px-4 py-3.5 text-right align-middle font-mono font-medium text-slate-900 tabular-nums">{formatRupiah(row.totalSPJAmount)}</td>
                                <td class="whitespace-nowrap px-4 py-3.5 text-right align-middle font-mono font-medium text-slate-900 tabular-nums">{formatRupiah(row.totalRiilAmount)}</td>
                                <td class="whitespace-nowrap px-4 py-3.5 align-middle">
                                    <div class="flex flex-col items-start gap-1">
                                        <span class="inline-flex items-center gap-1.5 text-xs font-medium {row.status === 'Sukses' ? 'text-emerald-700' : row.status === 'Pending' ? 'text-amber-700' : row.status === 'Ditolak' ? 'text-red-700' : 'text-slate-500'}">
                                            <span class="h-1.5 w-1.5 rounded-full {row.status === 'Sukses' ? 'bg-emerald-600' : row.status === 'Pending' ? 'bg-amber-500' : row.status === 'Ditolak' ? 'bg-red-600' : 'bg-slate-400'}"></span>
                                            {statusLabel(row.status)}
                                        </span>
                                        {#if row.budgetSource}
                                            <div class="flex items-center gap-1">
                                                <span class="inline-flex items-center rounded border border-blue-200 bg-blue-50 px-1.5 py-0.5 text-[10px] font-bold text-[#1B2856]">{row.budgetSource}</span>
                                                {#if row.paymentStatus === 'Paid'}
                                                    <span class="inline-flex items-center rounded border border-emerald-200 bg-emerald-50 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-700">Lunas</span>
                                                {/if}
                                            </div>
                                        {/if}
                                    </div>
                                </td>
                                <td class="whitespace-nowrap px-4 py-3.5 align-middle">
                                    <div class="flex items-center justify-center gap-1.5">
                                        {#if isVerifier}
                                            <a
                                                href={`/dashboard/admin/perdin?type=dalkot&search=${encodeURIComponent(row.businessId)}`}
                                                class="inline-flex h-8 items-center gap-1 rounded-lg border border-blue-200 bg-blue-50 px-2.5 text-[11px] font-semibold text-[#1B2856] transition-colors hover:bg-blue-100"
                                                title="Verifikasi & pilih anggaran GUP/LS di Verifikasi & Rekap Biaya"
                                            >
                                                <Check size={13} /> Verifikasi
                                            </a>
                                        {/if}
                                        <button
                                            type="button"
                                            class="inline-grid h-8 w-8 place-items-center rounded-lg border border-slate-200 bg-white text-slate-600 transition-colors hover:bg-slate-50 hover:text-[#1B2856]"
                                            title="Cetak Rincian Biaya Perjalanan Dinas"
                                            aria-label={`Cetak rincian biaya ${row.businessId}`}
                                            on:click={() => printRincianBiaya(row)}
                                        >
                                            <ReceiptText size={14} />
                                        </button>
                                        <button
                                            type="button"
                                            class="inline-grid h-8 w-8 place-items-center rounded-lg border border-slate-200 bg-white text-slate-600 transition-colors hover:bg-slate-50 hover:text-[#1B2856]"
                                            title="Cetak Daftar Penerimaan"
                                            aria-label={`Cetak daftar penerimaan ${row.businessId}`}
                                            on:click={() => printDaftarPenerimaan(row)}
                                        >
                                            <FileText size={14} />
                                        </button>
                                        <button
                                            type="button"
                                            class="inline-grid h-8 w-8 place-items-center rounded-lg border border-slate-200 bg-white text-slate-600 transition-colors hover:bg-slate-50 hover:text-emerald-700"
                                            title="Cetak Daftar Pengeluaran Riil (DPR)"
                                            aria-label={`Cetak DPR ${row.businessId}`}
                                            on:click={() => printDpr(row)}
                                        >
                                            <Printer size={14} />
                                        </button>
                                        <button
                                            type="button"
                                            class="inline-grid h-8 w-8 place-items-center rounded-lg border border-slate-200 bg-white text-slate-600 transition-colors hover:bg-slate-50 hover:text-slate-900"
                                            title="Detail dan Ubah"
                                            aria-label={`Detail dan Ubah ${row.businessId}`}
                                            on:click={() => openDetailModal(row)}
                                        >
                                            <Pencil size={14} />
                                        </button>
                                    </div>
                                </td>
                            </tr>

                            {#if expandedIds.has(row.id)}
                                <tr>
                                    <td colspan="8" class="border-b border-[#dbe8f1] bg-[#f4f9fd] px-3 pb-4 pt-1.5">
                                        <div class="grid gap-3 pt-1 xl:grid-cols-2">
                                            <section class="rounded-[12px] border border-[#d3e5f1] bg-[#eaf5fd] px-2 pb-2 pt-1.5 shadow-[inset_0_1px_0_rgba(255,255,255,0.85)]" aria-label="Rincian Petugas SPJ">
                                                <div class="relative z-10 mb-[-1px] ml-0.5 inline-flex min-w-[172px] items-center gap-2 rounded-t-[7px] border border-[#b9cad6] border-b-white bg-white px-3 py-2 text-[11px] font-semibold leading-none text-[#153e64]">
                                                    <Printer size={13} class="text-[#1f72d4]" />
                                                    <span>Rincian Petugas SPJ</span>
                                                </div>
                                                <div class="overflow-hidden rounded-b-[9px] rounded-tr-[9px] border border-[#b9cad6] bg-white">
                                                    <div class="overflow-x-auto">
                                                        <table class="no-mobile-sticky w-full min-w-[480px] table-fixed border-collapse text-xs">
                                                            <thead>
                                                                <tr class="bg-[#0b1f3a] text-white">
                                                                    <th class="w-[42%] border-r border-white/10 px-3 py-2.5 text-left text-[10px] font-semibold ">Nama Petugas</th>
                                                                    <th class="w-[20%] border-r border-white/10 px-3 py-2.5 text-left text-[10px] font-semibold ">Kategori Dalkot</th>
                                                                    <th class="w-[24%] border-r border-white/10 px-3 py-2.5 text-right text-[10px] font-semibold ">Biaya SPJ</th>
                                                                    <th class="w-[14%] px-2 py-2.5 text-center text-[10px] font-semibold ">DPR</th>
                                                                </tr>
                                                            </thead>
                                                            <tbody>
                                                                {#if getSPJOfficers(row).length === 0}
                                                                    <tr><td colspan="4" class="px-3 py-8 text-center text-slate-500">Belum ada Petugas SPJ.</td></tr>
                                                                {:else}
                                                                    {#each getSPJOfficers(row) as officer (officer.id)}
                                                                        <tr class="hover:bg-[#f5faff]">
                                                                            <td class="border-t border-[#e9f0f5] px-3 py-2.5 font-semibold text-slate-800">
                                                                                {officer.name}
                                                                                <div class="mt-0.5 text-[10px] font-normal text-slate-500">{officer.position || officer.nip || '-'}</div>
                                                                            </td>
                                                                            <td class="border-t border-[#e9f0f5] px-3 py-2.5 text-slate-600">SPJ</td>
                                                                            <td class="whitespace-nowrap border-t border-[#e9f0f5] px-3 py-2.5 text-right font-semibold text-slate-800">{formatRupiah(officer.amount)}</td>
                                                                            <td class="border-t border-[#e9f0f5] px-2 py-2.5 text-center">
                                                                                <div class="inline-flex items-center gap-1">
                                                                                    <button
                                                                                        type="button"
                                                                                        class="inline-flex h-7 w-7 items-center justify-center rounded border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 hover:text-[#1B2856] cursor-pointer"
                                                                                        title={`Cetak Rincian Biaya ${officer.name}`}
                                                                                        aria-label={`Cetak Rincian Biaya ${officer.name}`}
                                                                                        on:click={() => printRincianBiaya(row, [String(officer.employeeId || officer.name || officer.id)])}
                                                                                    >
                                                                                        <ReceiptText size={13} />
                                                                                    </button>
                                                                                    <button
                                                                                        type="button"
                                                                                        class="inline-flex h-7 w-7 items-center justify-center rounded border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 hover:text-emerald-700 cursor-pointer"
                                                                                        title={`Cetak DPR ${officer.name}`}
                                                                                        aria-label={`Cetak DPR ${officer.name}`}
                                                                                        on:click={() => printDpr(row, [String(officer.employeeId || officer.name || officer.id)])}
                                                                                    >
                                                                                        <Printer size={13} />
                                                                                    </button>
                                                                                </div>
                                                                            </td>
                                                                        </tr>
                                                                    {/each}
                                                                {/if}
                                                            </tbody>
                                                        </table>
                                                    </div>
                                                </div>
                                            </section>

                                            <section class="rounded-[12px] border border-[#d3e5f1] bg-[#eaf5fd] px-2 pb-2 pt-1.5 shadow-[inset_0_1px_0_rgba(255,255,255,0.85)]" aria-label="Rincian Petugas Riil">
                                                <div class="relative z-10 mb-[-1px] ml-0.5 inline-flex min-w-[172px] items-center gap-2 rounded-t-[7px] border border-[#b9cad6] border-b-white bg-white px-3 py-2 text-[11px] font-semibold leading-none text-[#153e64]">
                                                    <Users size={13} class="text-[#1f72d4]" />
                                                    <span>Rincian Petugas Riil</span>
                                                </div>
                                                <div class="overflow-hidden rounded-b-[9px] rounded-tr-[9px] border border-[#b9cad6] bg-white">
                                                    <div class="overflow-x-auto">
                                                        <table class="no-mobile-sticky w-full min-w-[480px] table-fixed border-collapse text-xs">
                                                            <thead>
                                                                <tr class="bg-[#0b1f3a] text-white">
                                                                    <th class="w-[42%] border-r border-white/10 px-3 py-2.5 text-left text-[10px] font-semibold ">Nama Petugas</th>
                                                                    <th class="w-[20%] border-r border-white/10 px-3 py-2.5 text-left text-[10px] font-semibold ">Kategori Dalkot</th>
                                                                    <th class="w-[24%] border-r border-white/10 px-3 py-2.5 text-right text-[10px] font-semibold ">Biaya Riil</th>
                                                                    <th class="w-[14%] px-2 py-2.5 text-center text-[10px] font-semibold ">DPR</th>
                                                                </tr>
                                                            </thead>
                                                            <tbody>
                                                                {#if getRiilOfficers(row).length === 0}
                                                                    <tr><td colspan="4" class="px-3 py-8 text-center text-slate-500">Belum ada Petugas Riil.</td></tr>
                                                                {:else}
                                                                    {#each getRiilOfficers(row) as officer (officer.id)}
                                                                        <tr class="hover:bg-[#f5faff]">
                                                                            <td class="border-t border-[#e9f0f5] px-3 py-2.5 font-semibold text-slate-800">
                                                                                {officer.name}
                                                                                <div class="mt-0.5 text-[10px] font-normal text-slate-500">{officer.position || officer.nip || '-'}</div>
                                                                            </td>
                                                                            <td class="border-t border-[#e9f0f5] px-3 py-2.5 text-slate-600">{row.category}</td>
                                                                            <td class="whitespace-nowrap border-t border-[#e9f0f5] px-3 py-2.5 text-right font-semibold text-slate-800">{formatRupiah(officer.amount)}</td>
                                                                            <td class="border-t border-[#e9f0f5] px-2 py-2.5 text-center">
                                                                                <div class="inline-flex items-center gap-1">
                                                                                    <button
                                                                                        type="button"
                                                                                        class="inline-flex h-7 w-7 items-center justify-center rounded border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 hover:text-[#1B2856] cursor-pointer"
                                                                                        title={`Cetak Rincian Biaya ${officer.name}`}
                                                                                        aria-label={`Cetak Rincian Biaya ${officer.name}`}
                                                                                        on:click={() => printRincianBiaya(row, [String(officer.employeeId || officer.name || officer.id)])}
                                                                                    >
                                                                                        <ReceiptText size={13} />
                                                                                    </button>
                                                                                    <button
                                                                                        type="button"
                                                                                        class="inline-flex h-7 w-7 items-center justify-center rounded border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 hover:text-emerald-700 cursor-pointer"
                                                                                        title={`Cetak DPR ${officer.name}`}
                                                                                        aria-label={`Cetak DPR ${officer.name}`}
                                                                                        on:click={() => printDpr(row, [String(officer.employeeId || officer.name || officer.id)])}
                                                                                    >
                                                                                        <Printer size={13} />
                                                                                    </button>
                                                                                </div>
                                                                            </td>
                                                                        </tr>
                                                                    {/each}
                                                                {/if}
                                                            </tbody>
                                                        </table>
                                                    </div>
                                                </div>
                                            </section>
                                        </div>
                                    </td>
                                </tr>
                            {/if}
                        {/each}
                    {/if}
                </tbody>
            </table>
        </div>
    </section>
</main>

{#if selectedDetail}
    <div class="fixed inset-0 z-[120] flex items-center justify-center p-4 sm:p-6">
        <button type="button" class="absolute inset-0 bg-slate-950/65 " aria-label="Tutup detail Dalkot" on:click={closeDetailModal}></button>

        <div class="relative z-10 max-h-[92vh] w-full max-w-4xl overflow-hidden rounded-[20px] border border-[#dbe5ef] bg-white shadow-[0_28px_70px_rgba(3,20,38,0.35)]" role="dialog" aria-modal="true" aria-labelledby="dalkot-detail-title" tabindex="-1">
            <header class="flex items-start justify-between gap-5 bg-[#1B2856] px-6 py-5 text-white">
                <div>
                    <p class="text-[10px] font-semibold  text-blue-200">Detail pengajuan Dalkot</p>
                    <div class="mt-2 flex flex-wrap items-center gap-2">
                        <h2 id="dalkot-detail-title" class="text-xl font-semibold">{selectedDetail.activityName}</h2>
                        <span class="rounded-md border border-white/20 bg-white/10 px-2 py-1 font-mono text-[11px] font-semibold tracking-wider">{selectedDetail.businessId}</span>
                    </div>
                    <p class="mt-1.5 text-xs text-slate-300">Lihat data lengkap sebelum membuka form perubahan.</p>
                </div>
                <button type="button" class="inline-grid h-9 w-9 shrink-0 place-items-center rounded-lg border border-white/15 bg-white/10 text-white transition hover:bg-white/20" aria-label="Tutup modal" on:click={closeDetailModal}>
                    <X size={17} />
                </button>
            </header>

            <div class="max-h-[calc(92vh-154px)] overflow-y-auto bg-[#f7fafc] p-5 sm:p-6">
                <div class="grid gap-4 lg:grid-cols-[1fr_280px]">
                    <section class="rounded-[14px] border border-[#dbe5ef] bg-white p-5 shadow-[0_6px_16px_rgba(15,41,76,0.05)]">
                        <div class="mb-4 flex flex-wrap items-center justify-between gap-3 border-b border-[#e5edf5] pb-4">
                            <div>
                                <p class="text-[10px] font-semibold  text-[#1f72d4]">Informasi kegiatan</p>
                                <h3 class="mt-1 text-base font-semibold text-[#0b1f3a]">Data Utama Dalkot</h3>
                            </div>
                            <span class={`inline-flex rounded-full border px-2.5 py-1 text-[11px] font-bold ${statusClass(selectedDetail.status)}`}>{statusLabel(selectedDetail.status)}</span>
                        </div>

                        {#if selectedDetail.status === 'Ditolak' && selectedDetail.rejectionReason}
                            <div class="mb-4 rounded-xl border border-red-200 bg-red-50 p-3.5 text-xs text-red-800">
                                <span class="font-bold">Alasan Penolakan:</span> {selectedDetail.rejectionReason}
                            </div>
                        {/if}

                        <dl class="grid gap-x-5 gap-y-4 sm:grid-cols-2">
                            <div>
                                <dt class="text-[10px] font-semibold  text-slate-400">Tanggal Pelaksanaan</dt>
                                <dd class="mt-1 text-sm font-semibold text-slate-800">{formatDate(selectedDetail.serviceDate)}</dd>
                            </div>
                            <div>
                                <dt class="text-[10px] font-semibold  text-slate-400">Kategori Dalkot</dt>
                                <dd class="mt-1 text-sm font-semibold text-slate-800">{selectedDetail.category}</dd>
                            </div>
                            <div>
                                <dt class="text-[10px] font-semibold  text-slate-400">Jenis Dalkot</dt>
                                <dd class="mt-1 text-sm font-semibold text-slate-800">{selectedDetail.dalkotType.replaceAll('_', ' ')}</dd>
                            </div>
                            <div>
                                <dt class="text-[10px] font-semibold  text-slate-400">Lokasi</dt>
                                <dd class="mt-1 text-sm font-semibold text-slate-800">{selectedDetail.location || '-'}</dd>
                            </div>
                            <div class="sm:col-span-2">
                                <dt class="text-[10px] font-semibold  text-slate-400">Pimpinan yang Didampingi</dt>
                                <dd class="mt-1 text-sm font-semibold text-slate-800">{selectedDetail.accompaniedOfficial || '-'}</dd>
                            </div>
                            <div>
                                <dt class="text-[10px] font-semibold  text-slate-400">Nomor Surat Tugas</dt>
                                <dd class="mt-1 break-words text-sm font-semibold text-slate-800">{selectedDetail.assignmentLetterNumber || '-'}</dd>
                            </div>
                            <div>
                                <dt class="text-[10px] font-semibold  text-slate-400">Tanggal Surat Tugas</dt>
                                <dd class="mt-1 text-sm font-semibold text-slate-800">{formatDate(selectedDetail.assignmentLetterDate)}</dd>
                            </div>
                        </dl>

                        <div class="mt-5 border-t border-[#e5edf5] pt-4">
                            <p class="text-[10px] font-semibold  text-slate-400">Isi Laporan</p>
                            <p class="mt-2 whitespace-pre-line text-sm leading-6 text-slate-700">{selectedDetail.reportContent || '-'}</p>
                        </div>

                        {#if selectedDetail.assignmentLetters && selectedDetail.assignmentLetters.length > 1}
                            <div class="mt-5 border-t border-[#e5edf5] pt-4 space-y-2">
                                <p class="text-[10px] font-semibold text-slate-400">Daftar Surat Tugas ({selectedDetail.assignmentLetters.length})</p>
                                <div class="space-y-2">
                                    {#each selectedDetail.assignmentLetters as st, idx}
                                        <div class="rounded-lg border border-blue-100 bg-blue-50/40 p-3 text-xs space-y-1">
                                            <div class="flex flex-wrap items-center justify-between gap-2">
                                                <span class="font-bold text-slate-800">{st.label || `Surat Tugas ${idx + 1}`}</span>
                                                <span class="font-mono text-[11px] text-[#1B2856]">{st.number || '-'}</span>
                                            </div>
                                            <p class="text-slate-700"><strong>Tujuan:</strong> {st.purpose || '-'}</p>
                                            {#if st.date}
                                                <p class="text-[11px] text-slate-500">Tanggal ST: {formatDate(st.date)}</p>
                                            {/if}
                                            {#if st.documentUrl}
                                                <a
                                                    href={st.documentUrl}
                                                    target="_blank"
                                                    rel="noopener noreferrer"
                                                    class="inline-flex items-center gap-1 text-[11px] font-semibold text-blue-600 hover:underline"
                                                >
                                                    Unduh Berkas ST ({st.documentOriginalName || 'Lampiran'})
                                                </a>
                                            {/if}
                                        </div>
                                    {/each}
                                </div>
                            </div>
                        {/if}
                    </section>

                    <aside class="space-y-4">
                        <section class="rounded-[14px] border border-[#f1d9a5] bg-[#fffaf0] p-4 shadow-[0_6px_16px_rgba(15,41,76,0.04)]">
                            <p class="text-[10px] font-semibold  text-[#9a6508]">Total Biaya SPJ</p>
                            <p class="mt-2 text-xl font-semibold text-[#684306]">{formatRupiah(selectedDetail.totalSPJAmount)}</p>
                            <p class="mt-1 text-[11px] text-[#9a6508]">{getSPJOfficers(selectedDetail).length} Petugas SPJ</p>
                        </section>
                        <section class="rounded-[14px] border border-[#bfe4d6] bg-[#f0fbf7] p-4 shadow-[0_6px_16px_rgba(15,41,76,0.04)]">
                            <p class="text-[10px] font-semibold  text-[#087852]">Total Biaya Riil</p>
                            <p class="mt-2 text-xl font-semibold text-[#07583e]">{formatRupiah(selectedDetail.totalRiilAmount)}</p>
                            <p class="mt-1 text-[11px] text-[#087852]">{getRiilOfficers(selectedDetail).length} Petugas Riil</p>
                        </section>
                        <div class="rounded-[14px] border border-blue-100 bg-blue-50 p-4 text-[11px] font-semibold leading-5 text-blue-800">
                            Biaya SPJ dan biaya Riil ditampilkan terpisah dan tidak dijumlahkan.
                        </div>
                    </aside>
                </div>
            </div>

            <footer class="flex flex-col-reverse gap-2.5 border-t border-[#e5edf5] bg-white px-6 py-4 sm:flex-row sm:items-center sm:justify-between">
                <div class="flex flex-wrap items-center gap-2">
                    <button type="button" class="rounded-[9px] border border-slate-300 bg-white px-4 py-2 text-xs font-bold text-slate-700 transition hover:bg-slate-50 cursor-pointer" on:click={() => printTravelReport(selectedDetail)}>Cetak Laporan</button>
                    <button type="button" class="rounded-[9px] border border-blue-200 bg-blue-50 px-4 py-2 text-xs font-bold text-[#1B2856] transition hover:bg-blue-100 cursor-pointer" on:click={() => printRincianBiaya(selectedDetail)}>Cetak Rincian Biaya</button>
                    <button type="button" class="rounded-[9px] border border-slate-300 bg-white px-4 py-2 text-xs font-bold text-slate-700 transition hover:bg-slate-50 cursor-pointer" on:click={() => printDaftarPenerimaan(selectedDetail)}>Cetak Daftar Penerimaan</button>
                    <button type="button" class="rounded-[9px] border border-slate-300 bg-white px-4 py-2 text-xs font-bold text-slate-700 transition hover:bg-slate-50 cursor-pointer" on:click={() => printDpr(selectedDetail)}>Cetak DPR</button>
                </div>
                <div class="flex flex-wrap items-center justify-end gap-2">
                    {#if isVerifier}
                        <a
                            href={`/dashboard/admin/perdin?type=dalkot&search=${encodeURIComponent(selectedDetail.businessId)}`}
                            class="inline-flex items-center justify-center gap-1.5 rounded-[9px] border border-blue-200 bg-blue-50 px-4 py-2 text-xs font-bold text-[#1B2856] transition hover:bg-blue-100"
                        >
                            <Check size={14} /> Verifikasi &amp; Anggaran
                        </a>
                    {/if}
                    <button type="button" class="inline-flex items-center justify-center gap-1.5 rounded-[9px] bg-[#1B2856] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#131D42] cursor-pointer" on:click={() => goto(`/dashboard/dalkot/pengajuan?id=${encodeURIComponent(selectedDetail.id)}`)}>
                        <Pencil size={14} /> Ubah Pengajuan
                    </button>
                    <button type="button" class="rounded-[9px] border border-slate-300 bg-white px-4 py-2 text-xs font-bold text-slate-700 transition hover:bg-slate-50 cursor-pointer" on:click={closeDetailModal}>Tutup</button>
                </div>
            </footer>
        </div>
    </div>
{/if}
