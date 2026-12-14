<script>
    import { createEventDispatcher } from 'svelte';
    import { portal } from '$lib/shared/actions/portal';
    import { fade, scale } from 'svelte/transition';
    import { api } from '$lib/shared/api';
    import { toast } from '$lib/shared/stores/toast';
    import { formatCurrency, formatLocations } from '$lib/shared/utils/utils';
    import { formatParticipantCount } from '$lib/shared/stores/master-data';

    const dispatch = createEventDispatcher();

    /** @type {Array<any>} */
    export let luarKotaGroups = [];
    /** @type {Array<any>} */
    export let luarNegeriGroups = [];
    /** @type {Array<any>} */
    export let dalkotRows = [];
    export let userRole = '';

    $: canVerifyTravel = userRole === 'super_admin' || userRole === 'tim_keuangan';
    $: canVerifyDalkot = userRole === 'super_admin' || userRole === 'tim_keuangan' || userRole === 'kasubag';

    let activeFilter = 'all'; // 'all' | 'luar_kota' | 'luar_negeri' | 'dalkot'
    let showAll = false;

    // Confirmation Dialog State
    let dialogOpen = false;
    /** @type {'approve' | 'reject'} */
    let dialogAction = 'approve';
    /** @type {any} */
    let selectedItem = null;
    let verifierNote = '';
    let selectedBudgetSource = '';
    let selectedFinanceSourceId = '';
    let submitting = false;
    let dialogError = '';

    // Finance Sources for GUP / LS selection when approving
    /** @type {Array<any>} */
    let financeSources = [];
    let loadedSourcesYear = 0;
    let loadingSources = false;

    function formatShortDate(d) {
        if (!d) return '-';
        try {
            return new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric' }).format(new Date(d));
        } catch {
            return String(d);
        }
    }

    function extractTravelST(item) {
        const set = new Set();
        if (item?.suratTugasNumber) set.add(String(item.suratTugasNumber).trim());
        if (Array.isArray(item?.suratTugasGroups)) {
            for (const g of item.suratTugasGroups) {
                if (g?.suratTugasNumber) set.add(String(g.suratTugasNumber).trim());
            }
        }
        if (Array.isArray(item?.employeesList)) {
            for (const e of item.employeesList) {
                if (e?.suratTugasNumber) set.add(String(e.suratTugasNumber).trim());
            }
        }
        return [...set].filter(Boolean).join(' · ');
    }

    function extractDalkotST(row) {
        const set = new Set();
        if (row?.assignmentLetterNumber) set.add(String(row.assignmentLetterNumber).trim());
        if (Array.isArray(row?.assignmentLetters)) {
            for (const l of row.assignmentLetters) {
                if (l?.number) set.add(String(l.number).trim());
            }
        }
        return [...set].filter(Boolean).join(' · ');
    }

    $: pendingItems = (() => {
        const items = [];

        if (canVerifyTravel) {
            for (const g of luarKotaGroups || []) {
                if (g.status !== 'Submitted') continue;
                items.push({
                    key: `lk-${g.spd || g.id}`,
                    kind: 'luar_kota',
                    kindLabel: 'Luar Kota',
                    code: g.spd || '-',
                    suratTugas: extractTravelST(g),
                    title: g.purpose || g.agenda || 'Perjalanan Dinas Luar Kota',
                    destination: formatLocations(g) || g.province || '-',
                    dateText:
                        g.endDate && formatShortDate(g.endDate) !== formatShortDate(g.startDate)
                            ? `${formatShortDate(g.startDate)} – ${formatShortDate(g.endDate)}`
                            : formatShortDate(g.startDate),
                    people: `${g.stakeholder || 'Tanpa pimpinan'} · ${formatParticipantCount(g.employeesList || [g])}`,
                    totalCost: Number(g.totalSpdCost || g.totalCost || 0),
                    year: g.startDate ? new Date(g.startDate).getFullYear() : new Date().getFullYear(),
                    href: `/dashboard/admin/perdin?type=luar_kota&search=${encodeURIComponent(g.spd || '')}`,
                    raw: g
                });
            }

            for (const g of luarNegeriGroups || []) {
                if (g.status !== 'Submitted') continue;
                items.push({
                    key: `ln-${g.spd || g.id}`,
                    kind: 'luar_negeri',
                    kindLabel: 'Luar Negeri',
                    code: g.spd || '-',
                    suratTugas: extractTravelST(g),
                    title: g.purpose || g.agenda || 'Perjalanan Dinas Luar Negeri',
                    destination: formatLocations(g) || g.province || '-',
                    dateText:
                        g.endDate && formatShortDate(g.endDate) !== formatShortDate(g.startDate)
                            ? `${formatShortDate(g.startDate)} – ${formatShortDate(g.endDate)}`
                            : formatShortDate(g.startDate),
                    people: `${g.stakeholder || 'Tanpa pimpinan'} · ${formatParticipantCount(g.employeesList || [g])}`,
                    totalCost: Number(g.totalSpdCost || g.totalCost || 0),
                    year: g.startDate ? new Date(g.startDate).getFullYear() : new Date().getFullYear(),
                    href: `/dashboard/admin/perdin?type=luar_negeri&search=${encodeURIComponent(g.spd || '')}`,
                    raw: g
                });
            }
        }

        if (canVerifyDalkot) {
            for (const row of dalkotRows || []) {
                if (row.status !== 'Pending') continue;
                const total = Number(row.totalSPJAmount || 0) + Number(row.totalRiilAmount || 0);
                items.push({
                    key: `dk-${row.id}`,
                    kind: 'dalkot',
                    kindLabel: 'Dalam Kota',
                    code: row.businessId || '-',
                    suratTugas: extractDalkotST(row),
                    title: row.activityName || 'Perjalanan Dinas Dalam Kota',
                    destination: row.location || 'DKI Jakarta',
                    dateText: formatShortDate(row.serviceDate),
                    people: `${row.accompaniedOfficial || 'Tanpa pimpinan'} · ${row.officerCount || row.officers?.length || 0} petugas`,
                    totalCost: total,
                    year: row.serviceDate ? new Date(row.serviceDate).getFullYear() : new Date().getFullYear(),
                    href: `/dashboard/admin/perdin?type=dalkot&search=${encodeURIComponent(row.businessId || '')}`,
                    raw: row
                });
            }
        }

        return items;
    })();

    $: filteredItems =
        activeFilter === 'all' ? pendingItems : pendingItems.filter((item) => item.kind === activeFilter);
    $: visibleItems = showAll ? filteredItems : filteredItems.slice(0, 5);

    $: filteredFinanceSources = financeSources.filter((src) => {
        if (!selectedBudgetSource) return true;
        return String(src?.type || '').toUpperCase() === selectedBudgetSource;
    });

    async function ensureFinanceSources(year) {
        const targetYear = Number(year) || new Date().getFullYear();
        if (loadedSourcesYear === targetYear && financeSources.length > 0) return;
        loadingSources = true;
        try {
            const res = await api.getFinanceSources(targetYear);
            financeSources = res?.sources || [];
            loadedSourcesYear = targetYear;
        } catch {
            financeSources = [];
        } finally {
            loadingSources = false;
        }
    }

    /** @param {any} item @param {'approve' | 'reject'} action */
    async function openConfirmDialog(item, action) {
        selectedItem = item;
        dialogAction = action;
        verifierNote = '';
        dialogError = '';
        selectedBudgetSource = item?.raw?.budgetSource || '';
        selectedFinanceSourceId = item?.raw?.financeSourceId || '';
        dialogOpen = true;

        if (action === 'approve') {
            await ensureFinanceSources(item?.year);
            if (!selectedBudgetSource && financeSources.length > 0) {
                const defaultSrc = financeSources.find((s) => Number(s.remaining || 0) > 0) || financeSources[0];
                if (defaultSrc) {
                    selectedBudgetSource = String(defaultSrc.type || '').toUpperCase();
                    selectedFinanceSourceId = defaultSrc.id || '';
                }
            }
        }
    }

    function closeConfirmDialog() {
        if (submitting) return;
        dialogOpen = false;
        selectedItem = null;
        verifierNote = '';
        dialogError = '';
    }

    function handleBudgetTypeChange() {
        const matching = financeSources.filter(
            (s) => String(s?.type || '').toUpperCase() === selectedBudgetSource
        );
        if (!matching.some((s) => s.id === selectedFinanceSourceId)) {
            selectedFinanceSourceId = matching[0]?.id || '';
        }
    }

    async function handleConfirmSubmit() {
        if (!selectedItem || submitting) return;
        dialogError = '';

        const cleanNote = verifierNote.trim();

        if (dialogAction === 'reject' && !cleanNote) {
            dialogError = 'Mohon isi catatan / alasan penolakan agar pengaju dapat melakukan perbaikan.';
            return;
        }

        if (dialogAction === 'approve' && selectedItem.kind === 'dalkot') {
            if (!selectedBudgetSource || !selectedFinanceSourceId) {
                dialogError = 'Pilih jenis anggaran (GUP/LS) dan sumber dana sebelum menyetujui Dalkot.';
                return;
            }
        }

        submitting = true;
        try {
            if (selectedItem.kind === 'dalkot') {
                if (dialogAction === 'approve') {
                    await api.verifyDalkot(selectedItem.raw.id, {
                        status: 'Sukses',
                        budgetSource: selectedBudgetSource,
                        financeSourceId: selectedFinanceSourceId,
                        rejectionReason: cleanNote || undefined
                    });
                    toast.success(`Pengajuan ${selectedItem.code} disetujui.`);
                } else {
                    await api.verifyDalkot(selectedItem.raw.id, {
                        status: 'Ditolak',
                        rejectionReason: cleanNote
                    });
                    toast.success(`Pengajuan ${selectedItem.code} ditolak beserta catatan.`);
                }
            } else {
                // Luar Kota / Luar Negeri: update all employee records in the SPD group
                const groupRecords = Array.isArray(selectedItem.raw.employeesList) && selectedItem.raw.employeesList.length > 0
                    ? selectedItem.raw.employeesList
                    : [selectedItem.raw];

                const nextStatus = dialogAction === 'approve' ? 'Approved' : 'Rejected';

                for (const rec of groupRecords) {
                    /** @type {any} */
                    const payload = { status: nextStatus };
                    if (dialogAction === 'approve' && selectedBudgetSource) {
                        payload.budgetSource = selectedBudgetSource;
                        if (selectedFinanceSourceId) {
                            payload.financeSourceId = selectedFinanceSourceId;
                        }
                    }
                    await api.updateRecord(rec.id, payload);
                }

                // Send verifier note notification to the applicant/staff if a note was provided
                if (cleanNote && groupRecords[0]?.id) {
                    const prefix = dialogAction === 'approve' ? '[Catatan Verifikasi - Disetujui]' : '[Catatan Penolakan]';
                    try {
                        await api.sendReportReminder(groupRecords[0].id, `${prefix} ${cleanNote}`);
                    } catch {
                        // Do not fail verification if secondary notification fails
                    }
                }

                toast.success(
                    dialogAction === 'approve'
                        ? `Pengajuan ${selectedItem.code} berhasil disetujui.`
                        : `Pengajuan ${selectedItem.code} ditolak beserta catatan.`
                );
            }

            dialogOpen = false;
            selectedItem = null;
            verifierNote = '';
            dispatch('verified');
        } catch (err) {
            dialogError = err instanceof Error ? err.message : 'Gagal memproses verifikasi pengajuan.';
        } finally {
            submitting = false;
        }
    }

    /** @param {KeyboardEvent} e */
    function handleKeydown(e) {
        if (dialogOpen && e.key === 'Escape' && !submitting) {
            closeConfirmDialog();
        }
    }
