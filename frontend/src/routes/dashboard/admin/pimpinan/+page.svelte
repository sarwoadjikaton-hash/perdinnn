<script>
    import { onMount } from 'svelte';
    import { api } from '$lib/shared/api';
    import { userStore } from '$lib/features/auth/store';
    import { pimpinanStore, loadMasterData } from '$lib/shared/stores/master-data';
    import { toast } from '$lib/shared/stores/toast';
    import { cn } from '$lib/shared/utils/utils';
    import Button from '$lib/shared/ui/button/Button.svelte';
    import Input from '$lib/shared/ui/input/Input.svelte';
    import Label from '$lib/shared/ui/label/Label.svelte';
    import Dialog from '$lib/shared/ui/dialog/Dialog.svelte';
    import DialogTitle from '$lib/shared/ui/dialog/DialogTitle.svelte';
    import { ConfirmationModal } from '$lib/shared/ui/confirmation-modal';

    let isLoading = true;
    /** @type {import('$lib/shared/api/types').Pimpinan[]} */
    let pimpinanList = [];
    let searchQuery = '';
    let selectedJabatanFilter = 'all';

    // Modal state for Add/Edit Pimpinan
    let isPimpinanModalOpen = false;
    let isEditingPimpinan = false;
    let editingPimpinanId = '';

    let pimpinanForm = {
        nama: '',
        jabatan: 'Staf Khusus Menteri',
        customJabatan: '',
        username: '',
        jabatanPendamping: 'Pelaksana Biro Umum',
        pendampingInput: '',
        pendampingList: /** @type {string[]} */ ([])
    };

    // Modal state for Add Pendamping
    let isAddPendampingModalOpen = false;
    let targetPimpinanId = '';
    let targetPimpinanNama = '';
    let pendampingForm = {
        nama: '',
        jabatan: 'Pelaksana Biro Umum',
        nip: ''
    };

    // Delete Confirmation
    let isDeleteConfirmOpen = false;
    let deleteType = /** @type {'pimpinan' | 'pendamping'} */ ('pimpinan');
    let deleteTargetId = '';
    let deletePimpinanId = '';
    let deleteItemName = '';

    const jabatanOptions = [
        'Sekretaris Jenderal',
        'Staf Khusus Menteri',
        'Staf Ahli',
        'Lainnya'
    ];

    onMount(async () => {
        await fetchPimpinan();
    });

    async function fetchPimpinan() {
        isLoading = true;
        try {
            const data = await api.getPimpinan();
            pimpinanList = data || [];
            pimpinanStore.set(pimpinanList);
        } catch (err) {
            console.error('Failed to load pimpinan:', err);
            toast.error('Gagal memuat data pimpinan');
        } finally {
            isLoading = false;
        }
    }

    $: filteredPimpinan = pimpinanList.filter((p) => {
        const matchesSearch =
            p.nama.toLowerCase().includes(searchQuery.toLowerCase()) ||
            p.jabatan.toLowerCase().includes(searchQuery.toLowerCase()) ||
            (p.username && p.username.toLowerCase().includes(searchQuery.toLowerCase())) ||
            (p.pendampingNames &&
                p.pendampingNames.some((name) =>
                    name.toLowerCase().includes(searchQuery.toLowerCase())
                ));

        if (!matchesSearch) return false;

        if (selectedJabatanFilter === 'all') return true;
        if (selectedJabatanFilter === 'sekjen')
            return p.jabatan.toLowerCase().includes('sekretaris jenderal');
        if (selectedJabatanFilter === 'stafsus')
            return p.jabatan.toLowerCase().includes('staf khusus');
        if (selectedJabatanFilter === 'sahli')
            return p.jabatan.toLowerCase().includes('staf ahli');
        return true;
    });

    $: canManagePimpinan =
        $userStore.role === 'super_admin' ||
        $userStore.role === 'tim_keuangan' ||
        $userStore.role === 'kasubag';

    $: totalPimpinan = pimpinanList.length;
    $: totalPendamping = pimpinanList.reduce(
        (sum, p) => sum + (p.pendampingList ? p.pendampingList.length : 0),
        0
    );

    function openAddModal() {
        if (!canManagePimpinan) return;
        isEditingPimpinan = false;
        editingPimpinanId = '';
        pimpinanForm = {
            nama: '',
            jabatan: 'Staf Khusus Menteri',
            customJabatan: '',
            username: '',
            jabatanPendamping: 'Pelaksana Biro Umum',
            pendampingInput: '',
            pendampingList: []
        };
        isPimpinanModalOpen = true;
    }

    /** @param {import('$lib/shared/api/types').Pimpinan} p */
    function openEditModal(p) {
        if (!canManagePimpinan) return;
        isEditingPimpinan = true;
        editingPimpinanId = p.id;
        const isStandardJabatan = jabatanOptions.slice(0, 3).includes(p.jabatan);
        pimpinanForm = {
            nama: p.nama,
            jabatan: isStandardJabatan ? p.jabatan : 'Lainnya',
            customJabatan: isStandardJabatan ? '' : p.jabatan,
            username: p.username || '',
            jabatanPendamping: p.jabatanPendamping || 'Pelaksana Biro Umum',
            pendampingInput: '',
            pendampingList: p.pendampingNames ? [...p.pendampingNames] : []
        };
        isPimpinanModalOpen = true;
    }

    function addPendampingChip() {
        const trimmed = pimpinanForm.pendampingInput.trim();
        if (trimmed && !pimpinanForm.pendampingList.includes(trimmed)) {
            pimpinanForm.pendampingList = [...pimpinanForm.pendampingList, trimmed];
            pimpinanForm.pendampingInput = '';
        }
    }

    /** @param {string} name */
    function removePendampingChip(name) {
        pimpinanForm.pendampingList = pimpinanForm.pendampingList.filter((n) => n !== name);
    }

    async function handleSavePimpinan() {
        const finalJabatan =
            pimpinanForm.jabatan === 'Lainnya'
                ? pimpinanForm.customJabatan.trim()
                : pimpinanForm.jabatan;

        if (!pimpinanForm.nama.trim()) {
            toast.error('Nama pimpinan wajib diisi');
            return;
        }
        if (!finalJabatan) {
            toast.error('Jabatan pimpinan wajib diisi');
            return;
        }

        try {
            if (isEditingPimpinan) {
                await api.updatePimpinan(editingPimpinanId, {
                    nama: pimpinanForm.nama.trim(),
                    jabatan: finalJabatan,
                    username: pimpinanForm.username.trim(),
                    jabatanPendamping: pimpinanForm.jabatanPendamping.trim(),
                    pendamping: pimpinanForm.pendampingList
                });
                toast.success('Pimpinan berhasil diperbarui');
            } else {
                await api.createPimpinan({
                    nama: pimpinanForm.nama.trim(),
                    jabatan: finalJabatan,
                    username: pimpinanForm.username.trim(),
                    jabatanPendamping: pimpinanForm.jabatanPendamping.trim(),
                    pendamping: pimpinanForm.pendampingList
                });
                toast.success('Pimpinan berhasil ditambahkan');
            }
            isPimpinanModalOpen = false;
            await fetchPimpinan();
            await loadMasterData();
        } catch (err) {
            console.error('Save pimpinan error:', err);
            toast.error('Gagal menyimpan data pimpinan');
        }
    }

    /** @param {import('$lib/shared/api/types').Pimpinan} p */
    function openAddPendampingModal(p) {
        if (!canManagePimpinan) return;
        targetPimpinanId = p.id;
        targetPimpinanNama = p.nama;
        pendampingForm = {
            nama: '',
            jabatan: p.jabatanPendamping || 'Pelaksana Biro Umum',
            nip: ''
        };
        isAddPendampingModalOpen = true;
    }

    async function handleSaveSinglePendamping() {
        if (!pendampingForm.nama.trim()) {
            toast.error('Nama pendamping wajib diisi');
            return;
        }

        try {
            await api.addPendamping(targetPimpinanId, {
                nama: pendampingForm.nama.trim(),
                jabatan: pendampingForm.jabatan.trim() || 'Pelaksana Biro Umum',
                nip: pendampingForm.nip.trim() || '-'
            });
            toast.success(`Pendamping berhasil ditambahkan ke ${targetPimpinanNama}`);
            isAddPendampingModalOpen = false;
            await fetchPimpinan();
            await loadMasterData();
        } catch (err) {
            console.error('Add pendamping error:', err);
            toast.error('Gagal menambahkan pendamping');
        }
    }

    /** @param {import('$lib/shared/api/types').Pimpinan} p */
    function confirmDeletePimpinan(p) {
        if (!canManagePimpinan) return;
        deleteType = 'pimpinan';
        deleteTargetId = p.id;
        deleteItemName = `${p.nama} (${p.jabatan})`;
        isDeleteConfirmOpen = true;
    }

    /**
     * @param {string} pimpinanId
     * @param {import('$lib/shared/api/types').PendampingItem} pendamping
     */
    function confirmDeletePendamping(pimpinanId, pendamping) {
        if (!canManagePimpinan) return;
        deleteType = 'pendamping';
        deletePimpinanId = pimpinanId;
        deleteTargetId = pendamping.id;
        deleteItemName = pendamping.nama;
        isDeleteConfirmOpen = true;
    }

    async function handleExecuteDelete() {
        try {
            if (deleteType === 'pimpinan') {
                await api.deletePimpinan(deleteTargetId);
                toast.success('Pimpinan berhasil dihapus');
            } else {
                await api.deletePendamping(deletePimpinanId, deleteTargetId);
                toast.success('Pendamping berhasil dihapus');
            }
            isDeleteConfirmOpen = false;
            await fetchPimpinan();
            await loadMasterData();
        } catch (err) {
            console.error('Delete error:', err);
            toast.error('Gagal menghapus data');
        }
    }

    /** @param {string} jabatan */
    function getJabatanBadgeClass(jabatan) {
        const j = (jabatan || '').toLowerCase();
        if (j.includes('sekretaris')) {
            return 'bg-blue-50 text-blue-700 border-blue-200';
        }
        if (j.includes('khusus')) {
            return 'bg-purple-50 text-purple-700 border-purple-200';
        }
        if (j.includes('ahli')) {
            return 'bg-emerald-50 text-emerald-700 border-emerald-200';
        }
        return 'bg-slate-100 text-slate-700 border-slate-200';
    }
