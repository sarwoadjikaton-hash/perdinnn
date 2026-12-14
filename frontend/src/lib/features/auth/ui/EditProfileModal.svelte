<script>
    import { createEventDispatcher } from 'svelte';
    import { api } from '$lib/shared/api';
    import { userStore } from '$lib/features/auth/store';
    import { toast } from '$lib/shared/stores/toast';

    export let isOpen = false;

    const dispatch = createEventDispatcher();

    let name = '';
    let nip = '';
    let nomorHp = '';
    let jabatan = '';
    let pangkat = '';
    let golongan = '';
    let isSaving = false;
    let errorMsg = '';

    let wasOpen = false;
    $: if (isOpen && !wasOpen) {
        wasOpen = true;
        name = $userStore?.name || '';
        nip = $userStore?.nip || '';
        nomorHp = $userStore?.nomorHp || '';
        jabatan = $userStore?.jabatan || '';
        pangkat = $userStore?.pangkat || '';
        golongan = $userStore?.golongan || '';
        errorMsg = '';
    } else if (!isOpen && wasOpen) {
        wasOpen = false;
    }

    function close() {
        if (isSaving) return;
        isOpen = false;
        dispatch('close');
    }

    async function handleSubmit() {
        errorMsg = '';
        if (!name.trim()) {
            errorMsg = 'Nama lengkap wajib diisi.';
            return;
        }
        isSaving = true;
        try {
            const updated = await api.updateMyProfile({
                name: name.trim(),
                nip: nip.trim(),
                nomorHp: nomorHp.trim(),
                jabatan: jabatan.trim(),
                pangkat: pangkat.trim(),
                golongan: golongan.trim()
            });
            userStore.update((u) => ({ ...u, ...updated, loggedIn: true }));
            toast.success('Profil berhasil diperbarui.');
            isOpen = false;
            dispatch('success', updated);
        } catch (err) {
            errorMsg = err?.message || 'Gagal menyimpan perubahan profil.';
        } finally {
            isSaving = false;
        }
    }
</script>

{#if isOpen}
    <div
        class="fixed inset-0 z-[9999] flex items-center justify-center p-4 bg-slate-900/65 backdrop-blur-[2px]"
        role="dialog"
        aria-modal="true"
        aria-labelledby="edit-profile-title"
    >
        <div class="w-full max-w-lg rounded-2xl bg-white border border-slate-200 shadow-2xl overflow-hidden">
            <!-- Solid Kemnaker Blue Header -->
            <div class="bg-[#163ea8] px-6 py-4.5 text-white flex items-center justify-between">
                <div>
                    <h3 id="edit-profile-title" class="text-base font-bold tracking-tight">Ubah Profil Akun</h3>
                    <p class="text-xs text-blue-100/85 mt-0.5">Perbarui informasi identitas dan kontak Anda di SIPERDIN.</p>
                </div>
                <button
                    type="button"
                    on:click={close}
                    aria-label="Tutup jendela ubah profil"
                    class="rounded-lg p-1.5 text-white/80 hover:text-white hover:bg-white/10 transition-colors cursor-pointer"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                    </svg>
                </button>
            </div>

            <form on:submit|preventDefault={handleSubmit} class="p-6 space-y-4">
                {#if errorMsg}
                    <div class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs font-semibold text-red-700">
                        {errorMsg}
                    </div>
                {/if}

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div class="sm:col-span-2 space-y-1.5">
                        <label for="prof-name" class="block text-xs font-semibold text-slate-700">Nama Lengkap</label>
                        <input
                            id="prof-name"
                            type="text"
                            bind:value={name}
                            required
                            placeholder="Nama lengkap sesuai data kepegawaian"
                            class="w-full h-10 rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#1B2856] focus:ring-4 focus:ring-blue-600/10 outline-none transition"
                        />
                    </div>

                    <div class="space-y-1.5">
                        <label for="prof-email" class="block text-xs font-semibold text-slate-500">Nama Pengguna / Akun</label>
                        <input
                            id="prof-email"
                            type="text"
                            value={$userStore?.email || '-'}
                            disabled
                            class="w-full h-10 rounded-xl border border-slate-200 bg-slate-100 px-3.5 text-xs font-semibold text-slate-500 cursor-not-allowed"
                        />
                    </div>

                    <div class="space-y-1.5">
                        <label for="prof-nip" class="block text-xs font-semibold text-slate-700">NIP</label>
                        <input
                            id="prof-nip"
                            type="text"
                            bind:value={nip}
                            placeholder="Nomor Induk Pegawai"
                            class="w-full h-10 rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#1B2856] focus:ring-4 focus:ring-blue-600/10 outline-none transition"
                        />
                    </div>

                    <div class="sm:col-span-2 space-y-1.5">
                        <label for="prof-jabatan" class="block text-xs font-semibold text-slate-700">Jabatan</label>
                        <input
                            id="prof-jabatan"
                            type="text"
                            bind:value={jabatan}
                            placeholder="Contoh: Analis Kebijakan / Pelaksana Biro Umum"
                            class="w-full h-10 rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#1B2856] focus:ring-4 focus:ring-blue-600/10 outline-none transition"
                        />
                    </div>

                    <div class="space-y-1.5">
                        <label for="prof-pangkat" class="block text-xs font-semibold text-slate-700">Pangkat</label>
                        <input
                            id="prof-pangkat"
                            type="text"
                            bind:value={pangkat}
                            placeholder="Contoh: Penata Muda"
                            class="w-full h-10 rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#1B2856] focus:ring-4 focus:ring-blue-600/10 outline-none transition"
                        />
                    </div>

                    <div class="space-y-1.5">
                        <label for="prof-golongan" class="block text-xs font-semibold text-slate-700">Golongan</label>
                        <input
                            id="prof-golongan"
                            type="text"
                            bind:value={golongan}
                            placeholder="Contoh: III/a"
                            class="w-full h-10 rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#1B2856] focus:ring-4 focus:ring-blue-600/10 outline-none transition"
                        />
                    </div>

                    <div class="sm:col-span-2 space-y-1.5">
                        <label for="prof-hp" class="block text-xs font-semibold text-slate-700">Nomor HP / WhatsApp</label>
                        <input
                            id="prof-hp"
                            type="text"
                            bind:value={nomorHp}
                            placeholder="Contoh: 0812xxxxxxxx"
                            class="w-full h-10 rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#1B2856] focus:ring-4 focus:ring-blue-600/10 outline-none transition"
                        />
                    </div>
                </div>

                <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
                    <button
                        type="button"
                        disabled={isSaving}
                        on:click={close}
                        class="rounded-xl border border-slate-200 bg-white hover:bg-slate-50 px-4 py-2 text-xs font-semibold text-slate-600 transition-colors cursor-pointer"
                    >
                        Batal
                    </button>
                    <button
                        type="submit"
                        disabled={isSaving}
                        class="rounded-xl bg-[#1B2856] hover:bg-[#131D42] px-4 py-2 text-xs font-semibold text-white transition-colors disabled:opacity-60 cursor-pointer"
                    >
                        {isSaving ? 'Menyimpan...' : 'Simpan Profil'}
                    </button>
                </div>
            </form>
        </div>
    </div>
{/if}
