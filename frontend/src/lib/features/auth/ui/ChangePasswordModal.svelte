<script>
    import { createEventDispatcher, onMount } from 'svelte';
    import { portal } from '$lib/shared/actions/portal';
    import { api } from '$lib/shared/api';
    import PasswordGuidance from '$lib/features/auth/ui/PasswordGuidance.svelte';

    export let isOpen = false;

    const dispatch = createEventDispatcher();
    let newPassword = '';
    let confirmPassword = '';
    let isLoading = false;
    let errorMessage = '';
    let showNewPassword = false;
    let showConfirmPassword = false;

    // Body scroll lock
    $: if (typeof document !== 'undefined') {
        document.body.style.overflow = isOpen ? 'hidden' : '';
    }

    onMount(() => {
        return () => {
            if (typeof document !== 'undefined') {
                document.body.style.overflow = '';
            }
        };
    });

    $: passwordsMatch = Boolean(newPassword && confirmPassword && newPassword === confirmPassword);
    $: canSubmit = newPassword.length >= 8 && passwordsMatch && !isLoading;

    async function handleSubmit() {
        errorMessage = '';

        if (!newPassword || !confirmPassword) {
            errorMessage = 'Semua kolom wajib diisi.';
            return;
        }

        if (newPassword.length < 8) {
            errorMessage = 'Kata sandi minimal 8 karakter.';
            return;
        }

        if (newPassword === '12345678') {
            errorMessage = 'Kata sandi baru tidak boleh sama dengan kata sandi bawaan (12345678).';
            return;
        }

        if (newPassword !== confirmPassword) {
            errorMessage = 'Konfirmasi kata sandi tidak cocok.';
            return;
        }

        isLoading = true;
        try {
            await api.changePassword(newPassword);
            newPassword = '';
            confirmPassword = '';
            dispatch('success');
            isOpen = false;
        } catch (e) {
            errorMessage = e?.message || 'Gagal mengubah kata sandi. Silakan coba lagi.';
        } finally {
            isLoading = false;
        }
    }
</script>

{#if isOpen}
    <div
        use:portal
        class="fixed inset-0 z-[9999] flex items-center justify-center p-4 bg-[#1F3FBF]/45 backdrop-blur-[2px]"
        role="dialog"
        aria-modal="true"
        aria-labelledby="change-pw-title"
    >
        <div class="w-full max-w-md rounded-2xl border border-[#DDE1EA] bg-[#FFFFFF] shadow-[0_20px_50px_rgba(15,23,42,0.22)] overflow-hidden">
            <!-- Deep Navy Header -->
            <div class="bg-[#1F3FBF] px-6 py-4 text-[#F4F5F7] flex items-center justify-between">
                <div>
                    <h3 id="change-pw-title" class="text-base font-semibold tracking-tight">Ubah Kata Sandi</h3>
                    <p class="text-xs text-[#F4F5F7]/75 mt-0.5">Buat kata sandi baru yang kuat untuk keamanan akun Anda.</p>
                </div>
                <button
                    type="button"
                    aria-label="Tutup"
                    class="rounded-lg p-1.5 text-[#F4F5F7]/80 hover:text-[#F4F5F7] hover:bg-white/10 transition-colors cursor-pointer"
                    on:click={() => {
                        isOpen = false;
                        dispatch('close');
                    }}
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                    </svg>
                </button>
            </div>

            <!-- Body -->
            <div class="p-6">
                {#if errorMessage}
                    <div class="mb-4 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs font-semibold text-red-700">
                        {errorMessage}
                    </div>
                {/if}

                <form on:submit|preventDefault={handleSubmit} class="space-y-4">
                    <div class="space-y-1.5">
                        <label for="newPassword" class="block text-xs font-semibold text-[#111827]">Buat Kata Sandi Baru</label>
                        <div class="relative flex items-center">
                            <input
                                id="newPassword"
                                type={showNewPassword ? 'text' : 'password'}
                                bind:value={newPassword}
                                placeholder="Minimal 8 karakter"
                                autocomplete="new-password"
                                required
                                class="w-full h-11 rounded-xl border border-[#DDE1EA] bg-white pl-3.5 pr-11 text-sm font-medium text-[#111827] focus:border-[#1F3FBF] focus:ring-3 focus:ring-[#1F3FBF]/15 outline-none transition"
                            />
                            <button
                                type="button"
                                aria-label={showNewPassword ? 'Sembunyikan kata sandi' : 'Lihat kata sandi'}
                                class="absolute right-2.5 flex h-8 w-8 items-center justify-center rounded-lg text-[#64748B] hover:bg-[#EAEDF2] hover:text-[#111827] transition-colors cursor-pointer"
                                on:click={() => (showNewPassword = !showNewPassword)}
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

                        <PasswordGuidance password={newPassword} />
                    </div>

                    <div class="space-y-1.5">
                        <label for="confirmPassword" class="block text-xs font-semibold text-[#111827]">Konfirmasi Kata Sandi Baru</label>
                        <div class="relative flex items-center">
                            <input
                                id="confirmPassword"
                                type={showConfirmPassword ? 'text' : 'password'}
                                bind:value={confirmPassword}
                                placeholder="Ketik ulang kata sandi baru"
                                autocomplete="new-password"
                                required
                                class="w-full h-11 rounded-xl border bg-white pl-3.5 pr-11 text-sm font-medium text-[#111827] outline-none transition {confirmPassword && !passwordsMatch
                                    ? 'border-red-300 focus:border-red-500 focus:ring-3 focus:ring-red-500/15'
                                    : passwordsMatch
                                      ? 'border-emerald-400 focus:border-emerald-500 focus:ring-3 focus:ring-emerald-500/15'
                                      : 'border-[#DDE1EA] focus:border-[#1F3FBF] focus:ring-3 focus:ring-[#1F3FBF]/15'}"
                            />
                            <button
                                type="button"
                                aria-label={showConfirmPassword ? 'Sembunyikan konfirmasi sandi' : 'Lihat konfirmasi sandi'}
                                class="absolute right-2.5 flex h-8 w-8 items-center justify-center rounded-lg text-[#64748B] hover:bg-[#EAEDF2] hover:text-[#111827] transition-colors cursor-pointer"
                                on:click={() => (showConfirmPassword = !showConfirmPassword)}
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

                    <div class="grid grid-cols-2 gap-3 pt-2">
                        <button
                            type="button"
                            disabled={isLoading}
                            on:click={() => {
                                isOpen = false;
                                dispatch('close');
                            }}
                            class="flex h-11 items-center justify-center rounded-xl border border-[#DDE1EA] bg-white px-4 text-sm font-medium text-[#111827] hover:bg-[#EAEDF2] transition-colors cursor-pointer"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={!canSubmit}
                            class="flex h-11 items-center justify-center rounded-xl bg-[#FFC83D] px-4 text-sm font-semibold text-[#111827] hover:bg-[#EAB308] disabled:opacity-50 disabled:cursor-not-allowed transition-colors cursor-pointer"
                        >
                            {isLoading ? 'Menyimpan...' : 'Simpan Sandi'}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    </div>
{/if}
