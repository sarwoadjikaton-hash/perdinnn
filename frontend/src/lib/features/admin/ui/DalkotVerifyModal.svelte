<script>
    import { createEventDispatcher } from 'svelte';
    import { api } from '$lib/shared/api';
    import { toast } from '$lib/shared/stores/toast';
    import { userStore } from '$lib/features/auth/store';
    import { formatCurrency } from '$lib/shared/utils/utils';
    import { isPimpinanRecord } from '$lib/shared/stores/master-data';

    export let open = false;
    export let record = null;

    const dispatch = createEventDispatcher();

    $: canMutateFinance = $userStore.role === 'super_admin' || $userStore.role === 'tim_keuangan';
    $: isPaid = record?.paymentStatus === 'Paid';

    let budgetSource = 'GUP';
    let financeSourceId = '';
    let sourceOptions = [];
    let loadingSources = false;
    let sourceError = '';
    let submitting = false;
    let showRejectBox = false;
    let rejectionReason = '';
    let lastInitKey = '';
    let sourceRequestSeq = 0;

    $: totalCost = record ? Number(record.totalSPJAmount || 0) + Number(record.totalRiilAmount || 0) : 0;
    $: recordYear = (() => {
        if (record?.serviceDate) {
            const y = new Date(`${String(record.serviceDate).slice(0, 10)}T00:00:00`).getFullYear();
            if (!Number.isNaN(y) && y >= 2020) return y;
        }
        return new Date().getFullYear();
    })();

    $: uniqueOfficers = (() => {
        if (!record?.officers) return [];
        const map = new Map();
        for (const off of record.officers) {
            const key = off.employeeId || String(off.name || '').toLowerCase().trim();
            if (!map.has(key)) {
                const isPim = isPimpinanRecord({
                    stakeholder: record.accompaniedOfficial || '',
                    employee: { name: off.name || '', position: off.position || '' }
                });
                map.set(key, {
                    name: off.name || '-',
                    position: off.position || '-',
                    grade: off.grade || '-',
                    isPimpinan: isPim,
                    spj: 0,
                    riil: 0
                });
            }
            const item = map.get(key);
            if (String(off.officerGroup || '').toUpperCase() === 'SPJ') {
                item.spj += Number(off.amount || 0);
            } else {
                item.riil += Number(off.amount || 0);
            }
        }
        return [...map.values()].sort((a, b) => Number(b.isPimpinan) - Number(a.isPimpinan));
    })();

    $: selectedOption = sourceOptions.find((o) => o.id === financeSourceId) || null;
    $: insufficientBalance = Boolean(selectedOption && totalCost > Number(selectedOption.available || 0));

    $: if (open && record) {
        const initKey = `${record.id}:${record.updatedAt || ''}`;
        if (initKey !== lastInitKey) {
            lastInitKey = initKey;
            budgetSource = record.budgetSource === 'LS' ? 'LS' : 'GUP';
            financeSourceId = record.financeSourceId || '';
            showRejectBox = false;
            rejectionReason = record.rejectionReason || '';
            loadSourceOptions(budgetSource);
        }
    }

    $: if (!open) {
        lastInitKey = '';
    }

    async function loadSourceOptions(type) {
        if (!record) return;
        const seq = ++sourceRequestSeq;
        loadingSources = true;
        sourceError = '';
        try {
            const opts = await api.getFinanceSourceOptions(recordYear, type, record.businessId);
            if (seq !== sourceRequestSeq || type !== budgetSource) return;
            sourceOptions = Array.isArray(opts) ? opts : [];
            if (financeSourceId && !sourceOptions.some((o) => o.id === financeSourceId)) {
                financeSourceId = '';
            }
            if (!financeSourceId && sourceOptions.length > 0) {
                const best = sourceOptions.find((o) => Number(o.available || 0) >= totalCost) || sourceOptions[0];
                financeSourceId = best.id;
            }
        } catch (err) {
            if (seq !== sourceRequestSeq) return;
            sourceOptions = [];
            sourceError = err instanceof Error ? err.message : 'Gagal memuat sumber dana.';
        } finally {
            if (seq === sourceRequestSeq) {
                loadingSources = false;
            }
        }
    }

    function selectBudgetType(type) {
        if (budgetSource === type) return;
        budgetSource = type;
        financeSourceId = '';
        loadSourceOptions(type);
    }

    async function handleApprove() {
        if (!record || submitting) return;
        if (!budgetSource || !financeSourceId) {
            toast.error('Pilih jenis anggaran (GUP/LS) dan sumber dana terlebih dahulu.');
            return;
        }
        if (insufficientBalance) {
            toast.error(`Saldo ${budgetSource} tidak mencukupi untuk nominal ini.`);
            return;
        }
        submitting = true;
        try {
            const updated = await api.verifyDalkot(record.id, {
                status: 'Sukses',
                budgetSource,
                financeSourceId
            });
            toast.success(`Dalkot ${record.businessId} berhasil disetujui menggunakan anggaran ${budgetSource}.`);
            dispatch('updated', updated);
            open = false;
        } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menyetujui pengajuan Dalkot.');
        } finally {
            submitting = false;
        }
    }

    async function handleReject() {
        if (!record || submitting) return;
        submitting = true;
        try {
            const updated = await api.verifyDalkot(record.id, {
                status: 'Ditolak',
                rejectionReason: rejectionReason.trim()
            });
            toast.success(`Dalkot ${record.businessId} ditolak.`);
            dispatch('updated', updated);
            open = false;
        } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menolak pengajuan Dalkot.');
        } finally {
            submitting = false;
        }
    }

    function formatDate(value) {
        if (!value) return '-';
        const d = new Date(`${String(value).slice(0, 10)}T00:00:00`);
        if (Number.isNaN(d.getTime())) return value;
        return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' });
    }
