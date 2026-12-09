<script>
    import { paginatedRecordsStore, paginatedMetadataStore, loadPaginatedRecords, updateRecord, isFetchingRecords } from '$lib/features/pengajuan/store';
    import LottieLoader from '$lib/shared/ui/loader/LottieLoader.svelte';
    import { onMount, onDestroy } from 'svelte';
    import { userStore } from '$lib/features/auth/store';
    import { cn, formatLocations } from '$lib/shared/utils/utils';
    import { formatParticipantCount } from '$lib/shared/stores/master-data';

    import AdminTableFilters from '$lib/features/admin/ui/AdminTableFilters.svelte';
    import EmptyState from '$lib/features/laporan/ui/EmptyState.svelte';
    import SkeletonTable from '$lib/shared/ui/loader/SkeletonTable.svelte';

    let searchQuery = '';
    let statusFilter = 'all';
    let sortOption = 'spj-desc';
    let startDate = '';
    let endDate = '';
    let limit = 50;

    let statusOptions = [
        { value: 'all', label: 'Semua Status' },
        { value: 'Pending', label: 'Belum Lapor' },
        { value: 'Completed', label: 'Selesai' }
    ];

    export let data;

    $: if (data?.recordsResponse) {
        paginatedRecordsStore.set(data.recordsResponse.data || []);
        paginatedMetadataStore.set({
            totalItems: data.recordsResponse.totalItems,
            totalRecords: data.recordsResponse.totalRecords,
            nextCursor: data.recordsResponse.nextCursor || null,
            limit: data.recordsResponse.limit
        });
    }

    /** @type {ReturnType<typeof setTimeout>} */
    let debounceTimer;
    let currentCursor = '';
    let isInitialMount = true;

    function handleFiltersChanged() {
        if (typeof window !== 'undefined') {
            if (isInitialMount && data?.recordsResponse) {
                isInitialMount = false;
                return;
            }
            isInitialMount = false;

            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(() => {
                currentCursor = '';
                fetchRecords(false);
            }, 300);
        }
    }
    $: searchQuery, statusFilter, sortOption, startDate, endDate, handleFiltersChanged();

    function fetchRecords(append = false) {
        if (!$userStore) return;

        const filters = {
            type: 'luar_negeri',
            search: searchQuery,
            report_status: statusFilter === 'all' ? undefined : statusFilter,
            sort_by: sortOption,
            start_date: startDate ? new Date(startDate).toISOString() : undefined,
            end_date: endDate ? new Date(endDate).toISOString() : undefined,
            limit
        };

        if (append && currentCursor) {
            filters.cursor = currentCursor;
        }

        loadPaginatedRecords(filters, append);
    }

    let groupedRecordsMap = {};
    let uniqueSPDs = [];
    let displayRecords = [];

    $: {
        const userEmail = $userStore?.email;
        const userId = $userStore?.id;
        const newGrouped = {};
        const newUnique = [];
        const newDisplay = [];
        const spdToIndex = {};

        for (const record of $paginatedRecordsStore) {
            const normType = (record.type || '').trim().toLowerCase();
            if (normType !== 'luar_negeri' && normType !== 'luar negeri') continue;

            const spd = record.spd;
            if (!newGrouped[spd]) {
                newGrouped[spd] = [];
                newUnique.push(spd);
                spdToIndex[spd] = newDisplay.length;
                newDisplay.push(record);
            }
            newGrouped[spd].push(record);

            if (record.email === userEmail || (record.employee && record.employee.email === userEmail) || record.employeeId === userId) {
                const idx = spdToIndex[spd];
                newDisplay[idx] = record;
            }
        }

        groupedRecordsMap = newGrouped;
        uniqueSPDs = newUnique;
        displayRecords = newDisplay;
    }

    function handleWindowScroll() {
        if (typeof window === 'undefined' || $isFetchingRecords) return;
        const scrollY = window.scrollY;
        const innerHeight = window.innerHeight;
        const scrollHeight = document.body.scrollHeight;
        if (scrollHeight - scrollY - innerHeight < 400) {
            if ($paginatedMetadataStore.nextCursor) {
                currentCursor = $paginatedMetadataStore.nextCursor;
                fetchRecords(true);
            }
        }
    }

    $: unviewed = $paginatedRecordsStore.filter(r => r.status === 'Draft' && !r.isViewed && (r.email === $userStore.email || (r.employee && r.employee.email === $userStore.email)));
    $: if (unviewed.length > 0) {
        unviewed.forEach(r => updateRecord(r.id, { isViewed: true }));
    }

    $: isStaffSide = $userStore?.role === 'staf' || $userStore?.role === 'protokol' || $userStore?.role === 'pimpinan';
    $: pendingStaffReports = displayRecords.filter((r) => r.status !== 'Rejected' && r.reportStatus !== 'Completed');

    onDestroy(() => {
        if (typeof window !== 'undefined') clearTimeout(debounceTimer);
    });

    onMount(() => {});
