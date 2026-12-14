<script>
    /** @type {'dashboard' | 'agenda' | 'form' | 'cards' | 'document' | 'table'} */
    export let variant = 'cards';
    export let count = 6;
</script>

<div class="w-full" role="status" aria-label="Memuat konten">
    {#if variant === 'dashboard'}
        <div class="space-y-5">
            <!-- Welcome Banner Skeleton -->
            <div class="rounded-xl border border-[#E4DCCE] bg-white p-5 sm:p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
                <div class="space-y-2.5 flex-1">
                    <div class="skeleton-shimmer h-3 w-36 rounded"></div>
                    <div class="skeleton-shimmer h-6 w-64 max-w-full rounded"></div>
                    <div class="skeleton-shimmer h-3.5 w-80 max-w-full rounded"></div>
                </div>
                <div class="flex gap-2">
                    <div class="skeleton-shimmer h-9 w-32 rounded-lg"></div>
                    <div class="skeleton-shimmer h-9 w-28 rounded-lg"></div>
                </div>
            </div>

            <!-- 4 Stat Cards Skeleton -->
            <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
                {#each Array(4) as _}
                    <div class="rounded-xl border border-[#E4DCCE] bg-white p-5 space-y-3">
                        <div class="flex items-center justify-between">
                            <div class="skeleton-shimmer h-3.5 w-28 rounded"></div>
                            <div class="skeleton-shimmer h-8 w-8 rounded-lg"></div>
                        </div>
                        <div class="skeleton-shimmer h-7 w-36 rounded"></div>
                        <div class="skeleton-shimmer h-1.5 w-full rounded-full"></div>
                        <div class="flex justify-between">
                            <div class="skeleton-shimmer h-3 w-20 rounded"></div>
                            <div class="skeleton-shimmer h-3 w-12 rounded"></div>
                        </div>
                    </div>
                {/each}
            </div>

            <!-- 3-Col Summary Strip Skeleton -->
            <div class="rounded-xl border border-[#E4DCCE] bg-white grid grid-cols-1 sm:grid-cols-3 divide-y sm:divide-y-0 sm:divide-x divide-[#EFE9DE]">
                {#each Array(3) as _}
                    <div class="flex items-center justify-between px-5 py-4">
                        <div class="space-y-2">
                            <div class="skeleton-shimmer h-3.5 w-28 rounded"></div>
                            <div class="skeleton-shimmer h-2.5 w-40 rounded"></div>
                        </div>
                        <div class="skeleton-shimmer h-7 w-10 rounded"></div>
                    </div>
                {/each}
            </div>

            <!-- Paired Charts Skeleton -->
            <div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
                <div class="lg:col-span-4 rounded-xl border border-[#E4DCCE] bg-white p-5 space-y-5">
                    <div class="space-y-2">
                        <div class="skeleton-shimmer h-4 w-32 rounded"></div>
                        <div class="skeleton-shimmer h-3 w-44 rounded"></div>
                    </div>
                    <div class="mx-auto skeleton-shimmer h-40 w-40 rounded-full"></div>
                    <div class="space-y-2">
                        <div class="skeleton-shimmer h-3 w-full rounded"></div>
                        <div class="skeleton-shimmer h-3 w-5/6 rounded"></div>
                    </div>
                </div>
                <div class="lg:col-span-8 rounded-xl border border-[#E4DCCE] bg-white p-5 space-y-5">
                    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                        <div class="space-y-2">
                            <div class="skeleton-shimmer h-4 w-44 rounded"></div>
                            <div class="skeleton-shimmer h-3 w-64 max-w-full rounded"></div>
                        </div>
                        <div class="skeleton-shimmer h-8 w-56 rounded-lg"></div>
                    </div>
                    <div class="flex items-end gap-3 h-48 pt-4">
                        {#each [42, 68, 54, 86, 60, 74, 48, 92] as h}
                            <div class="flex-1 h-full flex items-end">
                                <div class="skeleton-shimmer w-full rounded-t-md" style="height: {h}%;"></div>
                            </div>
                        {/each}
                    </div>
                </div>
            </div>
        </div>
    {:else if variant === 'agenda'}
        <div class="space-y-5">
            <div class="grid grid-cols-1 lg:grid-cols-3 gap-4 lg:gap-5">
                <!-- Calendar Skeleton -->
                <div class="lg:col-span-2 rounded-xl border border-[#E4DCCE] bg-white p-4 sm:p-5 space-y-4">
                    <div class="flex items-center justify-between border-b border-[#EFE9DE] pb-3.5">
                        <div class="flex items-center gap-2">
                            <div class="skeleton-shimmer h-8 w-8 rounded-lg"></div>
                            <div class="skeleton-shimmer h-5 w-36 rounded"></div>
                            <div class="skeleton-shimmer h-8 w-8 rounded-lg"></div>
                        </div>
                        <div class="skeleton-shimmer h-8 w-20 rounded-lg"></div>
                    </div>
                    <div class="grid grid-cols-7 gap-1.5">
                        {#each Array(35) as _}
                            <div class="skeleton-shimmer h-12 sm:h-20 rounded-lg"></div>
                        {/each}
                    </div>
                </div>
                <!-- Detail Sidebar Skeleton -->
                <div class="rounded-xl border border-[#E4DCCE] bg-white p-4 sm:p-5 space-y-3.5">
                    <div class="skeleton-shimmer h-4 w-40 rounded"></div>
                    {#each Array(3) as _}
                        <div class="rounded-lg border border-[#EFE9DE] bg-[#F7F3EB] p-3.5 space-y-2">
                            <div class="skeleton-shimmer h-3.5 w-3/4 rounded"></div>
                            <div class="skeleton-shimmer h-3 w-1/2 rounded"></div>
                            <div class="skeleton-shimmer h-3 w-full rounded"></div>
                        </div>
                    {/each}
                </div>
            </div>
        </div>
    {:else if variant === 'form'}
        <div class="space-y-5">
            <!-- Header Skeleton -->
            <div class="rounded-xl border border-[#E4DCCE] bg-white p-5 sm:p-6 space-y-2.5">
                <div class="skeleton-shimmer h-3 w-32 rounded"></div>
                <div class="skeleton-shimmer h-6 w-64 max-w-full rounded"></div>
                <div class="skeleton-shimmer h-3.5 w-80 max-w-full rounded"></div>
            </div>
            <!-- 2-Column Form Layout Skeleton -->
            <div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
                <div class="lg:col-span-8 space-y-4">
                    {#each Array(2) as _}
                        <div class="rounded-xl border border-[#E4DCCE] bg-white p-5 space-y-4">
                            <div class="skeleton-shimmer h-4 w-44 rounded"></div>
                            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                                <div class="space-y-2">
                                    <div class="skeleton-shimmer h-3 w-24 rounded"></div>
                                    <div class="skeleton-shimmer h-10 w-full rounded-lg"></div>
                                </div>
                                <div class="space-y-2">
                                    <div class="skeleton-shimmer h-3 w-28 rounded"></div>
                                    <div class="skeleton-shimmer h-10 w-full rounded-lg"></div>
                                </div>
                            </div>
                            <div class="space-y-2">
                                <div class="skeleton-shimmer h-3 w-32 rounded"></div>
                                <div class="skeleton-shimmer h-24 w-full rounded-lg"></div>
                            </div>
                        </div>
                    {/each}
                </div>
                <div class="lg:col-span-4 rounded-xl border border-[#E4DCCE] bg-white p-5 space-y-3">
                    <div class="skeleton-shimmer h-4 w-36 rounded"></div>
                    <div class="skeleton-shimmer h-10 w-full rounded-lg"></div>
                    {#each Array(5) as _}
                        <div class="flex items-center gap-3 py-1.5">
                            <div class="skeleton-shimmer h-8 w-8 rounded-lg shrink-0"></div>
                            <div class="flex-1 space-y-1.5">
                                <div class="skeleton-shimmer h-3 w-3/4 rounded"></div>
                                <div class="skeleton-shimmer h-2.5 w-1/2 rounded"></div>
                            </div>
                        </div>
                    {/each}
                </div>
            </div>
        </div>
    {:else if variant === 'document'}
        <div class="mx-auto w-full max-w-[680px] rounded-xl border border-[#E4DCCE] bg-white p-6 sm:p-8 space-y-6">
            <!-- Letterhead Skeleton -->
            <div class="flex items-center gap-4 border-b border-[#EFE9DE] pb-5">
                <div class="skeleton-shimmer h-14 w-14 rounded-lg shrink-0"></div>
                <div class="flex-1 space-y-2">
                    <div class="skeleton-shimmer h-4 w-3/4 rounded"></div>
                    <div class="skeleton-shimmer h-3 w-2/3 rounded"></div>
                    <div class="skeleton-shimmer h-2.5 w-1/2 rounded"></div>
                </div>
            </div>
            <!-- Title Skeleton -->
            <div class="flex flex-col items-center space-y-2">
                <div class="skeleton-shimmer h-4 w-40 rounded"></div>
                <div class="skeleton-shimmer h-3 w-56 rounded"></div>
            </div>
            <!-- Body Paragraphs -->
            <div class="space-y-2.5">
                <div class="skeleton-shimmer h-3 w-full rounded"></div>
                <div class="skeleton-shimmer h-3 w-11/12 rounded"></div>
                <div class="skeleton-shimmer h-3 w-4/5 rounded"></div>
            </div>
            <!-- Table Block -->
            <div class="rounded-lg border border-[#EFE9DE] p-4 space-y-3">
                {#each Array(4) as _}
                    <div class="grid grid-cols-4 gap-3">
                        <div class="skeleton-shimmer h-3 rounded"></div>
                        <div class="col-span-2 skeleton-shimmer h-3 rounded"></div>
                        <div class="skeleton-shimmer h-3 rounded"></div>
                    </div>
                {/each}
            </div>
            <!-- Signature Block -->
            <div class="flex justify-end pt-4">
                <div class="w-44 space-y-2">
                    <div class="skeleton-shimmer h-3 w-32 rounded"></div>
                    <div class="skeleton-shimmer h-12 w-full rounded"></div>
                    <div class="skeleton-shimmer h-3 w-36 rounded"></div>
                </div>
            </div>
        </div>
    {:else}
        <!-- Default: Responsive Cards Grid -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {#each Array(count) as _}
                <div class="rounded-xl border border-[#E4DCCE] bg-white p-5 space-y-3.5">
                    <div class="flex items-center gap-3">
                        <div class="skeleton-shimmer h-10 w-10 rounded-lg shrink-0"></div>
                        <div class="flex-1 space-y-2">
                            <div class="skeleton-shimmer h-3.5 w-3/4 rounded"></div>
                            <div class="skeleton-shimmer h-2.5 w-1/2 rounded"></div>
                        </div>
                    </div>
                    <div class="space-y-2 pt-1">
                        <div class="skeleton-shimmer h-3 w-full rounded"></div>
                        <div class="skeleton-shimmer h-3 w-5/6 rounded"></div>
                    </div>
                    <div class="flex justify-between pt-2 border-t border-[#EFE9DE]">
                        <div class="skeleton-shimmer h-3 w-24 rounded"></div>
                        <div class="skeleton-shimmer h-3 w-16 rounded"></div>
                    </div>
                </div>
            {/each}
        </div>
    {/if}
</div>
