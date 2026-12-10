<script>
    import LottieLoader from './LottieLoader.svelte';
    import { fade } from 'svelte/transition';
</script>

<div
    class="fixed inset-0 z-[100] grid h-[100dvh] w-screen place-items-center bg-[#f8f7f4]/88 backdrop-blur-sm px-6"
    transition:fade={{ duration: 150 }}
    role="status"
    aria-live="polite"
>
    <div class="flex flex-col items-center text-center">
        <LottieLoader size="80px" showLogo={true} />

        <div class="mt-4 space-y-0.5">
            <p class="text-[13px] font-semibold tracking-[-0.01em] text-[#1c1917]">
                SIPERDIN
            </p>
            <p class="text-[12px] text-[#78716c]">
                Memuat data
            </p>
        </div>
    </div>
</div>