</script>

<svelte:head>
    <title>Kelola Pimpinan & Pendamping | Perjadin Kemnaker RI</title>
</svelte:head>

<div class="space-y-6 w-full">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 bg-white p-6 rounded-2xl border border-slate-200 shadow-sm">
        <div>
            <div class="flex items-center gap-2">
                <div class="p-2 bg-blue-50 text-blue-600 rounded-lg">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
                    </svg>
                </div>
                <div>
                    <h1 class="text-xl sm:text-2xl font-bold text-slate-900 tracking-tight">Kelola Pimpinan & Pendamping</h1>
                    <p class="text-xs sm:text-sm text-slate-500 mt-0.5">
                        Daftar pimpinan beserta petugas pendamping di Biro Umum
                    </p>
                </div>
            </div>
        </div>

        {#if canManagePimpinan}
            <Button on:click={openAddModal} class="bg-[#1B2856] hover:bg-[#131D42] text-white shadow-sm flex items-center gap-2">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
                </svg>
                <span>Tambah Pimpinan</span>
            </Button>
        {:else}
            <span class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-xs font-semibold text-slate-500 self-start sm:self-center">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-slate-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                </svg>
                Mode Lihat Saja
            </span>
        {/if}
    </div>

    <!-- Quick Stats -->
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div class="bg-white p-5 rounded-xl border border-slate-200 shadow-sm flex items-center justify-between">
            <div>
                <p class="text-xs font-semibold text-slate-500 ">Total Pimpinan</p>
                <p class="text-2xl font-bold text-slate-900 mt-1">{totalPimpinan}</p>
            </div>
            <div class="p-3 bg-blue-50 text-blue-600 rounded-xl">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
                </svg>
            </div>
        </div>

        <div class="bg-white p-5 rounded-xl border border-slate-200 shadow-sm flex items-center justify-between">
            <div>
                <p class="text-xs font-semibold text-slate-500 ">Total Pendamping Terdaftar</p>
                <p class="text-2xl font-bold text-slate-900 mt-1">{totalPendamping}</p>
            </div>
            <div class="p-3 bg-emerald-50 text-emerald-600 rounded-xl">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
                </svg>
            </div>
        </div>

        <div class="bg-white p-5 rounded-xl border border-slate-200 shadow-sm flex items-center justify-between">
            <div>
                <p class="text-xs font-semibold text-slate-500 ">Akun Telegram Integrasi</p>
                <p class="text-2xl font-bold text-purple-600 mt-1">9 Akun</p>
            </div>
            <div class="p-3 bg-purple-50 text-purple-600 rounded-xl">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
                </svg>
            </div>
        </div>
    </div>

    <!-- Filters & Search -->
    <div class="flex flex-col sm:flex-row gap-3 items-center justify-between bg-white p-4 rounded-xl border border-slate-200 shadow-sm">
        <div class="relative w-full sm:w-80">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-slate-400">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
                </svg>
            </div>
            <Input
                type="text"
                placeholder="Cari nama, pimpinan, atau pendamping..."
                bind:value={searchQuery}
                class="pl-9 bg-slate-50/50 border-slate-200 text-sm h-9 w-full"
            />
        </div>

        <div class="flex items-center gap-2 w-full sm:w-auto overflow-x-auto pb-1 sm:pb-0">
            <span class="text-xs font-medium text-slate-500 whitespace-nowrap">Filter Jabatan:</span>
            <button
                type="button"
                class="px-3 py-1.5 rounded-lg text-xs font-medium transition-colors whitespace-nowrap {selectedJabatanFilter === 'all' ? 'bg-[#1B2856] text-white' : 'bg-slate-100 text-slate-700 hover:bg-slate-200'}"
                on:click={() => selectedJabatanFilter = 'all'}
            >
                Semua
            </button>
            <button
                type="button"
                class="px-3 py-1.5 rounded-lg text-xs font-medium transition-colors whitespace-nowrap {selectedJabatanFilter === 'sekjen' ? 'bg-[#1B2856] text-white' : 'bg-slate-100 text-slate-700 hover:bg-slate-200'}"
                on:click={() => selectedJabatanFilter = 'sekjen'}
            >
                Sekjen
            </button>
            <button
                type="button"
                class="px-3 py-1.5 rounded-lg text-xs font-medium transition-colors whitespace-nowrap {selectedJabatanFilter === 'stafsus' ? 'bg-[#1B2856] text-white' : 'bg-slate-100 text-slate-700 hover:bg-slate-200'}"
                on:click={() => selectedJabatanFilter = 'stafsus'}
            >
                Staf Khusus
            </button>
            <button
                type="button"
                class="px-3 py-1.5 rounded-lg text-xs font-medium transition-colors whitespace-nowrap {selectedJabatanFilter === 'sahli' ? 'bg-[#1B2856] text-white' : 'bg-slate-100 text-slate-700 hover:bg-slate-200'}"
                on:click={() => selectedJabatanFilter = 'sahli'}
            >
                Staf Ahli
            </button>
        </div>
    </div>

    <!-- Content / Cards Grid -->
    {#if isLoading}
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {#each Array(6) as _}
                <div class="bg-white p-5 rounded-xl border border-[#E4DCCE] space-y-3.5">
                    <div class="skeleton-shimmer h-3.5 rounded w-1/3"></div>
                    <div class="skeleton-shimmer h-5 rounded w-2/3"></div>
                    <div class="skeleton-shimmer h-16 rounded-lg"></div>
                </div>
            {/each}
        </div>
    {:else if filteredPimpinan.length === 0}
        <div class="bg-white p-12 text-center rounded-2xl border border-slate-200">
            <div class="inline-flex p-4 bg-slate-50 text-slate-400 rounded-full mb-3">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-8 w-8" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z" />
                </svg>
            </div>
            <h3 class="text-base font-semibold text-slate-800">Tidak ada pimpinan yang ditemukan</h3>
            <p class="text-xs text-slate-500 mt-1">Coba gunakan kata kunci pencarian yang berbeda atau tambahkan data pimpinan baru.</p>
        </div>
    {:else}
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {#each filteredPimpinan as p (p.id)}
                <div class="bg-white rounded-2xl border border-slate-200 hover:border-blue-300 shadow-sm hover:shadow-md transition-colors duration-200 flex flex-col justify-between overflow-hidden">
                    <!-- Top section -->
                    <div class="p-6">
                        <div class="flex items-start justify-between gap-2 mb-3">
                            <span class={cn("inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold border", getJabatanBadgeClass(p.jabatan))}>
                                {p.jabatan}
                            </span>
                            
                            {#if canManagePimpinan}
                                <div class="flex items-center gap-1">
                                    <button
                                        type="button"
                                        class="p-1.5 text-slate-400 hover:text-blue-600 rounded-lg hover:bg-slate-100 transition-colors"
                                        title="Edit Pimpinan"
                                        on:click={() => openEditModal(p)}
                                    >
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                                        </svg>
                                    </button>
                                    <button
                                        type="button"
                                        class="p-1.5 text-slate-400 hover:text-red-600 rounded-lg hover:bg-red-50 transition-colors"
                                        title="Hapus Pimpinan"
                                        on:click={() => confirmDeletePimpinan(p)}
                                    >
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                                        </svg>
                                    </button>
                                </div>
                            {/if}
                        </div>

                        <h2 class="text-lg font-bold text-slate-900 leading-snug">{p.nama}</h2>

                        {#if p.username}
                            <div class="mt-2.5 flex items-center gap-1.5 text-xs text-slate-500 bg-slate-50 px-3 py-1.5 rounded-lg border border-slate-100">
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-purple-600 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 12a4 4 0 10-8 0 4 4 0 008 0zm0 0v1.5a2.5 2.5 0 005 0V12a9 9 0 10-9 9m4.5-1.206a8.959 8.959 0 01-4.5 1.207" />
                                </svg>
                                <span class="font-medium text-slate-700">Akun:</span>
                                <span class="font-mono text-purple-700 font-semibold">{p.username}</span>
                            </div>
                        {/if}

                        <!-- Pendamping list -->
                        <div class="mt-4 pt-4 border-t border-slate-100">
                            <div class="flex items-center justify-between mb-2">
                                <span class="text-xs font-bold  text-slate-500">
                                    Petugas Pendamping ({p.pendampingList ? p.pendampingList.length : 0})
                                </span>
                                {#if canManagePimpinan}
                                    <button
                                        type="button"
                                        class="text-[11px] font-semibold text-blue-600 hover:text-blue-800 flex items-center gap-0.5"
                                        on:click={() => openAddPendampingModal(p)}
                                    >
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
                                        </svg>
                                        Tambah
                                    </button>
                                {/if}
                            </div>

                            {#if !p.pendampingList || p.pendampingList.length === 0}
                                <p class="text-xs text-slate-400 italic">Belum ada pendamping terdaftar</p>
                            {:else}
                                <div class="space-y-1.5">
                                    {#each p.pendampingList as item (item.id)}
                                        <div class="flex items-center justify-between bg-slate-50 hover:bg-slate-100/80 px-2.5 py-1.5 rounded-lg border border-slate-200/60 transition-colors group">
                                            <div class="flex items-center gap-2 min-w-0">
                                                <div class="h-2 w-2 rounded-full bg-blue-500 shrink-0"></div>
                                                <span class="text-xs font-medium text-slate-800 truncate">{item.nama}</span>
                                            </div>
                                            {#if canManagePimpinan}
                                                <button
                                                    type="button"
                                                    class="opacity-0 group-hover:opacity-100 p-1 text-slate-400 hover:text-red-600 transition-opacity"
                                                    title="Hapus Pendamping"
                                                    on:click={() => confirmDeletePendamping(p.id, item)}
                                                >
                                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                                                    </svg>
                                                </button>
                                            {/if}
                                        </div>
                                    {/each}
                                </div>
                            {/if}
                        </div>
                    </div>

                    <!-- Bottom Action bar -->
                    <div class="bg-slate-50 px-6 py-3 border-t border-slate-100 flex items-center justify-between text-xs text-slate-500">
                        <span>{p.jabatanPendamping || 'Pelaksana Biro Umum'}</span>
                        {#if canManagePimpinan}
                            <button
                                type="button"
                                class="font-semibold text-blue-600 hover:text-blue-800"
                                on:click={() => openEditModal(p)}
                            >
                                Kelola &rarr;
                            </button>
                        {/if}
                    </div>
                </div>
            {/each}
        </div>
    {/if}
</div>

<!-- Modal: Tambah / Edit Pimpinan -->
<Dialog bind:open={isPimpinanModalOpen} class="!w-[95vw] !max-w-lg !p-0 overflow-hidden flex flex-col rounded-2xl shadow-[0_8px_24px_rgba(28,25,23,0.10)]">
    <div class="border-b border-slate-100 p-6 bg-white sticky top-0 z-20 flex items-center justify-between">
        <DialogTitle class="text-lg font-bold text-slate-900 m-0">
            {isEditingPimpinan ? 'Edit Pimpinan & Pendamping' : 'Tambah Pimpinan Baru'}
        </DialogTitle>
        <button type="button" class="text-slate-400 hover:text-slate-600" on:click={() => isPimpinanModalOpen = false}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
        </button>
    </div>

    <form on:submit|preventDefault={handleSavePimpinan} class="p-6 space-y-4 overflow-y-auto max-h-[75vh]">
        <div>
            <Label for="pimpinan-nama" class="text-xs font-semibold text-slate-700">Nama Pimpinan *</Label>
            <Input
                id="pimpinan-nama"
                type="text"
                placeholder="Contoh: Cris Kuntadi"
                bind:value={pimpinanForm.nama}
                class="mt-1"
                required
            />
        </div>

        <div>
            <Label for="pimpinan-jabatan" class="text-xs font-semibold text-slate-700">Jabatan Pimpinan *</Label>
            <select
                id="pimpinan-jabatan"
                bind:value={pimpinanForm.jabatan}
                class="mt-1 block w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-[#FF7A1A] focus:outline-none focus:ring-1 focus:ring-[#FF7A1A]"
            >
                {#each jabatanOptions as opt}
                    <option value={opt}>{opt}</option>
                {/each}
            </select>
        </div>

        {#if pimpinanForm.jabatan === 'Lainnya'}
            <div>
                <Label for="custom-jabatan" class="text-xs font-semibold text-slate-700">Tuliskan Jabatan *</Label>
                <Input
                    id="custom-jabatan"
                    type="text"
                    placeholder="Contoh: Direktur Jenderal..."
                    bind:value={pimpinanForm.customJabatan}
                    class="mt-1"
                    required
                />
            </div>
        {/if}

        <div>
            <Label for="pimpinan-username" class="text-xs font-semibold text-slate-700">Username Akun Pendamping (Login Aplikasi & Telegram)</Label>
            <Input
                id="pimpinan-username"
                type="text"
                placeholder="Contoh: pendampingsekjen"
                bind:value={pimpinanForm.username}
                class="mt-1 font-mono text-sm"
            />
            <p class="text-[11px] text-slate-500 mt-1">
                Akun ini digunakan petugas pendamping untuk login ke web dan menerima notifikasi bot Telegram.
            </p>
        </div>

        <div>
            <Label for="jabatan-pendamping" class="text-xs font-semibold text-slate-700">Jabatan Petugas Pendamping</Label>
            <Input
                id="jabatan-pendamping"
                type="text"
                placeholder="Default: Pelaksana Biro Umum"
                bind:value={pimpinanForm.jabatanPendamping}
                class="mt-1"
            />
        </div>

        <div>
            <Label class="text-xs font-semibold text-slate-700">Daftar Anggota / Pendamping</Label>
            <div class="flex gap-2 mt-1">
                <Input
                    type="text"
                    placeholder="Ketik nama pendamping lalu Enter..."
                    bind:value={pimpinanForm.pendampingInput}
                    on:keydown={(e) => {
                        if (e.key === 'Enter') {
                            e.preventDefault();
                            addPendampingChip();
                        }
                    }}
                />
                <Button type="button" variant="outline" on:click={addPendampingChip}>
                    Tambah
                </Button>
            </div>

            {#if pimpinanForm.pendampingList.length > 0}
                <div class="flex flex-wrap gap-2 mt-2.5 p-3 bg-slate-50 rounded-xl border border-slate-100">
                    {#each pimpinanForm.pendampingList as name}
                        <span class="inline-flex items-center gap-1.5 px-3 py-1 bg-white text-slate-800 rounded-lg border border-slate-200 text-xs font-medium shadow-sm">
                            {name}
                            <button
                                type="button"
                                class="text-slate-400 hover:text-red-600 transition-colors"
                                on:click={() => removePendampingChip(name)}
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" viewBox="0 0 20 20" fill="currentColor">
                                    <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
                                </svg>
                            </button>
                        </span>
                    {/each}
                </div>
            {/if}
        </div>

        <div class="pt-4 border-t border-slate-100 flex items-center justify-end gap-2">
            <Button type="button" variant="outline" on:click={() => isPimpinanModalOpen = false}>
                Batal
            </Button>
            <Button type="submit" class="bg-[#1B2856] hover:bg-[#131D42] text-white shadow-sm">
                {isEditingPimpinan ? 'Simpan Perubahan' : 'Tambah Pimpinan'}
            </Button>
        </div>
    </form>
</Dialog>

<!-- Modal: Tambah 1 Pendamping -->
<Dialog bind:open={isAddPendampingModalOpen} class="!w-[95vw] !max-w-md !p-0 overflow-hidden flex flex-col rounded-2xl shadow-[0_8px_24px_rgba(28,25,23,0.10)]">
    <div class="border-b border-slate-100 p-6 bg-white sticky top-0 z-20 flex items-center justify-between">
        <div>
            <DialogTitle class="text-lg font-bold text-slate-900 m-0">Tambah Petugas Pendamping</DialogTitle>
            <p class="text-xs text-slate-500 mt-0.5">Untuk pimpinan: <strong>{targetPimpinanNama}</strong></p>
        </div>
        <button type="button" class="text-slate-400 hover:text-slate-600" on:click={() => isAddPendampingModalOpen = false}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
        </button>
    </div>

    <form on:submit|preventDefault={handleSaveSinglePendamping} class="p-6 space-y-4">
        <div>
            <Label for="single-pendamping-nama" class="text-xs font-semibold text-slate-700">Nama Lengkap Petugas *</Label>
            <Input
                id="single-pendamping-nama"
                type="text"
                placeholder="Contoh: Naufal"
                bind:value={pendampingForm.nama}
                class="mt-1"
                required
            />
        </div>

        <div>
            <Label for="single-pendamping-jabatan" class="text-xs font-semibold text-slate-700">Jabatan</Label>
            <Input
                id="single-pendamping-jabatan"
                type="text"
                placeholder="Pelaksana Biro Umum"
                bind:value={pendampingForm.jabatan}
                class="mt-1"
            />
        </div>

        <div>
            <Label for="single-pendamping-nip" class="text-xs font-semibold text-slate-700">NIP (Opsional)</Label>
            <Input
                id="single-pendamping-nip"
                type="text"
                placeholder="199XXXXXXXXXXXXXXX"
                bind:value={pendampingForm.nip}
                class="mt-1"
            />
        </div>

        <div class="pt-4 border-t border-slate-100 flex items-center justify-end gap-2">
            <Button type="button" variant="outline" on:click={() => isAddPendampingModalOpen = false}>
                Batal
            </Button>
            <Button type="submit" class="bg-[#1B2856] hover:bg-[#131D42] text-white shadow-sm">
                Tambahkan
            </Button>
        </div>
    </form>
</Dialog>

<!-- Confirmation Modal for Delete -->
<ConfirmationModal
    bind:open={isDeleteConfirmOpen}
    title={deleteType === 'pimpinan' ? 'Hapus Pimpinan' : 'Hapus Pendamping'}
    description={`Apakah Anda yakin ingin menghapus "${deleteItemName}"? Tindakan ini tidak dapat dibatalkan.`}
    confirmText="Ya, Hapus"
    cancelText="Batal"
    onConfirm={handleExecuteDelete}
/>
