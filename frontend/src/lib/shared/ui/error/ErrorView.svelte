<script>
    /** @type {number | 'network'} */
    export let status = 500;
    export let title = '';
    export let message = '';
    export let fullPage = true;
    export let showHome = true;
    export let showRetry = false;
    export let homeHref = '/dashboard';
    export let homeLabel = 'Kembali ke Beranda';

    const presets = {
        401: {
            code: '401',
            title: 'Sesi Masuk Diperlukan',
            message: 'Sesi akun Anda telah berakhir atau Anda belum masuk. Silakan masuk kembali untuk melanjutkan.',
            image: '/errors/error-401.jpg',
            alt: 'Ilustrasi 401 Autentikasi Diperlukan'
        },
        403: {
            code: '403',
            title: 'Akses Tidak Diizinkan',
            message: 'Maaf, akun Anda tidak memiliki hak akses untuk membuka halaman atau fitur ini. Hubungi administrator jika Anda merasa ini keliru.',
            image: '/errors/error-403.jpg',
            alt: 'Ilustrasi 403 Akses Ditolak'
        },
        404: {
            code: '404',
            title: 'Halaman Tidak Ditemukan',
            message: 'Halaman yang Anda cari tidak tersedia, telah dipindahkan, atau alamat URL yang dimasukkan kurang tepat.',
            image: '/errors/error-404.jpg',
            alt: 'Ilustrasi 404 Halaman Tidak Ditemukan'
        },
        500: {
            code: '500',
            title: 'Terjadi Gangguan pada Server',
            message: 'Sistem mengalami kendala teknis sementara saat memproses permintaan Anda. Silakan coba muat ulang beberapa saat lagi.',
            image: '/errors/error-500.svg',
            alt: 'Ilustrasi 500 Gangguan Server'
        },
        network: {
            code: 'Luring',
            title: 'Koneksi ke Server Terputus',
            message: 'Tidak dapat terhubung ke server SIPERDIN. Periksa koneksi jaringan Anda lalu coba kembali.',
            image: '/errors/error-network.svg',
            alt: 'Ilustrasi Gangguan Koneksi'
        }
    };

    $: resolvedPreset =
        status === 'network' || status === 0
            ? presets.network
            : status === 401
            ? presets[401]
            : status === 403
            ? presets[403]
            : status === 404
            ? presets[404]
            : presets[500];

    $: displayTitle = title || resolvedPreset.title;
    $: displayMessage = message || resolvedPreset.message;

    function retryPage() {
        if (typeof window !== 'undefined') {
            window.location.reload();
        }
    }
</script>

<div
    class={fullPage
        ? 'fixed inset-0 z-[100] w-screen h-[100dvh] bg-white overflow-y-auto flex flex-col items-center justify-center px-6 py-10 text-center'
        : 'w-full min-h-[70vh] bg-white rounded-2xl flex flex-col items-center justify-center px-6 py-10 text-center'}
>
    <div class="w-full max-w-2xl mx-auto flex flex-col items-center">
        <!-- Matching Flat Vector Illustration -->
        <div class="w-full mb-5 flex items-center justify-center">
            <img
                src={resolvedPreset.image}
                alt={resolvedPreset.alt}
                class="w-full max-w-[460px] sm:max-w-[520px] max-h-[44vh] object-contain select-none mix-blend-multiply"
            />
        </div>

        <!-- Title & Description -->
        <h1 class="text-2xl sm:text-3xl font-semibold text-slate-900 tracking-tight">
            {displayTitle}
        </h1>
        <p class="mx-auto mt-2.5 max-w-md text-sm sm:text-[15px] text-slate-500 leading-relaxed">
            {displayMessage}
        </p>

        <!-- Actions -->
        <div class="mt-7 flex flex-wrap items-center justify-center gap-3">
            {#if showRetry || (typeof status === 'number' && status >= 500) || status === 'network'}
                <button
                    type="button"
                    on:click={retryPage}
                    class="inline-flex items-center gap-2 rounded-xl border border-blue-200 bg-blue-50 px-5 py-2.5 text-sm font-semibold text-blue-700 hover:bg-blue-100 transition-colors cursor-pointer"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                    </svg>
                    <span>Muat Ulang</span>
                </button>
            {/if}

            {#if showHome}
                <a
                    href={status === 401 ? '/login' : homeHref}
                    class="inline-flex items-center gap-2 rounded-xl bg-[#1F3FBF] hover:bg-[#173199] px-6 py-2.5 text-sm font-semibold text-white transition-colors"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M10 19l-7-7m0 0l7-7m-7 7h18" />
                    </svg>
                    <span>{status === 401 ? 'Masuk Kembali' : homeLabel}</span>
                </a>
            {/if}
        </div>
    </div>
</div>
