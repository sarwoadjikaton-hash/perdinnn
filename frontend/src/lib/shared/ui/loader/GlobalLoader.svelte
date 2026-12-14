<script>
    import { fade } from 'svelte/transition';
</script>

<!-- Top Orange Progress Bar + Clean Structured Skeleton Card -->
<div
    class="fixed inset-0 z-[100] grid h-[100dvh] w-screen place-items-center bg-[#F7F3EB]/80 backdrop-blur-[2px] px-5"
    transition:fade={{ duration: 150 }}
    role="status"
    aria-live="polite"
    aria-label="Memuat konten"
>
    <div class="fixed top-0 inset-x-0 h-[3px] overflow-hidden bg-[#E4DCCE]">
        <div class="skeleton-bar h-full w-1/3 bg-[#FF7A1A]"></div>
    </div>

    <div class="w-full max-w-[380px] overflow-hidden rounded-2xl border border-[#E4DCCE] bg-white shadow-[0_16px_40px_rgba(27,40,86,0.12)]">
        <!-- Header Strip -->
        <div class="flex items-center gap-2.5 border-b border-[#EFE9DE] px-5 py-3.5">
            <div class="skeleton-shimmer h-4 w-4 shrink-0 rounded-full"></div>
            <div class="skeleton-shimmer h-2.5 w-24 rounded-full"></div>
            <div class="skeleton-shimmer h-2.5 w-16 rounded-full opacity-70"></div>
            <div class="skeleton-shimmer h-2.5 w-14 rounded-full opacity-50"></div>
        </div>
        <!-- 3 Structured Rows -->
        <div class="divide-y divide-[#EFE9DE]">
            {#each [0, 1, 2] as i}
                <div class="flex items-center gap-3.5 px-5 py-3.5">
                    <div class="skeleton-shimmer h-10 w-10 shrink-0 rounded-xl"></div>
                    <div class="min-w-0 flex-1 space-y-2">
                        <div class="skeleton-shimmer h-2.5 rounded-full" style="width: {i === 1 ? '68%' : '82%'};"></div>
                        <div class="skeleton-shimmer h-2 rounded-full opacity-80" style="width: {i === 2 ? '52%' : '60%'};"></div>
                        <div class="skeleton-shimmer h-2 rounded-full opacity-60" style="width: 38%;"></div>
                    </div>
                    <div class="skeleton-shimmer h-4 w-12 shrink-0 rounded-md"></div>
                </div>
            {/each}
        </div>
    </div>
</div>

<style>
    .skeleton-bar {
        animation: global-bar-slide 1.25s cubic-bezier(0.32, 0.72, 0, 1) infinite;
    }

    @keyframes global-bar-slide {
        0% {
            transform: translateX(-100%);
        }
        100% {
            transform: translateX(400%);
        }
    }
</style>