</script>

<svelte:head>
    <title>Laporan &amp; Berkas Luar Negeri | SIPERDIN</title>
</svelte:head>

<svelte:window on:scroll|passive={handleWindowScroll} />

<div class="space-y-5 pb-20 w-full">
    <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 bg-white px-6 py-5 rounded-xl shadow-[0_1px_2px_rgba(28,25,23,0.04)] border border-[#e6e3dc]">
        <div>
            <p class="text-xs font-medium text-slate-500">Dinas Luar Negeri</p>
            <h1 class="mt-1 text-2xl font-semibold text-slate-900 tracking-tight">Laporan &amp; Berkas Luar Negeri</h1>
            <p class="text-sm text-slate-500 mt-1">Tulis laporan kegiatan, unggah dokumentasi, dan lengkapi rincian biaya luar negeri</p>
        </div>
    </div>

    {#if isStaffSide && pendingStaffReports.length > 0}
        <div class="rounded-xl border border-amber-200 bg-amber-50/90 px-5 py-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div class="flex items-start sm:items-center gap-3">
                <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-amber-600 text-white">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4.5 w-4.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                    </svg>
                </div>
                <div>
                    <p class="text-xs font-bold text-amber-950">
                        Ada {pendingStaffReports.length} laporan luar negeri yang belum lengkap
                    </p>
                    <p class="text-[11px] text-amber-900/80 mt-0.5">
                        Lengkapi uraian laporan, dokumentasi kegiatan, dan bukti biaya pada setiap SPJ berstatus Belum Lapor di bawah ini.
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

    <div class="bg-white p-4 rounded-xl shadow-xs border border-slate-200">
        <AdminTableFilters
            bind:searchQuery
            bind:statusFilter
            bind:sortOption
            bind:startDate
            bind:endDate
            statusOptions={statusOptions}
        />
    </div>

    <div class="rounded-xl border border-slate-200 shadow-xs bg-white overflow-hidden relative flex flex-col">
        <div class="overflow-x-auto w-full relative min-h-[400px]">
            <table class="w-full text-sm text-left relative border-collapse">
                <thead class="bg-slate-50/80 sticky top-0 z-20 border-b border-slate-200/80 text-xs font-medium text-slate-500">
                    <tr>
                        <th class="min-w-[120px] font-semibold pl-5 py-3.5 bg-slate-50">{($userStore.role !== 'protokol' && $userStore.role !== 'staf' && $userStore.role !== 'pimpinan') ? 'ID SPJ' : 'No. SPJ'}</th>
                        <th class="min-w-[250px] font-semibold py-3.5 bg-slate-50">Tujuan &amp; Negara</th>
                        <th class="min-w-[160px] font-semibold py-3.5 bg-slate-50">Tanggal</th>
                        <th class="w-[120px] min-w-[120px] font-semibold py-3.5 bg-slate-50">Status Laporan</th>
                        <th class="w-[150px] min-w-[150px] font-semibold text-center pr-5 py-3.5 bg-slate-50">Aksi</th>
                    </tr>
                </thead>
                <tbody>
                    {#if displayRecords.length === 0}
                        <tr>
                            <td colspan="5" class="p-0">
                                {#if $isFetchingRecords}
                                    <SkeletonTable rows={8} />
                                {:else}
                                    <div class="p-12 text-center text-slate-500 w-full">
                                        <EmptyState />
                                    </div>
                                {/if}
                            </td>
                        </tr>
                    {:else}
                        {#each displayRecords as record (record.spd)}
                            <tr class="hover:bg-slate-50/50 border-b border-slate-100 transition-colors bg-white">
                                <td class="pl-5 py-4 align-middle">
                                    <span class="inline-flex items-center font-mono text-[13px] font-bold tracking-widest text-slate-700">{record.spd}</span>
                                    <div class="mt-1">
                                        <span class="inline-flex items-center rounded-full px-2 py-0.5 text-[9px] font-bold tracking-wide bg-indigo-50 text-indigo-700 border border-indigo-200">
                                            Luar Negeri
                                        </span>
                                    </div>
                                    <div class="mt-2 text-[10px] text-slate-400">
                                        {formatParticipantCount(groupedRecordsMap[record.spd] || [record])}
                                    </div>
                                </td>
                                <td class="py-4 align-top">
                                    <div class="font-medium text-slate-800 text-sm line-clamp-2">
                                        {record.stakeholder ? `${record.purpose} ${record.stakeholder}` : record.purpose}
                                    </div>
                                    {#if record.agenda}
                                        <div class="text-[11px] text-slate-600 mt-1.5 font-medium">
                                            <span class="text-slate-400 font-normal mr-1">Agenda:</span>{record.agenda}
                                        </div>
                                    {/if}
                                    <div class="text-xs text-slate-500 mt-1 flex items-center gap-1">
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-slate-400 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                                        </svg>
                                        <span class="line-clamp-2 leading-relaxed">{formatLocations(record)}</span>
                                    </div>
                                </td>
                                <td class="py-4 align-top text-xs text-slate-600">
                                    <div class="whitespace-nowrap">
                                        {new Date(record.startDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })}
                                    </div>
                                    <div class="text-slate-400 my-0.5 text-[10px]">s/d</div>
                                    <div class="whitespace-nowrap">
                                        {new Date(record.endDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })}
                                    </div>
                                </td>
                                <td class="py-4 align-top">
                                    <div class="flex flex-col gap-1.5 items-start">
                                        <span class={cn("inline-flex items-center rounded-full px-2.5 py-0.5 text-[10px] font-bold  border",
                                            record.reportStatus === 'Completed' ? "bg-emerald-50 text-emerald-700 border-emerald-100" :
                                            record.reportStatus === 'Draft' ? "bg-sky-50 text-sky-700 border-sky-100" :
                                            "bg-amber-50 text-amber-700 border-amber-100")}>
                                            {record.reportStatus === 'Completed' ? 'Selesai' :
                                             record.reportStatus === 'Draft' ? 'Draft' : 'Pending'}
                                        </span>
                                    </div>
                                </td>
                                <td class="text-center pr-5 py-4 align-top">
                                    <div class="flex items-center justify-center gap-2">
                                        <a href={`/dashboard/laporan/${encodeURIComponent(record.spd)}`} class="flex-1">
                                            <button
                                                type="button"
                                                class={cn("w-full px-2.5 py-1.5 rounded-lg text-[11px] font-medium shadow-sm transition-colors border flex items-center justify-center gap-1.5 whitespace-nowrap cursor-pointer",
                                                    record.reportStatus === 'Completed' || $userStore.role === 'kasubag'
                                                    ? "bg-white text-slate-700 border-slate-200 hover:bg-slate-50 hover:text-blue-600"
                                                    : "bg-[#14378c] border-[#14378c] hover:bg-[#0f2b70] text-white")}
                                            >
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                                                </svg>
                                                {$userStore.role === 'kasubag' ? 'Lihat Laporan' : (record.reportStatus === 'Completed' ? 'Edit Laporan' : 'Input Laporan')}
                                            </button>
                                        </a>
                                    </div>
                                </td>
                            </tr>
                        {/each}

                        {#if $isFetchingRecords && currentCursor}
                            <tr>
                                <td colspan="5" class="p-6 text-center">
                                    <div class="flex items-center justify-center gap-1">
                                        <LottieLoader size="32px" />
                                        <span class="text-sm text-slate-500">Memuat data selanjutnya...</span>
                                    </div>
                                </td>
                            </tr>
                        {/if}
                    {/if}
                </tbody>
            </table>
        </div>
    </div>
</div>