</script>

<svelte:window on:keydown={handleKeydown} />

{#if canVerifyTravel || canVerifyDalkot}
    <section class="rounded-xl border border-[#DDE1EA] bg-white shadow-[0_1px_2px_rgba(28,25,23,0.04)] overflow-hidden">
        <!-- Header -->
        <div class="flex flex-col gap-3 border-b border-[#EAEDF2] px-4 sm:px-5 py-4">
            <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                    <div class="flex flex-wrap items-center gap-2">
                        <h3 class="text-[15px] font-semibold text-[#111827]">
                            Verifikasi Langsung
                        </h3>
                        <span class="rounded-full px-2 py-0.5 font-mono text-[11px] font-semibold tabular-nums {pendingItems.length > 0
                            ? 'bg-[#FFC83D] text-[#111827]'
                            : 'bg-[#EAEDF2] text-[#64748B]'}">
                            {pendingItems.length} menunggu
                        </span>
                    </div>
                    <p class="mt-0.5 text-xs text-[#64748B]">
                        Terima atau tolak pengajuan perjalanan dinas langsung dari beranda beserta catatan
                    </p>
                </div>

                <a
                    href="/dashboard/admin/perdin"
                    class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-[#DDE1EA] bg-white hover:bg-[#EAEDF2] px-3 py-1.5 text-xs font-medium text-[#111827] transition-colors whitespace-nowrap"
                >
                    Halaman verifikasi →
                </a>
            </div>

            {#if pendingItems.length > 0 && canVerifyTravel}
                <div class="flex flex-wrap items-center gap-1.5">
                    {#each [
                        { id: 'all', label: 'Semua', count: pendingItems.length },
                        { id: 'luar_kota', label: 'Luar Kota', count: pendingItems.filter((i) => i.kind === 'luar_kota').length },
                        { id: 'luar_negeri', label: 'Luar Negeri', count: pendingItems.filter((i) => i.kind === 'luar_negeri').length },
                        { id: 'dalkot', label: 'Dalam Kota', count: pendingItems.filter((i) => i.kind === 'dalkot').length }
                    ] as f}
                        <button
                            type="button"
                            on:click={() => {
                                activeFilter = f.id;
                                showAll = false;
                            }}
                            class="rounded-lg border px-2.5 py-1 text-xs font-medium transition-colors cursor-pointer {activeFilter === f.id
                                ? 'border-[#1F3FBF] bg-[#1F3FBF] text-white'
                                : 'border-[#DDE1EA] bg-white text-[#475569] hover:bg-[#F4F5F7]'}"
                        >
                            {f.label} <span class="font-mono text-[10px] opacity-80 tabular-nums">({f.count})</span>
                        </button>
                    {/each}
                </div>
            {/if}
        </div>

        <!-- Pending Verification Rows -->
        {#if filteredItems.length === 0}
            <div class="flex flex-col sm:flex-row items-center justify-between gap-3 px-5 py-6 text-center sm:text-left">
                <div class="flex items-center gap-3">
                    <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-emerald-200 bg-emerald-50 text-emerald-700">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                        </svg>
                    </span>
                    <div>
                        <p class="text-sm font-medium text-[#111827]">Semua pengajuan sudah diverifikasi</p>
                        <p class="text-xs text-[#64748B] mt-0.5">Tidak ada pengajuan yang sedang menunggu persetujuan pada kategori ini</p>
                    </div>
                </div>
            </div>
        {:else}
            <div class="divide-y divide-[#EAEDF2]">
                {#each visibleItems as item (item.key)}
                    <div class="flex flex-col md:flex-row md:items-center justify-between gap-3 px-4 sm:px-5 py-3.5 hover:bg-[#F4F5F7]/50 transition-colors">
                        <div class="min-w-0 flex-1 space-y-1">
                            <div class="flex flex-wrap items-center gap-1.5">
                                <span class="font-mono text-xs font-semibold text-[#111827] tabular-nums">
                                    {item.code}
                                </span>
                                <span class="rounded bg-[#EDF1FF] px-1.5 py-0.5 text-[10px] font-semibold text-[#1F3FBF]">
                                    {item.kindLabel}
                                </span>
                                {#if item.suratTugas}
                                    <span class="truncate max-w-[240px] rounded bg-[#F4F5F7] border border-[#DDE1EA] px-1.5 py-0.5 font-mono text-[10px] text-[#475569]">
                                        ST: {item.suratTugas}
                                    </span>
                                {/if}
                            </div>

                            <div class="text-[13px] font-semibold text-[#111827] leading-snug line-clamp-1">
                                {item.title}
                            </div>

                            <div class="flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-xs text-[#64748B]">
                                <span class="font-medium text-[#475569]">{item.destination}</span>
                                <span>•</span>
                                <span class="font-mono text-[11px] tabular-nums">{item.dateText}</span>
                                <span>•</span>
                                <span class="truncate">{item.people}</span>
                            </div>
                        </div>

                        <div class="flex flex-wrap sm:flex-nowrap items-center justify-between md:justify-end gap-3 shrink-0 pt-1 md:pt-0 border-t border-[#EAEDF2] md:border-t-0">
                            <div class="text-left md:text-right">
                                <span class="block text-[10px] text-[#64748B]">Estimasi biaya</span>
                                <span class="font-mono text-xs font-semibold text-[#111827] tabular-nums">
                                    {formatCurrency(item.totalCost)}
                                </span>
                            </div>

                            <div class="flex items-center gap-1.5">
                                <a
                                    href={item.href}
                                    class="inline-flex h-8 items-center justify-center rounded-lg border border-[#DDE1EA] bg-white hover:bg-[#EAEDF2] px-2.5 text-xs font-medium text-[#475569] transition-colors whitespace-nowrap"
                                    title="Buka rincian lengkap"
                                >
                                    Rincian
                                </a>
                                <button
                                    type="button"
                                    on:click={() => openConfirmDialog(item, 'reject')}
                                    class="inline-flex h-8 items-center justify-center rounded-lg border border-red-200 bg-white hover:bg-red-50 px-3 text-xs font-semibold text-red-600 transition-colors cursor-pointer whitespace-nowrap"
                                >
                                    Tolak
                                </button>
                                <button
                                    type="button"
                                    on:click={() => openConfirmDialog(item, 'approve')}
                                    class="inline-flex h-8 items-center justify-center rounded-lg bg-[#1F3FBF] hover:bg-[#173199] px-3 text-xs font-semibold text-white transition-colors cursor-pointer whitespace-nowrap"
                                >
                                    Terima
                                </button>
                            </div>
                        </div>
                    </div>
                {/each}
            </div>

            {#if filteredItems.length > 5}
                <div class="border-t border-[#EAEDF2] bg-[#F4F5F7]/50 px-4 py-2.5 text-center">
                    <button
                        type="button"
                        on:click={() => (showAll = !showAll)}
                        class="text-xs font-medium text-[#1F3FBF] hover:underline cursor-pointer"
                    >
                        {showAll ? 'Tampilkan lebih sedikit' : `Tampilkan semua (${filteredItems.length} pengajuan)`}
                    </button>
                </div>
            {/if}
        {/if}
    </section>
{/if}

<!-- Centered Confirmation Dialog with Verification / Rejection Note -->
{#if dialogOpen && selectedItem}
    <div
        use:portal
        class="fixed inset-0 z-[9999] flex items-center justify-center p-4"
        role="dialog"
        aria-modal="true"
        aria-labelledby="quick-verify-dialog-title"
    >
        <!-- Backdrop -->
        <button
            type="button"
            aria-label="Tutup konfirmasi"
            on:click={closeConfirmDialog}
            transition:fade={{ duration: 150 }}
            class="fixed inset-0 bg-[#111827]/45 backdrop-blur-[2px] cursor-default"
        ></button>

        <!-- Centered Modal Panel -->
        <div
            transition:scale={{ start: 0.96, duration: 180 }}
            class="relative z-10 w-full max-w-[440px] overflow-hidden rounded-2xl border border-[#DDE1EA] bg-white shadow-[0_24px_60px_rgba(15,23,42,0.22)]"
        >
            <div class="px-6 pt-6 pb-5">
                <!-- Semantic Icon -->
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full {dialogAction === 'approve'
                    ? 'bg-[#EDF1FF] text-[#1F3FBF]'
                    : 'bg-red-50 text-red-600'}">
                    {#if dialogAction === 'approve'}
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                        </svg>
                    {:else}
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m9-.75a9 9 0 11-18 0 9 9 0 0118 0zm-9 3.75h.008v.008H12v-.008z" />
                        </svg>
                    {/if}
                </div>

                <!-- Title & Subtitle -->
                <div class="mt-3.5 text-center">
                    <h3 id="quick-verify-dialog-title" class="text-base font-semibold text-[#111827]">
                        {dialogAction === 'approve' ? 'Terima pengajuan ini?' : 'Tolak pengajuan ini?'}
                    </h3>
                    <p class="mt-1 text-xs text-[#64748B] leading-relaxed">
                        {dialogAction === 'approve'
                            ? 'Status pengajuan akan disetujui dan dapat dilanjutkan ke tahap pencairan.'
                            : 'Pengajuan akan ditandai ditolak dan catatan Anda akan dikirim ke pengaju.'}
                    </p>
                </div>

                <!-- Compact Item Summary -->
                <div class="mt-4 rounded-xl border border-[#EAEDF2] bg-[#F4F5F7] p-3 text-xs space-y-1">
                    <div class="flex items-center justify-between gap-2">
                        <span class="font-mono font-semibold text-[#111827] tabular-nums">{selectedItem.code}</span>
                        <span class="font-mono font-semibold text-[#1F3FBF] tabular-nums">{formatCurrency(selectedItem.totalCost)}</span>
                    </div>
                    <div class="text-[#111827] font-medium line-clamp-1">{selectedItem.title}</div>
                    <div class="text-[11px] text-[#64748B] truncate">
                        {selectedItem.destination} · {selectedItem.dateText}
                        {#if selectedItem.suratTugas}
                            · ST: {selectedItem.suratTugas}
                        {/if}
                    </div>
                </div>

                {#if dialogError}
                    <div class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs font-medium text-red-700">
                        {dialogError}
                    </div>
                {/if}

                <!-- Budget Source Picker (Required for Dalkot Approve, Optional/Helpful for LK & LN Approve) -->
                {#if dialogAction === 'approve'}
                    <div class="mt-4 space-y-2.5">
                        <div class="grid grid-cols-2 gap-2.5">
                            <div>
                                <label for="qv-budget-type" class="mb-1 block text-xs font-medium text-[#475569]">
                                    Anggaran {selectedItem.kind === 'dalkot' ? '*' : '(Opsional)'}
                                </label>
                                <select
                                    id="qv-budget-type"
                                    bind:value={selectedBudgetSource}
                                    on:change={handleBudgetTypeChange}
                                    disabled={submitting}
                                    class="h-9 w-full rounded-lg border border-[#DDE1EA] bg-white px-2.5 text-xs font-medium text-[#111827] outline-none focus:border-[#1F3FBF]"
                                >
                                    <option value="">{selectedItem.kind === 'dalkot' ? 'Pilih GUP / LS' : 'Belum dipilih'}</option>
                                    <option value="GUP">GUP</option>
                                    <option value="LS">LS</option>
                                </select>
                            </div>
                            <div>
                                <label for="qv-finance-source" class="mb-1 block text-xs font-medium text-[#475569]">
                                    Sumber Dana {selectedItem.kind === 'dalkot' ? '*' : '(Opsional)'}
                                </label>
                                <select
                                    id="qv-finance-source"
                                    bind:value={selectedFinanceSourceId}
                                    disabled={submitting || loadingSources || !selectedBudgetSource}
                                    class="h-9 w-full rounded-lg border border-[#DDE1EA] bg-white px-2.5 text-xs font-medium text-[#111827] outline-none focus:border-[#1F3FBF] disabled:bg-[#F4F5F7] disabled:text-[#64748B]"
                                >
                                    <option value="">
                                        {loadingSources ? 'Memuat...' : 'Pilih sumber dana'}
                                    </option>
                                    {#each filteredFinanceSources as src}
                                        <option value={src.id}>
                                            {src.name} (Sisa {formatCurrency(src.remaining || 0)})
                                        </option>
                                    {/each}
                                </select>
                            </div>
                        </div>
                    </div>
                {/if}

                <!-- Note / Catatan Field -->
                <div class="mt-4">
                    <label for="qv-verifier-note" class="mb-1.5 block text-xs font-medium text-[#111827]">
                        {dialogAction === 'approve'
                            ? 'Catatan Verifikasi (Opsional)'
                            : 'Catatan / Alasan Penolakan *'}
                    </label>
                    <textarea
                        id="qv-verifier-note"
                        rows="3"
                        bind:value={verifierNote}
                        disabled={submitting}
                        placeholder={dialogAction === 'approve'
                            ? 'Tambahkan catatan untuk pengaju atau tim keuangan jika diperlukan'
                            : 'Tuliskan alasan penolakan atau bagian yang perlu diperbaiki'}
                        class="w-full resize-none rounded-xl border border-[#DDE1EA] bg-[#F4F5F7]/60 px-3 py-2.5 text-xs text-[#111827] placeholder:text-[#64748B] focus:bg-white focus:border-[#1F3FBF] focus:outline-none transition-colors"
                    ></textarea>
                </div>

                <!-- Dual Action Footer -->
                <div class="mt-5 grid grid-cols-2 gap-2.5">
                    <button
                        type="button"
                        on:click={closeConfirmDialog}
                        disabled={submitting}
                        class="h-10 rounded-xl border border-[#DDE1EA] bg-white hover:bg-[#F4F5F7] text-xs font-semibold text-[#475569] transition-colors disabled:opacity-50 cursor-pointer"
                    >
                        Batal
                    </button>
                    <button
                        type="button"
                        on:click={handleConfirmSubmit}
                        disabled={submitting}
                        class="h-10 rounded-xl text-xs font-semibold text-white transition-colors disabled:opacity-60 cursor-pointer {dialogAction === 'approve'
                            ? 'bg-[#1F3FBF] hover:bg-[#173199]'
                            : 'bg-red-600 hover:bg-red-700'}"
                    >
                        {#if submitting}
                            Memproses...
                        {:else if dialogAction === 'approve'}
                            Ya, Terima
                        {:else}
                            Ya, Tolak
                        {/if}
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}
