<script>
    import { formatCurrency } from '$lib/shared/utils/utils';

    /** @type {Array<{category: string, amount: number, percent: number}>} */
    export let breakdown = [];
    /** @type {Array<{year: number, month: number, label: string, total: number, harian: number, hotel: number, tiket: number, transport: number, lainnya: number}>} */
    export let monthlyTrend = [];
    /** @type {Array<{province: string, trips: number, total: number}>} */
    export let topDestinations = [];
    /** @type {Array<any>} */
    export let dalkotRows = [];

    let activeTab = 'tren'; // 'tren' | 'rincian' | 'dalkot'

    $: totalSpending = (breakdown || []).reduce((acc, item) => acc + (item.amount || 0), 0);
    $: maxMonthly = Math.max(...(monthlyTrend || []).map((m) => m.total || 0), 1);
    $: peakMonth = (monthlyTrend || []).reduce((best, cur) => (!best || (cur.total || 0) > (best.total || 0) ? cur : best), null);
    $: maxDestTotal = Math.max(...(topDestinations || []).map((d) => d.total || 0), 1);

    let hoveredMonth = null;
    $: activeMonth = hoveredMonth || peakMonth;

    // Dalkot monthly aggregation (for optional 3rd tab)
    const monthShort = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
    $: dalkotMonthly = (() => {
        const map = new Map();
        for (const r of dalkotRows || []) {
            if (!r?.serviceDate) continue;
            const dt = new Date(r.serviceDate);
            if (isNaN(dt.getTime())) continue;
            const key = `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}`;
            if (!map.has(key)) {
                map.set(key, { key, label: `${monthShort[dt.getMonth()]} ${dt.getFullYear()}`, count: 0, spj: 0, riil: 0 });
            }
            const b = map.get(key);
            b.count += 1;
            b.spj += Number(r.totalSPJAmount || 0);
            b.riil += Number(r.totalRiilAmount || 0);
        }
        return [...map.values()].sort((a, b) => a.key.localeCompare(b.key)).slice(-6);
    })();
    $: maxDalkotVal = Math.max(...dalkotMonthly.flatMap((m) => [m.spj, m.riil]), 1);
    let hoveredDalkot = null;
    $: activeDalkotMonth = hoveredDalkot || (dalkotMonthly.length > 0 ? dalkotMonthly[dalkotMonthly.length - 1] : null);
    $: hasDalkot = (dalkotRows || []).length > 0;
    $: if (!hasDalkot && activeTab === 'dalkot') activeTab = 'tren';
</script>

