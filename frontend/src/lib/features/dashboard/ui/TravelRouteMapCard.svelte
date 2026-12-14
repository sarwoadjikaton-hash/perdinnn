<script>
    import { fade, scale } from 'svelte/transition';
    import {
        JAKARTA_ORIGIN,
        resolveGeoCoordinate,
        projectIndonesiaPercent,
        projectWorldPercent
    } from '$lib/features/dashboard/geo-coords';
    import { formatLocations, getStatusBadge } from '$lib/shared/utils/utils';

    /** @type {Array<any>} */
    export let luarKotaGroups = [];
    /** @type {Array<any>} */
    export let luarNegeriGroups = [];
    /** @type {Array<any>} */
    export let dalkotRows = [];
    export let isAdmin = false;

    let kindFilter = 'all'; // 'all' | 'luar_kota' | 'dalkot' | 'luar_negeri'
    let searchQuery = '';

    // Clicked pinpoint state (popup anchored directly above clicked pin)
    let selectedPinKey = '';
    let selectedTripIndex = 0;

    // Lightweight GPU zoom + pan on the static image
    let zoom = 1;
    let panX = 0;
    let panY = 0;
    let isDragging = false;
    let dragStartX = 0;
    let dragStartY = 0;
    let dragOriginPanX = 0;
    let dragOriginPanY = 0;
    /** @type {HTMLDivElement | null} */
    let viewportEl = null;

    const indoOrigin = projectIndonesiaPercent(JAKARTA_ORIGIN[0], JAKARTA_ORIGIN[1]);
    const worldOrigin = projectWorldPercent(JAKARTA_ORIGIN[0], JAKARTA_ORIGIN[1]);
    $: mapScope = (() => {
        if (kindFilter === 'luar_negeri') return 'world';
        if (kindFilter === 'luar_kota' || kindFilter === 'dalkot') return 'indonesia';
        if (
            searchQuery.trim() &&
            filteredTrips.length > 0 &&
            filteredTrips.every((t) => t.kind === 'luar_negeri')
        ) {
            return 'world';
        }
        return 'indonesia';
    })();
    $: originPt = mapScope === 'world' ? worldOrigin : indoOrigin;
    $: mapImageSrc = mapScope === 'world' ? '/map-world.jpg' : '/map-indonesia.jpg';
    $: svgW = 1600;
    $: svgH = mapScope === 'world' ? 860 : 700;

    /** @param {any} rec */
    function extractTravelSuratTugas(rec) {
        const nums = new Set();
        const pushNum = (v) => {
            const s = String(v || '').trim();
            if (s) nums.add(s);
        };
        pushNum(rec?.suratTugasNumber);
        if (Array.isArray(rec?.suratTugasGroups)) {
            for (const g of rec.suratTugasGroups) pushNum(g?.suratTugasNumber);
        }
        if (Array.isArray(rec?.employeesList)) {
            for (const emp of rec.employeesList) {
                pushNum(emp?.suratTugasNumber);
                if (Array.isArray(emp?.suratTugasGroups)) {
                    for (const g of emp.suratTugasGroups) pushNum(g?.suratTugasNumber);
                }
            }
        }
        return [...nums];
    }

    /** @param {any} row */
    function extractDalkotSuratTugas(row) {
        const nums = new Set();
        const pushNum = (v) => {
            const s = String(v || '').trim();
            if (s) nums.add(s);
        };
        pushNum(row?.assignmentLetterNumber);
        if (Array.isArray(row?.assignmentLetters)) {
            for (const l of row.assignmentLetters) pushNum(l?.number);
        }
        return [...nums];
    }

    function formatShortDate(d) {
        if (!d) return '-';
        try {
            return new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric' }).format(new Date(d));
        } catch {
            return String(d);
        }
    }

    // Normalize all trips (Luar Kota, Luar Negeri, Dalam Kota)
    $: allTrips = (() => {
        const list = [];

        for (const item of luarKotaGroups || []) {
            const firstLoc = Array.isArray(item.locations) && item.locations.length > 0 ? item.locations[0] : null;
            const locLabel = formatLocations(item);
            const [lat, lon] = resolveGeoCoordinate(
                firstLoc?.location || item.location || '',
                firstLoc?.province || item.province || '',
                'luar_kota'
            );
            const stNumbers = extractTravelSuratTugas(item);
            const badge = getStatusBadge(item);
            list.push({
                id: `lk-${item.spd || item.id}`,
                kind: 'luar_kota',
                kindLabel: 'Luar Kota',
                spjCode: item.spd || '-',
                suratTugasDisplay: stNumbers.length > 0 ? stNumbers.join(' · ') : 'Belum ada No. ST',
                destination: locLabel || item.province || '-',
                shortDestination: firstLoc?.location || item.location || item.province || '-',
                purpose: item.purpose || item.agenda || '-',
                stakeholder: item.stakeholder || 'Tanpa pimpinan',
                dateText:
                    item.endDate && formatShortDate(item.endDate) !== formatShortDate(item.startDate)
                        ? `${formatShortDate(item.startDate)} – ${formatShortDate(item.endDate)}`
                        : formatShortDate(item.startDate),
                statusLabel: badge.label,
                statusTone:
                    item.paymentStatus === 'Paid'
                        ? 'emerald'
                        : item.status === 'Approved'
                          ? 'blue'
                          : item.status === 'Rejected'
                            ? 'red'
                            : 'amber',
                lat,
                lon,
                href: isAdmin
                    ? `/dashboard/admin/perdin?type=luar_kota&search=${encodeURIComponent(item.spd || '')}`
                    : `/dashboard/laporan/${encodeURIComponent(item.spd || '')}`,
                sortTs: new Date(item.startDate || item.createdAt || 0).getTime()
            });
        }

        for (const item of luarNegeriGroups || []) {
            const firstLoc = Array.isArray(item.locations) && item.locations.length > 0 ? item.locations[0] : null;
            const locLabel = formatLocations(item);
            const [lat, lon] = resolveGeoCoordinate(
                firstLoc?.location || item.location || '',
                firstLoc?.province || item.province || '',
                'luar_negeri'
            );
            const stNumbers = extractTravelSuratTugas(item);
            const badge = getStatusBadge(item);
            list.push({
                id: `ln-${item.spd || item.id}`,
                kind: 'luar_negeri',
                kindLabel: 'Luar Negeri',
                spjCode: item.spd || '-',
                suratTugasDisplay: stNumbers.length > 0 ? stNumbers.join(' · ') : 'Belum ada No. ST',
                destination: locLabel || item.province || '-',
                shortDestination: firstLoc?.province || item.province || item.location || '-',
                purpose: item.purpose || item.agenda || '-',
                stakeholder: item.stakeholder || 'Tanpa pimpinan',
                dateText:
                    item.endDate && formatShortDate(item.endDate) !== formatShortDate(item.startDate)
                        ? `${formatShortDate(item.startDate)} – ${formatShortDate(item.endDate)}`
                        : formatShortDate(item.startDate),
                statusLabel: badge.label,
                statusTone:
                    item.paymentStatus === 'Paid'
                        ? 'emerald'
                        : item.status === 'Approved'
                          ? 'blue'
                          : item.status === 'Rejected'
                            ? 'red'
                            : 'amber',
                lat,
                lon,
                href: isAdmin
                    ? `/dashboard/admin/perdin?type=luar_negeri&search=${encodeURIComponent(item.spd || '')}`
                    : `/dashboard/laporan/${encodeURIComponent(item.spd || '')}`,
                sortTs: new Date(item.startDate || item.createdAt || 0).getTime()
            });
        }

        for (const row of dalkotRows || []) {
            const [lat, lon] = resolveGeoCoordinate(row.location || 'Jakarta', 'DKI Jakarta', 'dalkot');
            const stNumbers = extractDalkotSuratTugas(row);
            const statusLabel =
                row.status === 'Pending'
                    ? 'Menunggu'
                    : row.status === 'Sukses' && row.paymentStatus === 'Paid'
                      ? 'Lunas'
                      : row.status === 'Sukses'
                        ? 'Disetujui'
                        : row.status === 'Ditolak'
                          ? 'Ditolak'
                          : row.status || 'Draf';
            list.push({
                id: `dk-${row.id}`,
                kind: 'dalkot',
                kindLabel: 'Dalam Kota',
                spjCode: row.businessId || '-',
                suratTugasDisplay: stNumbers.length > 0 ? stNumbers.join(' · ') : 'Belum ada No. ST',
                destination: row.location || 'DKI Jakarta',
                shortDestination: row.location || 'DKI Jakarta',
                purpose: row.activityName || '-',
                stakeholder: row.accompaniedOfficial || 'Tanpa pimpinan',
                dateText: formatShortDate(row.serviceDate),
                statusLabel,
                statusTone:
                    row.status === 'Sukses'
                        ? 'emerald'
                        : row.status === 'Ditolak'
                          ? 'red'
                          : row.status === 'Pending'
                            ? 'amber'
                            : 'slate',
                lat,
                lon,
                href: isAdmin
                    ? `/dashboard/admin/perdin?type=dalkot&search=${encodeURIComponent(row.businessId || '')}`
                    : `/dashboard/dalkot/laporan/${encodeURIComponent(row.id)}`,
                sortTs: new Date(row.serviceDate || row.createdAt || 0).getTime()
            });
        }

        return list.sort((a, b) => b.sortTs - a.sortTs);
    })();

    $: filteredTrips = allTrips.filter((t) => {
        if (kindFilter !== 'all' && t.kind !== kindFilter) return false;
        const q = searchQuery.trim().toLowerCase();
        if (!q) return true;
        return (
            t.spjCode.toLowerCase().includes(q) ||
            t.suratTugasDisplay.toLowerCase().includes(q) ||
            t.destination.toLowerCase().includes(q) ||
            t.purpose.toLowerCase().includes(q) ||
            t.stakeholder.toLowerCase().includes(q)
        );
    });

    // Cluster nearby trips cleanly on exact Mercator percentages
    $: pinClusters = (() => {
        const scoped = filteredTrips.filter((t) =>
            mapScope === 'world' ? t.kind === 'luar_negeri' : t.kind !== 'luar_negeri'
        );
        const groups = new Map();
        const ox = (originPt.xPct / 100) * svgW;
        const oy = (originPt.yPct / 100) * svgH;

        for (const trip of scoped) {
            const pt =
                mapScope === 'world'
                    ? projectWorldPercent(trip.lat, trip.lon)
                    : projectIndonesiaPercent(trip.lat, trip.lon);
            const key = `${Math.round(trip.lat * 4)}_${Math.round(trip.lon * 4)}`;
            if (!groups.has(key)) {
                const dx = (pt.xPct / 100) * svgW;
                const dy = (pt.yPct / 100) * svgH;
                const dist = Math.hypot(dx - ox, dy - oy);
                const mx = (ox + dx) / 2;
                const my = (oy + dy) / 2 - Math.min(180, Math.max(36, dist * 0.24));
                groups.set(key, {
                    key,
                    xPct: pt.xPct,
                    yPct: pt.yPct,
                    label: trip.shortDestination,
                    arcPath:
                        dist > 18
                            ? `M ${ox.toFixed(1)} ${oy.toFixed(1)} Q ${mx.toFixed(1)} ${my.toFixed(1)} ${dx.toFixed(1)} ${dy.toFixed(1)}`
                            : '',
                    trips: [trip]
                });
            } else {
                groups.get(key).trips.push(trip);
            }
        }
        return [...groups.values()];
    })();

    // Auto-select pin if search narrows to 1 pinpoint
    $: if (searchQuery.trim() && pinClusters.length === 1) {
        selectedPinKey = pinClusters[0].key;
        selectedTripIndex = 0;
    }

    $: activeCluster = pinClusters.find((c) => c.key === selectedPinKey) || null;
    $: if (!activeCluster) {
        selectedTripIndex = 0;
    } else if (selectedTripIndex >= activeCluster.trips.length) {
        selectedTripIndex = 0;
    }
    $: activeTrip = activeCluster ? activeCluster.trips[selectedTripIndex] || activeCluster.trips[0] : null;

    // Smart popup placement directly above the clicked pinpoint (flips cleanly near top/left/right edges)
    $: popupBelow = activeCluster ? activeCluster.yPct < 36 : false;
    $: popupAlign = activeCluster
        ? activeCluster.xPct < 24
            ? 'left'
            : activeCluster.xPct > 76
              ? 'right'
              : 'center'
        : 'center';

    function togglePin(cluster) {
        if (selectedPinKey === cluster.key) {
            selectedPinKey = '';
            return;
        }
        selectedPinKey = cluster.key;
        selectedTripIndex = 0;
    }

    function closePin() {
        selectedPinKey = '';
        selectedTripIndex = 0;
    }

    function resetZoom() {
        zoom = 1;
        panX = 0;
        panY = 0;
    }

    function zoomIn() {
        zoom = Math.min(2.4, Number((zoom + 0.4).toFixed(1)));
    }

    function zoomOut() {
        const next = Math.max(1, Number((zoom - 0.4).toFixed(1)));
        zoom = next;
        if (next === 1) {
            panX = 0;
            panY = 0;
        } else {
            clampPan();
        }
    }

    function clampPan() {
        if (!viewportEl) return;
        const maxX = (viewportEl.clientWidth * (zoom - 1)) / 2;
        const maxY = (viewportEl.clientHeight * (zoom - 1)) / 2;
        panX = Math.max(-maxX, Math.min(maxX, panX));
        panY = Math.max(-maxY, Math.min(maxY, panY));
    }

    /** @param {PointerEvent} e */
    function onPointerDown(e) {
        if (zoom <= 1) return;
        if (e.target instanceof Element && e.target.closest('[data-pin-interactive]')) return;
        isDragging = true;
        dragStartX = e.clientX;
        dragStartY = e.clientY;
        dragOriginPanX = panX;
        dragOriginPanY = panY;
    }

    /** @param {PointerEvent} e */
    function onPointerMove(e) {
        if (!isDragging) return;
        panX = dragOriginPanX + (e.clientX - dragStartX);
        panY = dragOriginPanY + (e.clientY - dragStartY);
        clampPan();
    }

    function onPointerUp() {
        isDragging = false;
    }
