<script>
    import { formatLocations } from '$lib/shared/utils/utils';

    export let records = [];

    // State for current viewing month
    let currentDate = new Date();
    $: currentMonth = currentDate.getMonth();
    $: currentYear = currentDate.getFullYear();

    // Selected day for detail panel (defaults to today)
    let selectedDay = new Date().getDate();

    // Calendar Generation
    $: daysInMonth = new Date(currentYear, currentMonth + 1, 0).getDate();
    $: firstDayOfMonth = new Date(currentYear, currentMonth, 1).getDay(); // 0 is Sunday

    $: blanks = Array(firstDayOfMonth).fill(null);
    $: days = Array.from({ length: daysInMonth }, (_, i) => i + 1);

    // Process records into a hashmap of arrays by date key YYYY-M-D
    $: scheduledDates = (records || []).reduce((acc, record) => {
        if (!record?.startDate || !record?.endDate) return acc;

        let start = new Date(record.startDate);
        let end = new Date(record.endDate);
        if (isNaN(start.getTime()) || isNaN(end.getTime())) return acc;

        start.setHours(0, 0, 0, 0);
        end.setHours(0, 0, 0, 0);

        let loop = new Date(start);
        while (loop <= end) {
            const dateKey = `${loop.getFullYear()}-${loop.getMonth()}-${loop.getDate()}`;
            if (!acc[dateKey]) acc[dateKey] = [];
            if (!acc[dateKey].some((item) => (item.spd || item.id) === (record.spd || record.id))) {
                acc[dateKey].push(record);
            }
            loop.setDate(loop.getDate() + 1);
        }
        return acc;
    }, {});

    $: selectedDayRecords = selectedDay !== null
        ? (scheduledDates[`${currentYear}-${currentMonth}-${selectedDay}`] || [])
        : [];

    const monthNames = [
        'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
        'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
    ];
    const dayNames = ['Min', 'Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab'];

    function prevMonth() {
        if (currentMonth === 0) {
            currentDate = new Date(currentYear - 1, 11, 1);
        } else {
            currentDate = new Date(currentYear, currentMonth - 1, 1);
        }
        selectedDay = null;
    }

    function nextMonth() {
        if (currentMonth === 11) {
            currentDate = new Date(currentYear + 1, 0, 1);
        } else {
            currentDate = new Date(currentYear, currentMonth + 1, 1);
        }
        selectedDay = null;
    }

    function resetToToday() {
        const now = new Date();
        currentDate = now;
        selectedDay = now.getDate();
    }

    function isToday(day, month, year) {
        const today = new Date();
        return day === today.getDate() && month === today.getMonth() && year === today.getFullYear();
    }

    function getStakeholderName(record) {
        const raw = (record?.stakeholder || record?.pimpinanNama || '').trim();
        return raw || '';
    }

    function getShortStakeholder(record) {
        const raw = getStakeholderName(record);
        if (!raw) return record?.location || 'Penugasan';
        // Extract primary name before '(' if formatted as "Nama (Jabatan)"
        const clean = raw.split('(')[0].trim();
        return clean || raw;
    }

    function formatShortDate(dateStr) {
        if (!dateStr) return '-';
        const d = new Date(dateStr);
        if (isNaN(d.getTime())) return dateStr;
        return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' });
    }
</script>

