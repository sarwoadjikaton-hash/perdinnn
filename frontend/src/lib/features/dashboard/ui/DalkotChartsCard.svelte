<script>
    import { formatCurrency } from '$lib/shared/utils/utils';

    /** @type {Array<any>} */
    export let rows = [];

    const monthShort = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];

    $: statusSummary = [
        { label: 'Sukses', count: rows.filter((r) => r.status === 'Sukses').length, dot: 'bg-emerald-600' },
        { label: 'Menunggu verifikasi', count: rows.filter((r) => r.status === 'Pending').length, dot: 'bg-amber-500' },
        { label: 'Draf', count: rows.filter((r) => r.status === 'Draft').length, dot: 'bg-slate-400' }
    ].filter((s) => s.count > 0);

    $: categorySummary = [
        { label: 'Jam Kerja', count: rows.filter((r) => r.category === 'Jam Kerja').length },
        { label: 'Overtime', count: rows.filter((r) => r.category === 'Overtime').length },
        { label: 'Hari Libur', count: rows.filter((r) => r.category === 'Hari Libur').length }
    ].filter((c) => c.count > 0);

    $: monthlyData = (() => {
        const map = new Map();
        for (const r of rows) {
            if (!r.serviceDate) continue;
            const dt = new Date(r.serviceDate);
            if (isNaN(dt.getTime())) continue;
            const y = dt.getFullYear();
            const m = dt.getMonth();
            const key = `${y}-${String(m + 1).padStart(2, '0')}`;
            if (!map.has(key)) {
                map.set(key, {
                    key,
                    label: `${monthShort[m]} ${y}`,
                    count: 0,
                    spj: 0,
                    riil: 0
                });
            }
            const bucket = map.get(key);
            bucket.count += 1;
            bucket.spj += Number(r.totalSPJAmount || 0);
            bucket.riil += Number(r.totalRiilAmount || 0);
        }
        return [...map.values()].sort((a, b) => a.key.localeCompare(b.key)).slice(-6);
    })();

    $: maxMonthlyValue = Math.max(...monthlyData.flatMap((m) => [m.spj, m.riil]), 1);
    $: latestMonth = monthlyData.length > 0 ? monthlyData[monthlyData.length - 1] : null;

    $: locationData = (() => {
        const map = new Map();
        for (const r of rows) {
            const loc = (r.location || 'Lainnya').trim();
            if (!map.has(loc)) {
                map.set(loc, { location: loc, count: 0, spj: 0 });
            }
            const bucket = map.get(loc);
            bucket.count += 1;
            bucket.spj += Number(r.totalSPJAmount || 0);
        }
        return [...map.values()].sort((a, b) => b.count - a.count || b.spj - a.spj);
    })();

    $: maxLocationCount = Math.max(...locationData.map((l) => l.count), 1);

    let hoveredMonth = null;
    $: activeMonth = hoveredMonth || latestMonth;
</script>

