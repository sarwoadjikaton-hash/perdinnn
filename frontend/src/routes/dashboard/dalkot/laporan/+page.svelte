<script lang="ts">
    import { onMount } from 'svelte';
    import { FileText, MapPin, Printer, ReceiptText, Search } from 'lucide-svelte';
    import { api } from '$lib/shared/api';
    import type { DalkotRecord } from '$lib/shared/api/types';
    import { userStore } from '$lib/features/auth/store';
    import { toast } from '$lib/shared/stores/toast';
    import {
        preloadDalkotSettings,
        printDaftarPenerimaan,
        printDpr,
        printRincianBiaya
    } from '$lib/features/dalkot/print';
    import { extractPlainText } from '$lib/shared/ui/rich-editor/utils';
    import { formatDalkotParticipantCount } from '$lib/shared/stores/master-data';
    import EmptyState from '$lib/features/laporan/ui/EmptyState.svelte';
    import SkeletonTable from '$lib/shared/ui/loader/SkeletonTable.svelte';

    let rows: DalkotRecord[] = [];
    let loading = true;

    let searchQuery = '';
    let statusFilter: 'all' | 'Pending' | 'Completed' = 'all';
    let startDate = '';
    let endDate = '';
    let sortOption: 'date-desc' | 'date-asc' = 'date-desc';

    function getReportCompletionStatus(row: DalkotRecord): 'Completed' | 'Draft' | 'Pending' {
        const hasText = Boolean(extractPlainText(row.reportContent || '').trim());
        const hasDoc = Boolean(row.documentFilename || row.documentOriginalName);
        if (hasText && hasDoc) return 'Completed';
        if (hasText || hasDoc) return 'Draft';
        return 'Pending';
    }

    function uniqueOfficerCount(row: DalkotRecord): number {
        const ids = new Set(
            (row.officers || []).map((o) => String(o.employeeId || o.name || o.id))
        );
        return ids.size || row.officerCount || 0;
    }

    function formatDate(dateStr?: string | null): string {
        if (!dateStr) return '-';
        const d = new Date(dateStr);
        if (isNaN(d.getTime())) return dateStr;
        return d.toLocaleDateString('id-ID', {
            day: 'numeric',
            month: 'short',
            year: 'numeric'
        });
    }

    function formatRupiah(amount: number): string {
        return new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            maximumFractionDigits: 0
        }).format(Number(amount || 0));
    }

    $: filteredRows = rows
        .filter((row) => {
            const q = searchQuery.trim().toLowerCase();
            if (q) {
                const officerNames = (row.officers || []).map((o) => o.name).join(' ').toLowerCase();
                const hay = [
                    row.businessId,
                    row.activityName,
                    row.location,
                    row.accompaniedOfficial,
                    row.category,
                    row.assignmentLetterNumber,
                    officerNames
                ]
                    .filter(Boolean)
                    .join(' ')
                    .toLowerCase();
                if (!hay.includes(q)) return false;
            }

            const repStatus = getReportCompletionStatus(row);
            if (statusFilter === 'Completed' && repStatus !== 'Completed') return false;
            if (statusFilter === 'Pending' && repStatus === 'Completed') return false;

            const dStr = (row.serviceDate || '').slice(0, 10);
            if (startDate && dStr && dStr < startDate) return false;
            if (endDate && dStr && dStr > endDate) return false;
            return true;
        })
        .sort((a, b) => {
            const ta = Date.parse(a.serviceDate || a.createdAt || '') || 0;
            const tb = Date.parse(b.serviceDate || b.createdAt || '') || 0;
            return sortOption === 'date-asc' ? ta - tb : tb - ta;
        });

    $: isStaffSide =
        $userStore?.role === 'staf' ||
        $userStore?.role === 'protokol' ||
        $userStore?.role === 'pimpinan';

    $: pendingStaffReports = rows.filter(
        (r) => r.status !== 'Ditolak' && getReportCompletionStatus(r) !== 'Completed'
    );

    onMount(async () => {
        preloadDalkotSettings();
        loading = true;
        try {
            const res = await api.getDalkotList();
            rows = res?.rows || [];
        } catch (err: any) {
            toast.error(err?.message || 'Gagal memuat daftar laporan & berkas Dalam Kota.');
        } finally {
            loading = false;
        }
    });