<div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
    <!-- Left 2/3: Main Calendar -->
    <div class="lg:col-span-2 bg-white rounded-2xl border border-slate-200/75 shadow-[0_2px_12px_rgba(15,23,42,0.035)] overflow-hidden">
        <!-- Header -->
        <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between px-6 py-4.5 border-b border-slate-100 bg-white gap-4">
            <div class="flex items-center gap-3">
                <div class="flex h-9 w-9 items-center justify-center bg-blue-50 text-blue-600 ring-1 ring-blue-100 rounded-xl shrink-0">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4.5 w-4.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                    </svg>
                </div>
                <div>
                    <h3 class="text-[15px] font-bold text-slate-900 tracking-tight">Kalender Penugasan</h3>
                    <p class="text-[11px] text-slate-400">Klik tanggal untuk melihat detail tugas &amp; pimpinan yang didampingi</p>
                </div>
            </div>

            <div class="flex items-center justify-between w-full sm:w-auto gap-1.5 bg-slate-50 p-1 rounded-xl border border-slate-200/70">
                <button type="button" class="p-1.5 rounded-lg hover:bg-white text-slate-600 transition-colors cursor-pointer" on:click={prevMonth} aria-label="Bulan sebelumnya">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" /></svg>
                </button>
                <button type="button" class="text-xs font-bold text-slate-800 flex-1 text-center sm:w-32 hover:text-blue-600 transition-colors cursor-pointer px-2" on:click={resetToToday} title="Kembali ke hari ini">
                    {monthNames[currentMonth]} {currentYear}
                </button>
                <button type="button" class="p-1.5 rounded-lg hover:bg-white text-slate-600 transition-colors cursor-pointer" on:click={nextMonth} aria-label="Bulan berikutnya">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" /></svg>
                </button>
            </div>
        </div>

        <!-- Legends -->
        <div class="flex flex-wrap items-center gap-x-4 gap-y-2 py-2.5 px-6 bg-slate-50/70 border-b border-slate-100 text-[11px] text-slate-600">
            <span class="font-bold text-slate-700">Keterangan:</span>
            <div class="inline-flex items-center gap-1.5">
                <span class="w-3 h-3 rounded bg-amber-100 border border-amber-400"></span>
                <span>Terjadwal / Belum Lapor</span>
            </div>
            <div class="inline-flex items-center gap-1.5">
                <span class="w-3 h-3 rounded bg-emerald-100 border border-emerald-400"></span>
                <span>Laporan Selesai</span>
            </div>
            <div class="inline-flex items-center gap-1.5">
                <span class="w-3 h-3 rounded-full bg-[#1B2856]"></span>
                <span>Hari Ini</span>
            </div>
            <div class="inline-flex items-center gap-1.5">
                <span class="w-3 h-3 rounded border-2 border-[#1B2856] bg-blue-50"></span>
                <span>Tanggal Dipilih</span>
            </div>
        </div>

        <!-- Calendar Grid -->
        <div class="p-3 sm:p-5">
            <!-- Days Header -->
            <div class="grid grid-cols-7 gap-1 mb-2">
                {#each dayNames as day, i}
                    <div class="text-center text-[10px] sm:text-xs font-bold  {i === 0 ? 'text-red-500' : 'text-slate-400'}">
                        {day}
                    </div>
                {/each}
            </div>

            <!-- Days Grid -->
            <div class="grid grid-cols-7 gap-1 sm:gap-1.5">
                {#each blanks as _}
                    <div class="h-20 sm:h-24 bg-slate-50/50 rounded-xl border border-slate-100 border-dashed"></div>
                {/each}

                {#each days as day}
                    {@const dateKey = `${currentYear}-${currentMonth}-${day}`}
                    {@const dayRecords = scheduledDates[dateKey] || []}
                    {@const todayCell = isToday(day, currentMonth, currentYear)}
                    {@const isSelected = selectedDay === day}

                    <button
                        type="button"
                        on:click={() => (selectedDay = day)}
                        class="relative h-20 sm:h-24 rounded-xl p-1.5 flex flex-col justify-between text-left transition-colors duration-150 border cursor-pointer
                            {isSelected
                                ? 'border-[#1B2856] bg-blue-50/60 ring-2 ring-blue-500/20'
                                : todayCell
                                    ? 'border-blue-300 bg-white ring-1 ring-blue-200'
                                    : dayRecords.length > 0
                                        ? 'border-[#E4DCCE] bg-white hover:border-blue-300'
                                        : 'border-slate-100 bg-white hover:bg-slate-50 hover:border-slate-200'}"
                        title={dayRecords.length > 0
                            ? dayRecords.map((r) => `${getStakeholderName(r) ? `Mendampingi ${getStakeholderName(r)} — ` : ''}${r.purpose || r.location}`).join('\n')
                            : ''}
                    >
                        <div class="flex items-center justify-between w-full">
                            <span class="text-xs font-bold {todayCell ? 'flex h-5 w-5 items-center justify-center rounded-full bg-[#1B2856] text-white' : 'text-slate-700'}">
                                {day}
                            </span>
                            {#if dayRecords.length > 0}
                                <span class="rounded-full bg-blue-100 px-1.5 py-0.5 text-[9px] font-bold text-blue-800 leading-none">
                                    {dayRecords.length}
                                </span>
                            {/if}
                        </div>

                        {#if dayRecords.length > 0}
                            <div class="space-y-0.5 overflow-hidden w-full">
                                {#each dayRecords.slice(0, 2) as rec}
                                    {@const isCompleted = rec.reportStatus === 'Completed'}
                                    <div
                                        class="truncate rounded px-1 py-0.5 text-[9px] font-semibold border {isCompleted
                                            ? 'bg-emerald-100 text-emerald-800 border-emerald-200'
                                            : 'bg-amber-100 text-amber-900 border-amber-200'}"
                                    >
                                        {getShortStakeholder(rec)}
                                    </div>
                                {/each}
                                {#if dayRecords.length > 2}
                                    <div class="text-[9px] font-semibold text-slate-400">+{dayRecords.length - 2} lainnya</div>
                                {/if}
                            </div>
                        {/if}
                    </button>
                {/each}
            </div>
        </div>
    </div>

    <!-- Right 1/3: Detail Penugasan Tanggal Dipilih -->
    <div class="bg-white rounded-2xl border border-slate-200/75 shadow-[0_2px_12px_rgba(15,23,42,0.035)] p-5 sm:p-6 flex flex-col">
        <div class="border-b border-slate-100 pb-3.5">
            <h4 class="text-[15px] font-bold text-slate-900 tracking-tight">
                {#if selectedDay !== null}
                    Penugasan {selectedDay} {monthNames[currentMonth]} {currentYear}
                {:else}
                    Detail Penugasan
                {/if}
            </h4>
            <p class="text-[11px] text-slate-400 mt-0.5">
                Informasi pimpinan yang didampingi &amp; status laporan
            </p>
        </div>

        {#if selectedDay === null}
            <div class="py-12 text-center text-xs text-slate-400 my-auto">
                Klik salah satu tanggal pada kalender untuk melihat detail penugasan.
            </div>
        {:else if selectedDayRecords.length === 0}
            <div class="py-12 text-center text-xs text-slate-400 my-auto">
                Tidak ada jadwal perjalanan dinas pada tanggal ini.
            </div>
        {:else}
            <div class="mt-4 space-y-3.5 max-h-[520px] overflow-y-auto pr-1">
                {#each selectedDayRecords as rec}
                    {@const isCompleted = rec.reportStatus === 'Completed'}
                    {@const stakeholderName = getStakeholderName(rec)}
                    <div class="rounded-xl border border-slate-200/80 bg-slate-50/75 p-4 space-y-2.5 text-xs">
                        <!-- Mendampingi Siapa -->
                        <div class="flex items-start justify-between gap-2">
                            <div class="min-w-0">
                                <span class="block text-[10px] font-bold  text-blue-600">
                                    Mendampingi Pimpinan
                                </span>
                                <div class="mt-0.5 text-[13px] font-bold text-slate-900 leading-snug">
                                    {stakeholderName || 'Penugasan Mandiri / Tanpa Pimpinan'}
                                </div>
                            </div>
                            <span class="shrink-0 rounded-full px-2 py-0.5 text-[10px] font-bold border {isCompleted
                                ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                                : 'bg-amber-50 text-amber-800 border-amber-200'}">
                                {isCompleted ? 'Selesai' : 'Belum Lapor'}
                            </span>
                        </div>

                        <!-- Lokasi & Tanggal -->
                        <div class="space-y-1 text-slate-600 pt-2 border-t border-slate-200/60">
                            <div class="flex items-start gap-1.5 font-semibold text-slate-800">
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-blue-600 mt-0.5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
                                </svg>
                                <span>{formatLocations(rec)}</span>
                            </div>
                            <div class="flex items-center gap-1.5 text-[11px] text-slate-500">
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-slate-400 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                                </svg>
                                <span>{formatShortDate(rec.startDate)} — {formatShortDate(rec.endDate)}</span>
                            </div>
                        </div>

                        <!-- Detail Kegiatan -->
                        <div class="text-[11.5px] text-slate-700 leading-relaxed pt-1.5 border-t border-slate-200/60">
                            <span class="block text-[10px] font-bold  text-slate-400 mb-0.5">Tugas / Kegiatan</span>
                            {rec.agenda || rec.purpose || '-'}
                        </div>

                        <!-- Footer SPJ + Link -->
                        <div class="flex items-center justify-between pt-2 border-t border-slate-200/60 text-[11px]">
                            <span class="font-mono font-semibold text-slate-500">{rec.spd || '-'}</span>
                            {#if rec.spd}
                                <a
                                    href={`/dashboard/laporan/${encodeURIComponent(rec.spd)}`}
                                    class="font-semibold text-blue-600 hover:text-blue-800 inline-flex items-center gap-0.5"
                                >
                                    Buka Laporan &rarr;
                                </a>
                            {/if}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>
</div>
