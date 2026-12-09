<script>
    import { login } from '$lib/features/auth/store';
    import { goto } from '$app/navigation';
    import { loadMasterData } from '$lib/shared/stores/master-data';
    import { toast } from '$lib/shared/stores/toast';
    import { fade } from 'svelte/transition';

    import ChangePasswordModal from '$lib/features/auth/ui/ChangePasswordModal.svelte';
    import LottieLoader from '$lib/shared/ui/loader/LottieLoader.svelte';

    let email = '';
    let password = '';
    let showPassword = false;
    let isLoading = false;
    let errorMessage = '';
    /** @type {'empty_both' | 'empty_username' | 'empty_password' | 'username' | 'password' | 'inactive' | 'network' | 'generic' | ''} */
    let errorType = '';
    let isChangePasswordMode = false;

    function clearError() {
        if (errorMessage || errorType) {
            errorMessage = '';
            errorType = '';
        }
    }

    /**
     * @param {string} rawMessage
     */
    function classifyLoginError(rawMessage) {
        const lower = (rawMessage || '').toLowerCase();
        if (lower.includes('tidak terdaftar') || lower.includes('tidak ditemukan') || lower.includes('user not found')) {
            return {
                type: /** @type {const} */ ('username'),
                title: 'Akun belum terdaftar',
                message: 'Nama pengguna tidak ditemukan. Coba periksa kembali ejaan akun Anda.'
            };
        }
        if ((lower.includes('password') || lower.includes('kata sandi')) && (lower.includes('salah') || lower.includes('tidak sesuai') || lower.includes('wrong'))) {
            return {
                type: /** @type {const} */ ('password'),
                title: 'Kata sandi belum cocok',
                message: 'Kata sandi yang dimasukkan belum sesuai. Silakan coba lagi.'
            };
        }
        if (lower.includes('tidak aktif') || lower.includes('dinonaktifkan') || lower.includes('inactive')) {
            return {
                type: /** @type {const} */ ('inactive'),
                title: 'Akun tidak aktif',
                message: 'Akun ini sedang dinonaktifkan. Hubungi bagian administrasi untuk mengaktifkan kembali.'
            };
        }
        if (lower.includes('failed to fetch') || lower.includes('network') || lower.includes('koneksi') || lower.includes('econnrefused')) {
            return {
                type: /** @type {const} */ ('network'),
                title: 'Tidak dapat terhubung ke server',
                message: 'Koneksi ke server SIPERDIN terputus. Pastikan jaringan aktif lalu coba lagi.'
            };
        }
        if (lower.includes('invalid credentials')) {
            return {
                type: /** @type {const} */ ('generic'),
                title: 'Gagal masuk',
                message: 'Nama pengguna atau kata sandi belum sesuai. Silakan periksa kembali.'
            };
        }
        return {
            type: /** @type {const} */ ('generic'),
            title: 'Gagal masuk',
            message: rawMessage || 'Nama pengguna atau kata sandi belum sesuai.'
        };
    }

    $: errorTitle =
        errorType === 'empty_username' ? 'Nama Pengguna Belum Diisi' :
        errorType === 'empty_password' ? 'Kata Sandi Belum Diisi' :
        errorType === 'empty_both' ? 'Data Masuk Belum Lengkap' :
        errorType === 'username' ? 'Nama Pengguna Tidak Terdaftar' :
        errorType === 'password' ? 'Kata Sandi Salah' :
        errorType === 'inactive' ? 'Akun Tidak Aktif' :
        errorType === 'network' ? 'Koneksi Server Terputus' :
        'Gagal Masuk';

    $: hasUsernameError = errorType === 'username' || errorType === 'empty_username' || errorType === 'empty_both';
    $: hasPasswordError = errorType === 'password' || errorType === 'empty_password' || errorType === 'empty_both';

    async function handleLogin() {
        clearError();
        const trimmedEmail = email.trim();
        if (!trimmedEmail && !password) {
            errorType = 'empty_both';
            errorMessage = 'Nama Pengguna dan Kata Sandi wajib diisi terlebih dahulu.';
            toast.warning(errorMessage);
            return;
        }
        if (!trimmedEmail) {
            errorType = 'empty_username';
            errorMessage = 'Nama Pengguna / Akun wajib diisi terlebih dahulu.';
            toast.warning(errorMessage);
            return;
        }
        if (!password) {
            errorType = 'empty_password';
            errorMessage = 'Kata Sandi wajib diisi terlebih dahulu.';
            toast.warning(errorMessage);
            return;
        }

        isLoading = true;
        try {
            const result = await login(trimmedEmail, password);
            if (result.success) {
                goto('/dashboard');
            } else {
                const classified = classifyLoginError(result.error || '');
                errorType = classified.type;
                errorMessage = classified.message;
                toast.error(classified.message, 4500);
            }
        } catch (e) {
            console.error('Login error:', e);
            const classified = classifyLoginError(e instanceof Error ? e.message : 'network');
            errorType = classified.type;
            errorMessage = classified.message;
            toast.error(classified.message, 4500);
        } finally {
            isLoading = false;
        }
    }

    function onPasswordChanged() {
        loadMasterData();
        goto('/dashboard');
    }
