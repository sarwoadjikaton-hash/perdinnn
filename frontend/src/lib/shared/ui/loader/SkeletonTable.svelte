<script>
    export let rows = 6;
    export let compact = false;
</script>

<div class="w-full divide-y divide-[#EFE9DE] bg-white" role="status" aria-label="Memuat data tabel">
    {#each Array(rows) as _, i}
        <div class="flex items-start gap-4 px-4 {compact ? 'py-3' : 'py-4'}">
            <!-- Col 1: Code & Meta -->
            <div class="w-[120px] shrink-0 space-y-2">
                <div class="skeleton-shimmer h-3.5 w-20 rounded"></div>
                <div class="skeleton-shimmer h-2.5 w-16 rounded"></div>
                {#if !compact}
                    <div class="skeleton-shimmer h-2.5 w-12 rounded"></div>
                {/if}
            </div>

            <!-- Col 2: Title & Subtitle -->
            <div class="min-w-0 flex-1 space-y-2">
                <div
                    class="skeleton-shimmer h-3.5 rounded"
                    style="width: {i % 3 === 0 ? '82%' : i % 3 === 1 ? '68%' : '76%'};"
                ></div>
                <div
                    class="skeleton-shimmer h-2.5 rounded"
                    style="width: {i % 2 === 0 ? '48%' : '56%'};"
                ></div>
            </div>

            <!-- Col 3: Date (hidden on smallest screens) -->
            <div class="hidden sm:block w-[112px] shrink-0 space-y-2">
                <div class="skeleton-shimmer h-3 w-20 rounded"></div>
                {#if !compact}
                    <div class="skeleton-shimmer h-2.5 w-16 rounded"></div>
                {/if}
            </div>

            <!-- Col 4: Status -->
            <div class="hidden md:flex w-[110px] shrink-0 items-center gap-1.5 pt-0.5">
                <div class="skeleton-shimmer h-2 w-2 rounded-full"></div>
                <div class="skeleton-shimmer h-3 w-20 rounded"></div>
            </div>

            <!-- Col 5: Actions -->
            <div class="flex w-[88px] shrink-0 justify-end gap-1.5">
                <div class="skeleton-shimmer h-7 w-7 rounded-md"></div>
                <div class="skeleton-shimmer h-7 w-7 rounded-md"></div>
            </div>
        </div>
    {/each}
</div>
