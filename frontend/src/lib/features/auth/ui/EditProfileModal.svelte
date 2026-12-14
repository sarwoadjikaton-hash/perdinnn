<script>
    import { createEventDispatcher } from 'svelte';
    import { api } from '$lib/shared/api';
    import { userStore } from '$lib/features/auth/store';
    import { toast } from '$lib/shared/stores/toast';
    import PasswordGuidance from '$lib/features/auth/ui/PasswordGuidance.svelte';

    export let isOpen = false;
    /** @type {'profile' | 'password'} */
    export let initialTab = 'profile';

    const dispatch = createEventDispatcher();

    /** @type {'profile' | 'password'} */
    let activeTab = 'profile';

    // Profile form state
    let name = '';
    let email = '';
    let nip = '';
    let nomorHp = '';
    let jabatan = '';
    let pangkat = '';
    let golongan = '';
    let isSaving = false;
    let errorMsg = '';

    // Password form state
    let newPassword = '';
    let confirmPassword = '';
    let showNewPassword = false;
    let showConfirmPassword = false;
    let isSavingPassword = false;
    let passwordError = '';

    let wasOpen = false;
    $: if (isOpen && !wasOpen) {
        wasOpen = true;
        activeTab = initialTab || 'profile';
        name = $userStore?.name || '';
        email = $userStore?.email || '';
        nip = $userStore?.nip || '';
        nomorHp = $userStore?.nomorHp || '';
        jabatan = $userStore?.jabatan || '';
        pangkat = $userStore?.pangkat || '';
        golongan = $userStore?.golongan || '';
        errorMsg = '';
        newPassword = '';
        confirmPassword = '';
        showNewPassword = false;
        showConfirmPassword = false;
        passwordError = '';
    } else if (!isOpen && wasOpen) {
        wasOpen = false;
    }

    $: passwordsMatch = Boolean(newPassword && confirmPassword && newPassword === confirmPassword);
    $: canSavePassword = newPassword.length >= 8 && passwordsMatch && !isSavingPassword;

    function close() {
        if (isSaving || isSavingPassword) return;
        isOpen = false;
        dispatch('close');
    }

    async function handleProfileSubmit() {
        errorMsg = '';
        const cleanName = name.trim();
        const cleanEmail = email.trim();
        if (!cleanName) {
            errorMsg = 'Nama lengkap wajib diisi.';
            return;
        }
        if (!cleanEmail) {
            errorMsg = 'Nama pengguna wajib diisi.';
            return;
        }
        if (/\s/.test(cleanEmail)) {
            errorMsg = 'Nama pengguna tidak boleh mengandung spasi.';
            return;
        }
        if (cleanEmail.length < 3) {
            errorMsg = 'Nama pengguna minimal 3 karakter.';
            return;
        }
        isSaving = true;
        try {
            const updated = await api.updateMyProfile({
                name: cleanName,
                email: cleanEmail,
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

    async function handlePasswordSubmit() {
        passwordError = '';
        if (!newPassword || !confirmPassword) {
            passwordError = 'Semua kolom kata sandi wajib diisi.';
            return;
        }
        if (newPassword.length < 8) {
            passwordError = 'Kata sandi minimal 8 karakter.';
            return;
        }
        if (newPassword === '12345678') {
            passwordError = 'Kata sandi baru tidak boleh sama dengan kata sandi bawaan (12345678).';
            return;
        }
        if (newPassword !== confirmPassword) {
            passwordError = 'Konfirmasi kata sandi tidak cocok.';
            return;
        }

        isSavingPassword = true;
        try {
            await api.changePassword(newPassword);
            userStore.update((u) => ({ ...u, requirePasswordChange: false, passwordModalDismissed: true }));
            toast.success('Kata sandi berhasil diperbarui.');
            newPassword = '';
            confirmPassword = '';
            isOpen = false;
            dispatch('passwordSuccess');
        } catch (err) {
            passwordError = err?.message || 'Gagal mengubah kata sandi. Silakan coba lagi.';
        } finally {
            isSavingPassword = false;
        }
    }
</script>

{#if isOpen}
    <div
        class="fixed inset-0 z-[9999] flex items-center justify-center p-4 bg-[#1B2856]/45 backdrop-blur-[2px]"
        role="dialog"
        aria-modal="true"
        aria-labelledby="edit-profile-title"
    >
        <div class="w-full max-w-lg max-h-[90dvh] flex flex-col rounded-2xl bg-[#FCF9F4] border border-[#E4DCCE] shadow-[0_20px_50px_rgba(27,40,86,0.22)] overflow-hidden">
            <!-- Deep Navy Header -->
            <div class="bg-[#1B2856] px-6 py-4 text-[#F7F3EB] flex items-center justify-between shrink-0">
                <div>
                    <h3 id="edit-profile-title" class="text-base font-semibold tracking-tight">Pengaturan Akun</h3>
                    <p class="text-xs text-[#F7F3EB]/75 mt-0.5">Kelola profil, nama pengguna, dan keamanan kata sandi Anda.</p>
                </div>
                <button
                    type="button"
                    on:click={close}
                    aria-label="Tutup pengaturan akun"
                    class="rounded-lg p-1.5 text-[#F7F3EB]/80 hover:text-[#F7F3EB] hover:bg-white/10 transition-colors cursor-pointer"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                    </svg>
                </button>
            </div>

            <!-- Segmented Tab Switcher (Profil Akun | Ubah Kata Sandi) -->
            <div class="px-6 pt-4 pb-1 shrink-0">
                <div class="grid grid-cols-2 rounded-xl border border-[#E4DCCE] bg-[#EFE9DE] p-1 gap-1">
                    <button
                        type="button"
                        on:click={() => (activeTab = 'profile')}
                        class="rounded-lg py-2 text-xs font-semibold transition-colors cursor-pointer {activeTab === 'profile'
                            ? 'bg-white text-[#1B2856] shadow-[0_1px_3px_rgba(27,40,86,0.08)]'
                            : 'text-[#4A5575] hover:text-[#1B2856]'}"
                    >
                        Profil Akun
                    </button>
                    <button
                        type="button"
                        on:click={() => (activeTab = 'password')}
                        class="rounded-lg py-2 text-xs font-semibold transition-colors cursor-pointer {activeTab === 'password'
                            ? 'bg-white text-[#1B2856] shadow-[0_1px_3px_rgba(27,40,86,0.08)]'
                            : 'text-[#4A5575] hover:text-[#1B2856]'}"
                    >
                        Ubah Kata Sandi
                    </button>
                </div>
            </div>

            <div class="overflow-y-auto flex-1">
                {#if activeTab === 'profile'}
                    <form on:submit|preventDefault={handleProfileSubmit} class="p-6 pt-4 space-y-4">
                        {#if errorMsg}
                            <div class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs font-semibold text-red-700">
                                {errorMsg}
                            </div>
                        {/if}

                        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div class="sm:col-span-2 space-y-1.5">
                                <label for="prof-name" class="block text-xs font-semibold text-[#1B2856]">Nama Lengkap</label>
                                <input
                                    id="prof-name"
                                    type="text"
                                    bind:value={name}
                                    required
                                    placeholder="Nama lengkap sesuai data kepegawaian"
                                    class="w-full h-10 rounded-xl border border-[#E4DCCE] bg-white px-3.5 text-xs font-medium text-[#1B2856] focus:border-[#FF7A1A] focus:ring-3 focus:ring-[#FF7A1A]/15 outline-none transition"
                                />
                            </div>

                            <div class="space-y-1.5">
                                <label for="prof-email" class="block text-xs font-semibold text-[#1B2856]">Nama Pengguna / Akun</label>
                                <input
                                    id="prof-email"
                                    type="text"
                                    bind:value={email}
                                    required
                                    autocapitalize="none"
                                    spellcheck="false"
                                    placeholder="Nama pengguna untuk login"
                                    class="w-full h-10 rounded-xl border border-[#E4DCCE] bg-white px-3.5 text-xs font-medium text-[#1B2856] focus:border-[#FF7A1A] focus:ring-3 focus:ring-[#FF7A1A]/15 outline-none transition"
                                />
                                <p class="text-[11px] text-[#6E7894]">Dipakai saat masuk ke SIPERDIN (tanpa spasi).</p>
                            </div>

                            <div class="space-y-1.5">
                                <label for="prof-nip" class="block text-xs font-semibold text-[#1B2856]">NIP</label>
                                <input
                                    id="prof-nip"
                                    type="text"
                                    bind:value={nip}
                                    placeholder="Nomor Induk Pegawai"
                                    class="w-full h-10 rounded-xl border border-[#E4DCCE] bg-white px-3.5 text-xs font-medium text-[#1B2856] focus:border-[#FF7A1A] focus:ring-3 focus:ring-[#FF7A1A]/15 outline-none transition"
                                />
                            </div>

                            <div class="sm:col-span-2 space-y-1.5">
                                <label for="prof-jabatan" class="block text-xs font-semibold text-[#1B2856]">Jabatan</label>
                                <input
                                    id="prof-jabatan"
                                    type="text"
                                    bind:value={jabatan}
                                    placeholder="Contoh: Analis Kebijakan / Pelaksana Biro Umum"
                                    class="w-full h-10 rounded-xl border border-[#E4DCCE] bg-white px-3.5 text-xs font-medium text-[#1B2856] focus:border-[#FF7A1A] focus:ring-3 focus:ring-[#FF7A1A]/15 outline-none transition"
                                />
                            </div>

                            <div class="space-y-1.5">
                                <label for="prof-pangkat" class="block text-xs font-semibold text-[#1B2856]">Pangkat</label>
                                <input
                                    id="prof-pangkat"
                                    type="text"
                                    bind:value={pangkat}
                                    placeholder="Contoh: Penata Muda"
                                    class="w-full h-10 rounded-xl border border-[#E4DCCE] bg-white px-3.5 text-xs font-medium text-[#1B2856] focus:border-[#FF7A1A] focus:ring-3 focus:ring-[#FF7A1A]/15 outline-none transition"
                                />
                            </div>

                            <div class="space-y-1.5">
                                <label for="prof-golongan" class="block text-xs font-semibold text-[#1B2856]">Golongan</label>
                                <input
                                    id="prof-golongan"
                                    type="text"
                                    bind:value={golongan}
                                    placeholder="Contoh: III/a"
                                    class="w-full h-10 rounded-xl border border-[#E4DCCE] bg-white px-3.5 text-xs font-medium text-[#1B2856] focus:border-[#FF7A1A] focus:ring-3 focus:ring-[#FF7A1A]/15 outline-none transition"
                                />
                            </div>

                            <div class="sm:col-span-2 space-y-1.5">
                                <label for="prof-hp" class="block text-xs font-semibold text-[#1B2856]">Nomor HP / WhatsApp</label>
                                <input
                                    id="prof-hp"
                                    type="text"
                                    bind:value={nomorHp}
                                    placeholder="Contoh: 0812xxxxxxxx"
                                    class="w-full h-10 rounded-xl border border-[#E4DCCE] bg-white px-3.5 text-xs font-medium text-[#1B2856] focus:border-[#FF7A1A] focus:ring-3 focus:ring-[#FF7A1A]/15 outline-none transition"
                                />
                            </div>
                        </div>

                        <div class="flex items-center justify-end gap-2 pt-3 border-t border-[#E4DCCE]">
                            <button
                                type="button"
                                disabled={isSaving}
                                on:click={close}
                                class="rounded-xl border border-[#E4DCCE] bg-white hover:bg-[#EFE9DE] px-4 py-2 text-xs font-semibold text-[#4A5575] transition-colors cursor-pointer"
                            >
                                Batal
                            </button>
                            <button
                                type="submit"
                                disabled={isSaving}
                                class="rounded-xl bg-[#FF7A1A] hover:bg-[#F06A0A] px-4 py-2 text-xs font-semibold text-[#1B2856] transition-colors disabled:opacity-60 cursor-pointer"
                            >
                                {isSaving ? 'Menyimpan...' : 'Simpan Profil'}
                            </button>
                        </div>
                    </form>
                {:else}
                    <!-- Ubah Kata Sandi Tab with Real-Time Password Guidance -->
                    <form on:submit|preventDefault={handlePasswordSubmit} class="p-6 pt-4 space-y-4">
                        {#if passwordError}
                            <div class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs font-semibold text-red-700">
                                {passwordError}
                            </div>
                        {/if}

                        <div class="space-y-1.5">
                            <label for="prof-new-password" class="block text-xs font-semibold text-[#1B2856]">Buat Kata Sandi Baru</label>
                            <div class="relative flex items-center">
                                <input
                                    id="prof-new-password"
                                    type={showNewPassword ? 'text' : 'password'}
                                    bind:value={newPassword}
                                    required
                                    autocomplete="new-password"
                                    placeholder="Minimal 8 karakter"
                                    class="w-full h-11 rounded-xl border border-[#E4DCCE] bg-white pl-3.5 pr-11 text-sm font-medium text-[#1B2856] focus:border-[#FF7A1A] focus:ring-3 focus:ring-[#FF7A1A]/15 outline-none transition"
                                />
                                <button
                                    type="button"
                                    on:click={() => (showNewPassword = !showNewPassword)}
                                    aria-label={showNewPassword ? 'Sembunyikan kata sandi' : 'Lihat kata sandi'}
                                    class="absolute right-2.5 flex h-8 w-8 items-center justify-center rounded-lg text-[#6E7894] hover:bg-[#EFE9DE] hover:text-[#1B2856] transition-colors cursor-pointer"
                                >
                                    {#if showNewPassword}
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
                                        </svg>
                                    {:else}
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                                        </svg>
                                    {/if}
                                </button>
                            </div>

                            <!-- 4-Segment Strength Bar & Live Checklist -->
                            <PasswordGuidance password={newPassword} />
                        </div>

                        <div class="space-y-1.5">
                            <label for="prof-confirm-password" class="block text-xs font-semibold text-[#1B2856]">Konfirmasi Kata Sandi Baru</label>
                            <div class="relative flex items-center">
                                <input
                                    id="prof-confirm-password"
                                    type={showConfirmPassword ? 'text' : 'password'}
                                    bind:value={confirmPassword}
                                    required
                                    autocomplete="new-password"
                                    placeholder="Ketik ulang kata sandi baru"
                                    class="w-full h-11 rounded-xl border bg-white pl-3.5 pr-11 text-sm font-medium text-[#1B2856] outline-none transition {confirmPassword && !passwordsMatch
                                        ? 'border-red-300 focus:border-red-500 focus:ring-3 focus:ring-red-500/15'
                                        : passwordsMatch
                                          ? 'border-emerald-400 focus:border-emerald-500 focus:ring-3 focus:ring-emerald-500/15'
                                          : 'border-[#E4DCCE] focus:border-[#FF7A1A] focus:ring-3 focus:ring-[#FF7A1A]/15'}"
                                />
                                <button
                                    type="button"
                                    on:click={() => (showConfirmPassword = !showConfirmPassword)}
                                    aria-label={showConfirmPassword ? 'Sembunyikan konfirmasi sandi' : 'Lihat konfirmasi sandi'}
                                    class="absolute right-2.5 flex h-8 w-8 items-center justify-center rounded-lg text-[#6E7894] hover:bg-[#EFE9DE] hover:text-[#1B2856] transition-colors cursor-pointer"
                                >
                                    {#if showConfirmPassword}
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
                                        </svg>
                                    {:else}
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                                        </svg>
                                    {/if}
                                </button>
                            </div>
                            {#if confirmPassword && !passwordsMatch}
                                <p class="text-[11px] font-medium text-red-600">Kata sandi tidak cocok</p>
                            {:else if passwordsMatch}
                                <p class="text-[11px] font-medium text-emerald-700">Kata sandi cocok</p>
                            {/if}
                        </div>

                        <div class="flex items-center justify-end gap-2 pt-3 border-t border-[#E4DCCE]">
                            <button
                                type="button"
                                disabled={isSavingPassword}
                                on:click={close}
                                class="rounded-xl border border-[#E4DCCE] bg-white hover:bg-[#EFE9DE] px-4 py-2 text-xs font-semibold text-[#4A5575] transition-colors cursor-pointer"
                            >
                                Batal
                            </button>
                            <button
                                type="submit"
                                disabled={!canSavePassword}
                                class="rounded-xl bg-[#FF7A1A] hover:bg-[#F06A0A] px-4 py-2 text-xs font-semibold text-[#1B2856] transition-colors disabled:opacity-50 disabled:cursor-not-allowed cursor-pointer"
                            >
                                {isSavingPassword ? 'Menyimpan...' : 'Simpan Kata Sandi'}
                            </button>
                        </div>
                    </form>
                {/if}
            </div>
        </div>
    </div>
{/if}