<div class="rounded-xl border border-[#DDE1EA] bg-white shadow-[0_1px_2px_rgba(28,25,23,0.04)] overflow-hidden flex flex-col h-full">
    <!-- Card Header with Tab Switcher -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 px-5 py-4 border-b border-[#EAEDF2]">
        <div class="min-w-0">
            <h3 class="text-[15px] font-medium text-[#111827]">
                {#if activeTab === 'tren'}
                    Tren pengeluaran bulanan
                {:else if activeTab === 'rincian'}
                    Pos biaya dan tujuan terbanyak
                {:else}
                    Tren bulanan dalam kota
                {/if}
            </h3>
            <p class="text-xs text-[#64748B] mt-0.5 truncate">
                {#if activeTab === 'tren'}
                    {#if activeMonth}
                        <span class="font-medium text-[#111827]">{activeMonth.label}</span>
                        <span class="mx-1.5 text-[#CBD2E0]">•</span>
                        <span class="font-mono font-medium text-[#111827] tabular-nums">{formatCurrency(activeMonth.total)}</span>
                    {:else}
                        Realisasi belanja Luar Kota dan Luar Negeri per bulan
                    {/if}
                {:else if activeTab === 'rincian'}
                    Pembagian komponen biaya dan daerah tujuan terbanyak
                {:else if activeDalkotMonth}
                    {activeDalkotMonth.label} • {activeDalkotMonth.count} kegiatan dalam kota
                {:else}
                    Rincian transport dan uang harian dalam kota
                {/if}
            </p>
        </div>

        <div class="grid w-full sm:w-auto sm:inline-flex {hasDalkot ? 'grid-cols-3' : 'grid-cols-2'} rounded-lg border border-[#DDE1EA] bg-[#EAEDF2] p-0.5 gap-0.5 shrink-0">
            <button
                type="button"
                on:click={() => (activeTab = 'tren')}
                class="rounded-md px-2 sm:px-2.5 py-1.5 sm:py-1 text-[11px] sm:text-xs font-medium transition-colors cursor-pointer whitespace-nowrap text-center {activeTab === 'tren'
                    ? 'bg-white text-[#111827] shadow-[0_1px_2px_rgba(28,25,23,0.05)]'
                    : 'text-[#475569] hover:text-[#111827]'}"
            >
                Tren bulanan
            </button>
            <button
                type="button"
                on:click={() => (activeTab = 'rincian')}
                class="rounded-md px-2 sm:px-2.5 py-1.5 sm:py-1 text-[11px] sm:text-xs font-medium transition-colors cursor-pointer whitespace-nowrap text-center {activeTab === 'rincian'
                    ? 'bg-white text-[#111827] shadow-[0_1px_2px_rgba(28,25,23,0.05)]'
                    : 'text-[#475569] hover:text-[#111827]'}"
            >
                Pos &amp; tujuan
            </button>
            {#if hasDalkot}
                <button
                    type="button"
                    on:click={() => (activeTab = 'dalkot')}
                    class="rounded-md px-2 sm:px-2.5 py-1.5 sm:py-1 text-[11px] sm:text-xs font-medium transition-colors cursor-pointer whitespace-nowrap text-center {activeTab === 'dalkot'
                        ? 'bg-white text-[#111827] shadow-[0_1px_2px_rgba(28,25,23,0.05)]'
                        : 'text-[#475569] hover:text-[#111827]'}"
                >
                    Dalam kota
                </button>
            {/if}
        </div>
    </div>

    <!-- Body -->
    <div class="p-4 sm:p-5 flex-1 flex flex-col justify-between">
        {#if activeTab === 'tren'}
            {#if !monthlyTrend || monthlyTrend.length === 0}
                <div class="py-14 text-center text-xs text-slate-400">Belum ada data tren bulanan</div>
            {:else}
                <div>
                    <div class="relative h-52 pt-3 pb-1 border-b border-slate-200/80">
                        <div class="pointer-events-none absolute inset-x-0 top-3 bottom-1 flex flex-col justify-between">
                            <div class="border-t border-dashed border-slate-200/70 w-full"></div>
                            <div class="border-t border-dashed border-slate-200/70 w-full"></div>
                            <div class="border-t border-dashed border-slate-200/70 w-full"></div>
                        </div>

                        <div class="relative z-10 h-full flex items-end gap-3 px-1">
                            {#each monthlyTrend as m}
                                {@const heightPct = Math.max(Math.round((m.total / maxMonthly) * 100), m.total > 0 ? 8 : 3)}
                                {@const isActive = activeMonth === m}
                                <div
                                    class="flex-1 flex flex-col items-center h-full justify-end group cursor-pointer"
                                    role="presentation"
                                    on:mouseenter={() => (hoveredMonth = m)}
                                    on:mouseleave={() => (hoveredMonth = null)}
                                >
                                    <div class="w-full flex items-end justify-center h-full">
                                        <div
                                            class="w-full max-w-[38px] rounded-t-md transition-colors duration-150 {isActive
                                                ? 'bg-[#FFC83D]'
                                                : 'bg-[#1F3FBF]/20 group-hover:bg-[#1F3FBF]/40'}"
                                            style="height: {heightPct}%"
                                            title="{m.label}: {formatCurrency(m.total)}"
                                        ></div>
                                    </div>
                                </div>
                            {/each}
                        </div>
                    </div>

                    <div class="flex items-center gap-3 mt-2 px-1">
                        {#each monthlyTrend as m}
                            <div
                                class="flex-1 text-center text-xs font-mono font-medium truncate transition-colors {activeMonth === m ? 'text-[#111827]' : 'text-[#64748B]'}"
                                title={m.label}
                            >
                                {m.label.split(' ')[0]}
                            </div>
                        {/each}
                    </div>
                </div>

                {#if activeMonth}
                    <div class="mt-4 pt-4 border-t border-slate-100 grid grid-cols-2 sm:grid-cols-4 gap-2.5 text-xs">
                        <div class="rounded-lg bg-slate-50 px-3 py-2">
                            <span class="block text-[11px] text-slate-500">Uang Harian</span>
                            <span class="mt-0.5 block font-mono font-semibold text-slate-900 tabular-nums">{formatCurrency(activeMonth.harian)}</span>
                        </div>
                        <div class="rounded-lg bg-slate-50 px-3 py-2">
                            <span class="block text-[11px] text-slate-500">Penginapan</span>
                            <span class="mt-0.5 block font-mono font-semibold text-slate-900 tabular-nums">{formatCurrency(activeMonth.hotel)}</span>
                        </div>
                        <div class="rounded-lg bg-slate-50 px-3 py-2">
                            <span class="block text-[11px] text-slate-500">Tiket</span>
                            <span class="mt-0.5 block font-mono font-semibold text-slate-900 tabular-nums">{formatCurrency(activeMonth.tiket)}</span>
                        </div>
                        <div class="rounded-lg bg-slate-50 px-3 py-2">
                            <span class="block text-[11px] text-slate-500">Transport</span>
                            <span class="mt-0.5 block font-mono font-semibold text-slate-900 tabular-nums">{formatCurrency(activeMonth.transport)}</span>
                        </div>
                    </div>
                {/if}
            {/if}

        {:else if activeTab === 'rincian'}
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <!-- Pos Pengeluaran -->
                <div>
                    <h4 class="text-xs font-semibold  text-slate-500 mb-3">Pos Pengeluaran</h4>
                    {#if !breakdown || breakdown.length === 0 || totalSpending === 0}
                        <div class="py-8 text-center text-xs text-slate-400">Belum ada data realisasi biaya</div>
                    {:else}
                        <div class="space-y-3">
                            {#each breakdown as item, idx}
                                <div class="space-y-1">
                                    <div class="flex items-center justify-between text-xs gap-2">
                                        <span class="font-medium text-slate-700 truncate">{item.category}</span>
                                        <span class="font-mono text-slate-900 font-medium tabular-nums shrink-0">
                                            {formatCurrency(item.amount)}
                                            <span class="text-slate-400 ml-1">{item.percent}%</span>
                                        </span>
                                    </div>
                                    <div class="h-1.5 w-full rounded-full bg-slate-100 overflow-hidden">
                                        <div
                                            class="h-full rounded-full transition-[width] duration-300 {idx === 0 ? 'bg-[#FFC83D]' : 'bg-[#1F3FBF]/45'}"
                                            style="width: {Math.max(item.percent, item.amount > 0 ? 4 : 0)}%"
                                        ></div>
                                    </div>
                                </div>
                            {/each}
                        </div>
                    {/if}
                </div>

                <!-- 5 Provinsi Teratas -->
                <div>
                    <h4 class="text-xs font-semibold  text-slate-500 mb-3">Tujuan Serapan Terbesar</h4>
                    {#if !topDestinations || topDestinations.length === 0}
                        <div class="py-8 text-center text-xs text-slate-400">Belum ada data provinsi tujuan</div>
                    {:else}
                        <div class="space-y-3">
                            {#each topDestinations.slice(0, 5) as dest, idx}
                                {@const widthPct = Math.max(Math.round(((dest.total || 0) / maxDestTotal) * 100), 6)}
                                <div class="space-y-1">
                                    <div class="flex items-center justify-between text-xs gap-2">
                                        <div class="flex items-center gap-2 min-w-0">
                                            <span class="font-mono text-[11px] text-slate-400 w-4 shrink-0 tabular-nums">{idx + 1}.</span>
                                            <span class="font-medium text-slate-800 truncate">{dest.province}</span>
                                        </div>
                                        <span class="font-mono text-slate-900 font-medium tabular-nums shrink-0">
                                            {formatCurrency(dest.total)}
                                        </span>
                                    </div>
                                    <div class="h-1.5 w-full rounded-full bg-slate-100 overflow-hidden">
                                        <div
                                            class="h-full rounded-full transition-[width] duration-300 {idx === 0 ? 'bg-[#FFC83D]' : 'bg-[#1F3FBF]/45'}"
                                            style="width: {widthPct}%"
                                        ></div>
                                    </div>
                                </div>
                            {/each}
                        </div>
                    {/if}
                </div>
            </div>

        {:else}
            {#if dalkotMonthly.length === 0}
                <div class="py-14 text-center text-xs text-slate-400">Belum ada data tren bulanan Dalkot</div>
            {:else}
                <div>
                    <div class="flex items-center justify-end gap-3 text-xs font-medium text-slate-600 mb-2">
                        <span class="inline-flex items-center gap-1.5">
                            <span class="h-2 w-2 rounded-xs bg-[#1F3FBF]"></span>
                            SPJ
                        </span>
                        <span class="inline-flex items-center gap-1.5">
                            <span class="h-2 w-2 rounded-xs bg-slate-300"></span>
                            Riil
                        </span>
                    </div>
                    <div class="relative h-48 pt-3 pb-1 border-b border-slate-200/80">
                        <div class="pointer-events-none absolute inset-x-0 top-3 bottom-1 flex flex-col justify-between">
                            <div class="border-t border-dashed border-slate-200/70 w-full"></div>
                            <div class="border-t border-dashed border-slate-200/70 w-full"></div>
                            <div class="border-t border-dashed border-slate-200/70 w-full"></div>
                        </div>

                        <div class="relative z-10 h-full flex items-end justify-around gap-3 px-2">
                            {#each dalkotMonthly as m}
                                {@const spjH = Math.max(Math.round((m.spj / maxDalkotVal) * 100), m.spj > 0 ? 10 : 3)}
                                {@const riilH = Math.max(Math.round((m.riil / maxDalkotVal) * 100), m.riil > 0 ? 10 : 3)}
                                {@const isActive = activeDalkotMonth === m}
                                <div
                                    class="flex-1 max-w-[96px] flex items-end justify-center gap-1.5 h-full cursor-pointer group"
                                    role="presentation"
                                    on:mouseenter={() => (hoveredDalkot = m)}
                                    on:mouseleave={() => (hoveredDalkot = null)}
                                >
                                    <div
                                        class="w-6 sm:w-7 rounded-t-md transition-colors duration-150 {isActive ? 'bg-[#1F3FBF]' : 'bg-[#1F3FBF]/55 group-hover:bg-[#1F3FBF]'}"
                                        style="height: {spjH}%"
                                        title="SPJ {m.label}: {formatCurrency(m.spj)}"
                                    ></div>
                                    <div
                                        class="w-6 sm:w-7 rounded-t-md transition-colors duration-150 {isActive ? 'bg-slate-400' : 'bg-slate-200 group-hover:bg-slate-300'}"
                                        style="height: {riilH}%"
                                        title="Riil {m.label}: {formatCurrency(m.riil)}"
                                    ></div>
                                </div>
                            {/each}
                        </div>
                    </div>

                    <div class="flex items-center justify-around gap-3 px-2 mt-2">
                        {#each dalkotMonthly as m}
                            <div class="flex-1 max-w-[96px] text-center text-xs font-mono font-medium truncate {activeDalkotMonth === m ? 'text-[#111827]' : 'text-slate-400'}">
                                {m.label}
                            </div>
                        {/each}
                    </div>
                </div>

                {#if activeDalkotMonth}
                    <div class="mt-4 pt-4 border-t border-slate-100 grid grid-cols-3 gap-2.5 text-xs">
                        <div class="rounded-lg bg-slate-50 px-3 py-2">
                            <span class="block text-[11px] text-slate-500">Total SPJ</span>
                            <span class="mt-0.5 block font-mono font-semibold text-slate-900 tabular-nums">{formatCurrency(activeDalkotMonth.spj)}</span>
                        </div>
                        <div class="rounded-lg bg-slate-50 px-3 py-2">
                            <span class="block text-[11px] text-slate-500">Total Riil</span>
                            <span class="mt-0.5 block font-mono font-semibold text-slate-900 tabular-nums">{formatCurrency(activeDalkotMonth.riil)}</span>
                        </div>
                        <div class="rounded-lg bg-slate-50 px-3 py-2">
                            <span class="block text-[11px] text-slate-500">Selisih</span>
                            <span class="mt-0.5 block font-mono font-semibold text-slate-900 tabular-nums">{formatCurrency(Math.abs(activeDalkotMonth.spj - activeDalkotMonth.riil))}</span>
                        </div>
                    </div>
                {/if}
            {/if}
        {/if}
    </div>
</div>
