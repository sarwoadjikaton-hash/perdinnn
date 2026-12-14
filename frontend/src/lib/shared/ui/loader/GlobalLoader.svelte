<script>
    import { fade } from 'svelte/transition';
</script>

<!-- Subtle Top Shimmer Progress Bar + Centered Skeleton Card -->
<div
    class="fixed inset-0 z-[100] grid h-[100dvh] w-screen place-items-center bg-[#F7F3EB]/80 backdrop-blur-xs px-5"
    transition:fade={{ duration: 150 }}
    role="status"
    aria-live="polite"
    aria-label="Memuat data"
>
    <div class="fixed top-0 inset-x-0 h-[3px] overflow-hidden bg-[#E4DCCE]">
        <div class="skeleton-bar h-full w-1/3 bg-[#FF7A1A]"></div>
    </div>

    <div class="w-full max-w-sm rounded-2xl border border-[#E4DCCE] bg-[#FCF9F4] p-5 shadow-[0_12px_32px_rgba(28,25,23,0.08)] space-y-4">
        <div class="flex items-center gap-3">
            <div class="skeleton-shimmer h-10 w-10 rounded-lg shrink-0"></div>
            <div class="flex-1 space-y-2">
                <div class="skeleton-shimmer h-3.5 w-3/4 rounded"></div>
                <div class="skeleton-shimmer h-2.5 w-1/2 rounded"></div>
            </div>
        </div>
        <div class="space-y-2">
            <div class="skeleton-shimmer h-3 w-full rounded"></div>
            <div class="skeleton-shimmer h-3 w-5/6 rounded"></div>
            <div class="skeleton-shimmer h-3 w-2/3 rounded"></div>
        </div>
    </div>
</div>

<style>
    .skeleton-bar {
        animation: global-bar-slide 1.25s cubic-bezier(0.22, 1, 0.36, 1) infinite;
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
