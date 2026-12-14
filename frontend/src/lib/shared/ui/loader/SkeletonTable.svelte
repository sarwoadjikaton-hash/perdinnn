<script>
    export let rows = 5;
    export let compact = false;
</script>

<div class="w-full overflow-hidden bg-white" role="status" aria-label="Memuat data">
    {#if !compact}
        <!-- Top Header Strip (Circle + 3 Pill Bars) -->
        <div class="flex items-center gap-3 border-b border-[#EFE9DE] px-5 py-3.5">
            <div class="skeleton-shimmer h-5 w-5 shrink-0 rounded-full"></div>
            <div class="skeleton-shimmer h-2.5 w-28 rounded-full"></div>
            <div class="skeleton-shimmer hidden sm:block h-2.5 w-24 rounded-full opacity-75"></div>
            <div class="skeleton-shimmer hidden md:block h-2.5 w-20 rounded-full opacity-55"></div>
        </div>
    {/if}

    <!-- Structured List Rows (Square Thumbnail + 3 Descending Bars + Right Action Pill) -->
    <div class="divide-y divide-[#EFE9DE]">
        {#each Array(rows) as _, i}
            <div class="flex items-center gap-4 px-5 {compact ? 'py-3' : 'py-4'}">
                <div class="skeleton-shimmer {compact ? 'h-9 w-9 rounded-lg' : 'h-11 w-11 rounded-xl'} shrink-0"></div>

                <div class="min-w-0 flex-1 space-y-2">
                    <div
                        class="skeleton-shimmer h-3 rounded-full"
                        style="width: {i % 3 === 0 ? '64%' : i % 3 === 1 ? '54%' : '70%'};"
                    ></div>
                    <div
                        class="skeleton-shimmer h-2.5 rounded-full opacity-80"
                        style="width: {i % 2 === 0 ? '42%' : '48%'};"
                    ></div>
                    {#if !compact}
                        <div
                            class="skeleton-shimmer h-2 rounded-full opacity-60"
                            style="width: {i % 2 === 0 ? '28%' : '34%'};"
                        ></div>
                    {/if}
                </div>

                <div class="skeleton-shimmer h-5 w-14 sm:w-16 shrink-0 rounded-md"></div>
            </div>
        {/each}
    </div>
</div>