</script>

<svelte:head>
    <title>Laporan &amp; Berkas Dalam Kota | SIPERDIN</title>
</svelte:head>

<div class="space-y-5 pb-20 w-full">
    <div
        class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 bg-white px-6 py-5 rounded-xl shadow-[0_1px_2px_rgba(28,25,23,0.04)] border border-[#e6e3dc]"
    >
        <div>
            <p class="text-xs font-medium text-slate-500">Dinas Dalam Kota</p>
            <h1 class="mt-1 text-2xl font-semibold text-slate-900 tracking-tight">
                Laporan &amp; Berkas Dalam Kota
            </h1>
            <p class="text-sm text-slate-500 mt-1">
                Tulis laporan kegiatan, unggah dokumentasi, dan periksa rincian biaya dalam kota
            </p>
        </div>
    </div>

    {#if isStaffSide && pendingStaffReports.length > 0}
        <div
            class="rounded-xl border border-amber-200 bg-amber-50/90 px-5 py-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
            <div class="flex items-start sm:items-center gap-3">
                <div
                    class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-amber-600 text-white"
                >
                    <FileText size={18} />
                </div>
                <div>
                    <p class="text-xs font-bold text-amber-950">
                        Ada {pendingStaffReports.length} laporan dalam kota yang belum lengkap
                    </p>
                    <p class="text-[11px] text-amber-900/80 mt-0.5">
                        Lengkapi uraian laporan kegiatan dan unggah dokumentasi pendukung pada perjalanan berstatus Belum Lapor di bawah ini.
                    </p>
                </div>
            </div>
            {#if statusFilter !== 'Pending'}
                <button
                    type="button"
                    on:click={() => (statusFilter = 'Pending')}
                    class="shrink-0 rounded-xl bg-amber-600 hover:bg-amber-700 px-3.5 py-2 text-xs font-semibold text-white transition-colors cursor-pointer"
                >
                    Filter Belum Lapor
                </button>
            {/if}
        </div>
    {/if}

    <!-- Filter Bar -->
    <div class="bg-white p-4 rounded-xl shadow-xs border border-slate-200">
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
            <div class="relative lg:col-span-2">
                <Search
                    size={15}
                    class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"
                />
                <input
                    type="text"
                    bind:value={searchQuery}
                    placeholder="Cari ID Dalkot, kegiatan, lokasi, atau nama petugas..."
                    class="w-full h-10 rounded-lg border border-slate-200 bg-slate-50/60 pl-9 pr-3 text-sm text-slate-800 focus:bg-white focus:border-[#14378c] focus:outline-none"
                />
            </div>
            <select
                bind:value={statusFilter}
                aria-label="Filter status laporan"
                class="h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 focus:border-[#14378c] focus:outline-none"
            >
                <option value="all">Semua Status Laporan</option>
                <option value="Pending">Belum Lapor / Draft</option>
                <option value="Completed">Laporan Lengkap</option>
            </select>
            <div class="grid grid-cols-2 gap-2">
                <input
                    type="date"
                    bind:value={startDate}
                    aria-label="Tanggal mulai"
                    class="h-10 rounded-lg border border-slate-200 bg-white px-2.5 text-xs text-slate-700 focus:border-[#14378c] focus:outline-none"
                />
                <input
                    type="date"
                    bind:value={endDate}
                    aria-label="Tanggal selesai"
                    class="h-10 rounded-lg border border-slate-200 bg-white px-2.5 text-xs text-slate-700 focus:border-[#14378c] focus:outline-none"
                />
            </div>
            <select
                bind:value={sortOption}
                aria-label="Urutkan"
                class="h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 focus:border-[#14378c] focus:outline-none"
            >
                <option value="date-desc">Tanggal Terbaru</option>
                <option value="date-asc">Tanggal Terlama</option>
            </select>
        </div>
    </div>

    <!-- Table -->
    <div
        class="rounded-xl border border-[#e6e3dc] shadow-[0_1px_2px_rgba(28,25,23,0.04)] bg-white overflow-hidden relative flex flex-col"
    >
        <div class="overflow-x-auto w-full relative min-h-[380px]">
            <table class="w-full min-w-[780px] text-sm text-left relative border-collapse">
                <thead
                    class="bg-[#f8f7f4] sticky top-0 z-10 border-b border-[#e6e3dc] text-xs font-medium text-[#57534e]"
                >
                    <tr>
                        <th class="min-w-[128px] font-medium px-4 py-3 bg-[#f8f7f4]">ID Dalkot</th>
                        <th class="min-w-[230px] font-medium px-4 py-3 bg-[#f8f7f4]">Kegiatan &amp; Lokasi</th>
                        <th class="min-w-[124px] font-medium px-4 py-3 bg-[#f8f7f4]">Tanggal</th>
                        <th class="min-w-[144px] font-medium px-4 py-3 bg-[#f8f7f4]">Status Laporan</th>
                        <th class="w-[164px] min-w-[164px] font-medium text-center px-4 py-3 bg-[#f8f7f4]">Aksi</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-[#f2f0eb]">
                    {#if loading}
                        <tr>
                            <td colspan="5" class="p-0">
                                <SkeletonTable rows={6} />
                            </td>
                        </tr>
                    {:else if filteredRows.length === 0}
                        <tr>
                            <td colspan="5" class="p-12 text-center text-[#78716c] w-full">
                                <EmptyState />
                            </td>
                        </tr>
                    {:else}
                        {#each filteredRows as row (row.id)}
                            {@const repStatus = getReportCompletionStatus(row)}
                            {@const totalNominal = Number(row.totalSPJAmount || 0) + Number(row.totalRiilAmount || 0)}
                            <tr
                                class="hover:bg-[#f8f7f4]/70 transition-colors bg-white"
                            >
                                <td class="px-4 py-3.5 align-top">
                                    <div class="font-mono text-[13px] font-semibold text-[#1c1917] tabular-nums whitespace-nowrap">
                                        {row.businessId}
                                    </div>
                                    <div class="mt-1 text-[11px] font-medium text-[#14378c] leading-snug">
                                        {row.category}
                                    </div>
                                    <div class="mt-1 font-mono text-[11px] text-[#57534e] tabular-nums whitespace-nowrap">
                                        {formatRupiah(totalNominal)}
                                    </div>
                                </td>
                                <td class="px-4 py-3.5 align-top max-w-[300px]">
                                    <div class="font-medium text-[#1c1917] text-[13px] leading-snug line-clamp-2">
                                        {row.activityName}
                                    </div>
                                    {#if row.accompaniedOfficial}
                                        <div class="text-[11px] text-[#57534e] mt-1 truncate" title={row.accompaniedOfficial}>
                                            <span class="text-[#78716c]">Pimpinan:</span> {row.accompaniedOfficial}
                                        </div>
                                    {/if}
                                    <div class="text-[11px] text-[#78716c] mt-1 flex items-center gap-1.5">
                                        <MapPin size={12} class="text-[#78716c] shrink-0" />
                                        <span class="truncate">{row.location} • {formatDalkotParticipantCount(row.officers, row.accompaniedOfficial)}</span>
                                    </div>
                                </td>
                                <td class="px-4 py-3.5 align-top text-xs text-[#57534e] whitespace-nowrap font-mono tabular-nums">
                                    {formatDate(row.serviceDate)}
                                </td>
                                <td class="px-4 py-3.5 align-top whitespace-nowrap">
                                    <div class="flex flex-col gap-1 items-start">
                                        <span
                                            class="inline-flex items-center gap-1.5 text-xs font-medium {repStatus === 'Completed'
                                                ? 'text-emerald-700'
                                                : repStatus === 'Draft'
                                                    ? 'text-[#14378c]'
                                                    : 'text-amber-700'}"
                                        >
                                            <span
                                                class="h-1.5 w-1.5 rounded-full {repStatus === 'Completed'
                                                    ? 'bg-emerald-600'
                                                    : repStatus === 'Draft'
                                                        ? 'bg-[#14378c]'
                                                        : 'bg-amber-500'}"
                                            ></span>
                                            {repStatus === 'Completed'
                                                ? 'Selesai'
                                                : repStatus === 'Draft'
                                                    ? 'Draft'
                                                    : 'Belum Lapor'}
                                        </span>
                                        <span
                                            class="text-[11px] {row.status === 'Sukses'
                                                ? 'text-emerald-700/80'
                                                : row.status === 'Ditolak'
                                                    ? 'text-red-600'
                                                    : 'text-[#78716c]'}"
                                        >
                                            {row.status === 'Sukses'
                                                ? 'Disetujui'
                                                : row.status === 'Ditolak'
                                                    ? 'Ditolak'
                                                    : 'Menunggu verifikasi'}
                                        </span>
                                    </div>
                                </td>
                                <td class="text-center px-4 py-3.5 align-top">
                                    <div class="flex items-center justify-center gap-1.5">
                                        <button
                                            type="button"
                                            title="Cetak Rincian Biaya"
                                            aria-label={`Cetak Rincian Biaya ${row.businessId}`}
                                            on:click={() => printRincianBiaya(row)}
                                            class="inline-grid h-8 w-8 shrink-0 place-items-center rounded-lg border border-blue-200 bg-blue-50/70 text-[#14378c] hover:bg-blue-100 transition-colors cursor-pointer"
                                        >
                                            <ReceiptText size={14} />
                                        </button>
                                        <button
                                            type="button"
                                            title="Cetak Daftar Penerimaan"
                                            aria-label={`Cetak Daftar Penerimaan ${row.businessId}`}
                                            on:click={() => printDaftarPenerimaan(row)}
                                            class="inline-grid h-8 w-8 shrink-0 place-items-center rounded-lg border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 hover:text-[#14378c] transition-colors cursor-pointer"
                                        >
                                            <FileText size={14} />
                                        </button>
                                        <button
                                            type="button"
                                            title="Cetak Daftar Pengeluaran Riil (DPR)"
                                            aria-label={`Cetak DPR ${row.businessId}`}
                                            on:click={() => printDpr(row)}
                                            class="inline-grid h-8 w-8 shrink-0 place-items-center rounded-lg border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 hover:text-emerald-700 transition-colors cursor-pointer"
                                        >
                                            <Printer size={14} />
                                        </button>
                                        <a href="/dashboard/dalkot/laporan/{encodeURIComponent(row.id)}">
                                            <button
                                                type="button"
                                                class="px-3 py-1.5 rounded-lg text-[11px] font-semibold shadow-xs transition-colors border inline-flex items-center justify-center gap-1.5 whitespace-nowrap cursor-pointer {repStatus === 'Completed' || $userStore.role === 'kasubag'
                                                    ? 'bg-white text-slate-700 border-slate-200 hover:bg-slate-50 hover:text-[#14378c]'
                                                    : 'bg-[#14378c] border-[#14378c] hover:bg-[#0f2b70] text-white'}"
                                            >
                                                <FileText size={13} />
                                                {$userStore.role === 'kasubag'
                                                    ? 'Lihat Laporan'
                                                    : repStatus === 'Completed'
                                                        ? 'Edit Laporan'
                                                        : 'Input Laporan'}
                                            </button>
                                        </a>
                                    </div>
                                </td>
                            </tr>
                        {/each}
                    {/if}
                </tbody>
            </table>
        </div>
    </div>
</div>
