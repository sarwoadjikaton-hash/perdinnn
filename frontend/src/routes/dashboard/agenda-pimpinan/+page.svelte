<script>
    import { onMount } from 'svelte';
    import { api } from '$lib/shared/api';
    import { toast } from '$lib/shared/stores/toast';

    let loading = true;
    let stakeholders = [];
    let agendas = [];

    // Filters
    let selectedStakeholder = 'all'; // 'all' or pimpinan name
    let searchQuery = '';
    let statusFilter = 'all'; // 'all', 'Berlangsung', 'Akan Datang', 'Selesai'

    // Calendar state
    let calendarDate = new Date();
    $: calendarMonth = calendarDate.getMonth();
    $: calendarYear = calendarDate.getFullYear();

    const monthNames = [
        "Januari", "Februari", "Maret", "April", "Mei", "Juni",
        "Juli", "Agustus", "September", "Oktober", "November", "Desember"
    ];
    const dayNames = ["Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"];

    $: daysInMonth = new Date(calendarYear, calendarMonth + 1, 0).getDate();
    $: firstDayOfMonth = new Date(calendarYear, calendarMonth, 1).getDay();
    $: blanks = Array(firstDayOfMonth).fill(null);
    $: days = Array.from({ length: daysInMonth }, (_, i) => i + 1);

    async function loadAgendaData() {
        loading = true;
        try {
            const res = await api.getAgendaPimpinan();
            stakeholders = res.stakeholders || [];
            agendas = res.agendas || [];
        } catch (err) {
            console.error('Failed to load agenda pimpinan:', err);
            toast.error('Gagal memuat agenda pimpinan: ' + (err.message || 'Terjadi kesalahan'));
        } finally {
            loading = false;
        }
    }

    onMount(() => {
        loadAgendaData();
    });

    function formatDate(dateStr) {
        if (!dateStr) return '-';
        const d = new Date(dateStr);
        if (isNaN(d.getTime())) return dateStr;
        const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
        return `${d.getDate().toString().padStart(2, '0')} ${months[d.getMonth()]} ${d.getFullYear()}`;
    }

    $: selectedStakeholderObj = selectedStakeholder === 'all'
        ? null
        : stakeholders.find((sh) => sh.nama?.toLowerCase() === selectedStakeholder.toLowerCase()) || null;

    // Filtered agendas reactive calculation
    $: filteredAgendas = agendas.filter((item) => {
        if (selectedStakeholder !== 'all') {
            const matchesPimpinan =
                item.stakeholder?.toLowerCase().includes(selectedStakeholder.toLowerCase()) ||
                item.pimpinanNama?.toLowerCase().includes(selectedStakeholder.toLowerCase());
            if (!matchesPimpinan) return false;
        }

        if (statusFilter !== 'all') {
            if (item.timelineStatus !== statusFilter) return false;
        }

        if (searchQuery.trim() !== '') {
            const q = searchQuery.toLowerCase().trim();
            const inLocation = item.location?.toLowerCase().includes(q) || item.province?.toLowerCase().includes(q);
            const inAgenda = item.agenda?.toLowerCase().includes(q) || item.purpose?.toLowerCase().includes(q);
            const inPimpinan = item.pimpinanNama?.toLowerCase().includes(q) || item.stakeholder?.toLowerCase().includes(q);
            const inSpd = item.spdNumber?.toLowerCase().includes(q) || item.suratTugasNumber?.toLowerCase().includes(q);
            const inPetugas = item.petugas?.some((p) => p.name?.toLowerCase().includes(q));
            if (!inLocation && !inAgenda && !inPimpinan && !inSpd && !inPetugas) return false;
        }

        return true;
    });

    // Stats (global)
    $: activeAgendas = agendas.filter((a) => a.timelineStatus === 'Berlangsung').length;
    $: upcomingAgendas = agendas.filter((a) => a.timelineStatus === 'Akan Datang').length;
    $: completedAgendas = agendas.filter((a) => a.timelineStatus === 'Selesai').length;

    // Calendar lookup synced with active filters
    $: calendarMap = filteredAgendas.reduce((acc, a) => {
        if (!a.startDate || !a.endDate) return acc;
        let start = new Date(a.startDate);
        let end = new Date(a.endDate);
        start.setHours(0, 0, 0, 0);
        end.setHours(0, 0, 0, 0);

        let curr = new Date(start);
        while (curr <= end) {
            let key = `${curr.getFullYear()}-${curr.getMonth()}-${curr.getDate()}`;
            if (!acc[key]) acc[key] = [];
            acc[key].push(a);
            curr.setDate(curr.getDate() + 1);
        }
        return acc;
    }, {});

    let selectedCalendarDay = new Date().getDate();
    $: selectedDayAgendas = selectedCalendarDay !== null
        ? (calendarMap[`${calendarYear}-${calendarMonth}-${selectedCalendarDay}`] || [])
        : [];

    function prevCalendarMonth() {
        if (calendarMonth === 0) {
            calendarDate = new Date(calendarYear - 1, 11, 1);
        } else {
            calendarDate = new Date(calendarYear, calendarMonth - 1, 1);
        }
        selectedCalendarDay = null;
    }

    function nextCalendarMonth() {
        if (calendarMonth === 11) {
            calendarDate = new Date(calendarYear + 1, 0, 1);
        } else {
            calendarDate = new Date(calendarYear, calendarMonth + 1, 1);
        }
        selectedCalendarDay = null;
    }

    function resetCalendarToToday() {
        calendarDate = new Date();
        selectedCalendarDay = new Date().getDate();
    }

    function getPimpinanInitial(nama) {
        if (!nama) return 'P';
        const parts = nama.split(' ');
        if (parts.length >= 2) return parts[0][0] + parts[1][0];
        return nama.slice(0, 2).toUpperCase();
    }

    function getPimpinanColor(nama) {
        const colors = [
            'bg-blue-600 text-white',
            'bg-indigo-600 text-white',
            'bg-purple-600 text-white',
            'bg-cyan-600 text-white',
            'bg-teal-600 text-white',
            'bg-sky-600 text-white',
            'bg-violet-600 text-white',
            'bg-amber-600 text-white',
            'bg-emerald-600 text-white',
        ];
        let hash = 0;
        for (let i = 0; i < (nama || '').length; i++) {
            hash = (hash << 5) - hash + nama.charCodeAt(i);
        }
        return colors[Math.abs(hash) % colors.length];
    }

    function getStatusChipClass(status) {
        if (status === 'Berlangsung') return 'bg-emerald-50 text-emerald-800 border border-emerald-200/80';
        if (status === 'Akan Datang') return 'bg-[#eef2fa] text-[#14378c] border border-[#dce4f5]';
        return 'bg-[#f2f0eb] text-[#57534e] border border-[#e6e3dc]';
    }

    function getStatusDotClass(status) {
        if (status === 'Berlangsung') return 'bg-emerald-600';
        if (status === 'Akan Datang') return 'bg-[#14378c]';
        return 'bg-[#a8a29e]';
    }