</script>

{#if open && record}
    <!-- svelte-ignore a11y-click-events-have-key-events -->
    <!-- svelte-ignore a11y-no-static-element-interactions -->
    <div
        class="fixed inset-0 z-50 flex items-center justify-center bg-[#1c1917]/40 p-4 overflow-y-auto"
        on:click={() => !submitting && (open = false)}
    >
        <div
            class="w-full max-w-2xl rounded-2xl border border-[#e6e3dc] bg-white shadow-[0_8px_24px_rgba(28,25,23,0.12)] overflow-hidden my-auto"
            on:click|stopPropagation
        >
            <!-- Header -->
            <div class="flex items-start justify-between gap-4 border-b border-[#f2f0eb] bg-[#fdfcfa] px-6 py-4">
                <div>
                    <div class="flex items-center gap-2">
                        <span class="font-mono text-xs font-medium text-[#14378c] bg-[#eef2fa] border border-[#d6e0f5] px-2 py-0.5 rounded">
                            {record.businessId}
                        </span>
                        <span class="inline-flex items-center rounded bg-[#f2f0eb] px-2 py-0.5 text-xs font-medium text-[#57534e]">
                            Dalam Kota
                        </span>
                        <span class="font-mono text-xs text-[#78716c]">{formatDate(record.serviceDate)}</span>
                    </div>
                    <h3 class="mt-1.5 text-base font-medium text-[#1c1917] leading-snug">
                        Verifikasi biaya dalam kota
                    </h3>
                    <p class="mt-0.5 text-xs text-[#57534e] line-clamp-2">{record.activityName}</p>
                </div>
                <button
                    type="button"
                    disabled={submitting}
                    on:click={() => (open = false)}
                    class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-200/70 hover:text-slate-700 transition-colors cursor-pointer"
                    aria-label="Tutup modal verifikasi"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                    </svg>
                </button>
            </div>

            <!-- Body -->
            <div class="max-h-[72vh] overflow-y-auto px-6 py-5 space-y-5">
                <!-- Info Ringkas -->
                <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 rounded-xl border border-[#e6e3dc] bg-[#f8f7f4] p-3.5 text-xs">
                    <div>
                        <span class="block text-[11px] text-[#78716c]">Wilayah &amp; kategori</span>
                        <span class="mt-0.5 block font-medium text-[#1c1917]">{record.location}</span>
                        <span class="text-[11px] text-[#57534e]">{record.category}</span>
                    </div>
                    <div>
                        <span class="block text-[11px] text-[#78716c]">Pimpinan</span>
                        <span class="mt-0.5 block font-medium text-[#1c1917]">
                            {record.accompaniedOfficial || 'Tanpa pimpinan'}
                        </span>
                    </div>
                    <div class="sm:text-right">
                        <span class="block text-[11px] text-[#78716c]">Total biaya</span>
                        <span class="mt-0.5 block font-mono text-base font-medium text-[#14378c] tabular-nums">
                            {formatCurrency(totalCost)}
                        </span>
                        <span class="font-mono text-[11px] text-[#78716c]">
                            T {formatCurrency(record.totalSPJAmount || 0)} + UH {formatCurrency(record.totalRiilAmount || 0)}
                        </span>
                    </div>
                </div>

                <!-- Rincian Petugas -->
                <div>
                    <h4 class="text-xs font-medium text-[#57534e] mb-2">
                        Rincian petugas ({uniqueOfficers.length} orang)
                    </h4>
                    <div class="overflow-hidden rounded-xl border border-[#e6e3dc]">
                        <table class="w-full text-left text-xs">
                            <thead class="bg-[#f8f7f4] border-b border-[#e6e3dc] text-xs font-medium text-[#57534e]">
                                <tr>
                                    <th class="px-3.5 py-2.5 font-medium">Nama petugas</th>
                                    <th class="px-3 py-2.5 text-right font-medium">Transport</th>
                                    <th class="px-3 py-2.5 text-right font-medium">Uang harian</th>
                                    <th class="px-3.5 py-2.5 text-right font-medium">Subtotal</th>
                                </tr>
                            </thead>
                            <tbody class="divide-y divide-slate-100">
                                {#each uniqueOfficers as off}
                                    <tr>
                                        <td class="px-3.5 py-2.5">
                                            <div class="flex items-center gap-1.5 flex-wrap">
                                                <span class="font-semibold text-slate-800">{off.name}</span>
                                                {#if off.isPimpinan}
                                                    <span class="rounded bg-amber-50 border border-amber-200 px-1.5 py-0.5 text-[9px] font-bold uppercase text-amber-700">Pimpinan</span>
                                                {/if}
                                            </div>
                                            <div class="text-[11px] text-slate-400">{off.position}</div>
                                        </td>
                                        <td class="px-3.5 py-2.5 text-right font-mono tabular-nums text-slate-700">{formatCurrency(off.spj)}</td>
                                        <td class="px-3.5 py-2.5 text-right font-mono tabular-nums text-slate-700">{formatCurrency(off.riil)}</td>
                                        <td class="px-3.5 py-2.5 text-right font-mono font-bold tabular-nums text-slate-900">{formatCurrency(off.spj + off.riil)}</td>
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>
                </div>

                <!-- Pilihan Sumber Anggaran GUP / LS -->
                <div class="rounded-xl border border-blue-200/80 bg-blue-50/40 p-4 space-y-3.5">
                    <div class="flex items-center justify-between gap-2">
                        <div>
                            <h4 class="text-xs font-bold text-slate-900">Sumber Anggaran &amp; Pemotongan Pagu</h4>
                            <p class="text-[11px] text-slate-500 mt-0.5">
                                Pilih mekanisme GUP atau LS serta sumber dana DIPA tahun {recordYear}.
                            </p>
                        </div>
                        <div class="inline-flex rounded-lg border border-slate-200 bg-white p-0.5">
                            <button
                                type="button"
                                on:click={() => selectBudgetType('GUP')}
                                class="rounded-md px-3 py-1 text-xs font-bold transition-colors cursor-pointer {budgetSource === 'GUP'
                                    ? 'bg-[#14378c] text-white'
                                    : 'text-slate-600 hover:text-slate-900'}"
                            >
                                GUP
                            </button>
                            <button
                                type="button"
                                on:click={() => selectBudgetType('LS')}
                                class="rounded-md px-3 py-1 text-xs font-bold transition-colors cursor-pointer {budgetSource === 'LS'
                                    ? 'bg-[#14378c] text-white'
                                    : 'text-slate-600 hover:text-slate-900'}"
                            >
                                LS
                            </button>
                        </div>
                    </div>

                    <div>
                        <label for="dalkot-finance-source" class="block text-xs font-semibold text-slate-700 mb-1.5">
                            Sumber Dana ({budgetSource})
                        </label>
                        {#if loadingSources}
                            <div class="rounded-lg border border-slate-200 bg-white px-3 py-2.5 text-xs text-slate-500">
                                Memuat daftar sumber dana {budgetSource}...
                            </div>
                        {:else if sourceError}
                            <div class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">
                                {sourceError}
                            </div>
                        {:else if sourceOptions.length === 0}
                            <div class="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800">
                                Belum ada sumber dana dengan alokasi <strong>{budgetSource}</strong> pada tahun {recordYear}. Tambahkan alokasi di menu <strong>Keuangan → Sumber Dana</strong>.
                            </div>
                        {:else}
                            <select
                                id="dalkot-finance-source"
                                bind:value={financeSourceId}
                                class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2.5 text-xs font-medium text-slate-800 outline-none focus:border-[#14378c] focus:ring-2 focus:ring-blue-100"
                            >
                                {#each sourceOptions as opt}
                                    <option value={opt.id}>
                                        {opt.code} — {opt.name} (Sisa {budgetSource}: {formatCurrency(opt.available || 0)})
                                    </option>
                                {/each}
                            </select>
                            {#if selectedOption}
                                <div class="mt-2 flex items-center justify-between text-[11px]">
                                    <span class="text-slate-500">
                                        Saldo tersedia: <strong class="font-mono text-slate-800">{formatCurrency(selectedOption.available || 0)}</strong>
                                    </span>
                                    <span class="font-mono font-semibold {insufficientBalance ? 'text-red-600' : 'text-emerald-700'}">
                                        {insufficientBalance
                                            ? `Kurang ${formatCurrency(totalCost - Number(selectedOption.available || 0))}`
                                            : `Sisa setelah setujui: ${formatCurrency(Number(selectedOption.available || 0) - totalCost)}`}
                                    </span>
                                </div>
                            {/if}
                        {/if}
                    </div>
                </div>

                {#if showRejectBox}
                    <div class="rounded-xl border border-red-200 bg-red-50/50 p-4 space-y-2">
                        <label for="dalkot-reject-reason" class="block text-xs font-bold text-red-800">
                            Alasan Penolakan (Opsional)
                        </label>
                        <textarea
                            id="dalkot-reject-reason"
                            rows="3"
                            bind:value={rejectionReason}
                            placeholder="Jelaskan catatan perbaikan agar petugas dapat merevisi pengajuan..."
                            class="w-full rounded-lg border border-red-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-red-500"
                        ></textarea>
                    </div>
                {/if}
            </div>

            <!-- Footer -->
            <div class="flex flex-col-reverse sm:flex-row sm:items-center justify-between gap-2.5 border-t border-slate-100 bg-slate-50/70 px-6 py-4">
                <div>
                    {#if canMutateFinance && !isPaid}
                        {#if !showRejectBox}
                            <button
                                type="button"
                                disabled={submitting}
                                on:click={() => (showRejectBox = true)}
                                class="inline-flex items-center gap-1.5 rounded-lg border border-red-200 bg-red-50 px-3.5 py-2 text-xs font-semibold text-red-700 hover:bg-red-100 transition-colors cursor-pointer disabled:opacity-50"
                            >
                                Tolak Pengajuan
                            </button>
                        {:else}
                            <div class="flex items-center gap-2">
                                <button
                                    type="button"
                                    disabled={submitting}
                                    on:click={handleReject}
                                    class="inline-flex items-center gap-1.5 rounded-lg bg-red-600 px-3.5 py-2 text-xs font-semibold text-white hover:bg-red-700 transition-colors cursor-pointer disabled:opacity-50"
                                >
                                    {submitting ? 'Memproses...' : 'Konfirmasi Tolak'}
                                </button>
                                <button
                                    type="button"
                                    disabled={submitting}
                                    on:click={() => (showRejectBox = false)}
                                    class="rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-medium text-slate-600 hover:bg-slate-50 cursor-pointer"
                                >
                                    Batal
                                </button>
                            </div>
                        {/if}
                    {/if}
                </div>

                <div class="flex items-center justify-end gap-2">
                    <button
                        type="button"
                        disabled={submitting}
                        on:click={() => (open = false)}
                        class="rounded-lg border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50 transition-colors cursor-pointer"
                    >
                        Tutup
                    </button>
                    {#if canMutateFinance}
                        <button
                            type="button"
                            disabled={submitting || !financeSourceId || insufficientBalance}
                            on:click={handleApprove}
                            class="inline-flex items-center gap-1.5 rounded-lg bg-[#14378c] px-4 py-2 text-xs font-semibold text-white hover:bg-[#0f2b70] transition-colors cursor-pointer disabled:opacity-50"
                        >
                            {submitting ? 'Menyimpan...' : `Setujui (${budgetSource})`}
                        </button>
                    {/if}
                </div>
            </div>
        </div>
    </div>
{/if}
