<script>
    import { createEventDispatcher, onDestroy } from 'svelte';
    import { portal } from '$lib/shared/actions/portal';
    import { fade, fly } from 'svelte/transition';

    const dispatch = createEventDispatcher();

    /** @type {'single' | 'range'} */
    export let mode = 'single';
    /** @type {'default' | 'filter' | 'split'} */
    export let variant = 'default';

    // Single mode value (YYYY-MM-DD)
    export let value = '';
    // Range mode values (YYYY-MM-DD)
    export let startDate = '';
    export let endDate = '';

    export let label = '';
    export let startLabel = 'Berangkat';
    export let endLabel = 'Pulang';
    export let placeholder = '';
    export let min = '';
    export let max = '';
    export let disabled = false;
    export let required = false;
    export let clearable = true;
    export let showPresets = false;
    export let compact = false;
    export let id = '';
    let className = '';
    export { className as class };

    const MONTH_NAMES = [
        'Januari',
        'Februari',
        'Maret',
        'April',
        'Mei',
        'Juni',
        'Juli',
        'Agustus',
        'September',
        'Oktober',
        'November',
        'Desember'
    ];
    const MONTH_SHORT = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
    const DAY_SHORT = ['Min', 'Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab'];
    // Calendar header starts Monday -> Sunday (Indonesian / Traveloka convention)
    const WEEKDAYS = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

    const now = new Date();
    const todayStr = toIsoDate(now.getFullYear(), now.getMonth(), now.getDate());
    const currentYear = now.getFullYear();
    const yearOptions = Array.from({ length: 11 }, (_, i) => currentYear - 5 + i);

    let isOpen = false;
    let viewYear = currentYear;
    let viewMonth = now.getMonth();

    // Draft selection inside open sheet/modal
    let draftSingle = '';
    let draftStart = '';
    let draftEnd = '';
    let hoverDate = '';

    /** @param {number} y @param {number} m @param {number} d */
    function toIsoDate(y, m, d) {
        return `${y}-${String(m + 1).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
    }

    /** @param {string} iso */
    function parseIsoDate(iso) {
        if (!iso || typeof iso !== 'string') return null;
        const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(iso.trim());
        if (!m) return null;
        const y = Number(m[1]);
        const mo = Number(m[2]) - 1;
        const d = Number(m[3]);
        const dt = new Date(y, mo, d);
        if (dt.getFullYear() !== y || dt.getMonth() !== mo || dt.getDate() !== d) return null;
        return dt;
    }

    /** @param {string} iso */
    function normalizeIso(iso) {
        const dt = parseIsoDate(iso);
        return dt ? toIsoDate(dt.getFullYear(), dt.getMonth(), dt.getDate()) : '';
    }

    /** @param {string} iso @param {boolean} withDay */
    function formatDisplay(iso, withDay = true) {
        const dt = parseIsoDate(iso);
        if (!dt) return '';
        const dayName = DAY_SHORT[dt.getDay()];
        const d = dt.getDate();
        const mo = MONTH_SHORT[dt.getMonth()];
        const y = dt.getFullYear();
        return withDay ? `${dayName}, ${d} ${mo} ${y}` : `${d} ${mo} ${y}`;
    }

    /** @param {string} iso */
    function formatCompactShort(iso, includeYear = true) {
        const dt = parseIsoDate(iso);
        if (!dt) return '';
        const d = dt.getDate();
        const mo = MONTH_SHORT[dt.getMonth()];
        return includeYear ? `${d} ${mo} ${dt.getFullYear()}` : `${d} ${mo}`;
    }

    /** @param {string} a @param {string} b */
    function countDaysInclusive(a, b) {
        const da = parseIsoDate(a);
        const db = parseIsoDate(b);
        if (!da || !db) return 0;
        const diff = Math.round((db.getTime() - da.getTime()) / 86400000);
        return diff >= 0 ? diff + 1 : 0;
    }

    /**
     * Build 6-week (or 5-week) Monday-first grid for given year & month.
     * @param {number} y
     * @param {number} m
     */
    function buildMonthCells(y, m) {
        const firstDay = new Date(y, m, 1);
        const daysInMonth = new Date(y, m + 1, 0).getDate();
        // Monday = 0 ... Sunday = 6
        const leadingBlanks = (firstDay.getDay() + 6) % 7;
        const cells = [];
        for (let i = 0; i < leadingBlanks; i++) {
            cells.push(null);
        }
        for (let d = 1; d <= daysInMonth; d++) {
            const iso = toIsoDate(y, m, d);
            const weekdayIndex = (leadingBlanks + d - 1) % 7;
            cells.push({
                day: d,
                iso,
                isSunday: weekdayIndex === 6,
                isToday: iso === todayStr
            });
        }
        return cells;
    }

    /** @param {string} iso */
    function isDateDisabled(iso) {
        const minNorm = normalizeIso(min);
        const maxNorm = normalizeIso(max);
        if (minNorm && iso < minNorm) return true;
        if (maxNorm && iso > maxNorm) return true;
        return false;
    }

    function openPicker() {
        if (disabled) return;
        const normSingle = normalizeIso(value);
        const normStart = normalizeIso(startDate);
        const normEnd = normalizeIso(endDate);

        draftSingle = normSingle;
        draftStart = normStart;
        draftEnd = normEnd;
        hoverDate = '';

        const anchor = parseIsoDate(mode === 'range' ? (normStart || normEnd || todayStr) : (normSingle || todayStr)) || now;
        viewYear = anchor.getFullYear();
        viewMonth = anchor.getMonth();
        isOpen = true;
    }

    function closePicker() {
        isOpen = false;
        hoverDate = '';
    }

    function prevMonth() {
        if (viewMonth === 0) {
            viewMonth = 11;
            viewYear -= 1;
        } else {
            viewMonth -= 1;
        }
    }

    function nextMonth() {
        if (viewMonth === 11) {
            viewMonth = 0;
            viewYear += 1;
        } else {
            viewMonth += 1;
        }
    }

    /** @param {string} iso */
    function handleDaySelect(iso) {
        if (isDateDisabled(iso)) return;

        if (mode === 'single') {
            draftSingle = iso;
            value = iso;
            dispatch('change', { value: iso });
            closePicker();
            return;
        }

        // Traveloka 2-tap range logic:
        // 1) If no start or both start & end already chosen -> start new range
        // 2) If start chosen & end empty:
        //    - if tapped earlier than start -> make tapped the new start
        //    - else -> set as end
        if (!draftStart || (draftStart && draftEnd)) {
            draftStart = iso;
            draftEnd = '';
        } else if (iso < draftStart) {
            draftEnd = draftStart;
            draftStart = iso;
        } else {
            draftEnd = iso;
        }
    }

    function applyRange() {
        const finalStart = draftStart || '';
        const finalEnd = draftEnd || draftStart || '';
        startDate = finalStart;
        endDate = finalEnd;
        dispatch('change', { startDate: finalStart, endDate: finalEnd });
        closePicker();
    }

    function selectTodaySingle() {
        if (isDateDisabled(todayStr)) return;
        draftSingle = todayStr;
        value = todayStr;
        dispatch('change', { value: todayStr });
        closePicker();
    }

    function clearSelection() {
        if (mode === 'single') {
            draftSingle = '';
            value = '';
            dispatch('change', { value: '' });
        } else {
            draftStart = '';
            draftEnd = '';
            startDate = '';
            endDate = '';
            dispatch('change', { startDate: '', endDate: '' });
        }
        closePicker();
    }

    /** @param {'this_month' | 'last_30' | 'this_year'} preset */
    function applyPreset(preset) {
        const y = now.getFullYear();
        const m = now.getMonth();
        let s = '';
        let e = '';
        if (preset === 'this_month') {
            const lastDay = new Date(y, m + 1, 0).getDate();
            s = toIsoDate(y, m, 1);
            e = toIsoDate(y, m, lastDay);
        } else if (preset === 'last_30') {
            const past = new Date(y, m, now.getDate() - 29);
            s = toIsoDate(past.getFullYear(), past.getMonth(), past.getDate());
            e = todayStr;
        } else if (preset === 'this_year') {
            s = toIsoDate(y, 0, 1);
            e = toIsoDate(y, 11, 31);
        }
        draftStart = s;
        draftEnd = e;
        startDate = s;
        endDate = e;
        dispatch('change', { startDate: s, endDate: e });
        closePicker();
    }

    /** @param {MouseEvent} e */
    function handleClearTrigger(e) {
        e.stopPropagation();
        if (disabled) return;
        if (mode === 'single') {
            value = '';
            dispatch('change', { value: '' });
        } else {
            startDate = '';
            endDate = '';
            dispatch('change', { startDate: '', endDate: '' });
        }
    }

    /** @param {KeyboardEvent} e */
    function handleWindowKeydown(e) {
        if (isOpen && e.key === 'Escape') {
            e.preventDefault();
            closePicker();
        }
    }

    // Lock body scroll while sheet/modal is open
    $: if (typeof document !== 'undefined') {
        if (isOpen) {
            document.body.style.overflow = 'hidden';
        } else if (document.body.style.overflow === 'hidden') {
            document.body.style.overflow = '';
        }
    }

    onDestroy(() => {
        if (typeof document !== 'undefined' && isOpen) {
            document.body.style.overflow = '';
        }
    });

    // Next month for 2-month desktop range view
    $: secondMonth = viewMonth === 11 ? 0 : viewMonth + 1;
    $: secondYear = viewMonth === 11 ? viewYear + 1 : viewYear;

    $: month1Cells = buildMonthCells(viewYear, viewMonth);
    $: month2Cells = mode === 'range' ? buildMonthCells(secondYear, secondMonth) : [];

    // Preview range (includes hover preview when only start is selected)
    $: previewRangeStart =
        draftStart && !draftEnd && hoverDate && hoverDate < draftStart ? hoverDate : draftStart;
    $: previewRangeEnd =
        draftStart && !draftEnd && hoverDate
            ? hoverDate < draftStart
                ? draftStart
                : hoverDate
            : draftEnd;

    $: selectedDays = countDaysInclusive(startDate, endDate);
    $: draftDays = countDaysInclusive(draftStart, draftEnd || draftStart);

    // Compact filter display string
    $: filterRangeSummary = (() => {
        const s = normalizeIso(startDate);
        const e = normalizeIso(endDate);
        if (s && e) {
            const ds = parseIsoDate(s);
            const de = parseIsoDate(e);
            if (s === e) return formatCompactShort(s, true);
            const sameYear = ds && de && ds.getFullYear() === de.getFullYear();
            return `${formatCompactShort(s, !sameYear)} – ${formatCompactShort(e, true)}`;
        }
        if (s) return `Mulai ${formatCompactShort(s, true)}`;
        if (e) return `Sampai ${formatCompactShort(e, true)}`;
        return placeholder || 'Rentang tanggal';
    })();

    $: hasValue = mode === 'single' ? Boolean(normalizeIso(value)) : Boolean(normalizeIso(startDate) || normalizeIso(endDate));
    $: effectiveHeaderTitle =
        label || (mode === 'range' ? `Pilih ${startLabel} & ${endLabel}` : 'Pilih Tanggal');
</script>

<svelte:window on:keydown={handleWindowKeydown} />

{#if mode === 'range' && variant === 'split'}
    <!-- Traveloka Split Range Card Trigger (Berangkat ↔ Pulang + Durasi) -->
    <button
        type="button"
        {id}
        {disabled}
        on:click={openPicker}
        class="group w-full rounded-xl border border-[#DDE1EA] bg-white px-3.5 py-2.5 text-left transition-colors hover:border-[#1F3FBF]/50 focus:outline-none focus:border-[#1F3FBF] focus:ring-2 focus:ring-[#1F3FBF]/15 disabled:cursor-not-allowed disabled:bg-[#F4F5F7] disabled:opacity-75 cursor-pointer {className}"
    >
        <div class="grid grid-cols-[1fr_auto_1fr] items-center gap-2">
            <!-- Start Column -->
            <div class="min-w-0">
                <div class="flex items-center gap-1.5 text-[11px] font-medium text-[#64748B]">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 shrink-0 text-[#1F3FBF]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                    </svg>
                    <span class="truncate">{startLabel}</span>
                </div>
                <div class="mt-1 truncate text-xs sm:text-[13px] font-semibold tabular-nums {startDate ? 'text-[#111827]' : 'text-[#64748B]/70 font-normal'}">
                    {startDate ? formatDisplay(startDate, true) : 'Pilih tanggal'}
                </div>
            </div>

            <!-- Middle Duration Route Pill -->
            <div class="flex flex-col items-center justify-center px-1">
                {#if selectedDays > 0}
                    <span class="rounded-full bg-[#EDF1FF] px-2 py-0.5 font-mono text-[10px] font-semibold text-[#1F3FBF] tabular-nums whitespace-nowrap">
                        {selectedDays} hr
                    </span>
                {:else}
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-[#CBD2E0]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12m0 0l-7.5 7.5M21 12H3" />
                    </svg>
                {/if}
            </div>

            <!-- End Column -->
            <div class="min-w-0 text-right">
                <div class="flex items-center justify-end gap-1.5 text-[11px] font-medium text-[#64748B]">
                    <span class="truncate">{endLabel}</span>
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 shrink-0 text-[#1F3FBF]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                    </svg>
                </div>
                <div class="mt-1 truncate text-xs sm:text-[13px] font-semibold tabular-nums {endDate ? 'text-[#111827]' : 'text-[#64748B]/70 font-normal'}">
                    {endDate ? formatDisplay(endDate, true) : 'Pilih tanggal'}
                </div>
            </div>
        </div>
    </button>
{:else if mode === 'range'}
    <!-- Compact Traveloka Filter Date-Range Trigger -->
    <div class="relative flex items-center w-full sm:w-auto {className}">
        <button
            type="button"
            {id}
            {disabled}
            on:click={openPicker}
            class="flex w-full sm:w-auto items-center justify-between gap-2 rounded-lg border bg-white px-3 text-left transition-colors focus:outline-none focus:border-[#1F3FBF] focus:ring-2 focus:ring-[#1F3FBF]/15 disabled:cursor-not-allowed disabled:opacity-60 cursor-pointer {compact ? 'h-9 text-xs' : 'h-10 text-xs sm:text-sm'} {hasValue
                ? 'border-[#1F3FBF]/45 text-[#111827]'
                : 'border-[#DDE1EA] text-[#475569] hover:border-[#CBD2E0]'}"
        >
            <span class="flex min-w-0 items-center gap-2">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 shrink-0 {hasValue ? 'text-[#1F3FBF]' : 'text-[#64748B]'}" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.75">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                </svg>
                <span class="truncate tabular-nums {hasValue ? 'font-medium text-[#111827]' : 'text-[#64748B]'}">
                    {filterRangeSummary}
                </span>
            </span>

            <span class="flex shrink-0 items-center gap-1.5">
                {#if hasValue && selectedDays > 0}
                    <span class="rounded bg-[#EDF1FF] px-1.5 py-0.5 font-mono text-[10px] font-semibold text-[#1F3FBF] tabular-nums">
                        {selectedDays} hr
                    </span>
                {/if}
                {#if hasValue && clearable && !disabled}
                    <span
                        role="button"
                        tabindex="0"
                        aria-label="Hapus filter tanggal"
                        on:click={handleClearTrigger}
                        on:keydown={(e) => (e.key === 'Enter' || e.key === ' ') && handleClearTrigger(e)}
                        class="flex h-5 w-5 items-center justify-center rounded-md text-[#64748B] hover:bg-[#EAEDF2] hover:text-[#111827] transition-colors"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                    </span>
                {:else}
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-[#64748B]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7" />
                    </svg>
                {/if}
            </span>
        </button>
    </div>
{:else}
    <!-- Single Date Trigger -->
    <button
        type="button"
        {id}
        {disabled}
        on:click={openPicker}
        class="flex w-full items-center justify-between gap-2 rounded-lg border border-[#DDE1EA] bg-white px-3 text-left transition-colors hover:border-[#CBD2E0] focus:outline-none focus:border-[#1F3FBF] focus:ring-2 focus:ring-[#1F3FBF]/15 disabled:cursor-not-allowed disabled:bg-[#F4F5F7] disabled:opacity-70 cursor-pointer {compact ? 'h-9 text-xs' : 'h-10 text-sm'} {className}"
    >
        <span class="flex min-w-0 items-center gap-2">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 shrink-0 {value ? 'text-[#1F3FBF]' : 'text-[#64748B]'}" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.75">
                <path stroke-linecap="round" stroke-linejoin="round" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
            </svg>
            <span class="truncate tabular-nums {value ? 'font-medium text-[#111827]' : 'text-[#64748B]/80 font-normal'}">
                {value ? formatDisplay(value, true) : (placeholder || 'Pilih tanggal')}
            </span>
        </span>

        {#if value && clearable && !required && !disabled}
            <span
                role="button"
                tabindex="0"
                aria-label="Hapus tanggal"
                on:click={handleClearTrigger}
                on:keydown={(e) => (e.key === 'Enter' || e.key === ' ') && handleClearTrigger(e)}
                class="flex h-5 w-5 shrink-0 items-center justify-center rounded-md text-[#64748B] hover:bg-[#EAEDF2] hover:text-[#111827] transition-colors"
            >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                </svg>
            </span>
        {:else}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 shrink-0 text-[#64748B]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                <path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7" />
            </svg>
        {/if}
    </button>
{/if}

{#if isOpen}
    <div
        use:portal
        class="fixed inset-0 z-[9999] flex items-end sm:items-center justify-center sm:p-4"
        role="dialog"
        aria-modal="true"
        aria-label={effectiveHeaderTitle}
    >
        <!-- Backdrop -->
        <button
            type="button"
            aria-label="Tutup pemilih tanggal"
            on:click={closePicker}
            transition:fade={{ duration: 150 }}
            class="fixed inset-0 bg-[#111827]/45 backdrop-blur-[2px] cursor-default"
        ></button>

        <!-- Traveloka-Style Calendar Sheet (Bottom Sheet on Mobile, Crisp Centered Modal on Desktop) -->
        <div
            transition:fly={{ y: 24, duration: 220 }}
            class="relative z-10 flex max-h-[88dvh] w-full flex-col overflow-hidden rounded-t-[24px] sm:rounded-2xl border border-[#DDE1EA] bg-white shadow-[0_24px_60px_rgba(15,23,42,0.24)] {mode === 'range'
                ? 'sm:max-w-[660px]'
                : 'sm:max-w-[392px]'}"
        >
            <!-- Mobile Handle -->
            <div class="flex justify-center pt-2.5 pb-1 sm:hidden">
                <span class="h-1 w-10 rounded-full bg-[#DDE1EA]"></span>
            </div>

            <!-- Traveloka Header with Live Selected Date Summary -->
            <div class="border-b border-[#EAEDF2] bg-white px-5 pt-3 pb-4 sm:pt-4">
                <div class="flex items-center justify-between gap-3">
                    <div>
                        <h3 class="text-[15px] font-semibold text-[#111827] leading-tight">
                            {effectiveHeaderTitle}
                        </h3>
                        <p class="mt-0.5 text-xs text-[#64748B]">
                            {mode === 'range'
                                ? !draftStart || (draftStart && draftEnd)
                                    ? `Ketuk tanggal ${startLabel.toLowerCase()}, lalu tanggal ${endLabel.toLowerCase()}`
                                    : `Sekarang pilih tanggal ${endLabel.toLowerCase()}`
                                : 'Ketuk tanggal pada kalender'}
                        </p>
                    </div>
                    <button
                        type="button"
                        on:click={closePicker}
                        aria-label="Tutup"
                        class="flex h-8 w-8 items-center justify-center rounded-lg text-[#64748B] hover:bg-[#F4F5F7] hover:text-[#111827] transition-colors cursor-pointer"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                    </button>
                </div>

                {#if mode === 'range'}
                    <!-- Traveloka Start -> End Live Summary Strip -->
                    <div class="mt-3.5 grid grid-cols-[1fr_auto_1fr] items-center gap-2 rounded-xl bg-[#F4F5F7] p-2.5 border border-[#EAEDF2]">
                        <div class="rounded-lg px-2.5 py-1.5 transition-colors {!draftStart || (draftStart && draftEnd) ? 'bg-white border border-[#1F3FBF]/35' : ''}">
                            <span class="block text-[10px] font-medium text-[#64748B]">{startLabel}</span>
                            <span class="mt-0.5 block truncate text-xs font-semibold tabular-nums {draftStart ? 'text-[#111827]' : 'text-[#64748B]/70 font-normal'}">
                                {draftStart ? formatDisplay(draftStart, true) : 'Belum dipilih'}
                            </span>
                        </div>

                        <div class="flex flex-col items-center px-1">
                            {#if draftStart && draftDays > 0}
                                <span class="rounded-full bg-[#FFC83D] px-2 py-0.5 font-mono text-[10px] font-semibold text-[#111827] tabular-nums">
                                    {draftDays} hr
                                </span>
                            {:else}
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-[#94A3B8]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12m0 0l-7.5 7.5M21 12H3" />
                                </svg>
                            {/if}
                        </div>

                        <div class="rounded-lg px-2.5 py-1.5 text-right transition-colors {draftStart && !draftEnd ? 'bg-white border border-[#1F3FBF]/35' : ''}">
                            <span class="block text-[10px] font-medium text-[#64748B]">{endLabel}</span>
                            <span class="mt-0.5 block truncate text-xs font-semibold tabular-nums {draftEnd ? 'text-[#111827]' : 'text-[#64748B]/70 font-normal'}">
                                {draftEnd ? formatDisplay(draftEnd, true) : draftStart ? 'Pilih tanggal' : 'Belum dipilih'}
                            </span>
                        </div>
                    </div>

                    {#if showPresets}
                        <div class="mt-3 flex flex-wrap items-center gap-1.5">
                            <button
                                type="button"
                                on:click={() => applyPreset('this_month')}
                                class="rounded-full border border-[#DDE1EA] bg-white px-3 py-1 text-xs font-medium text-[#475569] hover:border-[#1F3FBF] hover:text-[#1F3FBF] transition-colors cursor-pointer"
                            >
                                Bulan ini
                            </button>
                            <button
                                type="button"
                                on:click={() => applyPreset('last_30')}
                                class="rounded-full border border-[#DDE1EA] bg-white px-3 py-1 text-xs font-medium text-[#475569] hover:border-[#1F3FBF] hover:text-[#1F3FBF] transition-colors cursor-pointer"
                            >
                                30 hari terakhir
                            </button>
                            <button
                                type="button"
                                on:click={() => applyPreset('this_year')}
                                class="rounded-full border border-[#DDE1EA] bg-white px-3 py-1 text-xs font-medium text-[#475569] hover:border-[#1F3FBF] hover:text-[#1F3FBF] transition-colors cursor-pointer"
                            >
                                Tahun {currentYear}
                            </button>
                        </div>
                    {/if}
                {/if}
            </div>

            <!-- Month / Year Navigator -->
            <div class="flex items-center justify-between gap-2 border-b border-[#EAEDF2] bg-[#F4F5F7]/60 px-4 py-2.5">
                <button
                    type="button"
                    on:click={prevMonth}
                    aria-label="Bulan sebelumnya"
                    class="flex h-8 w-8 items-center justify-center rounded-lg border border-[#DDE1EA] bg-white text-[#475569] hover:border-[#1F3FBF] hover:text-[#1F3FBF] transition-colors cursor-pointer"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" />
                    </svg>
                </button>

                <div class="flex items-center gap-1.5">
                    <select
                        bind:value={viewMonth}
                        aria-label="Pilih bulan"
                        class="h-8 rounded-lg border border-[#DDE1EA] bg-white px-2.5 text-xs font-semibold text-[#111827] outline-none focus:border-[#1F3FBF]"
                    >
                        {#each MONTH_NAMES as mName, idx}
                            <option value={idx}>{mName}</option>
                        {/each}
                    </select>
                    <select
                        bind:value={viewYear}
                        aria-label="Pilih tahun"
                        class="h-8 rounded-lg border border-[#DDE1EA] bg-white px-2.5 font-mono text-xs font-semibold text-[#111827] tabular-nums outline-none focus:border-[#1F3FBF]"
                    >
                        {#each yearOptions as yr}
                            <option value={yr}>{yr}</option>
                        {/each}
                    </select>
                </div>

                <button
                    type="button"
                    on:click={nextMonth}
                    aria-label="Bulan berikutnya"
                    class="flex h-8 w-8 items-center justify-center rounded-lg border border-[#DDE1EA] bg-white text-[#475569] hover:border-[#1F3FBF] hover:text-[#1F3FBF] transition-colors cursor-pointer"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" />
                    </svg>
                </button>
            </div>

            <!-- Calendar Grids (1 Month on Mobile / Single; 2 Side-by-Side Months on Desktop Range) -->
            <div class="flex-1 overflow-y-auto px-4 py-4">
                <div class="grid gap-6 {mode === 'range' ? 'grid-cols-1 sm:grid-cols-2' : 'grid-cols-1'}">
                    <!-- Month 1 -->
                    <div>
                        <div class="mb-2.5 text-center text-xs font-semibold text-[#111827]">
                            {MONTH_NAMES[viewMonth]} {viewYear}
                        </div>
                        <div class="mb-1.5 grid grid-cols-7 text-center">
                            {#each WEEKDAYS as wd, idx}
                                <span class="py-1 text-[11px] font-medium {idx === 6 ? 'text-red-500' : 'text-[#64748B]'}">
                                    {wd}
                                </span>
                            {/each}
                        </div>
                        <div class="grid grid-cols-7 gap-y-1">
                            {#each month1Cells as cell}
                                {#if !cell}
                                    <div class="h-10"></div>
                                {:else}
                                    {@const cellDisabled = isDateDisabled(cell.iso)}
                                    {@const isSingleSel = mode === 'single' && draftSingle === cell.iso}
                                    {@const isStart = mode === 'range' && previewRangeStart === cell.iso}
                                    {@const isEnd = mode === 'range' && previewRangeEnd === cell.iso}
                                    {@const isEndpoint = isSingleSel || isStart || isEnd}
                                    {@const isInRange =
                                        mode === 'range' &&
                                        Boolean(previewRangeStart && previewRangeEnd) &&
                                        cell.iso > previewRangeStart &&
                                        cell.iso < previewRangeEnd}
                                    {@const hasRangeSpan =
                                        mode === 'range' &&
                                        Boolean(previewRangeStart && previewRangeEnd && previewRangeStart !== previewRangeEnd)}
                                    <div
                                        class="relative flex h-10 items-center justify-center {isInRange
                                            ? 'bg-[#EDF1FF]'
                                            : isStart && hasRangeSpan
                                              ? 'bg-gradient-to-r from-transparent from-50% to-[#EDF1FF] to-50%'
                                              : isEnd && hasRangeSpan
                                                ? 'bg-gradient-to-l from-transparent from-50% to-[#EDF1FF] to-50%'
                                                : ''}"
                                    >
                                        <button
                                            type="button"
                                            disabled={cellDisabled}
                                            on:click={() => handleDaySelect(cell.iso)}
                                            on:mouseenter={() => {
                                                if (mode === 'range' && draftStart && !draftEnd) {
                                                    hoverDate = cell.iso;
                                                }
                                            }}
                                            class="relative z-10 flex h-9 w-9 flex-col items-center justify-center rounded-xl text-[13px] font-mono tabular-nums transition-colors {cellDisabled
                                                ? 'cursor-not-allowed text-[#CBD2E0]'
                                                : isEndpoint
                                                  ? 'bg-[#1F3FBF] font-semibold text-white cursor-pointer'
                                                  : isInRange
                                                    ? 'font-medium text-[#1F3FBF] hover:bg-[#D6DFFF] cursor-pointer'
                                                    : cell.isSunday
                                                      ? 'text-red-500 hover:bg-[#F4F5F7] cursor-pointer'
                                                      : 'text-[#111827] hover:bg-[#F4F5F7] cursor-pointer'}"
                                        >
                                            <span>{cell.day}</span>
                                            {#if cell.isToday}
                                                <span
                                                    class="absolute bottom-1 h-1 w-1 rounded-full {isEndpoint ? 'bg-[#FFC83D]' : 'bg-[#FFC83D]'}"
                                                ></span>
                                            {/if}
                                        </button>
                                    </div>
                                {/if}
                            {/each}
                        </div>
                    </div>

                    <!-- Month 2 (Desktop Range View Only) -->
                    {#if mode === 'range'}
                        <div class="hidden sm:block">
                            <div class="mb-2.5 text-center text-xs font-semibold text-[#111827]">
                                {MONTH_NAMES[secondMonth]} {secondYear}
                            </div>
                            <div class="mb-1.5 grid grid-cols-7 text-center">
                                {#each WEEKDAYS as wd, idx}
                                    <span class="py-1 text-[11px] font-medium {idx === 6 ? 'text-red-500' : 'text-[#64748B]'}">
                                        {wd}
                                    </span>
                                {/each}
                            </div>
                            <div class="grid grid-cols-7 gap-y-1">
                                {#each month2Cells as cell}
                                    {#if !cell}
                                        <div class="h-10"></div>
                                    {:else}
                                        {@const cellDisabled = isDateDisabled(cell.iso)}
                                        {@const isStart = previewRangeStart === cell.iso}
                                        {@const isEnd = previewRangeEnd === cell.iso}
                                        {@const isEndpoint = isStart || isEnd}
                                        {@const isInRange =
                                            Boolean(previewRangeStart && previewRangeEnd) &&
                                            cell.iso > previewRangeStart &&
                                            cell.iso < previewRangeEnd}
                                        {@const hasRangeSpan = Boolean(
                                            previewRangeStart && previewRangeEnd && previewRangeStart !== previewRangeEnd
                                        )}
                                        <div
                                            class="relative flex h-10 items-center justify-center {isInRange
                                                ? 'bg-[#EDF1FF]'
                                                : isStart && hasRangeSpan
                                                  ? 'bg-gradient-to-r from-transparent from-50% to-[#EDF1FF] to-50%'
                                                  : isEnd && hasRangeSpan
                                                    ? 'bg-gradient-to-l from-transparent from-50% to-[#EDF1FF] to-50%'
                                                    : ''}"
                                        >
                                            <button
                                                type="button"
                                                disabled={cellDisabled}
                                                on:click={() => handleDaySelect(cell.iso)}
                                                on:mouseenter={() => {
                                                    if (draftStart && !draftEnd) {
                                                        hoverDate = cell.iso;
                                                    }
                                                }}
                                                class="relative z-10 flex h-9 w-9 flex-col items-center justify-center rounded-xl text-[13px] font-mono tabular-nums transition-colors {cellDisabled
                                                    ? 'cursor-not-allowed text-[#CBD2E0]'
                                                    : isEndpoint
                                                      ? 'bg-[#1F3FBF] font-semibold text-white cursor-pointer'
                                                      : isInRange
                                                        ? 'font-medium text-[#1F3FBF] hover:bg-[#D6DFFF] cursor-pointer'
                                                        : cell.isSunday
                                                          ? 'text-red-500 hover:bg-[#F4F5F7] cursor-pointer'
                                                          : 'text-[#111827] hover:bg-[#F4F5F7] cursor-pointer'}"
                                            >
                                                <span>{cell.day}</span>
                                                {#if cell.isToday}
                                                    <span class="absolute bottom-1 h-1 w-1 rounded-full bg-[#FFC83D]"></span>
                                                {/if}
                                            </button>
                                        </div>
                                    {/if}
                                {/each}
                            </div>
                        </div>
                    {/if}
                </div>
            </div>

            <!-- Action Footer -->
            <div class="flex items-center justify-between gap-2.5 border-t border-[#EAEDF2] bg-[#F4F5F7]/70 px-5 pt-3 pb-[max(0.85rem,env(safe-area-inset-bottom))] sm:py-3.5">
                {#if mode === 'single'}
                    <div class="flex items-center gap-2">
                        <button
                            type="button"
                            on:click={selectTodaySingle}
                            disabled={isDateDisabled(todayStr)}
                            class="rounded-lg border border-[#DDE1EA] bg-white px-3 py-2 text-xs font-medium text-[#1F3FBF] hover:bg-[#EDF1FF] disabled:opacity-45 transition-colors cursor-pointer"
                        >
                            Hari ini
                        </button>
                        {#if clearable && !required && draftSingle}
                            <button
                                type="button"
                                on:click={clearSelection}
                                class="rounded-lg px-2.5 py-2 text-xs font-medium text-[#64748B] hover:text-red-600 transition-colors cursor-pointer"
                            >
                                Hapus
                            </button>
                        {/if}
                    </div>
                    <button
                        type="button"
                        on:click={closePicker}
                        class="rounded-lg border border-[#DDE1EA] bg-white px-4 py-2 text-xs font-medium text-[#475569] hover:bg-[#EAEDF2] transition-colors cursor-pointer"
                    >
                        Tutup
                    </button>
                {:else}
                    <button
                        type="button"
                        on:click={clearSelection}
                        disabled={!draftStart && !draftEnd}
                        class="rounded-lg border border-[#DDE1EA] bg-white px-3.5 py-2 text-xs font-medium text-[#475569] hover:bg-[#EAEDF2] disabled:opacity-45 transition-colors cursor-pointer"
                    >
                        Reset
                    </button>
                    <button
                        type="button"
                        on:click={applyRange}
                        disabled={!draftStart}
                        class="flex-1 sm:flex-none rounded-xl bg-[#1F3FBF] hover:bg-[#173199] px-5 py-2.5 text-xs font-semibold text-white transition-colors disabled:opacity-45 cursor-pointer tabular-nums"
                    >
                        {#if draftStart && draftEnd}
                            Terapkan ({draftDays} hari)
                        {:else if draftStart}
                            Terapkan (1 hari)
                        {:else}
                            Pilih tanggal
                        {/if}
                    </button>
                {/if}
            </div>
        </div>
    </div>
{/if}
