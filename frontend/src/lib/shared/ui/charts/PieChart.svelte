<script>
    export let data = []; // { label: string, value: number, color: string }
    export let title = '';
    export let subtitle = 'Distribusi berdasarkan status terkini';
    export let embedded = false;
    /** 'horizontal' (legend di kanan) | 'vertical' (legend di bawah chart) */
    export let layout = 'horizontal';

    let total = 0;
    $: total = data.reduce((acc, d) => acc + d.value, 0);

    let hoveredIndex = null;
    $: if (data) {
        hoveredIndex = null;
    }

    let slices = [];
    $: {
        let currentAngle = 0;
        slices = data.map((d, idx) => {
            const angle = total > 0 ? (d.value / total) * 360 : 0;
            const startAngle = currentAngle;
            currentAngle += angle;
            return { ...d, idx, startAngle, endAngle: currentAngle };
        });
    }

    $: activeSlice = hoveredIndex !== null ? slices[hoveredIndex] : null;
    $: centerValue = activeSlice ? activeSlice.value : total;
    $: centerLabel = activeSlice
        ? `${Math.round((activeSlice.value / Math.max(total, 1)) * 100)}%`
        : 'Total';

    function getCoordinatesForPercent(percent) {
        const x = Math.cos(2 * Math.PI * percent);
        const y = Math.sin(2 * Math.PI * percent);
        return [x, y];
    }

    function getPath(slice) {
        const start = getCoordinatesForPercent(slice.startAngle / 360);
        const end = getCoordinatesForPercent(slice.endAngle / 360);
        const largeArcFlag = slice.endAngle - slice.startAngle > 180 ? 1 : 0;
        return `M 0 0 L ${start[0]} ${start[1]} A 1 1 0 ${largeArcFlag} 1 ${end[0]} ${end[1]} Z`;
    }
</script>

<div class={embedded ? "flex flex-col h-full" : "bg-white p-5 rounded-xl border border-[#e6e3dc] shadow-[0_1px_2px_rgba(28,25,23,0.04)] flex flex-col h-full"}>
    {#if title}
        <div class="flex items-center justify-between {embedded ? 'mb-4' : 'mb-5'}">
            <div>
                <h3 class="{embedded ? 'text-sm' : 'text-[15px]'} font-semibold text-slate-900">{title}</h3>
                {#if subtitle}
                    <p class="text-xs text-slate-500 mt-0.5">{subtitle}</p>
                {/if}
            </div>
            {#if total > 0}
                <span class="text-xs font-mono font-medium text-slate-500 tabular-nums">
                    {total} data
                </span>
            {/if}
        </div>
    {/if}

    <div class="flex-1 flex flex-col {layout === 'vertical' ? 'items-center justify-center gap-5' : 'sm:flex-row items-center justify-center gap-6'}">
        {#if total > 0}
            <div class="relative {layout === 'vertical' ? 'w-40 h-40 sm:w-44 sm:h-44' : 'w-36 h-36 sm:w-40 sm:h-40'} shrink-0">
                <svg viewBox="-1.04 -1.04 2.08 2.08" class="w-full h-full transform -rotate-90 overflow-visible">
                    {#each slices as slice}
                        {@const isHovered = hoveredIndex === slice.idx}
                        {@const isDimmed = hoveredIndex !== null && !isHovered}
                        {#if slice.endAngle - slice.startAngle >= 359.99}
                            <circle
                                cx="0"
                                cy="0"
                                r="1"
                                fill={slice.color}
                                class="transition-opacity duration-150 cursor-pointer"
                                style="opacity: {isDimmed ? 0.35 : 1};"
                                role="presentation"
                                on:mouseenter={() => (hoveredIndex = slice.idx)}
                                on:mouseleave={() => (hoveredIndex = null)}
                            >
                                <title>{slice.label}: {slice.value} (100%)</title>
                            </circle>
                        {:else if slice.value > 0}
                            <path
                                d={getPath(slice)}
                                fill={slice.color}
                                stroke="white"
                                stroke-width="0.03"
                                class="transition-opacity duration-150 cursor-pointer"
                                style="opacity: {isDimmed ? 0.35 : 1};"
                                role="presentation"
                                on:mouseenter={() => (hoveredIndex = slice.idx)}
                                on:mouseleave={() => (hoveredIndex = null)}
                            >
                                <title>{slice.label}: {slice.value} ({Math.round((slice.value / total) * 100)}%)</title>
                            </path>
                        {/if}
                    {/each}
                    <!-- Smooth Inner Donut Hole -->
                    <circle cx="0" cy="0" r="0.7" fill="white" />
                </svg>

                <!-- Dynamic Center KPI -->
                <div class="absolute inset-0 flex flex-col items-center justify-center pointer-events-none px-4 text-center">
                    <span class="font-mono text-2xl font-semibold text-slate-900 tabular-nums leading-none">
                        {centerValue}
                    </span>
                    <span
                        class="text-[11px] font-medium mt-1 truncate max-w-[88px]"
                        style="color: {activeSlice ? activeSlice.color : '#64748b'}"
                    >
                        {activeSlice ? activeSlice.label : centerLabel}
                    </span>
                    {#if activeSlice}
                        <span class="text-[11px] font-mono font-medium text-slate-500 mt-0.5 tabular-nums">{centerLabel}</span>
                    {/if}
                </div>
            </div>

            <!-- Interactive Breakdown Legend -->
            <div class="{layout === 'vertical' ? 'w-full space-y-1.5 pt-3 border-t border-slate-100' : 'w-full sm:flex-1 space-y-2 min-w-0'}">
                {#each slices as item}
                    {@const pct = total > 0 ? Math.round((item.value / total) * 100) : 0}
                    {@const isHovered = hoveredIndex === item.idx}
                    <div
                        class="group/row rounded-lg px-2.5 py-2 transition-colors duration-150 cursor-pointer {isHovered
                            ? 'bg-slate-50'
                            : 'hover:bg-slate-50/70'}"
                        role="presentation"
                        on:mouseenter={() => (hoveredIndex = item.idx)}
                        on:mouseleave={() => (hoveredIndex = null)}
                    >
                        <div class="flex items-center justify-between gap-3 mb-1.5">
                            <div class="flex items-center gap-2 min-w-0">
                                <span
                                    class="w-2 h-2 rounded-full shrink-0"
                                    style="background-color: {item.color}"
                                ></span>
                                <span class="text-xs font-medium text-slate-700 truncate">{item.label}</span>
                            </div>
                            <div class="flex items-center gap-2 shrink-0 font-mono text-xs tabular-nums">
                                <span class="font-semibold text-slate-900">{item.value}</span>
                                <span class="text-slate-400 w-8 text-right">{pct}%</span>
                            </div>
                        </div>
                        <div class="h-1.5 w-full rounded-full bg-slate-100 overflow-hidden">
                            <div
                                class="h-full rounded-full transition-[width,opacity] duration-200"
                                style="width: {Math.max(pct, 3)}%; background-color: {item.color}; opacity: {isHovered ? 1 : 0.85};"
                            ></div>
                        </div>
                    </div>
                {/each}
            </div>
        {:else}
            <div class="text-slate-400 text-xs py-12 text-center">Belum ada data untuk ditampilkan</div>
        {/if}
    </div>
</div>