</script>

<svelte:head>
    <title>SIPERDIN | Sistem Informasi Perjalanan Dinas</title>
    <meta name="description" content="Sistem Informasi Manajemen Perjalanan Dinas Sekretariat Jenderal Kementerian Ketenagakerjaan RI." />
</svelte:head>

<!-- Full-Viewport Split-Screen on Desktop + Architectural Hero Sheet on Mobile -->
<div class="relative min-h-[100dvh] w-full overflow-x-hidden bg-[#0e2257] lg:bg-slate-900 font-sans text-[#1c1917] lg:text-slate-900 selection:bg-[#14378c] selection:text-white flex flex-col lg:flex-row">
    <!-- RIGHT BACKGROUND LAYER (Desktop Only: Spans Behind Curved Seam) -->
    <div class="hidden lg:block fixed inset-y-0 right-0 left-[32%] xl:left-[30%] z-0 overflow-hidden bg-blue-950">
        <img
            src="/gedung-kemnaker-hd.jpg"
            alt="Gedung Kantor Pusat Kementerian Ketenagakerjaan RI"
            class="w-full h-full object-cover object-top select-none pointer-events-none"
        />
    </div>

    <!-- MOBILE-ONLY ARCHITECTURAL HERO (Full-bleed Gedung Kemnaker RI with calm scrim) -->
    <header class="lg:hidden relative h-[236px] sm:h-[272px] w-full shrink-0 overflow-hidden bg-[#0e2257]">
        <img
            src="/gedung-kemnaker-hd.jpg"
            alt="Gedung Kantor Pusat Kementerian Ketenagakerjaan RI"
            class="h-full w-full object-cover object-[center_20%] select-none pointer-events-none"
        />
        <div
            class="absolute inset-0"
            style="background: linear-gradient(180deg, rgba(11, 27, 68, 0.56) 0%, rgba(11, 27, 68, 0.24) 44%, rgba(11, 27, 68, 0.88) 100%);"
        ></div>

        <div class="relative z-10 flex h-full flex-col justify-between px-5 sm:px-8 pt-[max(1.25rem,env(safe-area-inset-top))] pb-10">
            <a href="/" class="inline-flex items-center gap-3 self-start">
                <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-[10px] bg-white/95 p-1.5 shadow-[0_2px_8px_rgba(11,27,68,0.22)]">
                    <img
                        src="/kemnaker-ri-logo-only.webp"
                        alt="Logo Kemnaker RI"
                        class="h-full w-full object-contain"
                    />
                </span>
                <div class="flex flex-col">
                    <span class="text-[15px] font-semibold text-white leading-tight">
                        SIPERDIN
                    </span>
                    <span class="text-[12px] text-white/80 leading-tight mt-0.5">
                        Setjen Kementerian Ketenagakerjaan RI
                    </span>
                </div>
            </a>

            <div class="max-w-sm">
                <p class="text-[18px] sm:text-[20px] font-medium text-white leading-[1.25] tracking-[-0.01em]">
                    Perjalanan dinas &amp; keuangan
                </p>
                <p class="mt-1 text-[13px] text-white/80 leading-snug">
                    Ruang kerja TU Sekjen, Sahli, dan Stafsus
                </p>
            </div>
        </div>
    </header>

    <!-- LEFT PANEL (Desktop Curved Split) / RISING AUTH SHEET (Mobile) -->
    <section class="relative z-10 -mt-6 lg:mt-0 flex-1 lg:flex-none w-full lg:w-[44%] xl:w-[37%] lg:min-h-screen flex flex-col justify-between bg-[#fdfcfa] lg:bg-white rounded-t-[24px] lg:rounded-t-none lg:rounded-r-[48px] px-5 sm:px-8 lg:px-11 pt-7 pb-[max(1.75rem,env(safe-area-inset-bottom))] lg:py-7 shadow-[0_-8px_28px_rgba(11,27,68,0.18)] lg:shadow-[16px_0_48px_rgba(15,23,42,0.16)]">
        <!-- Desktop Brand Header -->
        <a href="/" class="hidden lg:inline-flex items-center gap-3 group self-start">
            <img
                src="/kemnaker-ri-logo-only.webp"
                alt="Logo Kemnaker RI"
                class="h-10 w-auto object-contain transition-transform duration-300 group-hover:scale-105"
            />
            <div class="flex flex-col">
                <span class="text-base sm:text-lg font-extrabold text-slate-900 tracking-tight leading-tight group-hover:text-blue-600 transition-colors">
                    SIPERDIN
                </span>
                <span class="text-[11px] text-slate-500 font-medium leading-tight mt-0.5">
                    Sekretariat Jenderal Kementerian Ketenagakerjaan RI
                </span>
            </div>
        </a>

        <!-- Center Executive Login Form -->
        <div id="login-card" class="w-full max-w-[400px] lg:max-w-[388px] mx-auto lg:my-auto py-0 lg:py-6">
            <!-- Form Heading -->
            <div class="mb-6 lg:mb-7">
                <h1 class="text-[22px] sm:text-[24px] lg:text-[26px] font-semibold lg:font-bold tracking-[-0.015em] lg:tracking-tight text-[#1c1917] lg:text-slate-900 leading-tight">
                    Masuk ke SIPERDIN
                </h1>
                <p class="mt-1.5 text-[13px] text-[#57534e] lg:text-slate-500 leading-relaxed">
                    Masukkan nama pengguna dan kata sandi akun pegawai
                </p>
            </div>

            <!-- Contextual Error Alert -->
            {#if errorMessage}
                <div
                    role="alert"
                    class="mb-5 px-3.5 py-3 rounded-[10px] lg:rounded-xl border flex items-start gap-3 animate-shake {errorType === 'empty_both' || errorType === 'empty_username' || errorType === 'empty_password' || errorType === 'inactive'
                        ? 'bg-amber-50/90 border-amber-200/90 text-amber-900'
                        : 'bg-red-50/90 border-red-200/90 text-red-800'}"
                    in:fade
                >
                    <div class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg {errorType === 'empty_both' || errorType === 'empty_username' || errorType === 'empty_password' || errorType === 'inactive'
                        ? 'bg-amber-100 text-amber-700'
                        : 'bg-red-100 text-red-600'}">
                        {#if errorType === 'username'}
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M13 7a4 4 0 11-8 0 4 4 0 018 0zM9 14a6 6 0 00-6 6v1h12v-1a6 6 0 00-6-6zM21 12l-4 4m0-4l4 4" />
                            </svg>
                        {:else if errorType === 'password'}
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                            </svg>
                        {:else if errorType === 'network'}
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 5.636a9 9 0 010 12.728M5.636 5.636a9 9 0 000 12.728M3 3l18 18" />
                            </svg>
                        {:else if errorType === 'inactive'}
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                            </svg>
                        {:else}
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                                <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd" />
                            </svg>
                        {/if}
                    </div>
                    <div class="min-w-0 flex-1">
                        <p class="text-xs font-semibold leading-snug">{errorTitle}</p>
                        <p class="mt-0.5 text-[12px] lg:text-[11px] leading-relaxed opacity-90">{errorMessage}</p>
                    </div>
                </div>
            {/if}

            <!-- Login Form -->
            <form on:submit|preventDefault={handleLogin} class="space-y-4">
                <!-- Username Field -->
                <div class="group space-y-1.5">
                    <label for="login-username" class="block text-[13px] lg:text-xs font-medium lg:font-semibold text-[#1c1917] lg:text-slate-700">
                        Nama pengguna
                    </label>
                    <div class="relative flex items-center h-12 lg:h-11 rounded-[10px] lg:rounded-xl border px-3.5 transition-[border-color,background-color,box-shadow] duration-150 {hasUsernameError
                        ? 'border-red-400 bg-red-50/40 focus-within:bg-white focus-within:border-red-500 focus-within:ring-[3px] focus-within:ring-red-500/12'
                        : 'border-[#e6e3dc] lg:border-slate-200 bg-white lg:bg-slate-50/70 hover:border-[#d6d3cb] lg:hover:border-slate-300 lg:hover:bg-slate-50 focus-within:bg-white focus-within:border-[#14378c] lg:focus-within:border-blue-600 focus-within:ring-[3px] focus-within:ring-[#14378c]/12 lg:focus-within:ring-blue-600/10'}">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px] shrink-0 mr-2.5 transition-colors {hasUsernameError ? 'text-red-500' : 'text-[#78716c] lg:text-slate-400 group-focus-within:text-[#14378c] lg:group-focus-within:text-blue-600'}" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
                        </svg>
                        <input
                            id="login-username"
                            type="text"
                            bind:value={email}
                            on:input={clearError}
                            autocomplete="username"
                            autocapitalize="none"
                            spellcheck="false"
                            placeholder="Nama pengguna akun"
                            aria-invalid={hasUsernameError}
                            class="login-input w-full bg-transparent text-base lg:text-sm text-[#1c1917] lg:text-slate-900 placeholder:text-[#78716c]/70 lg:placeholder:text-slate-400 font-normal lg:font-medium outline-none"
                        />
                    </div>
                </div>

                <!-- Password Field -->
                <div class="group space-y-1.5">
                    <label for="login-password" class="block text-[13px] lg:text-xs font-medium lg:font-semibold text-[#1c1917] lg:text-slate-700">
                        Kata sandi
                    </label>
                    <div class="relative flex items-center h-12 lg:h-11 rounded-[10px] lg:rounded-xl border pl-3.5 pr-1.5 lg:pr-2 transition-[border-color,background-color,box-shadow] duration-150 {hasPasswordError
                        ? 'border-red-400 bg-red-50/40 focus-within:bg-white focus-within:border-red-500 focus-within:ring-[3px] focus-within:ring-red-500/12'
                        : 'border-[#e6e3dc] lg:border-slate-200 bg-white lg:bg-slate-50/70 hover:border-[#d6d3cb] lg:hover:border-slate-300 lg:hover:bg-slate-50 focus-within:bg-white focus-within:border-[#14378c] lg:focus-within:border-blue-600 focus-within:ring-[3px] focus-within:ring-[#14378c]/12 lg:focus-within:ring-blue-600/10'}">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px] shrink-0 mr-2.5 transition-colors {hasPasswordError ? 'text-red-500' : 'text-[#78716c] lg:text-slate-400 group-focus-within:text-[#14378c] lg:group-focus-within:text-blue-600'}" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                        </svg>
                        <input
                            id="login-password"
                            type={showPassword ? 'text' : 'password'}
                            bind:value={password}
                            on:input={clearError}
                            autocomplete="current-password"
                            placeholder="Kata sandi akun"
                            aria-invalid={hasPasswordError}
                            class="login-input w-full bg-transparent text-base lg:text-sm text-[#1c1917] lg:text-slate-900 placeholder:text-[#78716c]/70 lg:placeholder:text-slate-400 font-normal lg:font-medium outline-none pr-1"
                        />
                        <button
                            type="button"
                            class="flex h-9 w-9 lg:h-8 lg:w-8 items-center justify-center rounded-lg text-[#78716c] lg:text-slate-400 hover:text-[#1c1917] lg:hover:text-slate-700 hover:bg-[#f2f0eb] lg:hover:bg-slate-200/60 focus:outline-none transition-colors cursor-pointer shrink-0"
                            on:click={() => showPassword = !showPassword}
                            tabindex="-1"
                            aria-label={showPassword ? 'Sembunyikan kata sandi' : 'Lihat kata sandi'}
                        >
                            {#if showPassword}
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.542 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
                                </svg>
                            {:else}
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                                </svg>
                            {/if}
                        </button>
                    </div>
                </div>

                <!-- Primary Submit Button -->
                <div class="pt-2">
                    <button
                        type="submit"
                        class="group w-full h-12 lg:h-11 text-[15px] lg:text-sm font-medium lg:font-semibold text-white bg-[#14378c] hover:bg-[#0f2b70] lg:bg-blue-600 lg:hover:bg-blue-700 active:scale-[0.985] lg:shadow-sm lg:shadow-blue-600/20 lg:hover:shadow-md lg:hover:shadow-blue-600/25 transition-[background-color,transform] duration-150 rounded-[10px] lg:rounded-xl flex items-center justify-center gap-2 cursor-pointer disabled:opacity-70 disabled:cursor-not-allowed"
                        disabled={isLoading}
                    >
                        {#if isLoading}
                            <div class="flex items-center justify-center gap-2">
                                <LottieLoader size="32px" className="brightness-0 invert" />
                                <span>Sedang masuk...</span>
                            </div>
                        {:else}
                            <span>Masuk</span>
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 transition-transform duration-150 group-hover:translate-x-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12m0 0l-7.5 7.5M21 12H3" />
                            </svg>
                        {/if}
                    </button>
                </div>
            </form>
        </div>

        <!-- Compact Footer -->
        <footer class="mt-8 pt-4 border-t border-[#e6e3dc] lg:border-t-0 lg:mt-0 text-[12px] lg:text-[11px] text-[#78716c] lg:text-slate-400 space-y-0.5 w-full max-w-[400px] lg:max-w-none mx-auto lg:mx-0">
            <p class="font-medium lg:font-semibold text-[#57534e] lg:text-slate-600">Kementerian Ketenagakerjaan Republik Indonesia</p>
            <p>Jl. Jend. Gatot Subroto Kav. 51, Jakarta Selatan • 2026</p>
        </footer>
    </section>

    <!-- RIGHT PANEL CONTENT: Unobstructed HD Gedung Kemnaker RI + Editorial Highlights -->
    <section class="relative z-10 hidden lg:flex lg:w-[56%] xl:w-[63%] min-h-screen flex-col justify-end p-10 xl:p-12 pointer-events-none">
        <div class="space-y-6 pointer-events-auto">
            <div class="max-w-2xl space-y-2.5">
                <h2 class="text-3xl xl:text-4xl font-bold text-white tracking-tight leading-[1.16] [text-shadow:0_2px_12px_rgba(11,30,91,0.75)]">
                    Pencatatan &amp; Keuangan <span class="text-sky-300">Perjalanan Dinas</span>
                    Sekjen, Sahli &amp; Stafsus
                </h2>
                <p class="text-sm text-white/95 font-medium leading-relaxed [text-shadow:0_1px_10px_rgba(11,30,91,0.85)]">
                    Ruang kerja TU Sekjen, Sahli, dan Stafsus untuk mengatur surat tugas, agenda pimpinan, laporan kegiatan, dan pertanggungjawaban biaya perjalanan dinas.
                </p>
            </div>

            <!-- Refined Kemnaker Concentric-Ring Feature Cards (Flat Solid Colors, No Gradients) -->
            <div class="grid grid-cols-2 xl:grid-cols-4 gap-3">
                <!-- 1. Tata Naskah 2026 -->
                <div class="group relative overflow-hidden rounded-2xl min-h-[118px] p-4 bg-[#1d4ed8]/88 backdrop-blur-md border border-white/20 shadow-[0_8px_24px_rgba(9,24,74,0.28)] transition-all duration-300 hover:-translate-y-0.5 hover:border-white/35">
                    <!-- Concentric Circles -->
                    <div class="pointer-events-none absolute -right-7 -bottom-8 h-28 w-28 rounded-full bg-white/[0.08] transition-transform duration-300 group-hover:scale-105"></div>
                    <div class="pointer-events-none absolute -right-3 -bottom-4 h-20 w-20 rounded-full bg-white/[0.12] transition-transform duration-300 group-hover:scale-110"></div>

                    <!-- Original Copy Preserved -->
                    <div class="relative z-10 pr-7">
                        <h3 class="text-[13px] font-bold text-white tracking-tight leading-snug">Tata Naskah 2026</h3>
                        <p class="mt-1 text-[11px] font-medium text-blue-100/90 leading-relaxed">Penomoran surat tugas sesuai aturan dan siap cetak ke DOCX atau PDF</p>
                    </div>

                    <!-- Floating Duotone Emblem -->
                    <div class="pointer-events-none absolute right-3 bottom-2.5 z-10 text-white drop-shadow-[0_4px_10px_rgba(11,30,91,0.4)] transition-transform duration-300 group-hover:scale-105 group-hover:-rotate-3">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-7 w-7" viewBox="0 0 24 24" fill="none">
                            <path d="M6 3.75A1.75 1.75 0 0 1 7.75 2h5.879a1.75 1.75 0 0 1 1.237.513l3.621 3.621A1.75 1.75 0 0 1 19 7.371V20.25A1.75 1.75 0 0 1 17.25 22H7.75A1.75 1.75 0 0 1 6 20.25V3.75Z" fill="white" fill-opacity="0.22" stroke="white" stroke-width="1.5"/>
                            <path d="M13.5 2.25V6.5a1 1 0 0 0 1 1h4.25" stroke="white" stroke-width="1.5" stroke-linecap="round"/>
                            <path d="M9.5 12h5.5M9.5 15.5h4" stroke="white" stroke-width="1.6" stroke-linecap="round"/>
                        </svg>
                    </div>
                </div>

                <!-- 2. Bot Telegram -->
                <div class="group relative overflow-hidden rounded-2xl min-h-[118px] p-4 bg-[#0369a1]/88 backdrop-blur-md border border-white/20 shadow-[0_8px_24px_rgba(9,24,74,0.28)] transition-all duration-300 hover:-translate-y-0.5 hover:border-white/35">
                    <div class="pointer-events-none absolute -right-7 -bottom-8 h-28 w-28 rounded-full bg-white/[0.08] transition-transform duration-300 group-hover:scale-105"></div>
                    <div class="pointer-events-none absolute -right-3 -bottom-4 h-20 w-20 rounded-full bg-white/[0.12] transition-transform duration-300 group-hover:scale-110"></div>

                    <div class="relative z-10 pr-7">
                        <h3 class="text-[13px] font-bold text-white tracking-tight leading-snug">Laporan Lapangan</h3>
                        <p class="mt-1 text-[11px] font-medium text-sky-100/90 leading-relaxed">Kirim catatan kegiatan dan foto dokumentasi langsung dari lokasi</p>
                    </div>

                    <div class="pointer-events-none absolute right-3 bottom-2.5 z-10 text-white drop-shadow-[0_4px_10px_rgba(11,30,91,0.4)] transition-transform duration-300 group-hover:scale-105 group-hover:-rotate-3">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-7 w-7" viewBox="0 0 24 24" fill="none">
                            <path d="M20.665 3.717 2.935 10.554c-1.21.486-1.203 1.161-.222 1.462l4.552 1.42 10.532-6.645c.498-.303.953-.14.579.192l-8.533 7.701-.314 4.692c.46 0 .663-.211.921-.46l2.211-2.15 4.599 3.397c.848.467 1.457.227 1.668-.785l3.019-14.228c.309-1.239-.473-1.8-1.282-1.434Z" fill="white" fill-opacity="0.24" stroke="white" stroke-width="1.4" stroke-linejoin="round"/>
                        </svg>
                    </div>
                </div>

                <!-- 3. Agenda Pimpinan -->
                <div class="group relative overflow-hidden rounded-2xl min-h-[118px] p-4 bg-[#1e3a8a]/90 backdrop-blur-md border border-white/20 shadow-[0_8px_24px_rgba(9,24,74,0.28)] transition-all duration-300 hover:-translate-y-0.5 hover:border-white/35">
                    <div class="pointer-events-none absolute -right-7 -bottom-8 h-28 w-28 rounded-full bg-white/[0.08] transition-transform duration-300 group-hover:scale-105"></div>
                    <div class="pointer-events-none absolute -right-3 -bottom-4 h-20 w-20 rounded-full bg-white/[0.12] transition-transform duration-300 group-hover:scale-110"></div>

                    <div class="relative z-10 pr-7">
                        <h3 class="text-[13px] font-bold text-white tracking-tight leading-snug">Agenda Pimpinan</h3>
                        <p class="mt-1 text-[11px] font-medium text-blue-100/90 leading-relaxed">Jadwal perjalanan Sekjen, Sahli, dan Stafsus beserta pendampingnya</p>
                    </div>

                    <div class="pointer-events-none absolute right-3 bottom-2.5 z-10 text-white drop-shadow-[0_4px_10px_rgba(11,30,91,0.4)] transition-transform duration-300 group-hover:scale-105 group-hover:-rotate-3">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-7 w-7" viewBox="0 0 24 24" fill="none">
                            <rect x="3.5" y="5" width="17" height="15.5" rx="2.5" fill="white" fill-opacity="0.22" stroke="white" stroke-width="1.5"/>
                            <path d="M3.5 9.5h17" stroke="white" stroke-width="1.5"/>
                            <path d="M8 3v3.5M16 3v3.5" stroke="white" stroke-width="1.6" stroke-linecap="round"/>
                            <rect x="7.5" y="12.5" width="3" height="2.5" rx="0.6" fill="white"/>
                            <rect x="13" y="12.5" width="3" height="2.5" rx="0.6" fill="white" fill-opacity="0.55"/>
                        </svg>
                    </div>
                </div>

                <!-- 4. SBM & DIPA 2026 -->
                <div class="group relative overflow-hidden rounded-2xl min-h-[118px] p-4 bg-[#0f4c81]/90 backdrop-blur-md border border-white/20 shadow-[0_8px_24px_rgba(9,24,74,0.28)] transition-all duration-300 hover:-translate-y-0.5 hover:border-white/35">
                    <div class="pointer-events-none absolute -right-7 -bottom-8 h-28 w-28 rounded-full bg-white/[0.08] transition-transform duration-300 group-hover:scale-105"></div>
                    <div class="pointer-events-none absolute -right-3 -bottom-4 h-20 w-20 rounded-full bg-white/[0.12] transition-transform duration-300 group-hover:scale-110"></div>

                    <div class="relative z-10 pr-7">
                        <h3 class="text-[13px] font-bold text-white tracking-tight leading-snug">SBM &amp; DIPA 2026</h3>
                        <p class="mt-1 text-[11px] font-medium text-blue-100/90 leading-relaxed">Hitung uang harian, representasi, dan rekap anggaran mengacu PMK SBM</p>
                    </div>

                    <div class="pointer-events-none absolute right-3 bottom-2.5 z-10 text-white drop-shadow-[0_4px_10px_rgba(11,30,91,0.4)] transition-transform duration-300 group-hover:scale-105 group-hover:-rotate-3">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-7 w-7" viewBox="0 0 24 24" fill="none">
                            <rect x="4.5" y="3" width="15" height="18" rx="2.5" fill="white" fill-opacity="0.22" stroke="white" stroke-width="1.5"/>
                            <rect x="7.5" y="6" width="9" height="3.2" rx="0.8" fill="white" fill-opacity="0.85"/>
                            <circle cx="8.7" cy="12.7" r="1" fill="white"/>
                            <circle cx="12" cy="12.7" r="1" fill="white"/>
                            <circle cx="15.3" cy="12.7" r="1" fill="white"/>
                            <circle cx="8.7" cy="16.3" r="1" fill="white"/>
                            <circle cx="12" cy="16.3" r="1" fill="white"/>
                            <rect x="14.3" y="15.3" width="2" height="2" rx="0.5" fill="white"/>
                        </svg>
                    </div>
                </div>
            </div>
        </div>
    </section>

    <ChangePasswordModal bind:isOpen={isChangePasswordMode} on:success={onPasswordChanged} />
</div>

<style>
    @keyframes shake {
        0%, 100% { transform: translateX(0); }
        25% { transform: translateX(-5px); }
        75% { transform: translateX(5px); }
    }
    .animate-shake {
        animation: shake 0.3s ease-in-out;
    }
    .login-input:-webkit-autofill,
    .login-input:-webkit-autofill:hover,
    .login-input:-webkit-autofill:focus {
        -webkit-text-fill-color: #0f172a;
        -webkit-box-shadow: 0 0 0 1000px transparent inset;
        transition: background-color 5000s ease-in-out 0s;
    }
</style>