{#if rows.length > 0}
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
        <!-- Wide Primary Chart: Tren Bulanan Dalkot (SPJ vs Riil) -->
        <div class="lg:col-span-7 rounded-xl border border-[#e6e3dc] bg-white p-5 sm:p-6 shadow-[0_1px_2px_rgba(28,25,23,0.04)] flex flex-col justify-between">
            <div>
                <div class="flex flex-wrap items-start justify-between gap-2 mb-5">
                    <div>
                        <h3 class="text-[15px] font-semibold text-slate-900">Tren Bulanan Dalkot (SPJ vs Riil)</h3>
                        <p class="text-xs text-slate-500 mt-0.5">
                            {#if activeMonth}
                                {activeMonth.label} • {activeMonth.count} kegiatan
                            {:else}
                                Perbandingan nilai SPJ dan pembayaran riil
                            {/if}
                        </p>
                    </div>
                    <div class="flex items-center gap-3 text-xs font-medium text-slate-600">
                        <span class="inline-flex items-center gap-1.5">
                            <span class="h-2 w-2 rounded-xs bg-[#14378c]"></span>
                            SPJ
                        </span>
                        <span class="inline-flex items-center gap-1.5">
                            <span class="h-2 w-2 rounded-xs bg-slate-300"></span>
                            Riil
                        </span>
                    </div>
                </div>

                {#if monthlyData.length === 0}
                    <div class="py-12 text-center text-xs text-slate-400">Belum ada data tren bulanan Dalkot</div>
                {:else}
                    <div class="relative h-48 pt-4 pb-1 border-b border-slate-200/80">
                        <div class="pointer-events-none absolute inset-x-0 top-4 bottom-1 flex flex-col justify-between">
                            <div class="border-t border-dashed border-slate-200/70 w-full"></div>
                            <div class="border-t border-dashed border-slate-200/70 w-full"></div>
                            <div class="border-t border-dashed border-slate-200/70 w-full"></div>
                        </div>

                        <div class="relative z-10 h-full flex items-end justify-around gap-3 px-2">
                            {#each monthlyData as m}
                                {@const spjHeight = Math.max(Math.round((m.spj / maxMonthlyValue) * 100), m.spj > 0 ? 10 : 3)}
                                {@const riilHeight = Math.max(Math.round((m.riil / maxMonthlyValue) * 100), m.riil > 0 ? 10 : 3)}
                                {@const isActive = activeMonth === m}
                                <div
                                    class="flex-1 max-w-[96px] flex items-end justify-center gap-1.5 h-full cursor-pointer group"
                                    role="presentation"
                                    on:mouseenter={() => (hoveredMonth = m)}
                                    on:mouseleave={() => (hoveredMonth = null)}
                                >
                                    <div
                                        class="w-6 sm:w-7 rounded-t-md transition-colors duration-150 {isActive ? 'bg-[#14378c]' : 'bg-[#14378c]/55 group-hover:bg-[#14378c]'}"
                                        style="height: {spjHeight}%"
                                        title="SPJ {m.label}: {formatCurrency(m.spj)}"
                                    ></div>
                                    <div
                                        class="w-6 sm:w-7 rounded-t-md transition-colors duration-150 {isActive ? 'bg-slate-400' : 'bg-slate-200 group-hover:bg-slate-300'}"
                                        style="height: {riilHeight}%"
                                        title="Riil {m.label}: {formatCurrency(m.riil)}"
                                    ></div>
                                </div>
                            {/each}
                        </div>
                    </div>

                    <div class="flex items-center justify-around gap-3 px-2 mt-2.5">
                        {#each monthlyData as m}
                            <div
                                class="flex-1 max-w-[96px] text-center text-xs font-mono font-medium truncate transition-colors {activeMonth === m ? 'text-[#14378c]' : 'text-slate-400'}"
                                title={m.label}
                            >
                                {m.label}
                            </div>
                        {/each}
                    </div>

                    {#if activeMonth}
                        <div class="mt-4 pt-3.5 border-t border-slate-100 grid grid-cols-3 gap-2.5 text-xs">
                            <div class="rounded-lg bg-slate-50 px-3 py-2">
                                <span class="block text-[11px] text-slate-500">Total SPJ</span>
                                <span class="font-mono font-semibold text-slate-900 tabular-nums">{formatCurrency(activeMonth.spj)}</span>
                            </div>
                            <div class="rounded-lg bg-slate-50 px-3 py-2">
                                <span class="block text-[11px] text-slate-500">Total Riil</span>
                                <span class="font-mono font-semibold text-slate-900 tabular-nums">{formatCurrency(activeMonth.riil)}</span>
                            </div>
                            <div class="rounded-lg bg-slate-50 px-3 py-2">
                                <span class="block text-[11px] text-slate-500">Selisih</span>
                                <span class="font-mono font-semibold tabular-nums {activeMonth.spj - activeMonth.riil < 0 ? 'text-red-600' : 'text-emerald-700'}">
                                    {formatCurrency(activeMonth.spj - activeMonth.riil)}
                                </span>
                            </div>
                        </div>
                    {/if}
                {/if}
            </div>
        </div>

        <!-- Right Column: Compact Status/Kategori & Sebaran Wilayah -->
        <div class="lg:col-span-5 flex flex-col gap-5">
            <!-- Ringkasan Status & Kategori -->
            <div class="rounded-xl border border-[#e6e3dc] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
                <h3 class="text-[15px] font-semibold text-slate-900">Status &amp; Kategori Dalkot</h3>
                <p class="text-xs text-slate-500 mt-0.5 mb-4">Sebaran status dan jenis jam tugas</p>

                <div class="grid grid-cols-2 gap-4">
                    <div class="space-y-2">
                        <span class="block text-xs font-medium text-slate-500">Status</span>
                        {#each statusSummary as s}
                            <div class="flex items-center justify-between text-xs">
                                <span class="inline-flex items-center gap-2 text-slate-700">
                                    <span class="h-1.5 w-1.5 rounded-full {s.dot}"></span>
                                    {s.label}
                                </span>
                                <span class="font-mono font-semibold text-slate-900 tabular-nums">{s.count}</span>
                            </div>
                        {/each}
                    </div>
                    <div class="space-y-2 border-l border-slate-100 pl-4">
                        <span class="block text-xs font-medium text-slate-500">Kategori</span>
                        {#each categorySummary as c}
                            <div class="flex items-center justify-between text-xs">
                                <span class="text-slate-700">{c.label}</span>
                                <span class="font-mono font-semibold text-slate-900 tabular-nums">{c.count}</span>
                            </div>
                        {/each}
                    </div>
                </div>
            </div>

            <!-- Sebaran Wilayah Dalkot -->
            <div class="rounded-xl border border-[#e6e3dc] bg-white p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)] flex-1">
                <div class="flex items-start justify-between gap-2 mb-4">
                    <div>
                        <h3 class="text-[15px] font-semibold text-slate-900">Sebaran Wilayah Dalkot</h3>
                        <p class="text-xs text-slate-500 mt-0.5">Kegiatan dan nilai SPJ per wilayah</p>
                    </div>
                    <span class="text-xs font-mono text-slate-500 tabular-nums">{locationData.length} wilayah</span>
                </div>

                <div class="space-y-3">
                    {#each locationData as item, idx}
                        {@const widthPct = Math.max(Math.round((item.count / maxLocationCount) * 100), 10)}
                        <div class="space-y-1">
                            <div class="flex items-center justify-between text-xs gap-2">
                                <span class="font-medium text-slate-800 truncate">{item.location}</span>
                                <span class="font-mono text-slate-700 tabular-nums shrink-0">
                                    <strong class="font-semibold text-slate-900">{item.count}</strong>
                                    <span class="text-slate-400 ml-1">• {formatCurrency(item.spj)}</span>
                                </span>
                            </div>
                            <div class="h-1.5 w-full rounded-full bg-slate-100 overflow-hidden">
                                <div
                                    class="h-full rounded-full transition-[width] duration-300 {idx === 0 ? 'bg-[#14378c]' : 'bg-slate-400'}"
                                    style="width: {widthPct}%"
                                ></div>
                            </div>
                        </div>
                    {/each}
                </div>
            </div>
        </div>
    </div>
{/if}
