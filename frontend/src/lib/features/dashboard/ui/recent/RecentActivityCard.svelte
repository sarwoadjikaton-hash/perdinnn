<script>
    import { userStore } from '$lib/features/auth/store';
    export let title = 'Aktivitas Terbaru';
    export let viewAllLink = '';

    $: isProtokol = $userStore.role !== 'super_admin' && $userStore.role !== 'kasubag';
</script>

<div class="bg-white rounded-2xl border border-slate-200/75 shadow-[0_2px_12px_rgba(15,23,42,0.035)] overflow-hidden flex flex-col h-full">
    <!-- Clean White Header -->
    <div class="px-6 py-4.5 border-b border-slate-100 flex justify-between items-center gap-3 bg-white">
        <div class="flex items-center gap-3">
            <div class="flex h-9 w-9 items-center justify-center rounded-xl bg-blue-50 text-blue-600 ring-1 ring-blue-100 shrink-0">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4.5 w-4.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
            </div>
            <div>
                <h3 class="font-bold text-slate-900 text-[15px] tracking-tight leading-tight">{title}</h3>
                <p class="text-[11px] text-slate-400 mt-0.5">Pembaruan perjalanan dinas terakhir</p>
            </div>
        </div>
        {#if viewAllLink}
            <a
                href={viewAllLink}
                class="group inline-flex items-center gap-1.5 rounded-xl bg-blue-50/80 hover:bg-blue-100/80 border border-blue-100 px-3.5 py-1.5 text-xs font-semibold text-blue-700 transition-colors shrink-0"
            >
                <span>Lihat Semua</span>
                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12m0 0l-7.5 7.5M21 12H3" />
                </svg>
            </a>
        {/if}
    </div>

    <!-- Table Container -->
    <div class="flex-1 overflow-x-auto">
        <table class="w-full min-w-[640px] text-sm text-left border-collapse">
            <thead class="bg-slate-50/70 text-slate-400 font-semibold uppercase text-[10.5px] tracking-wider border-b border-slate-100">
                <tr>
                    {#if isProtokol}
                        <th class="px-6 py-3.5 font-semibold">Nomor SPJ</th>
                        <th class="px-6 py-3.5 font-semibold">Tujuan &amp; Lokasi</th>
                        <th class="px-6 py-3.5 font-semibold">Tanggal</th>
                        <th class="px-6 py-3.5 font-semibold text-center">Status</th>
                    {:else}
                        <th class="px-6 py-3.5 font-semibold">Pegawai</th>
                        <th class="px-6 py-3.5 font-semibold">Tujuan &amp; Lokasi</th>
                        <th class="px-6 py-3.5 font-semibold">Tanggal</th>
                        <th class="px-6 py-3.5 font-semibold text-center">Status</th>
                        <th class="px-6 py-3.5 font-semibold text-right">Biaya</th>
                    {/if}
                </tr>
            </thead>
            <tbody class="divide-y divide-slate-100/90 bg-white">
                <slot />
            </tbody>
        </table>
    </div>
</div>
