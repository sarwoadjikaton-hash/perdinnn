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
        if (status === 'Berlangsung') return 'bg-emerald-100 text-emerald-800 border border-emerald-200';
        if (status === 'Akan Datang') return 'bg-blue-100 text-blue-800 border border-blue-200';
        return 'bg-slate-100 text-slate-700 border border-slate-200';
    }
</script>

<svelte:head>
    <title>Agenda Pimpinan - SIPERDIN Kemnaker RI</title>
</svelte:head>

<div class="w-full space-y-6 pb-20">
    <!-- Top Header Banner -->
    <div class="rounded-xl border border-[#e6e3dc] bg-white p-6 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
            <div>
                <p class="text-xs font-medium text-slate-500">Jadwal &amp; Penugasan Protokol</p>
                <h1 class="mt-1 text-2xl font-semibold tracking-tight text-slate-900">
                    Agenda Pimpinan
                </h1>
                <p class="mt-1 text-sm text-slate-500">
                    Jadwal perjalanan dinas pimpinan beserta pendamping protokol
                </p>
            </div>

            <div class="flex items-center gap-2.5">
                <button
                    type="button"
                    on:click={loadAgendaData}
                    disabled={loading}
                    class="inline-flex h-10 items-center gap-2 rounded-lg border border-slate-200 bg-white px-4 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 transition-colors cursor-pointer"
                >
                    <svg class="h-4 w-4 {loading ? 'animate-spin text-[#14378c]' : 'text-slate-500'}" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                    </svg>
                    Segarkan
                </button>
            </div>
        </div>

        <!-- Stats Overview Cards -->
        <div class="mt-5 grid grid-cols-2 gap-3.5 sm:grid-cols-4">
            <div class="rounded-lg border border-slate-200/80 bg-slate-50/70 p-4">
                <div class="text-xs font-medium text-slate-500">Total Pimpinan</div>
                <div class="mt-1.5 flex items-baseline gap-2">
                    <span class="font-mono text-2xl font-semibold text-slate-900 tabular-nums">{stakeholders.length || 9}</span>
                    <span class="text-xs text-slate-400">Stakeholder</span>
                </div>
            </div>

            <div class="rounded-lg border border-slate-200/80 bg-slate-50/70 p-4">
                <div class="text-xs font-medium text-slate-500">Berlangsung</div>
                <div class="mt-1.5 flex items-baseline gap-2">
                    <span class="font-mono text-2xl font-semibold text-emerald-700 tabular-nums">{activeAgendas}</span>
                    <span class="text-xs text-slate-400">Hari ini</span>
                </div>
            </div>

            <div class="rounded-lg border border-slate-200/80 bg-slate-50/70 p-4">
                <div class="text-xs font-medium text-slate-500">Akan Datang</div>
                <div class="mt-1.5 flex items-baseline gap-2">
                    <span class="font-mono text-2xl font-semibold text-[#14378c] tabular-nums">{upcomingAgendas}</span>
                    <span class="text-xs text-slate-400">Terjadwal</span>
                </div>
            </div>

            <div class="rounded-lg border border-slate-200/80 bg-slate-50/70 p-4">
                <div class="text-xs font-medium text-slate-500">Selesai</div>
                <div class="mt-1.5 flex items-baseline gap-2">
                    <span class="font-mono text-2xl font-semibold text-slate-700 tabular-nums">{completedAgendas}</span>
                    <span class="text-xs text-slate-400">Riwayat</span>
                </div>
            </div>
        </div>
    </div>

    <!-- Unified Compact Filter Bar (Dropdown Pimpinan + Search + Status Filter) -->
    <div class="rounded-2xl border border-slate-200/80 bg-white p-4 sm:p-5 shadow-[0_2px_12px_rgba(15,23,42,0.035)] space-y-4">
        <div class="flex flex-col xl:flex-row items-stretch xl:items-center gap-3">
            <!-- Dropdown Pilih Pimpinan -->
            <div class="w-full xl:w-80 shrink-0">
                <label for="pimpinan-dropdown" class="sr-only">Pilih Pimpinan</label>
                <select
                    id="pimpinan-dropdown"
                    bind:value={selectedStakeholder}
                    class="w-full h-10 rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 text-xs font-semibold text-slate-800 focus:bg-white focus:border-blue-600 focus:outline-none focus:ring-4 focus:ring-blue-600/10 transition"
                >
                    <option value="all">Semua Pimpinan ({agendas.length} Agenda)</option>
                    {#each stakeholders as sh}
                        <option value={sh.nama}>
                            {sh.nama} — {sh.jabatan} ({sh.totalAgendas} Agenda)
                        </option>
                    {/each}
                </select>
            </div>

            <!-- Search Input -->
            <div class="relative flex-1 min-w-0">
                <input
                    type="text"
                    bind:value={searchQuery}
                    placeholder="Cari lokasi, kota, agenda, No. SPD, atau nama petugas..."
                    class="w-full h-10 rounded-xl border border-slate-200 bg-slate-50/70 pl-10 pr-4 text-xs font-medium text-slate-800 placeholder-slate-400 focus:bg-white focus:border-blue-600 focus:outline-none focus:ring-4 focus:ring-blue-600/10 transition"
                />
                <svg class="absolute left-3.5 top-3 h-4 w-4 text-slate-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
                </svg>
            </div>

            <!-- Status Filter Pills -->
            <div class="inline-flex flex-wrap items-center rounded-xl border border-slate-200 bg-slate-50/70 p-1 gap-1 shrink-0">
                <button
                    type="button"
                    on:click={() => (statusFilter = 'all')}
                    class="rounded-lg px-3 py-1.5 text-xs font-semibold transition cursor-pointer {statusFilter === 'all' ? 'bg-slate-900 text-white shadow-2xs' : 'text-slate-600 hover:text-slate-900'}"
                >
                    Semua ({agendas.length})
                </button>
                <button
                    type="button"
                    on:click={() => (statusFilter = 'Berlangsung')}
                    class="rounded-lg px-3 py-1.5 text-xs font-semibold transition cursor-pointer {statusFilter === 'Berlangsung' ? 'bg-emerald-600 text-white shadow-2xs' : 'text-slate-600 hover:text-slate-900'}"
                >
                    Berlangsung ({activeAgendas})
                </button>
                <button
                    type="button"
                    on:click={() => (statusFilter = 'Akan Datang')}
                    class="rounded-lg px-3 py-1.5 text-xs font-semibold transition cursor-pointer {statusFilter === 'Akan Datang' ? 'bg-blue-600 text-white shadow-2xs' : 'text-slate-600 hover:text-slate-900'}"
                >
                    Akan Datang ({upcomingAgendas})
                </button>
                <button
                    type="button"
                    on:click={() => (statusFilter = 'Selesai')}
                    class="rounded-lg px-3 py-1.5 text-xs font-semibold transition cursor-pointer {statusFilter === 'Selesai' ? 'bg-slate-600 text-white shadow-2xs' : 'text-slate-600 hover:text-slate-900'}"
                >
                    Selesai ({completedAgendas})
                </button>
            </div>
        </div>

        <!-- Selected Pimpinan Compact Info Strip -->
        {#if selectedStakeholderObj}
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-xl border border-blue-100 bg-blue-50/60 px-4 py-3">
                <div class="flex flex-wrap items-center gap-3">
                    <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl font-bold text-xs {getPimpinanColor(selectedStakeholderObj.nama)}">
                        {getPimpinanInitial(selectedStakeholderObj.nama)}
                    </span>
                    <div>
                        <div class="text-xs font-bold text-slate-900">{selectedStakeholderObj.nama}</div>
                        <div class="text-[11px] font-medium text-slate-600">{selectedStakeholderObj.jabatan}</div>
                    </div>
                    {#if selectedStakeholderObj.pendamping && selectedStakeholderObj.pendamping.length > 0}
                        <div class="flex flex-wrap items-center gap-1.5 sm:border-l sm:border-blue-200/80 sm:pl-3">
                            <span class="text-[10px] font-bold  text-slate-500">Pendamping:</span>
                            {#each selectedStakeholderObj.pendamping as p}
                                <span class="rounded-md bg-white border border-blue-100 px-2 py-0.5 text-[11px] font-semibold text-blue-800">
                                    {p}
                                </span>
                            {/each}
                        </div>
                    {/if}
                </div>
                <button
                    type="button"
                    on:click={() => (selectedStakeholder = 'all')}
                    class="self-start sm:self-center text-xs font-semibold text-blue-700 hover:text-blue-900 inline-flex items-center gap-1 cursor-pointer shrink-0"
                >
                    Tampilkan Semua
                    <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
                </button>
            </div>
        {/if}
    </div>

    {#if loading}
        <div class="rounded-2xl border border-slate-200/80 bg-white p-12 text-center shadow-sm">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-blue-600 border-r-transparent"></div>
            <p class="mt-4 text-sm font-semibold text-slate-600">Memuat data agenda pimpinan...</p>
        </div>
    {:else}
        <!-- BAGIAN 1: KALENDER AGENDA PIMPINAN (Terpisah dari Daftar) -->
        <section class="space-y-4">
            <div class="flex items-center justify-between px-0.5">
                <div>
                    <h2 class="text-lg font-bold text-slate-900 tracking-tight">Kalender Agenda</h2>
                    <p class="text-xs text-slate-500 mt-0.5">Klik tanggal pada kalender untuk melihat rincian jadwal pimpinan pada hari tersebut.</p>
                </div>
            </div>

            <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <!-- Main Calendar Box -->
                <div class="lg:col-span-2 rounded-2xl border border-slate-200/80 bg-white p-6 shadow-[0_2px_12px_rgba(15,23,42,0.035)]">
                    <!-- Calendar Header -->
                    <div class="flex flex-wrap items-center justify-between gap-3 pb-4 border-b border-slate-100">
                        <div class="flex items-center gap-2">
                            <button
                                type="button"
                                on:click={prevCalendarMonth}
                                aria-label="Bulan sebelumnya"
                                class="rounded-xl border border-slate-200 p-2 text-slate-600 hover:bg-slate-50 transition cursor-pointer"
                            >
                                <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" /></svg>
                            </button>
                            <h3 class="text-base font-bold text-slate-900 min-w-[150px] text-center">
                                {monthNames[calendarMonth]} {calendarYear}
                            </h3>
                            <button
                                type="button"
                                on:click={nextCalendarMonth}
                                aria-label="Bulan berikutnya"
                                class="rounded-xl border border-slate-200 p-2 text-slate-600 hover:bg-slate-50 transition cursor-pointer"
                            >
                                <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" /></svg>
                            </button>
                        </div>

                        <button
                            type="button"
                            on:click={resetCalendarToToday}
                            class="rounded-xl border border-blue-200 bg-blue-50/70 px-3 py-1.5 text-xs font-semibold text-blue-700 hover:bg-blue-100 transition cursor-pointer"
                        >
                            Hari Ini
                        </button>
                    </div>

                    <!-- Penjelasan Setiap Warna Kalender -->
                    <div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl border border-slate-200/70 bg-slate-50/80 px-4 py-2.5 text-[11px] text-slate-600">
                        <span class="font-bold text-slate-700 mr-1">Keterangan Warna:</span>
                        <div class="inline-flex items-center gap-1.5">
                            <span class="h-3 w-3 rounded bg-emerald-100 border border-emerald-400"></span>
                            <span><strong class="text-emerald-800">Hijau</strong> = Berlangsung (aktif hari ini)</span>
                        </div>
                        <div class="inline-flex items-center gap-1.5">
                            <span class="h-3 w-3 rounded bg-blue-100 border border-blue-400"></span>
                            <span><strong class="text-blue-800">Biru</strong> = Akan Datang (terjadwal)</span>
                        </div>
                        <div class="inline-flex items-center gap-1.5">
                            <span class="h-3 w-3 rounded bg-slate-200 border border-slate-400"></span>
                            <span><strong class="text-slate-700">Abu-abu</strong> = Selesai (riwayat)</span>
                        </div>
                        <div class="inline-flex items-center gap-1.5">
                            <span class="h-3 w-3 rounded-full bg-blue-600"></span>
                            <span><strong class="text-slate-800">Bulatan Biru</strong> = Tanggal Hari Ini</span>
                        </div>
                        <div class="inline-flex items-center gap-1.5">
                            <span class="h-3 w-3 rounded border-2 border-blue-600 bg-blue-50"></span>
                            <span><strong class="text-slate-800">Bingkai Biru</strong> = Tanggal Dipilih</span>
                        </div>
                    </div>

                    <!-- Day of week headers -->
                    <div class="mt-4 grid grid-cols-7 gap-1 text-center text-xs font-bold text-slate-400">
                        {#each dayNames as dn, idx}
                            <div class="py-2 {idx === 0 ? 'text-red-500' : ''}">{dn}</div>
                        {/each}
                    </div>

                    <!-- Days Grid -->
                    <div class="grid grid-cols-7 gap-1.5">
                        {#each blanks as _}
                            <div class="h-24 rounded-xl bg-slate-50/50 border border-dashed border-slate-100 p-1"></div>
                        {/each}

                        {#each days as d}
                            {@const dayKey = `${calendarYear}-${calendarMonth}-${d}`}
                            {@const dayAgendas = calendarMap[dayKey] || []}
                            {@const isToday = d === new Date().getDate() && calendarMonth === new Date().getMonth() && calendarYear === new Date().getFullYear()}
                            {@const isSelected = selectedCalendarDay === d}

                            <button
                                type="button"
                                on:click={() => (selectedCalendarDay = d)}
                                class="h-24 rounded-xl p-1.5 transition border text-left cursor-pointer flex flex-col justify-between {isSelected
                                    ? 'border-blue-600 bg-blue-50/60 ring-2 ring-blue-500/20'
                                    : isToday
                                        ? 'border-blue-300 bg-white ring-1 ring-blue-200'
                                        : 'border-slate-100 hover:border-slate-200 bg-white hover:bg-slate-50/70'}"
                            >
                                <div class="flex items-center justify-between w-full">
                                    <span class="text-xs font-bold {isToday ? 'flex h-5 w-5 items-center justify-center rounded-full bg-blue-600 text-white' : 'text-slate-700'}">
                                        {d}
                                    </span>
                                    {#if dayAgendas.length > 0}
                                        <span class="rounded-full bg-blue-100 px-1.5 py-0.5 text-[9px] font-bold text-blue-800 leading-none">
                                            {dayAgendas.length}
                                        </span>
                                    {/if}
                                </div>

                                <!-- Chips for Agendas on this day -->
                                <div class="space-y-0.5 overflow-hidden w-full">
                                    {#each dayAgendas.slice(0, 2) as item}
                                        <div
                                            class="truncate rounded px-1.5 py-0.5 text-[9px] font-semibold {getStatusChipClass(item.timelineStatus)}"
                                            title={`${item.pimpinanNama} (${item.timelineStatus}): ${item.location}`}
                                        >
                                            {item.pimpinanNama.split(' ')[0]}: {item.location}
                                        </div>
                                    {/each}
                                    {#if dayAgendas.length > 2}
                                        <div class="text-[9px] text-slate-400 font-semibold">+{dayAgendas.length - 2} lainnya</div>
                                    {/if}
                                </div>
                            </button>
                        {/each}
                    </div>
                </div>

                <!-- Day Detail Sidebar -->
                <div class="rounded-2xl border border-slate-200/80 bg-white p-6 shadow-[0_2px_12px_rgba(15,23,42,0.035)] flex flex-col">
                    <h3 class="text-base font-bold text-slate-900 border-b border-slate-100 pb-3">
                        {selectedCalendarDay !== null
                            ? `Agenda Tanggal ${selectedCalendarDay} ${monthNames[calendarMonth]} ${calendarYear}`
                            : 'Pilih Tanggal pada Kalender'}
                    </h3>

                    {#if selectedCalendarDay === null}
                        <div class="py-12 text-center text-xs text-slate-400 my-auto">
                            Klik salah satu tanggal pada kalender untuk melihat detail agenda pimpinan.
                        </div>
                    {:else if selectedDayAgendas.length === 0}
                        <div class="py-12 text-center text-xs text-slate-400 my-auto">
                            Tidak ada agenda perjalanan dinas tercatat pada tanggal ini.
                        </div>
                    {:else}
                        <div class="mt-4 space-y-3.5 max-h-[540px] overflow-y-auto pr-1">
                            {#each selectedDayAgendas as item}
                                <div class="rounded-xl border border-slate-200/75 bg-slate-50/80 p-4 space-y-2 text-xs">
                                    <div class="flex items-center justify-between gap-2">
                                        <span class="font-bold text-slate-900">{item.pimpinanNama}</span>
                                        <span class="text-[10px] font-bold rounded-full px-2 py-0.5 shrink-0 {getStatusChipClass(item.timelineStatus)}">
                                            {item.timelineStatus}
                                        </span>
                                    </div>
                                    <div class="text-slate-700 font-semibold">
                                        {item.location}, {item.province}
                                    </div>
                                    <div class="text-slate-500">
                                        {formatDate(item.startDate)} — {formatDate(item.endDate)}
                                    </div>
                                    <div class="text-slate-700 pt-1.5 border-t border-slate-200/70 leading-relaxed">
                                        {item.agenda || item.purpose || '-'}
                                    </div>
                                    {#if item.petugas && item.petugas.length > 0}
                                        <div class="text-[11px] text-slate-500 pt-1">
                                            <span class="font-bold text-slate-700">Pendamping:</span> {item.petugas.map((p) => p.name).join(', ')}
                                        </div>
                                    {/if}
                                </div>
                            {/each}
                        </div>
                    {/if}
                </div>
            </div>
        </section>

        <!-- BAGIAN 2: DAFTAR AGENDA PIMPINAN (Terpisah di bawah Kalender) -->
        <section class="space-y-4 pt-2">
            <div class="flex flex-wrap items-center justify-between gap-2 px-0.5">
                <div>
                    <h2 class="text-lg font-bold text-slate-900 tracking-tight">Daftar Agenda Pimpinan</h2>
                    <p class="text-xs text-slate-500 mt-0.5">
                        Menampilkan {filteredAgendas.length} dari {agendas.length} agenda perjalanan dinas.
                    </p>
                </div>
                {#if selectedStakeholder !== 'all' || searchQuery.trim() !== '' || statusFilter !== 'all'}
                    <button
                        type="button"
                        on:click={() => { selectedStakeholder = 'all'; searchQuery = ''; statusFilter = 'all'; }}
                        class="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-600 hover:bg-slate-50 transition cursor-pointer"
                    >
                        Reset Filter
                    </button>
                {/if}
            </div>

            {#if filteredAgendas.length === 0}
                <div class="rounded-2xl border border-slate-200/80 bg-white p-12 text-center shadow-[0_2px_12px_rgba(15,23,42,0.035)]">
                    <div class="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-slate-100 text-slate-400">
                        <svg class="h-7 w-7" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                        </svg>
                    </div>
                    <h3 class="mt-4 text-base font-bold text-slate-800">Tidak ada agenda ditemukan</h3>
                    <p class="mt-1 text-xs text-slate-500 max-w-sm mx-auto">
                        Tidak ada agenda perjalanan dinas yang sesuai dengan kriteria filter pimpinan atau kata kunci pencarian.
                    </p>
                    <button
                        type="button"
                        on:click={() => { selectedStakeholder = 'all'; searchQuery = ''; statusFilter = 'all'; }}
                        class="mt-4 inline-flex items-center gap-1.5 rounded-xl bg-blue-600 px-4 py-2 text-xs font-semibold text-white shadow-sm hover:bg-blue-700 transition cursor-pointer"
                    >
                        Reset Semua Filter
                    </button>
                </div>
            {:else}
                <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
                    {#each filteredAgendas as item}
                        <div class="flex flex-col justify-between rounded-2xl border border-slate-200/80 bg-white p-5 shadow-[0_2px_12px_rgba(15,23,42,0.035)] hover:shadow-[0_10px_24px_rgba(15,23,42,0.07)] transition-colors group">
                            <div>
                                <div class="flex items-start justify-between gap-3">
                                    <div class="flex items-center gap-3 min-w-0">
                                        <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl font-bold text-xs {getPimpinanColor(item.pimpinanNama)}">
                                            {getPimpinanInitial(item.pimpinanNama)}
                                        </div>
                                        <div class="min-w-0">
                                            <h3 class="text-sm font-bold text-slate-900 group-hover:text-blue-600 transition truncate" title={item.pimpinanNama}>
                                                {item.pimpinanNama}
                                            </h3>
                                            <p class="text-[11px] font-medium text-slate-500 truncate" title={item.pimpinanJabatan}>
                                                {item.pimpinanJabatan}
                                            </p>
                                        </div>
                                    </div>

                                    {#if item.timelineStatus === 'Berlangsung'}
                                        <span class="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-2.5 py-1 text-[10px] font-bold text-emerald-700 border border-emerald-200 shrink-0">
                                            <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
                                            Berlangsung
                                        </span>
                                    {:else if item.timelineStatus === 'Akan Datang'}
                                        <span class="inline-flex items-center rounded-full bg-blue-50 px-2.5 py-1 text-[10px] font-bold text-blue-700 border border-blue-200 shrink-0">
                                            Akan Datang
                                        </span>
                                    {:else}
                                        <span class="inline-flex items-center rounded-full bg-slate-100 px-2.5 py-1 text-[10px] font-semibold text-slate-600 border border-slate-200 shrink-0">
                                            Selesai
                                        </span>
                                    {/if}
                                </div>

                                <!-- Date & Location -->
                                <div class="mt-4 space-y-2 rounded-xl bg-slate-50 p-3 text-xs">
                                    <div class="flex items-center gap-2 text-slate-700 font-semibold">
                                        <svg class="h-4 w-4 text-blue-600 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
                                        </svg>
                                        <span class="truncate">{item.location}, {item.province}</span>
                                    </div>

                                    <div class="flex items-center gap-2 text-slate-600">
                                        <svg class="h-4 w-4 text-slate-400 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                                        </svg>
                                        <span>{formatDate(item.startDate)} s/d {formatDate(item.endDate)} ({item.days} Hari)</span>
                                    </div>
                                </div>

                                <!-- Agenda Description -->
                                <div class="mt-3.5">
                                    <div class="text-[10px] font-bold  text-slate-400">Detail Kegiatan</div>
                                    <p class="mt-1 text-xs text-slate-700 font-medium line-clamp-3 leading-relaxed">
                                        {item.agenda || item.purpose || '-'}
                                    </p>
                                </div>

                                <!-- Assigned Pendamping / Petugas -->
                                <div class="mt-3.5 border-t border-slate-100 pt-3">
                                    <div class="text-[10px] font-bold  text-slate-400">Petugas Pendamping</div>
                                    <div class="mt-1.5 flex flex-wrap gap-1.5">
                                        {#if item.petugas && item.petugas.length > 0}
                                            {#each item.petugas as p}
                                                <span class="inline-flex items-center gap-1 rounded-lg bg-blue-50 px-2 py-0.5 text-[11px] font-semibold text-blue-700 border border-blue-100">
                                                    <svg class="h-3 w-3 text-blue-500" fill="currentColor" viewBox="0 0 20 20">
                                                        <path fill-rule="evenodd" d="M10 9a3 3 0 100-6 3 3 0 000 6zm-7 9a7 7 0 1114 0H3z" clip-rule="evenodd" />
                                                    </svg>
                                                    {p.name}
                                                </span>
                                            {/each}
                                        {:else}
                                            <span class="text-xs text-slate-400 italic">Belum ada penugasan petugas</span>
                                        {/if}
                                    </div>
                                </div>
                            </div>

                            <!-- Card Footer: Metadata & Link -->
                            <div class="mt-4 pt-3 border-t border-slate-100 flex items-center justify-between text-[11px] text-slate-500">
                                <div class="truncate pr-2">
                                    <span class="font-bold text-slate-700">SPD:</span> {item.spdNumber || '-'}
                                    {#if item.suratTugasNumber}
                                        <span class="mx-1.5">•</span>
                                        <span class="font-bold text-slate-700">ST:</span> {item.suratTugasNumber}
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