</script>

<svelte:head>
    <title>Agenda Pimpinan - SIPERDIN Kemnaker RI</title>
</svelte:head>

<div class="w-full space-y-5 pb-12">
    <!-- Top Header Banner -->
    <div class="rounded-xl border border-[#e6e3dc] bg-white p-5 sm:p-6 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
                <p class="text-xs font-medium text-[#78716c]">Jadwal &amp; Penugasan Protokol</p>
                <h1 class="mt-1 text-xl sm:text-2xl font-semibold tracking-tight text-[#1c1917]">
                    Agenda Pimpinan
                </h1>
                <p class="mt-1 text-xs sm:text-sm text-[#57534e]">
                    Jadwal perjalanan dinas pimpinan beserta pendamping protokol
                </p>
            </div>

            <div class="flex items-center gap-2">
                <button
                    type="button"
                    on:click={loadAgendaData}
                    disabled={loading}
                    class="inline-flex h-9 items-center gap-2 rounded-lg border border-[#e6e3dc] bg-white px-3.5 text-xs font-medium text-[#1c1917] hover:bg-[#f2f0eb] disabled:opacity-50 transition-colors cursor-pointer"
                >
                    <svg class="h-4 w-4 {loading ? 'animate-spin text-[#14378c]' : 'text-[#78716c]'}" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                    </svg>
                    Segarkan
                </button>
            </div>
        </div>

        <!-- Stats Overview Cards -->
        <div class="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div class="rounded-lg border border-[#e6e3dc] bg-[#f8f7f4] p-3.5">
                <div class="text-xs text-[#57534e]">Total Pimpinan</div>
                <div class="mt-1.5 flex items-baseline gap-1.5">
                    <span class="font-mono text-xl sm:text-2xl font-medium text-[#1c1917] tabular-nums">{stakeholders.length || 9}</span>
                    <span class="text-[11px] text-[#78716c]">pejabat</span>
                </div>
            </div>

            <div class="rounded-lg border border-[#e6e3dc] bg-[#f8f7f4] p-3.5">
                <div class="text-xs text-[#57534e]">Berlangsung</div>
                <div class="mt-1.5 flex items-baseline gap-1.5">
                    <span class="font-mono text-xl sm:text-2xl font-medium text-emerald-700 tabular-nums">{activeAgendas}</span>
                    <span class="text-[11px] text-[#78716c]">hari ini</span>
                </div>
            </div>

            <div class="rounded-lg border border-[#e6e3dc] bg-[#f8f7f4] p-3.5">
                <div class="text-xs text-[#57534e]">Akan Datang</div>
                <div class="mt-1.5 flex items-baseline gap-1.5">
                    <span class="font-mono text-xl sm:text-2xl font-medium text-[#14378c] tabular-nums">{upcomingAgendas}</span>
                    <span class="text-[11px] text-[#78716c]">terjadwal</span>
                </div>
            </div>

            <div class="rounded-lg border border-[#e6e3dc] bg-[#f8f7f4] p-3.5">
                <div class="text-xs text-[#57534e]">Selesai</div>
                <div class="mt-1.5 flex items-baseline gap-1.5">
                    <span class="font-mono text-xl sm:text-2xl font-medium text-[#57534e] tabular-nums">{completedAgendas}</span>
                    <span class="text-[11px] text-[#78716c]">riwayat</span>
                </div>
            </div>
        </div>
    </div>

    <!-- Unified Compact Filter Bar -->
    <div class="rounded-xl border border-[#e6e3dc] bg-white p-4 shadow-[0_1px_2px_rgba(28,25,23,0.04)] space-y-3">
        <div class="flex flex-col xl:flex-row items-stretch xl:items-center gap-2.5">
            <!-- Dropdown Pilih Pimpinan -->
            <div class="w-full xl:w-72 shrink-0">
                <label for="pimpinan-dropdown" class="sr-only">Pilih Pimpinan</label>
                <select
                    id="pimpinan-dropdown"
                    bind:value={selectedStakeholder}
                    class="w-full h-10 rounded-lg border border-[#e6e3dc] bg-[#f8f7f4] px-3 text-xs font-medium text-[#1c1917] focus:bg-white focus:border-[#14378c] focus:outline-none focus:ring-2 focus:ring-[#14378c]/10 transition-colors"
                >
                    <option value="all">Semua Pimpinan ({agendas.length} agenda)</option>
                    {#each stakeholders as sh}
                        <option value={sh.nama}>
                            {sh.nama} — {sh.jabatan} ({sh.totalAgendas})
                        </option>
                    {/each}
                </select>
            </div>

            <!-- Search Input -->
            <div class="relative flex-1 min-w-0">
                <input
                    type="text"
                    bind:value={searchQuery}
                    placeholder="Cari lokasi, agenda, SPD, atau petugas"
                    class="w-full h-10 rounded-lg border border-[#e6e3dc] bg-[#f8f7f4] pl-9 pr-3 text-xs text-[#1c1917] placeholder:text-[#78716c] focus:bg-white focus:border-[#14378c] focus:outline-none focus:ring-2 focus:ring-[#14378c]/10 transition-colors"
                />
                <svg class="absolute left-3 top-3 h-4 w-4 text-[#78716c]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
                </svg>
            </div>

            <!-- Status Filter Tabs (2x2 on mobile, inline on sm+) -->
            <div class="grid grid-cols-2 sm:inline-flex items-center rounded-lg border border-[#e6e3dc] bg-[#f2f0eb] p-0.5 gap-0.5 shrink-0">
                <button
                    type="button"
                    on:click={() => (statusFilter = 'all')}
                    class="rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors cursor-pointer whitespace-nowrap {statusFilter === 'all' ? 'bg-white text-[#1c1917] shadow-[0_1px_2px_rgba(28,25,23,0.06)]' : 'text-[#57534e] hover:text-[#1c1917]'}"
                >
                    Semua ({agendas.length})
                </button>
                <button
                    type="button"
                    on:click={() => (statusFilter = 'Berlangsung')}
                    class="rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors cursor-pointer whitespace-nowrap {statusFilter === 'Berlangsung' ? 'bg-white text-emerald-700 shadow-[0_1px_2px_rgba(28,25,23,0.06)]' : 'text-[#57534e] hover:text-[#1c1917]'}"
                >
                    Berlangsung ({activeAgendas})
                </button>
                <button
                    type="button"
                    on:click={() => (statusFilter = 'Akan Datang')}
                    class="rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors cursor-pointer whitespace-nowrap {statusFilter === 'Akan Datang' ? 'bg-white text-[#14378c] shadow-[0_1px_2px_rgba(28,25,23,0.06)]' : 'text-[#57534e] hover:text-[#1c1917]'}"
                >
                    Akan Datang ({upcomingAgendas})
                </button>
                <button
                    type="button"
                    on:click={() => (statusFilter = 'Selesai')}
                    class="rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors cursor-pointer whitespace-nowrap {statusFilter === 'Selesai' ? 'bg-white text-[#1c1917] shadow-[0_1px_2px_rgba(28,25,23,0.06)]' : 'text-[#57534e] hover:text-[#1c1917]'}"
                >
                    Selesai ({completedAgendas})
                </button>
            </div>
        </div>

        <!-- Selected Pimpinan Compact Info Strip -->
        {#if selectedStakeholderObj}
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-lg border border-[#dce4f5] bg-[#eef2fa]/60 px-3.5 py-2.5">
                <div class="flex flex-wrap items-center gap-2.5">
                    <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg font-medium text-xs {getPimpinanColor(selectedStakeholderObj.nama)}">
                        {getPimpinanInitial(selectedStakeholderObj.nama)}
                    </span>
                    <div class="min-w-0">
                        <div class="text-xs font-semibold text-[#1c1917] truncate">{selectedStakeholderObj.nama}</div>
                        <div class="text-[11px] text-[#57534e] truncate">{selectedStakeholderObj.jabatan}</div>
                    </div>
                    {#if selectedStakeholderObj.pendamping && selectedStakeholderObj.pendamping.length > 0}
                        <div class="flex flex-wrap items-center gap-1.5 sm:border-l sm:border-[#dce4f5] sm:pl-3">
                            <span class="text-[11px] text-[#78716c]">Pendamping:</span>
                            {#each selectedStakeholderObj.pendamping as p}
                                <span class="rounded bg-white border border-[#e6e3dc] px-2 py-0.5 text-[11px] font-medium text-[#1c1917]">
                                    {p}
                                </span>
                            {/each}
                        </div>
                    {/if}
                </div>
                <button
                    type="button"
                    on:click={() => (selectedStakeholder = 'all')}
                    class="self-start sm:self-center text-xs font-medium text-[#14378c] hover:underline inline-flex items-center gap-1 cursor-pointer shrink-0"
                >
                    Tampilkan semua
                    <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" /></svg>
                </button>
            </div>
        {/if}
    </div>

    {#if loading}
        <div class="rounded-xl border border-[#e6e3dc] bg-white p-12 text-center shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <div class="inline-block h-7 w-7 animate-spin rounded-full border-2 border-[#e6e3dc] border-t-[#14378c]"></div>
            <p class="mt-3 text-xs font-medium text-[#57534e]">Memuat data agenda pimpinan</p>
        </div>
    {:else}
        <!-- BAGIAN 1: KALENDER AGENDA PIMPINAN -->
        <section class="space-y-3">
            <div class="px-0.5">
                <h2 class="text-[15px] font-semibold text-[#1c1917]">Kalender Agenda</h2>
                <p class="text-xs text-[#78716c] mt-0.5">Pilih tanggal pada kalender untuk melihat rincian jadwal pimpinan</p>
            </div>

            <div class="grid grid-cols-1 lg:grid-cols-3 gap-4 lg:gap-5">
                <!-- Main Calendar Box -->
                <div class="lg:col-span-2 rounded-xl border border-[#e6e3dc] bg-white p-4 sm:p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
                    <!-- Calendar Header -->
                    <div class="flex items-center justify-between gap-2 pb-3.5 border-b border-[#f2f0eb]">
                        <div class="flex items-center gap-1.5 sm:gap-2">
                            <button
                                type="button"
                                on:click={prevCalendarMonth}
                                aria-label="Bulan sebelumnya"
                                class="flex h-8 w-8 items-center justify-center rounded-lg border border-[#e6e3dc] text-[#57534e] hover:bg-[#f2f0eb] hover:text-[#1c1917] transition-colors cursor-pointer"
                            >
                                <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" /></svg>
                            </button>
                            <h3 class="text-sm sm:text-base font-semibold text-[#1c1917] min-w-[132px] sm:min-w-[156px] text-center tabular-nums">
                                {monthNames[calendarMonth]} {calendarYear}
                            </h3>
                            <button
                                type="button"
                                on:click={nextCalendarMonth}
                                aria-label="Bulan berikutnya"
                                class="flex h-8 w-8 items-center justify-center rounded-lg border border-[#e6e3dc] text-[#57534e] hover:bg-[#f2f0eb] hover:text-[#1c1917] transition-colors cursor-pointer"
                            >
                                <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" /></svg>
                            </button>
                        </div>

                        <button
                            type="button"
                            on:click={resetCalendarToToday}
                            class="h-8 rounded-lg border border-[#dce4f5] bg-[#eef2fa] px-3 text-xs font-medium text-[#14378c] hover:bg-[#e1e8f7] transition-colors cursor-pointer"
                        >
                            Hari ini
                        </button>
                    </div>

                    <!-- Quiet Compact Legend -->
                    <div class="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-[11px] text-[#57534e]">
                        <span class="inline-flex items-center gap-1.5">
                            <span class="h-2 w-2 rounded-full bg-emerald-600"></span>
                            Berlangsung
                        </span>
                        <span class="inline-flex items-center gap-1.5">
                            <span class="h-2 w-2 rounded-full bg-[#14378c]"></span>
                            Akan datang
                        </span>
                        <span class="inline-flex items-center gap-1.5">
                            <span class="h-2 w-2 rounded-full bg-[#a8a29e]"></span>
                            Selesai
                        </span>
                        <span class="inline-flex items-center gap-1.5">
                            <span class="h-2.5 w-2.5 rounded-full border border-[#14378c] bg-[#eef2fa]"></span>
                            Hari ini
                        </span>
                    </div>

                    <!-- Day of week headers -->
                    <div class="mt-3 grid grid-cols-7 gap-1 text-center text-[11px] font-medium text-[#78716c]">
                        {#each dayNames as dn, idx}
                            <div class="py-1.5 {idx === 0 ? 'text-red-500/80' : ''}">{dn}</div>
                        {/each}
                    </div>

                    <!-- Days Grid (Compact dot tiles on mobile, rich chip cells on sm+) -->
                    <div class="grid grid-cols-7 gap-1 sm:gap-1.5">
                        {#each blanks as _}
                            <div class="h-12 sm:h-24 rounded-lg sm:rounded-xl bg-[#f8f7f4]/60 border border-dashed border-[#f2f0eb]"></div>
                        {/each}

                        {#each days as d}
                            {@const dayKey = `${calendarYear}-${calendarMonth}-${d}`}
                            {@const dayAgendas = calendarMap[dayKey] || []}
                            {@const isToday = d === new Date().getDate() && calendarMonth === new Date().getMonth() && calendarYear === new Date().getFullYear()}
                            {@const isSelected = selectedCalendarDay === d}

                            <button
                                type="button"
                                on:click={() => (selectedCalendarDay = d)}
                                class="h-12 sm:h-24 rounded-lg sm:rounded-xl p-1 sm:p-1.5 transition-colors border text-left cursor-pointer flex flex-col items-center justify-center sm:items-stretch sm:justify-between {isSelected
                                    ? 'border-[#14378c] bg-[#eef2fa]/80'
                                    : isToday
                                        ? 'border-[#14378c]/40 bg-white'
                                        : 'border-[#f2f0eb] hover:border-[#e6e3dc] bg-white hover:bg-[#f8f7f4]'}"
                            >
                                <!-- Day number + desktop count -->
                                <div class="flex items-center justify-center sm:justify-between w-full">
                                    <span class="font-mono text-xs tabular-nums {isToday
                                        ? 'flex h-6 w-6 sm:h-5 sm:w-5 items-center justify-center rounded-full bg-[#14378c] font-medium text-white'
                                        : isSelected
                                            ? 'font-semibold text-[#14378c]'
                                            : 'font-medium text-[#1c1917]'}">
                                        {d}
                                    </span>
                                    {#if dayAgendas.length > 0}
                                        <span class="hidden sm:inline-flex font-mono text-[10px] font-medium text-[#14378c] bg-[#eef2fa] px-1.5 py-0.5 rounded leading-none tabular-nums">
                                            {dayAgendas.length}
                                        </span>
                                    {/if}
                                </div>

                                <!-- Mobile: Clean Status Dots (never chops text on 360px screens) -->
                                {#if dayAgendas.length > 0}
                                    <div class="mt-1 flex sm:hidden items-center justify-center gap-0.5">
                                        {#each dayAgendas.slice(0, 3) as item}
                                            <span class="h-1.5 w-1.5 rounded-full {getStatusDotClass(item.timelineStatus)}"></span>
                                        {/each}
                                        {#if dayAgendas.length > 3}
                                            <span class="text-[9px] font-mono leading-none text-[#78716c]">+</span>
                                        {/if}
                                    </div>
                                {:else}
                                    <div class="mt-1 h-1.5 sm:hidden"></div>
                                {/if}

                                <!-- Desktop: Agenda Preview Chips -->
                                <div class="hidden sm:block space-y-0.5 overflow-hidden w-full">
                                    {#each dayAgendas.slice(0, 2) as item}
                                        <div
                                            class="truncate rounded px-1.5 py-0.5 text-[10px] font-medium {getStatusChipClass(item.timelineStatus)}"
                                            title={`${item.pimpinanNama} (${item.timelineStatus}): ${item.location}`}
                                        >
                                            {item.pimpinanNama.split(' ')[0]}: {item.location}
                                        </div>
                                    {/each}
                                    {#if dayAgendas.length > 2}
                                        <div class="text-[10px] text-[#78716c] font-medium">+{dayAgendas.length - 2} lainnya</div>
                                    {/if}
                                </div>
                            </button>
                        {/each}
                    </div>
                </div>

                <!-- Day Detail Sidebar -->
                <div class="rounded-xl border border-[#e6e3dc] bg-white p-4 sm:p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)] flex flex-col">
                    <div class="flex items-center justify-between gap-2 border-b border-[#f2f0eb] pb-3">
                        <h3 class="text-sm font-semibold text-[#1c1917]">
                            {selectedCalendarDay !== null
                                ? `${selectedCalendarDay} ${monthNames[calendarMonth]} ${calendarYear}`
                                : 'Rincian Tanggal'}
                        </h3>
                        {#if selectedCalendarDay !== null && selectedDayAgendas.length > 0}
                            <span class="font-mono text-[11px] text-[#78716c] tabular-nums">
                                {selectedDayAgendas.length} agenda
                            </span>
                        {/if}
                    </div>

                    {#if selectedCalendarDay === null}
                        <div class="py-10 text-center text-xs text-[#78716c] my-auto">
                            Pilih tanggal pada kalender untuk melihat rincian agenda
                        </div>
                    {:else if selectedDayAgendas.length === 0}
                        <div class="py-10 text-center text-xs text-[#78716c] my-auto">
                            Tidak ada agenda perjalanan dinas pada tanggal ini
                        </div>
                    {:else}
                        <div class="mt-3.5 space-y-3 max-h-[480px] overflow-y-auto pr-0.5">
                            {#each selectedDayAgendas as item}
                                <div class="rounded-lg border border-[#e6e3dc] bg-[#f8f7f4] p-3.5 space-y-1.5 text-xs">
                                    <div class="flex items-start justify-between gap-2">
                                        <span class="font-semibold text-[#1c1917] leading-snug">{item.pimpinanNama}</span>
                                        <span class="inline-flex items-center gap-1 text-[11px] font-medium shrink-0 {item.timelineStatus === 'Berlangsung' ? 'text-emerald-700' : item.timelineStatus === 'Akan Datang' ? 'text-[#14378c]' : 'text-[#78716c]'}">
                                            <span class="h-1.5 w-1.5 rounded-full {getStatusDotClass(item.timelineStatus)}"></span>
                                            {item.timelineStatus}
                                        </span>
                                    </div>
                                    <div class="text-[#1c1917] font-medium">
                                        {item.location}{item.province ? `, ${item.province}` : ''}
                                    </div>
                                    <div class="font-mono text-[11px] text-[#78716c] tabular-nums">
                                        {formatDate(item.startDate)} – {formatDate(item.endDate)}
                                    </div>
                                    <div class="text-[#57534e] pt-1.5 border-t border-[#e6e3dc] leading-relaxed">
                                        {item.agenda || item.purpose || '-'}
                                    </div>
                                    {#if item.petugas && item.petugas.length > 0}
                                        <div class="text-[11px] text-[#78716c] pt-0.5">
                                            <span class="font-medium text-[#57534e]">Pendamping:</span> {item.petugas.map((p) => p.name).join(', ')}
                                        </div>
                                    {/if}
                                </div>
                            {/each}
                        </div>
                    {/if}
                </div>
            </div>
        </section>

        <!-- BAGIAN 2: DAFTAR AGENDA PIMPINAN -->
        <section class="space-y-3.5 pt-2">
            <div class="flex flex-wrap items-center justify-between gap-2 px-0.5">
                <div>
                    <h2 class="text-[15px] font-semibold text-[#1c1917]">Daftar Agenda Pimpinan</h2>
                    <p class="text-xs text-[#78716c] mt-0.5 tabular-nums">
                        Menampilkan {filteredAgendas.length} dari {agendas.length} agenda
                    </p>
                </div>
                {#if selectedStakeholder !== 'all' || searchQuery.trim() !== '' || statusFilter !== 'all'}
                    <button
                        type="button"
                        on:click={() => { selectedStakeholder = 'all'; searchQuery = ''; statusFilter = 'all'; }}
                        class="rounded-lg border border-[#e6e3dc] bg-white px-3 py-1.5 text-xs font-medium text-[#57534e] hover:bg-[#f2f0eb] transition-colors cursor-pointer"
                    >
                        Reset filter
                    </button>
                {/if}
            </div>

            {#if filteredAgendas.length === 0}
                <div class="rounded-xl border border-[#e6e3dc] bg-white p-10 text-center shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
                    <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-[#f2f0eb] text-[#78716c]">
                        <svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                        </svg>
                    </div>
                    <h3 class="mt-3 text-sm font-semibold text-[#1c1917]">Tidak ada agenda ditemukan</h3>
                    <p class="mt-1 text-xs text-[#78716c] max-w-sm mx-auto">
                        Tidak ada jadwal yang cocok dengan filter pimpinan atau kata kunci pencarian
                    </p>
                    <button
                        type="button"
                        on:click={() => { selectedStakeholder = 'all'; searchQuery = ''; statusFilter = 'all'; }}
                        class="mt-4 inline-flex items-center gap-1.5 rounded-lg bg-[#14378c] px-3.5 py-2 text-xs font-medium text-white hover:bg-[#0f2b70] transition-colors cursor-pointer"
                    >
                        Reset semua filter
                    </button>
                </div>
            {:else}
                <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                    {#each filteredAgendas as item}
                        <div class="flex flex-col justify-between rounded-xl border border-[#e6e3dc] bg-white p-4 sm:p-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)] hover:border-[#d6d3cb] transition-colors group">
                            <div>
                                <div class="flex items-start justify-between gap-2.5">
                                    <div class="flex items-center gap-2.5 min-w-0">
                                        <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg font-medium text-xs {getPimpinanColor(item.pimpinanNama)}">
                                            {getPimpinanInitial(item.pimpinanNama)}
                                        </div>
                                        <div class="min-w-0">
                                            <h3 class="text-sm font-semibold text-[#1c1917] group-hover:text-[#14378c] transition-colors truncate" title={item.pimpinanNama}>
                                                {item.pimpinanNama}
                                            </h3>
                                            <p class="text-[11px] text-[#78716c] truncate" title={item.pimpinanJabatan}>
                                                {item.pimpinanJabatan}
                                            </p>
                                        </div>
                                    </div>

                                    <span class="inline-flex items-center gap-1.5 text-[11px] font-medium shrink-0 {item.timelineStatus === 'Berlangsung' ? 'text-emerald-700' : item.timelineStatus === 'Akan Datang' ? 'text-[#14378c]' : 'text-[#78716c]'}">
                                        <span class="h-1.5 w-1.5 rounded-full {getStatusDotClass(item.timelineStatus)}"></span>
                                        {item.timelineStatus}
                                    </span>
                                </div>

                                <!-- Date & Location -->
                                <div class="mt-3.5 space-y-1.5 rounded-lg bg-[#f8f7f4] border border-[#f2f0eb] p-3 text-xs">
                                    <div class="flex items-center gap-2 text-[#1c1917] font-medium">
                                        <svg class="h-4 w-4 text-[#14378c] shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
                                        </svg>
                                        <span class="truncate">{item.location}{item.province ? `, ${item.province}` : ''}</span>
                                    </div>

                                    <div class="flex items-center gap-2 text-[#57534e] font-mono text-[11px] tabular-nums">
                                        <svg class="h-4 w-4 text-[#78716c] shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                            <path stroke-linecap="round" stroke-linejoin="round" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                                        </svg>
                                        <span class="truncate">{formatDate(item.startDate)} – {formatDate(item.endDate)} ({item.days} hr)</span>
                                    </div>
                                </div>

                                <!-- Agenda Description -->
                                <div class="mt-3">
                                    <div class="text-[11px] font-medium text-[#78716c]">Detail kegiatan</div>
                                    <p class="mt-1 text-xs text-[#1c1917] line-clamp-3 leading-relaxed">
                                        {item.agenda || item.purpose || '-'}
                                    </p>
                                </div>

                                <!-- Assigned Pendamping / Petugas -->
                                <div class="mt-3 border-t border-[#f2f0eb] pt-2.5">
                                    <div class="text-[11px] font-medium text-[#78716c]">Petugas pendamping</div>
                                    <div class="mt-1.5 flex flex-wrap gap-1.5">
                                        {#if item.petugas && item.petugas.length > 0}
                                            {#each item.petugas as p}
                                                <span class="inline-flex items-center rounded-md bg-[#f2f0eb] px-2 py-0.5 text-[11px] font-medium text-[#1c1917]">
                                                    {p.name}
                                                </span>
                                            {/each}
                                        {:else}
                                            <span class="text-xs text-[#78716c]">Belum ada penugasan petugas</span>
                                        {/if}
                                    </div>
                                </div>
                            </div>

                            <!-- Card Footer: Metadata & Link -->
                            <div class="mt-3.5 pt-2.5 border-t border-[#f2f0eb] flex items-center justify-between text-[11px] text-[#78716c]">
                                <div class="truncate pr-2 font-mono tabular-nums">
                                    <span class="font-medium text-[#57534e]">SPD:</span> {item.spdNumber || '-'}
                                    {#if item.suratTugasNumber}
                                        <span class="mx-1">•</span>
                                        <span class="font-medium text-[#57534e]">ST:</span> {item.suratTugasNumber}
                                    {/if}
                                </div>

                                {#if item.spdNumber}
                                    <a
                                        href={`/dashboard/laporan/${encodeURIComponent(item.spdNumber)}`}
                                        class="font-semibold text-blue-600 hover:text-blue-800 transition inline-flex items-center gap-0.5 shrink-0"
                                    >
                                        Laporan
                                        <svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" /></svg>
                                    </a>
                                {/if}
                            </div>
                        </div>
                    {/each}
                </div>
            {/if}
        </section>
    {/if}
</div>