</script>

<svelte:window on:pointermove={onPointerMove} on:pointerup={onPointerUp} />

<section class="rounded-xl border border-[#DDE1EA] bg-white shadow-[0_1px_2px_rgba(28,25,23,0.04)] overflow-hidden">
    <!-- Header -->
    <div class="flex flex-col gap-3 border-b border-[#EAEDF2] px-4 sm:px-5 py-4">
        <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
                <h3 class="text-[15px] font-semibold text-[#111827]">
                    {isAdmin ? 'Peta Riwayat Perjalanan Dinas' : 'Peta Riwayat Perjalanan Saya'}
                </h3>
                <span class="rounded-full bg-[#EDF1FF] px-2 py-0.5 font-mono text-[11px] font-semibold text-[#1F3FBF] tabular-nums">
                    {filteredTrips.length} perjalanan
                </span>
            </div>
            <p class="mt-0.5 text-xs text-[#64748B]">
                Ketuk titik lokasi di peta untuk melihat detail Surat Tugas dan ID SPJ
            </p>
        </div>

        <!-- Search by No. Surat Tugas / ID SPJ + Kind Filter Chips -->
        <div class="flex flex-col sm:flex-row sm:items-center gap-2">
            <div class="relative flex-1">
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-[#64748B]"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.6"
                >
                    <path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
                </svg>
                <input
                    type="text"
                    bind:value={searchQuery}
                    placeholder="Cari No. Surat Tugas, ID SPJ, atau kota tujuan"
                    class="h-9 w-full rounded-lg border border-[#DDE1EA] bg-[#F4F5F7]/70 pl-9 pr-8 text-xs text-[#111827] placeholder:text-[#64748B] focus:bg-white focus:border-[#1F3FBF] focus:outline-none transition-colors"
                />
                {#if searchQuery}
                    <button
                        type="button"
                        aria-label="Hapus pencarian"
                        on:click={() => (searchQuery = '')}
                        class="absolute right-2 top-1/2 -translate-y-1/2 rounded p-1 text-[#64748B] hover:text-[#111827] cursor-pointer"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                    </button>
                {/if}
            </div>

            <div class="flex flex-wrap items-center gap-1.5">
                {#each [
                    { id: 'all', label: 'Semua' },
                    { id: 'luar_kota', label: 'Luar Kota' },
                    { id: 'dalkot', label: 'Dalam Kota' },
                    { id: 'luar_negeri', label: 'Luar Negeri' }
                ] as tab}
                    <button
                        type="button"
                        on:click={() => {
                            kindFilter = tab.id;
                            closePin();
                            resetZoom();
                        }}
                        class="rounded-lg border px-2.5 py-1.5 text-xs font-medium transition-colors cursor-pointer {kindFilter === tab.id
                            ? 'border-[#1F3FBF] bg-[#1F3FBF] text-white'
                            : 'border-[#DDE1EA] bg-white text-[#475569] hover:bg-[#F4F5F7]'}"
                    >
                        {tab.label}
                    </button>
                {/each}
            </div>
        </div>
    </div>

    <!-- Lightweight Static High-Res Map Image + Exact Mercator Route & Pin Overlay -->
    <!-- svelte-ignore a11y-click-events-have-key-events -->
    <!-- svelte-ignore a11y-no-static-element-interactions -->
    <div
        bind:this={viewportEl}
        on:pointerdown={onPointerDown}
        on:click={() => closePin()}
        class="relative w-full overflow-hidden bg-[#CFE5FA] select-none {zoom > 1
            ? isDragging
                ? 'cursor-grabbing'
                : 'cursor-grab'
            : ''}"
    >
        <!-- Top-Right Zoom Controls -->
        <div
            data-pin-interactive="true"
            on:click|stopPropagation
            class="absolute right-3 top-3 z-30 flex flex-col gap-1 rounded-lg border border-[#DDE1EA] bg-white/95 p-1 shadow-xs"
        >
            <button
                type="button"
                aria-label="Perbesar peta"
                on:click={zoomIn}
                class="flex h-7 w-7 items-center justify-center rounded-md text-[#111827] hover:bg-[#F4F5F7] transition-colors cursor-pointer text-sm font-semibold"
            >
                +
            </button>
            <button
                type="button"
                aria-label="Perkecil peta"
                on:click={zoomOut}
                class="flex h-7 w-7 items-center justify-center rounded-md text-[#111827] hover:bg-[#F4F5F7] transition-colors cursor-pointer text-sm font-semibold"
            >
                −
            </button>
            {#if zoom > 1}
                <button
                    type="button"
                    aria-label="Reset zoom"
                    on:click={resetZoom}
                    class="flex h-7 w-7 items-center justify-center rounded-md font-mono text-[10px] font-semibold text-[#1F3FBF] hover:bg-[#EDF1FF] transition-colors cursor-pointer"
                >
                    1×
                </button>
            {/if}
        </div>

        <!-- Bottom-Left Quiet Legend -->
        <div class="pointer-events-none absolute bottom-3 left-3 z-20 hidden sm:flex items-center gap-3 rounded-lg border border-[#DDE1EA]/90 bg-white/92 px-3 py-1.5 text-[11px] text-[#475569] shadow-xs">
            <span class="inline-flex items-center gap-1.5 font-medium text-[#111827]">
                <span class="h-2.5 w-2.5 rounded-full bg-[#1F3FBF] ring-2 ring-[#1F3FBF]/20"></span>
                Jakarta (Kemnaker RI)
            </span>
            <span class="inline-flex items-center gap-1.5">
                <span class="h-2.5 w-2.5 rounded-full bg-[#FFC83D] ring-1 ring-[#1F3FBF]"></span>
                Titik tujuan (klik untuk detail)
            </span>
        </div>

        <!-- Transformable Map Stage (exact aspect ratio of static image -> 100% pin accuracy on all screens) -->
        <div
            class="relative w-full origin-center {isDragging ? '' : 'transition-transform duration-200 ease-out'} {mapScope === 'world'
                ? 'aspect-[1600/860]'
                : 'aspect-[1600/700]'}"
            style="transform: translate3d({panX}px, {panY}px, 0) scale({zoom});"
        >
            <!-- Static Real Geographic Map Image (Local Asset, 0 External Requests, Instant Load) -->
            <img
                src={mapImageSrc}
                alt={mapScope === 'world' ? 'Peta Dunia' : 'Peta Indonesia'}
                draggable="false"
                loading="lazy"
                class="block h-full w-full object-cover pointer-events-none"
            />

            <!-- Flight Route Arcs SVG Layer (Aligned 1:1 with Static Image Coordinates) -->
            <svg
                viewBox={`0 0 ${svgW} ${svgH}`}
                preserveAspectRatio="none"
                class="pointer-events-none absolute inset-0 h-full w-full"
            >
                <!-- Inactive Route Arcs -->
                {#each pinClusters as cluster (cluster.key)}
                    {#if cluster.arcPath && (!activeCluster || activeCluster.key !== cluster.key)}
                        <path
                            d={cluster.arcPath}
                            fill="none"
                            stroke="#1F3FBF"
                            stroke-opacity={activeCluster ? '0.24' : '0.52'}
                            stroke-width="2.4"
                            stroke-dasharray="7 8"
                            stroke-linecap="round"
                        />
                    {/if}
                {/each}

                <!-- Active Highlighted Route Arc -->
                {#each pinClusters as cluster (cluster.key)}
                    {#if cluster.arcPath && activeCluster && activeCluster.key === cluster.key}
                        <path
                            d={cluster.arcPath}
                            fill="none"
                            stroke="#1F3FBF"
                            stroke-opacity="0.34"
                            stroke-width="7.5"
                            stroke-linecap="round"
                        />
                        <path
                            d={cluster.arcPath}
                            fill="none"
                            stroke="#FFC83D"
                            stroke-width="4"
                            stroke-linecap="round"
                        />
                    {/if}
                {/each}
            </svg>

            <!-- Jakarta Origin Hub Marker -->
            <div
                class="pointer-events-none absolute z-10 -translate-x-1/2 -translate-y-1/2"
                style="left: {originPt.xPct}%; top: {originPt.yPct}%;"
            >
                <span class="flex h-5 w-5 items-center justify-center rounded-full bg-[#1F3FBF]/20">
                    <span class="h-2.5 w-2.5 rounded-full border-2 border-white bg-[#1F3FBF] shadow-xs"></span>
                </span>
            </div>

            <!-- Interactive Pinpoint Markers -->
            {#each pinClusters as cluster (cluster.key)}
                {@const isSel = activeCluster && activeCluster.key === cluster.key}
                {@const count = cluster.trips.length}
                <div
                    data-pin-interactive="true"
                    class="absolute -translate-x-1/2 -translate-y-full {isSel ? 'z-30' : 'z-20'}"
                    style="left: {cluster.xPct}%; top: {cluster.yPct}%;"
                >
                    <button
                        type="button"
                        on:click|stopPropagation={() => togglePin(cluster)}
                        title={`${cluster.label} (${count} perjalanan)`}
                        aria-label={`${cluster.label} (${count} perjalanan)`}
                        class="group relative flex items-center justify-center rounded-full shadow-[0_4px_12px_rgba(15,23,42,0.28)] transition-transform duration-150 hover:scale-110 active:scale-95 cursor-pointer {count > 1
                            ? isSel
                                ? 'h-8 w-8 border-2 border-[#1F3FBF] bg-[#FFC83D] text-[#111827]'
                                : 'h-7 w-7 border-2 border-white bg-[#1F3FBF] text-white'
                            : isSel
                              ? 'h-7 w-7 border-2 border-[#1F3FBF] bg-[#FFC83D]'
                              : 'h-6 w-6 border-2 border-[#1F3FBF] bg-[#FFC83D]'}"
                    >
                        {#if count > 1}
                            <span class="font-mono text-[11px] font-bold tabular-nums leading-none">{count}</span>
                        {:else}
                            <span class="h-1.5 w-1.5 rounded-full bg-[#1F3FBF]"></span>
                        {/if}
                        <!-- Pin Teardrop Pointer Tip -->
                        <span
                            class="pointer-events-none absolute left-1/2 -bottom-[6px] h-0 w-0 -translate-x-1/2 border-l-[4.5px] border-r-[4.5px] border-t-[6px] border-l-transparent border-r-transparent border-t-[#1F3FBF]"
                        ></span>
                    </button>

                    <!-- Desktop Anchored Detail Popover Directly ABOVE the Clicked Pinpoint -->
                    {#if isSel && activeTrip}
                        <div
                            on:click|stopPropagation
                            transition:scale={{ start: 0.94, duration: 150 }}
                            class="hidden sm:block absolute z-40 w-[288px] rounded-2xl border border-[#DDE1EA] bg-white p-3.5 shadow-[0_18px_42px_rgba(15,23,42,0.22)] {popupBelow
                                ? 'top-full mt-3'
                                : 'bottom-full mb-3'} {popupAlign === 'left'
                                ? 'left-0 -translate-x-3'
                                : popupAlign === 'right'
                                  ? 'right-0 translate-x-3'
                                  : 'left-1/2 -translate-x-1/2'}"
                            style="transform-origin: bottom center; {zoom > 1 ? `zoom: ${(1 / zoom).toFixed(3)};` : ''}"
                        >
                            <!-- Pointer Triangle Anchored to Pin -->
                            <span
                                class="pointer-events-none absolute h-2.5 w-2.5 rotate-45 border-[#DDE1EA] bg-white {popupBelow
                                    ? '-top-[5.5px] border-l border-t'
                                    : '-bottom-[5.5px] border-r border-b'} {popupAlign === 'left'
                                    ? 'left-5'
                                    : popupAlign === 'right'
                                      ? 'right-5'
                                      : 'left-1/2 -translate-x-1/2'}"
                            ></span>

                            <div class="relative">
                                <div class="flex items-start justify-between gap-2">
                                    <div class="flex flex-wrap items-center gap-1.5 min-w-0">
                                        <span class="rounded bg-[#EDF1FF] px-2 py-0.5 font-mono text-[11px] font-semibold text-[#1F3FBF] tabular-nums">
                                            {activeTrip.spjCode}
                                        </span>
                                        <span class="rounded bg-[#F4F5F7] border border-[#DDE1EA] px-1.5 py-0.5 text-[10px] font-medium text-[#475569]">
                                            {activeTrip.kindLabel}
                                        </span>
                                        <span class="inline-flex items-center gap-1 text-[11px] font-medium {activeTrip.statusTone === 'emerald'
                                            ? 'text-emerald-700'
                                            : activeTrip.statusTone === 'blue'
                                              ? 'text-[#1F3FBF]'
                                              : activeTrip.statusTone === 'red'
                                                ? 'text-red-600'
                                                : 'text-amber-700'}">
                                            <span class="h-1.5 w-1.5 rounded-full {activeTrip.statusTone === 'emerald'
                                                ? 'bg-emerald-600'
                                                : activeTrip.statusTone === 'blue'
                                                  ? 'bg-[#1F3FBF]'
                                                  : activeTrip.statusTone === 'red'
                                                    ? 'bg-red-600'
                                                    : 'bg-amber-500'}"></span>
                                            {activeTrip.statusLabel}
                                        </span>
                                    </div>
                                    <button
                                        type="button"
                                        aria-label="Tutup detail"
                                        on:click={closePin}
                                        class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-[#64748B] hover:bg-[#F4F5F7] hover:text-[#111827] cursor-pointer"
                                    >
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                                        </svg>
                                    </button>
                                </div>

                                <div class="mt-2 text-[13px] font-semibold text-[#111827] leading-snug">
                                    Jakarta → {activeTrip.destination}
                                </div>
                                <div class="mt-1 font-mono text-[11px] font-medium text-[#1F3FBF] break-words">
                                    ST: {activeTrip.suratTugasDisplay}
                                </div>
                                <div class="mt-1 text-[11px] text-[#475569] tabular-nums">
                                    {activeTrip.dateText} · {activeTrip.stakeholder}
                                </div>
                                <p class="mt-1.5 text-[11.5px] text-[#64748B] line-clamp-2 leading-relaxed">
                                    {activeTrip.purpose}
                                </p>

                                <div class="mt-3 flex items-center justify-between gap-2 border-t border-[#EAEDF2] pt-2.5">
                                    {#if cluster.trips.length > 1}
                                        <div class="flex items-center gap-1.5">
                                            <button
                                                type="button"
                                                aria-label="Sebelumnya"
                                                on:click={() =>
                                                    (selectedTripIndex =
                                                        (selectedTripIndex - 1 + cluster.trips.length) %
                                                        cluster.trips.length)}
                                                class="flex h-6 w-6 items-center justify-center rounded-md border border-[#DDE1EA] bg-white hover:bg-[#F4F5F7] text-[#475569] cursor-pointer"
                                            >
                                                ‹
                                            </button>
                                            <span class="font-mono text-[11px] text-[#475569] tabular-nums">
                                                {selectedTripIndex + 1}/{cluster.trips.length}
                                            </span>
                                            <button
                                                type="button"
                                                aria-label="Berikutnya"
                                                on:click={() =>
                                                    (selectedTripIndex = (selectedTripIndex + 1) % cluster.trips.length)}
                                                class="flex h-6 w-6 items-center justify-center rounded-md border border-[#DDE1EA] bg-white hover:bg-[#F4F5F7] text-[#475569] cursor-pointer"
                                            >
                                                ›
                                            </button>
                                        </div>
                                    {:else}
                                        <span class="text-[11px] text-[#64748B]">1 perjalanan</span>
                                    {/if}

                                    <a
                                        href={activeTrip.href}
                                        class="inline-flex items-center justify-center rounded-lg bg-[#1F3FBF] hover:bg-[#173199] px-3 py-1.5 text-[11.5px] font-medium text-white transition-colors whitespace-nowrap"
                                    >
                                        {isAdmin ? 'Buka detail' : 'Lihat laporan'} →
                                    </a>
                                </div>
                            </div>
                        </div>
                    {/if}
                </div>
            {/each}
        </div>

        <!-- Empty Map State -->
        {#if pinClusters.length === 0}
            <div class="pointer-events-none absolute inset-0 z-20 flex items-center justify-center p-4">
                <div class="rounded-xl border border-[#DDE1EA] bg-white/95 px-4 py-2 text-center text-xs text-[#475569] shadow-xs">
                    Belum ada titik perjalanan untuk peta {mapScope === 'world' ? 'Luar Negeri' : 'Indonesia'}
                </div>
            </div>
        {/if}
    </div>

    <!-- Mobile Detail Card (Clean full-width card right below map when a pin is tapped on small screens) -->
    {#if activeCluster && activeTrip}
        <div
            transition:fade={{ duration: 150 }}
            class="sm:hidden border-t border-[#DDE1EA] bg-white p-4"
        >
            <div class="flex items-start justify-between gap-2">
                <div class="flex flex-wrap items-center gap-1.5 min-w-0">
                    <span class="rounded bg-[#EDF1FF] px-2 py-0.5 font-mono text-[11px] font-semibold text-[#1F3FBF] tabular-nums">
                        {activeTrip.spjCode}
                    </span>
                    <span class="rounded bg-[#F4F5F7] border border-[#DDE1EA] px-2 py-0.5 text-[10px] font-medium text-[#475569]">
                        {activeTrip.kindLabel}
                    </span>
                    <span class="text-[11px] font-medium {activeTrip.statusTone === 'emerald'
                        ? 'text-emerald-700'
                        : activeTrip.statusTone === 'blue'
                          ? 'text-[#1F3FBF]'
                          : activeTrip.statusTone === 'red'
                            ? 'text-red-600'
                            : 'text-amber-700'}">
                        · {activeTrip.statusLabel}
                    </span>
                </div>
                <button
                    type="button"
                    aria-label="Tutup detail"
                    on:click={closePin}
                    class="flex h-7 w-7 shrink-0 items-center justify-center rounded-md text-[#64748B] hover:bg-[#F4F5F7] cursor-pointer"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                    </svg>
                </button>
            </div>

            <div class="mt-2 text-sm font-semibold text-[#111827] leading-snug">
                Jakarta → {activeTrip.destination}
            </div>
            <div class="mt-1 font-mono text-[11px] font-medium text-[#1F3FBF] break-words">
                ST: {activeTrip.suratTugasDisplay}
            </div>
            <div class="mt-1 text-xs text-[#475569] tabular-nums">
                {activeTrip.dateText} · {activeTrip.stakeholder}
            </div>
            <p class="mt-1 text-xs text-[#64748B] line-clamp-2">
                {activeTrip.purpose}
            </p>

            <div class="mt-3 flex items-center justify-between gap-2 border-t border-[#EAEDF2] pt-3">
                {#if activeCluster.trips.length > 1}
                    <div class="flex items-center gap-1.5">
                        <button
                            type="button"
                            aria-label="Sebelumnya"
                            on:click={() =>
                                (selectedTripIndex =
                                    (selectedTripIndex - 1 + activeCluster.trips.length) %
                                    activeCluster.trips.length)}
                            class="flex h-8 w-8 items-center justify-center rounded-lg border border-[#DDE1EA] bg-white text-[#475569] cursor-pointer"
                        >
                            ‹
                        </button>
                        <span class="font-mono text-xs text-[#475569] tabular-nums">
                            {selectedTripIndex + 1}/{activeCluster.trips.length}
                        </span>
                        <button
                            type="button"
                            aria-label="Berikutnya"
                            on:click={() =>
                                (selectedTripIndex = (selectedTripIndex + 1) % activeCluster.trips.length)}
                            class="flex h-8 w-8 items-center justify-center rounded-lg border border-[#DDE1EA] bg-white text-[#475569] cursor-pointer"
                        >
                            ›
                        </button>
                    </div>
                {:else}
                    <span class="text-[11px] text-[#64748B]">1 perjalanan di lokasi ini</span>
                {/if}

                <a
                    href={activeTrip.href}
                    class="inline-flex items-center justify-center rounded-lg bg-[#1F3FBF] hover:bg-[#173199] px-3.5 py-2 text-xs font-medium text-white transition-colors whitespace-nowrap"
                >
                    {isAdmin ? 'Buka detail' : 'Lihat laporan'} →
                </a>
            </div>
        </div>
    {/if}
</section>
