<script>
    import { userStore } from '$lib/features/auth/store';
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { api } from '$lib/shared/api';
    import { dashboardSummaryStore } from '$lib/features/dashboard/store';
    import { toast } from '$lib/shared/stores/toast';
    import Button from '$lib/shared/ui/button/Button.svelte';
    import { formatCurrency, formatLocations, getStatusBadge, getTripChecklist } from '$lib/shared/utils/utils';
    import { formatParticipantCount } from '$lib/shared/stores/master-data';

    // Granular Components
    import WelcomeBanner from '$lib/features/dashboard/ui/welcome/WelcomeBanner.svelte';
    import WelcomeContent from '$lib/features/dashboard/ui/welcome/WelcomeContent.svelte';
    import WelcomeActions from '$lib/features/dashboard/ui/welcome/WelcomeActions.svelte';
    import SkeletonPage from '$lib/shared/ui/loader/SkeletonPage.svelte';

    import StatsGrid from '$lib/features/dashboard/ui/stats/StatsGrid.svelte';
    import StatCard from '$lib/features/dashboard/ui/stats/StatCard.svelte';

    import RecentActivityCard from '$lib/features/dashboard/ui/recent/RecentActivityCard.svelte';
    import ActivityItem from '$lib/features/dashboard/ui/recent/ActivityItem.svelte';
    import EmptyActivity from '$lib/features/dashboard/ui/recent/EmptyActivity.svelte';

    import TimelineCalendar from '$lib/features/dashboard/ui/timeline/TimelineCalendar.svelte';
    import PieChart from '$lib/shared/ui/charts/PieChart.svelte';
    import SpendingTrendCard from '$lib/features/dashboard/ui/SpendingTrendCard.svelte';
    import TravelRouteMapCard from '$lib/features/dashboard/ui/TravelRouteMapCard.svelte';
    import QuickVerificationCard from '$lib/features/dashboard/ui/QuickVerificationCard.svelte';
    
    export let data;

    // Only show loading spinner if we don't have cached data yet
    let isFetchingStats = !$dashboardSummaryStore;

    // Helper for currency
    function formatIDR(amount) {
        return formatCurrency(amount);
    }

    // Compact currency for card display (shorter format for large numbers)
    function formatIDRCompact(amount) {
        if (amount >= 1_000_000_000) {
            const val = (amount / 1_000_000_000).toFixed(2);
            return `Rp ${val.replace('.', ',')} M`;
        }
        if (amount >= 100_000_000) {
            const val = (amount / 1_000_000).toFixed(1);
            return `Rp ${val.replace('.', ',')} Jt`;
        }
        return formatCurrency(amount);
    }

    // Reactive loader visibility based on store state
    $: isFetchingStats = !$dashboardSummaryStore;

    $: stats = $dashboardSummaryStore || {
        totalTrips: 0,
        activeTrips: 0,
        statusCompleted: 0,
        statusInProgress: 0,
        statusAssigned: 0,
        statusRejected: 0,
        reportCompleted: 0,
        reportPending: 0,
        recentRecords: [],
        budgets: []
    };

    // Staff-specific alerts: unread admin reminders + all pending & calendar reports for this staff
    let adminReminders = [];
    let staffPendingRecords = [];
    let staffAllRecords = [];

    // Finance Source Pagu Summary & Master Pagu Settings (Dalkot, Luar Kota, Luar Negeri)
    let financeSummary = null;
    let loadedFinanceYear = null;
    let masterSettings = {};
    let showBudgetValues = true;
    let paguModalOpen = false;
    let savingPagu = false;
    let paguForm = { dalkot: 0, luarKota: 0, luarNegeri: 0 };

    async function loadMasterSettings() {
        if (!$userStore?.loggedIn) return;
        try {
            const res = await api.getSettings();
            if (res && typeof res === 'object') {
                masterSettings = res;
            }
        } catch {
            // Optional setting fallback
        }
    }

    function openPaguModal() {
        paguForm = {
            dalkot: paguDalkot,
            luarKota: paguLuarKota,
            luarNegeri: paguLuarNegeri
        };
        paguModalOpen = true;
    }

    function parseRupiahInput(val) {
        const cleaned = String(val ?? '').replace(/[^0-9]/g, '');
        return cleaned ? Number(cleaned) : 0;
    }

    function formatRupiahPlain(val) {
        const num = Number(val || 0);
        return num > 0 ? num.toLocaleString('id-ID') : '';
    }

    async function savePaguSettings() {
        if (savingPagu) return;
        savingPagu = true;
        try {
            const payload = {
                [`budget_pagu_dalkot_${filterYear}`]: String(Math.max(0, Math.round(Number(paguForm.dalkot || 0)))),
                [`budget_pagu_luar_kota_${filterYear}`]: String(Math.max(0, Math.round(Number(paguForm.luarKota || 0)))),
                [`budget_pagu_luar_negeri_${filterYear}`]: String(Math.max(0, Math.round(Number(paguForm.luarNegeri || 0))))
            };
            await api.updateSettings(payload);
            masterSettings = { ...masterSettings, ...payload };
            paguModalOpen = false;
            toast.success(`Pagu anggaran tahun ${filterYear} berhasil disimpan.`);
        } catch (e) {
            toast.error(e?.message || 'Gagal menyimpan pagu anggaran.');
        } finally {
            savingPagu = false;
        }
    }

    // Dalkot & Per-Type Recent Activity Dashboard Data
    let dalkotRows = [];
    let dalkotSummary = { totalRecords: 0, totalOfficers: 0, totalSPJAmount: 0, totalRiilAmount: 0 };
    let luarKotaGroups = [];
    let luarNegeriGroups = [];

    function groupRecordsBySpd(rows) {
        const map = new Map();
        for (const r of rows || []) {
            const key = r.spd || r.id;
            if (!map.has(key)) {
                map.set(key, {
                    ...r,
                    employeesList: [r],
                    totalSpdCost: Number(r.totalCost || 0)
                });
            } else {
                const g = map.get(key);
                g.employeesList.push(r);
                g.totalSpdCost += Number(r.totalCost || 0);
            }
        }
        return [...map.values()];
    }

    function extractRecordsArray(res) {
        if (Array.isArray(res)) return res;
        if (Array.isArray(res?.data)) return res.data;
        if (Array.isArray(res?.records)) return res.records;
        return [];
    }

    async function loadDalkotDashboard() {
        if (!$userStore?.loggedIn) return;
        try {
            const [dalkotRes, recordsRes] = await Promise.all([
                api.getDalkotList().catch(() => null),
                api.getRecords().catch(() => [])
            ]);
            dalkotRows = dalkotRes?.rows || [];
            dalkotSummary = dalkotRes?.summary || { totalRecords: dalkotRows.length, totalOfficers: 0, totalSPJAmount: 0, totalRiilAmount: 0 };

            const allRecords = extractRecordsArray(recordsRes);
            const lkRaw = [];
            const lnRaw = [];
            for (const rec of allRecords) {
                const t = String(rec?.type || '').trim().toLowerCase();
                if (t === 'luar_negeri' || t === 'luar negeri') {
                    lnRaw.push(rec);
                } else if (t !== 'dalam_kota' && t !== 'dalam kota' && t !== 'dalkot') {
                    lkRaw.push(rec);
                }
            }
            const sortNewest = (a, b) => {
                const da = new Date(a?.startDate || a?.createdAt || 0).getTime();
                const db = new Date(b?.startDate || b?.createdAt || 0).getTime();
                if (db !== da) return db - da;
                return String(b?.spd || '').localeCompare(String(a?.spd || ''));
            };
            luarKotaGroups = groupRecordsBySpd(lkRaw).sort(sortNewest);
            luarNegeriGroups = groupRecordsBySpd(lnRaw).sort(sortNewest);
        } catch {
            dalkotRows = [];
            luarKotaGroups = [];
            luarNegeriGroups = [];
        }
    }

    $: dalkotDraftCount = dalkotRows.filter((r) => r.status === 'Draft').length;
    $: dalkotPendingCount = dalkotRows.filter((r) => r.status === 'Pending').length;
    $: dalkotSuccessCount = dalkotRows.filter((r) => r.status === 'Sukses').length;
    $: recentDalkotRows = dalkotRows.slice(0, 5);
    $: recentLuarKotaRows = luarKotaGroups.slice(0, 5);
    $: recentLuarNegeriRows = luarNegeriGroups.slice(0, 5);
    $: combinedTotalTrips = (luarKotaGroups.length + luarNegeriGroups.length > 0)
        ? (luarKotaGroups.length + luarNegeriGroups.length + dalkotRows.length)
        : (Number(totalTrips || 0) + (dalkotRows || []).length);
    $: totalPendingVerification =
        luarKotaGroups.filter((g) => g.status === 'Submitted').length +
        luarNegeriGroups.filter((g) => g.status === 'Submitted').length +
        dalkotPendingCount;

    function formatDalkotDate(dateStr) {
        if (!dateStr) return '-';
        try {
            return new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric' }).format(new Date(dateStr));
        } catch {
            return dateStr;
        }
    }

    async function loadFinanceSummary(year) {
        if (!$userStore?.loggedIn || !isFinanceOrAdmin) return;
        loadedFinanceYear = year;
        try {
            const res = await api.getFinanceSources(year);
            if (loadedFinanceYear === year) {
                financeSummary = res?.summary || null;
            }
        } catch {
            if (loadedFinanceYear === year) {
                financeSummary = null;
            }
        }
    }

    async function loadStaffAlerts() {
        if (!$userStore?.loggedIn || isFinanceOrAdmin) return;
        try {
            const [notifRes, pendingRes, allOwnRes] = await Promise.all([
                api.getNotifications(),
                api.getRecords({ report_status: 'Pending', limit: 20 }),
                api.getRecords({ limit: 50 })
            ]);
            adminReminders = (notifRes?.notifications || []).filter(
                (n) => !n.isRead && n.type === 'report_reminder'
            );
            const myEmail = ($userStore.email || '').toLowerCase();
            const myId = $userStore.id;
            const belongsToMe = (r) => {
                const recEmail = (r.email || r.employee?.email || '').toLowerCase();
                return (myId && r.employeeId === myId) || (myEmail && recEmail === myEmail) || (!r.employeeId && !recEmail);
            };
            const ownPending = extractRecordsArray(pendingRes).filter(
                (r) => r.status !== 'Rejected' && r.reportStatus !== 'Completed' && belongsToMe(r)
            );
            staffPendingRecords = [...new Map(ownPending.map((item) => [item.spd || item.id, item])).values()];

            const ownAll = extractRecordsArray(allOwnRes).filter((r) => r.status !== 'Rejected' && belongsToMe(r));
            staffAllRecords = [...new Map(ownAll.map((item) => [item.spd || item.id, item])).values()];
        } catch {
            // Keep dashboard resilient if secondary alert fetch fails
        }
    }

    async function handleOpenReminder(notif) {
        try {
            await api.markNotificationRead(notif.id);
            adminReminders = adminReminders.filter((n) => n.id !== notif.id);
        } catch {
            // Ignore
        }
        if (notif.link) {
            goto(notif.link);
        }
    }

    async function handleMarkReminderRead(notif) {
        try {
            await api.markNotificationRead(notif.id);
            adminReminders = adminReminders.filter((n) => n.id !== notif.id);
        } catch {
            // Ignore
        }
    }

    onMount(() => {
        // Let the non-blocking +page.ts handle the data fetching (Stale-While-Revalidate).
        // If the store is populated, we hide the loader instantly.
        if ($dashboardSummaryStore) {
            isFetchingStats = false;
        }
        loadStaffAlerts();
        loadDalkotDashboard();
        loadMasterSettings();
    });

    $: totalTrips = stats.totalTrips;
    $: activeTrips = stats.activeTrips;
    
    // Server-Side Chart Data
    $: statusData = [
        { label: 'Selesai', value: stats.statusCompleted, color: '#10b981' },
        { label: 'Dalam Proses', value: stats.statusInProgress, color: '#f97316' },
        { label: 'Ditugaskan', value: stats.statusAssigned, color: '#eab308' },
        { label: 'Ditolak', value: stats.statusRejected, color: '#ef4444' }
    ].filter(d => d.value > 0);

    $: reportData = [
         { label: 'Laporan Selesai', value: stats.reportCompleted, color: '#3b82f6' },
         { label: 'Belum Lapor', value: stats.reportPending, color: '#a855f7' }
    ].filter(d => d.value > 0);

    $: hasChartData = statusData.length > 0 || reportData.length > 0;
    let activeStatusChart = 'pengajuan'; // 'pengajuan' | 'laporan'
    let activeActivityTab = 'luar_kota'; // 'luar_kota' | 'luar_negeri' | 'dalkot'
    $: activeStatusChartData = activeStatusChart === 'pengajuan' ? statusData : reportData;
    $: totalStatusCount = statusData.reduce((sum, item) => sum + Number(item.value || 0), 0);
    $: totalReportCount = reportData.reduce((sum, item) => sum + Number(item.value || 0), 0);
    $: hasSpendingAnalytics =
        (stats.spendingBreakdown || []).length > 0 ||
        (stats.monthlyTrend || []).some((m) => Number(m?.total || 0) > 0) ||
        (stats.topDestinations || []).length > 0;

    // Recent Records
    $: recentRecords = stats.recentRecords.map((r, i) => ({ ...r, nomorSpdPetugas: String(i+1).padStart(3, '0') }));
    $: newAssignments = stats.statusAssigned;
    $: pendingReports = stats.reportPending;
    $: myUniqueTrips = [...new Map(stats.recentRecords.map(item => [item.spd, item])).values()];
    $: myCalendarTrips = [...new Map([...staffAllRecords, ...myUniqueTrips].map(item => [item.spd || item.id, item])).values()];

    // --- Budget Filter Logic ---
    const currentDate = new Date();
    let filterMonth = 0; // 0 = Semua Bulan
    let filterYear = currentDate.getFullYear();

    const monthNames = [
        'Semua Bulan', 'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
        'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
    ];

    $: availableYears = (() => {
        const years = new Set();
        years.add(currentDate.getFullYear());
        (stats.budgets || []).forEach(b => years.add(b.year));
        (stats.categoryBudgets || []).forEach(b => years.add(b.year));
        return [...years].sort((a, b) => b - a);
    })();

    $: filteredTotalCost = (stats.budgets || []).reduce((acc, b) => {
        const yearMatch = b.year === filterYear;
        const monthMatch = filterMonth === 0 || b.month === filterMonth;
        
        if (yearMatch && monthMatch) {
            return acc + b.total;
        }
        return acc;
    }, 0);

    function aggregateCategoryBudget(category) {
        const rows = Array.isArray(stats.categoryBudgets) ? stats.categoryBudgets : [];
        let total = 0;
        let count = 0;
        for (const item of rows) {
            if (item.category !== category) continue;
            if (item.year !== filterYear) continue;
            if (filterMonth !== 0 && item.month !== filterMonth) continue;
            total += Number(item.total || 0);
            count += Number(item.count || 0);
        }
        return { total, count };
    }

    $: hasServerCategoryBudgets = Array.isArray(stats.categoryBudgets) && stats.categoryBudgets.length > 0;
    $: fallbackDalkotFiltered = dalkotRows.reduce((acc, row) => {
        if (!row?.serviceDate || row.status === 'Ditolak') return acc;
        const dt = new Date(row.serviceDate);
        if (isNaN(dt.getTime())) return acc;
        if (dt.getFullYear() !== filterYear) return acc;
        if (filterMonth !== 0 && dt.getMonth() + 1 !== filterMonth) return acc;
        acc.total += Number(row.totalSPJAmount || 0) + Number(row.totalRiilAmount || 0);
        acc.count += 1;
        return acc;
    }, { total: 0, count: 0 });

    $: dalkotBudgetStats = hasServerCategoryBudgets ? aggregateCategoryBudget('dalkot') : fallbackDalkotFiltered;
    $: luarKotaBudgetStats = hasServerCategoryBudgets
        ? aggregateCategoryBudget('luar_kota')
        : { total: filteredTotalCost, count: totalTrips };
    $: luarNegeriBudgetStats = hasServerCategoryBudgets
        ? aggregateCategoryBudget('luar_negeri')
        : { total: 0, count: 0 };

    $: totalBudgetRealization = dalkotBudgetStats.total + luarKotaBudgetStats.total + luarNegeriBudgetStats.total;
    $: totalBudgetCount = dalkotBudgetStats.count + luarKotaBudgetStats.count + luarNegeriBudgetStats.count;

    $: isFinanceOrAdmin = $userStore.role === 'super_admin' || $userStore.role === 'tim_keuangan' || $userStore.role === 'kasubag';
    $: if ($userStore?.loggedIn && isFinanceOrAdmin && filterYear && loadedFinanceYear !== filterYear) {
        loadFinanceSummary(filterYear);
    }

    function recordMatchesCurrentUser(rec) {
        const myId = $userStore?.id;
        const myEmail = String($userStore?.email || '').toLowerCase();
        const myName = String($userStore?.name || '').toLowerCase().trim();
        const list = Array.isArray(rec?.employeesList) && rec.employeesList.length > 0 ? rec.employeesList : [rec];
        return list.some((r) => {
            const recEmail = String(r?.email || r?.employee?.email || '').toLowerCase();
            const recName = String(r?.employee?.name || '').toLowerCase().trim();
            return (
                (myId && (String(r?.employeeId) === String(myId) || String(r?.creatorId) === String(myId))) ||
                (myEmail && recEmail === myEmail) ||
                (myName && recName === myName)
            );
        });
    }

    function dalkotMatchesCurrentUser(row) {
        const myId = $userStore?.id;
        const myName = String($userStore?.name || '').toLowerCase().trim();
        const officers = Array.isArray(row?.officers) ? row.officers : [];
        if (officers.length === 0) return true;
        return officers.some((o) => {
            const oName = String(o?.name || '').toLowerCase().trim();
            return (myId && o?.employeeId && String(o.employeeId) === String(myId)) || (myName && oName === myName);
        });
    }

    $: mapLuarKotaGroups = isFinanceOrAdmin
        ? luarKotaGroups
        : luarKotaGroups.filter(recordMatchesCurrentUser);
    $: mapLuarNegeriGroups = isFinanceOrAdmin
        ? luarNegeriGroups
        : luarNegeriGroups.filter(recordMatchesCurrentUser);
    $: mapDalkotRows = isFinanceOrAdmin
        ? dalkotRows
        : dalkotRows.filter(dalkotMatchesCurrentUser);

    async function handleQuickVerified() {
        await Promise.all([
            loadDalkotDashboard(),
            api
                .getDashboardSummary()
                .then((res) => {
                    if (res) dashboardSummaryStore.set(res);
                })
                .catch(() => {})
        ]);
        if (isFinanceOrAdmin && filterYear) {
            loadedFinanceYear = null;
            loadFinanceSummary(filterYear);
        }
    }

    $: paguTotalFunds = Number(financeSummary?.totalFunds || 0);
    $: paguDalkot = Number(masterSettings?.[`budget_pagu_dalkot_${filterYear}`] || 0);
    $: paguLuarKota = Number(masterSettings?.[`budget_pagu_luar_kota_${filterYear}`] || 0);
    $: paguLuarNegeri = Number(masterSettings?.[`budget_pagu_luar_negeri_${filterYear}`] || 0);
    $: sumCategoryPagu = paguDalkot + paguLuarKota + paguLuarNegeri;
    $: paguTotalAnggaran = sumCategoryPagu > 0 ? sumCategoryPagu : paguTotalFunds;
    const formatPercentLabel = (val) => {
        const n = Number(val || 0);
        if (!Number.isFinite(n) || n <= 0) return '0%';
        return `${Number.isInteger(n) ? n : n.toFixed(1)}%`;
    };
    $: paguRemaining = Math.max(paguTotalAnggaran - totalBudgetRealization, 0);
    $: absorptionPercentExact = paguTotalAnggaran > 0
        ? Number(((totalBudgetRealization / paguTotalAnggaran) * 100).toFixed(1))
        : 0;
    $: absorptionPercent = Math.min(100, absorptionPercentExact);
    $: dalkotAbsorptionExact = paguDalkot > 0 ? Number(((dalkotBudgetStats.total / paguDalkot) * 100).toFixed(1)) : 0;
    $: luarKotaAbsorptionExact = paguLuarKota > 0 ? Number(((luarKotaBudgetStats.total / paguLuarKota) * 100).toFixed(1)) : 0;
    $: luarNegeriAbsorptionExact = paguLuarNegeri > 0 ? Number(((luarNegeriBudgetStats.total / paguLuarNegeri) * 100).toFixed(1)) : 0;
    $: dalkotAbsorption = Math.min(100, dalkotAbsorptionExact);
    $: luarKotaAbsorption = Math.min(100, luarKotaAbsorptionExact);
    $: luarNegeriAbsorption = Math.min(100, luarNegeriAbsorptionExact);
    $: staffReportAlertItems = (() => {
        const mergedMap = new Map();
        for (const r of [...staffPendingRecords, ...(myUniqueTrips || [])]) {
            if (!r || r.status === 'Rejected' || r.reportStatus === 'Completed') continue;
            const key = r.spd || r.id;
            if (!mergedMap.has(key)) mergedMap.set(key, r);
        }
        return [...mergedMap.values()]
            .map((r) => ({ record: r, checklist: getTripChecklist(r) }))
            .filter((item) => item.record.reportStatus !== 'Completed' || (item.checklist.isTripEnded && (item.checklist.missingSteps.length > 0 || item.checklist.missingFiles.length > 0)))
            .sort((a, b) => Number(b.checklist.isTripEnded) - Number(a.checklist.isTripEnded));
    })();

    // Description text based on filter
    $: budgetDescription = filterMonth === 0 
        ? `Realisasi belanja tahun ${filterYear}` 
        : `Realisasi ${monthNames[filterMonth]} ${filterYear}`;

    let showMonthDropdown = false;
    let showYearDropdown = false;

    function selectMonth(m) {
        filterMonth = m;
        showMonthDropdown = false;
    }

    function selectYear(y) {
        filterYear = y;
        showYearDropdown = false;
    }

    function resetFilter() {
        filterMonth = 0;
        filterYear = currentDate.getFullYear();
        showMonthDropdown = false;
        showYearDropdown = false;
    }

    function toggleMonthDropdown() {
        showMonthDropdown = !showMonthDropdown;
        showYearDropdown = false;
    }

    function toggleYearDropdown() {
        showYearDropdown = !showYearDropdown;
        showMonthDropdown = false;
    }

    function handleClickOutside(e) {
        const target = e.target;
        if (!target.closest('.budget-dropdown-wrapper')) {
            showMonthDropdown = false;
            showYearDropdown = false;
        }
    }
</script>


<div class="space-y-6 relative">
    {#if isFetchingStats}
        <div class="absolute inset-0 z-40 bg-[#F4F5F7]">
            <SkeletonPage variant="dashboard" />
        </div>
    {/if}
    <!-- 1. Welcome Section (Organism) -->
    <WelcomeBanner role={$userStore.role}>
        <WelcomeContent role={$userStore.role} />
        
        <WelcomeActions>
            <a href="/dashboard/pengajuan/new" class="w-full md:w-auto">
                <Button class="w-full md:w-auto bg-[#FFC83D] text-[#111827] hover:bg-[#EAB308] border-0 font-semibold h-9 px-4 rounded-full transition-colors whitespace-nowrap cursor-pointer">
                    Ajukan perjalanan
                </Button>
            </a>
            {#if isFinanceOrAdmin}
                 <a href="/dashboard/admin/perdin" class="w-full md:w-auto">
                    <Button variant="outline" class="w-full md:w-auto bg-white border-[#DDE1EA] text-[#111827] hover:bg-[#EAEDF2] h-9 px-4 rounded-lg transition-colors whitespace-nowrap cursor-pointer">
                       Verifikasi &amp; biaya
                    </Button>
                 </a>
            {/if}
        </WelcomeActions>
    </WelcomeBanner>

    <!-- 1.5 Peringatan Admin & Notifikasi Segera Selesaikan Laporan (Sisi Akun Staff Masing-Masing) -->
    {#if !isFinanceOrAdmin}
        {#if adminReminders.length > 0}
            <div class="rounded-xl border border-red-200 bg-red-50/60 p-5 space-y-3">
                <div class="flex items-start gap-3">
                    <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-red-600 text-white">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                        </svg>
                    </div>
                    <div>
                        <h3 class="text-sm font-medium text-red-950">
                            Ada {adminReminders.length} pengingat penyelesaian laporan
                        </h3>
                        <p class="text-xs text-red-800/90 mt-0.5">
                            Tim keuangan meminta kelengkapan laporan untuk perjalanan berikut
                        </p>
                    </div>
                </div>
                <div class="space-y-2">
                    {#each adminReminders as notif (notif.id)}
                        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-lg border border-red-200/80 bg-white px-4 py-3">
                            <div class="min-w-0">
                                <div class="text-xs font-medium text-[#111827]">{notif.title}</div>
                                <div class="text-xs text-[#475569] mt-0.5 leading-relaxed">{notif.message}</div>
                                <div class="font-mono text-[11px] text-[#64748B] mt-1">
                                    {notif.actorName || 'Tim Keuangan'} • {new Date(notif.createdAt).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' })}
                                </div>
                            </div>
                            <div class="flex items-center gap-2 shrink-0">
                                <button
                                    type="button"
                                    on:click={() => handleOpenReminder(notif)}
                                    class="inline-flex items-center justify-center px-3 py-1.5 rounded-lg bg-red-600 hover:bg-red-700 text-white text-xs font-medium transition-colors cursor-pointer"
                                >
                                    Buka laporan
                                </button>
                                <button
                                    type="button"
                                    on:click={() => handleMarkReminderRead(notif)}
                                    class="inline-flex items-center justify-center px-3 py-1.5 rounded-lg border border-[#DDE1EA] bg-white hover:bg-[#EAEDF2] text-[#475569] text-xs font-medium transition-colors cursor-pointer"
                                >
                                    Tandai dibaca
                                </button>
                            </div>
                        </div>
                    {/each}
                </div>
            </div>
        {/if}

        {#if staffReportAlertItems.length > 0}
            <div class="rounded-xl border border-amber-200 bg-amber-50/60 p-5 space-y-3">
                <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                    <div class="flex items-start gap-3">
                        <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-amber-600 text-white">
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                            </svg>
                        </div>
                        <div>
                            <h3 class="text-sm font-medium text-amber-950">
                                Ada {staffReportAlertItems.length} laporan yang belum lengkap
                            </h3>
                            <p class="text-xs text-amber-900/80 mt-0.5">
                                Lengkapi isi laporan dan berkas pendukung pada perjalanan berikut
                            </p>
                        </div>
                    </div>
                    <a
                        href="/dashboard/laporan"
                        class="shrink-0 inline-flex items-center justify-center rounded-lg border border-amber-300 bg-white px-3 py-1.5 text-xs font-medium text-amber-900 hover:bg-amber-100/70 transition-colors self-start sm:self-center"
                    >
                        Semua laporan
                    </a>
                </div>
                <div class="space-y-2">
                    {#each staffReportAlertItems.slice(0, 5) as { record, checklist }}
                        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-lg border border-amber-200/80 bg-white px-4 py-3">
                            <div class="min-w-0">
                                <div class="flex flex-wrap items-center gap-2">
                                    <span class="font-mono text-xs font-medium text-[#111827]">{record.spd || 'Perjadin'}</span>
                                    <span class="text-xs font-medium text-[#111827]">{record.purpose || record.location}</span>
                                    {#if checklist.isTripEnded}
                                        <span class="rounded bg-red-50 border border-red-200 text-red-700 px-1.5 py-0.5 text-[11px] font-medium">
                                            Perjalanan selesai
                                        </span>
                                    {:else}
                                        <span class="rounded bg-amber-50 border border-amber-200 text-amber-800 px-1.5 py-0.5 text-[11px] font-medium">
                                            Belum lengkap
                                        </span>
                                    {/if}
                                </div>
                                <div class="text-xs text-[#475569] mt-1">
                                    {#if checklist.missingSteps.length > 0 || checklist.missingFiles.length > 0}
                                        Kurang: {[...checklist.missingSteps, ...checklist.missingFiles].join(' • ')}
                                    {:else}
                                        Status laporan masih menunggu, cek kembali kelengkapannya
                                    {/if}
                                </div>
                            </div>
                            <a
                                href="/dashboard/laporan/{encodeURIComponent(record.spd || '')}"
                                class="shrink-0 inline-flex items-center justify-center px-3.5 py-2 rounded-xl bg-amber-600 hover:bg-amber-700 text-white text-xs font-semibold transition-colors"
                            >
                                Selesaikan Laporan
                            </a>
                        </div>
                    {/each}
                </div>
            </div>
        {/if}

        {#if newAssignments > 0}
        <div class="rounded-2xl border border-blue-100 bg-white p-5 shadow-[0_2px_12px_rgba(15,23,42,0.035)] flex flex-col md:flex-row items-center justify-between gap-4">
            <div class="flex items-center gap-4 w-full md:w-auto">
                <div class="h-11 w-11 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center shrink-0 ring-1 ring-blue-100">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
                    </svg>
                </div>
                <div>
                    <h3 class="text-sm font-bold text-slate-900">Anda memiliki {newAssignments} Penugasan / Pengajuan</h3>
                    <p class="text-slate-500 text-xs mt-0.5">Silakan pantau status verifikasi dan kelengkapan laporan Anda.</p>
                </div>
            </div>
            
            <div class="w-full md:w-auto shrink-0">
                <a href="/dashboard/laporan?from=notif" class="inline-flex w-full md:w-auto items-center justify-center px-4 py-2 text-xs font-semibold text-white bg-[#1F3FBF] hover:bg-[#173199] rounded-xl transition-colors">
                    Lihat Detail
                </a>
            </div>
        </div>
        {:else if totalTrips > 0 && staffReportAlertItems.length === 0 && adminReminders.length === 0}
        <div class="bg-white border border-[#DDE1EA] rounded-xl p-5 flex flex-col sm:flex-row items-center justify-between gap-4 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
            <div class="flex items-center gap-3.5 text-center sm:text-left">
                <div class="h-9 w-9 rounded-lg bg-emerald-50 text-emerald-700 flex items-center justify-center border border-emerald-200/70 shrink-0">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                    </svg>
                </div>
                <div>
                    <h3 class="text-sm font-medium text-[#111827]">Semua laporan sudah lengkap</h3>
                    <p class="text-[#64748B] text-xs mt-0.5">Tidak ada berkas perjalanan dinas yang masih tertunda</p>
                </div>
            </div>
            <div class="w-full sm:w-auto">
                <a href="/dashboard/laporan" class="inline-flex w-full sm:w-auto items-center justify-center px-3.5 py-2 text-xs font-medium text-[#111827] bg-[#EDF1FF] hover:bg-[#e1e8f7] rounded-lg transition-colors">
                    Lihat riwayat perjalanan
                </a>
            </div>
        </div>
        {/if}
    {/if}

    <!-- 2. Ringkasan Anggaran (Total, Dalkot, Luar Kota, Luar Negeri) -->
    {#if isFinanceOrAdmin}
    <section class="space-y-3">
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5">
            <div>
                <h2 class="text-[15px] font-medium text-[#111827]">Ringkasan anggaran</h2>
                <p class="text-xs text-[#64748B] mt-0.5">{budgetDescription} — Dalam Kota, Luar Kota, dan Luar Negeri</p>
            </div>
            <!-- svelte-ignore a11y-click-events-have-key-events -->
            <!-- svelte-ignore a11y-no-static-element-interactions -->
            <div class="flex items-center gap-1.5 flex-wrap" on:click|stopPropagation>
                <!-- Month Dropdown -->
                <div class="budget-dropdown-wrapper">
                    <button type="button" class="budget-pill" on:click={toggleMonthDropdown}>
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3 opacity-70" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" /></svg>
                        <span>{filterMonth === 0 ? 'Semua Bulan' : monthNames[filterMonth]}</span>
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-2.5 w-2.5 opacity-60 transition-transform" class:rotate-180={showMonthDropdown} fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M19 9l-7 7-7-7" /></svg>
                    </button>
                    {#if showMonthDropdown}
                        <div class="budget-dropdown-panel">
                            <div class="budget-dropdown-grid">
                                {#each monthNames as name, i}
                                    <button 
                                        type="button"
                                        class="budget-dropdown-item" 
                                        class:active={filterMonth === i}
                                        on:click={() => selectMonth(i)}
                                    >
                                        {i === 0 ? 'Semua' : name.substring(0, 3)}
                                    </button>
                                {/each}
                            </div>
                        </div>
                    {/if}
                </div>

                <!-- Year Dropdown -->
                <div class="budget-dropdown-wrapper">
                    <button type="button" class="budget-pill" on:click={toggleYearDropdown}>
                        <span>{filterYear}</span>
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-2.5 w-2.5 opacity-60 transition-transform" class:rotate-180={showYearDropdown} fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M19 9l-7 7-7-7" /></svg>
                    </button>
                    {#if showYearDropdown}
                        <div class="budget-dropdown-panel budget-dropdown-panel-sm">
                            {#each availableYears as year}
                                <button 
                                    type="button"
                                    class="budget-dropdown-item-row" 
                                    class:active={filterYear === year}
                                    on:click={() => selectYear(year)}
                                >
                                    {year}
                                </button>
                            {/each}
                        </div>
                    {/if}
                </div>

                {#if filterMonth !== 0 || filterYear !== currentDate.getFullYear()}
                    <button 
                        type="button"
                        class="budget-filter-reset"
                        on:click={resetFilter}
                        title="Reset filter"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                    </button>
                {/if}

                <button
                    type="button"
                    class="budget-pill"
                    on:click={() => (showBudgetValues = !showBudgetValues)}
                    title={showBudgetValues ? 'Sembunyikan nominal anggaran' : 'Tampilkan nominal anggaran'}
                >
                    {#if showBudgetValues}
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 opacity-75" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
                        </svg>
                        <span>Sembunyikan</span>
                    {:else}
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 opacity-75" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                            <path stroke-linecap="round" stroke-linejoin="round" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                        </svg>
                        <span>Tampilkan</span>
                    {/if}
                </button>

                <button
                    type="button"
                    class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-semibold text-slate-700 hover:bg-slate-50 hover:border-slate-300 transition-colors cursor-pointer"
                    on:click={openPaguModal}
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-[#111827]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                    </svg>
                    Atur Pagu
                </button>
            </div>
        </div>

        <StatsGrid>
            <!-- 1. Total Anggaran -->
            <StatCard 
                title="Total Anggaran" 
                value={formatIDR(totalBudgetRealization)} 
                description={`${totalBudgetCount} kegiatan tercatat${paguTotalAnggaran > 0 && showBudgetValues ? ` · ${formatPercentLabel(absorptionPercentExact)} terserap` : ''}`} 
                iconColor="emerald"
                textColorClass="text-slate-900 font-mono tabular-nums"
                isSecret={true}
                revealed={showBudgetValues}
                autoShrink={true}
            >
                <div slot="icon">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                </div>

                <div slot="meta" let:isRevealed>
                    <div class="space-y-2">
                        {#if paguTotalAnggaran > 0}
                            <a
                                href="/dashboard/keuangan/sumber-dana"
                                class="block group/pagu space-y-1.5"
                                title="Buka halaman Sumber Dana"
                            >
                                <div class="flex items-center justify-between gap-2 text-[11px] font-medium">
                                    <span class="text-slate-500">Serapan Total</span>
                                    <span class="tabular-nums font-bold {absorptionPercentExact > 100 ? 'text-rose-600' : 'text-emerald-700'}">
                                        {isRevealed ? formatPercentLabel(absorptionPercentExact) : '••%'}
                                    </span>
                                </div>
                                <div class="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
                                    <div
                                        class="h-full rounded-full transition-colors duration-300 {absorptionPercentExact > 100 ? 'bg-rose-500' : 'bg-emerald-500'}"
                                        style="width: {absorptionPercent}%"
                                    ></div>
                                </div>
                                <div class="flex items-center justify-between gap-2 text-[11px] font-medium text-slate-500">
                                    <span class="truncate group-hover/pagu:text-emerald-700 transition-colors">
                                        Pagu: <strong class="font-semibold text-slate-700 tabular-nums">{isRevealed ? formatIDRCompact(paguTotalAnggaran) : '••••••'}</strong>
                                    </span>
                                    <span class="shrink-0 tabular-nums text-emerald-700 font-semibold">
                                        {isRevealed ? `Sisa ${formatIDRCompact(paguRemaining)}` : '••••'}
                                    </span>
                                </div>
                            </a>
                        {/if}
                        <a href="/dashboard/admin/perdin" class="inline-flex items-center text-[11px] font-medium text-emerald-700 hover:underline">
                            Lihat semua rincian →
                        </a>
                    </div>
                </div>
            </StatCard>

            <!-- 2. Anggaran Dalam Kota -->
            <StatCard 
                title="Anggaran Dalam Kota" 
                value={formatIDR(dalkotBudgetStats.total)} 
                description={`${dalkotBudgetStats.count} kegiatan dalam kota`} 
                iconColor="blue"
                textColorClass="text-slate-900 font-mono tabular-nums"
                isSecret={true}
                revealed={showBudgetValues}
                autoShrink={true}
            >
                <div slot="icon">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
                    </svg>
                </div>

                <div slot="meta" let:isRevealed>
                    <div class="space-y-2">
                        {#if paguDalkot > 0}
                            <div class="space-y-1.5">
                                <div class="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
                                    <div class="h-full rounded-full bg-[#1F3FBF] transition-colors duration-300" style="width: {dalkotAbsorption}%"></div>
                                </div>
                                <div class="flex items-center justify-between gap-2 text-[11px] font-medium text-slate-500">
                                    <span class="truncate">
                                        Pagu: <strong class="font-semibold text-slate-700 tabular-nums">{isRevealed ? formatIDRCompact(paguDalkot) : '••••••'}</strong>
                                    </span>
                                    <span class="shrink-0 tabular-nums text-blue-700 font-semibold">
                                        {isRevealed ? formatPercentLabel(dalkotAbsorptionExact) : '••%'}
                                    </span>
                                </div>
                            </div>
                        {/if}
                        <a href="/dashboard/admin/perdin?type=dalkot" class="inline-flex items-center text-[11px] font-medium text-blue-700 hover:underline">
                            Lihat rincian Dalam Kota →
                        </a>
                    </div>
                </div>
            </StatCard>

            <!-- 3. Anggaran Luar Kota -->
            <StatCard 
                title="Anggaran Luar Kota" 
                value={formatIDR(luarKotaBudgetStats.total)} 
                description={`${luarKotaBudgetStats.count} perjalanan luar kota`} 
                iconColor="amber"
                textColorClass="text-slate-900 font-mono tabular-nums"
                isSecret={true}
                revealed={showBudgetValues}
                autoShrink={true}
            >
                <div slot="icon">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                        <path stroke-linecap="round" stroke-linejoin="round" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
                    </svg>
                </div>

                <div slot="meta" let:isRevealed>
                    <div class="space-y-2">
                        {#if paguLuarKota > 0}
                            <div class="space-y-1.5">
                                <div class="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
                                    <div class="h-full rounded-full bg-amber-500 transition-colors duration-300" style="width: {luarKotaAbsorption}%"></div>
                                </div>
                                <div class="flex items-center justify-between gap-2 text-[11px] font-medium text-slate-500">
                                    <span class="truncate">
                                        Pagu: <strong class="font-semibold text-slate-700 tabular-nums">{isRevealed ? formatIDRCompact(paguLuarKota) : '••••••'}</strong>
                                    </span>
                                    <span class="shrink-0 tabular-nums text-amber-700 font-semibold">
                                        {isRevealed ? formatPercentLabel(luarKotaAbsorptionExact) : '••%'}
                                    </span>
                                </div>
                            </div>
                        {/if}
                        <a href="/dashboard/admin/perdin?type=luar_kota" class="inline-flex items-center text-[11px] font-medium text-amber-700 hover:underline">
                            Lihat rincian Luar Kota →
                        </a>
                    </div>
                </div>
            </StatCard>

            <!-- 4. Anggaran Luar Negeri -->
            <StatCard 
                title="Anggaran Luar Negeri" 
                value={formatIDR(luarNegeriBudgetStats.total)} 
                description={`${luarNegeriBudgetStats.count} perjalanan luar negeri`} 
                iconColor="purple"
                textColorClass="text-slate-900 font-mono tabular-nums"
                isSecret={true}
                revealed={showBudgetValues}
                autoShrink={true}
            >
                <div slot="icon">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                </div>

                <div slot="meta" let:isRevealed>
                    <div class="space-y-2">
                        {#if paguLuarNegeri > 0}
                            <div class="space-y-1.5">
                                <div class="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
                                    <div class="h-full rounded-full bg-violet-600 transition-colors duration-300" style="width: {luarNegeriAbsorption}%"></div>
                                </div>
                                <div class="flex items-center justify-between gap-2 text-[11px] font-medium text-slate-500">
                                    <span class="truncate">
                                        Pagu: <strong class="font-semibold text-slate-700 tabular-nums">{isRevealed ? formatIDRCompact(paguLuarNegeri) : '••••••'}</strong>
                                    </span>
                                    <span class="shrink-0 tabular-nums text-violet-700 font-semibold">
                                        {isRevealed ? formatPercentLabel(luarNegeriAbsorptionExact) : '••%'}
                                    </span>
                                </div>
                            </div>
                        {/if}
                        <a href="/dashboard/admin/perdin?type=luar_negeri" class="inline-flex items-center text-[11px] font-medium text-violet-700 hover:underline">
                            Lihat rincian Luar Negeri →
                        </a>
                    </div>
                </div>
            </StatCard>
        </StatsGrid>
    </section>
    {/if}

    <!-- 2.2 Ringkasan Aktivitas Perjalanan -->
    {#if isFinanceOrAdmin}
        <div class="rounded-xl border border-[#DDE1EA] bg-white shadow-[0_1px_2px_rgba(28,25,23,0.04)] grid grid-cols-1 sm:grid-cols-3 divide-y sm:divide-y-0 sm:divide-x divide-[#EAEDF2]">
            <div class="flex items-center justify-between gap-3 px-5 py-3.5">
                <div class="min-w-0">
                    <span class="block text-xs font-medium text-[#475569]">Total perjalanan</span>
                    <span class="block text-[11px] text-[#64748B] truncate">
                        {dalkotRows.length} Dalam Kota • {luarKotaGroups.length} Luar Kota • {luarNegeriGroups.length} Luar Negeri
                    </span>
                </div>
                <span class="font-mono text-2xl font-medium text-[#111827] tabular-nums shrink-0">{combinedTotalTrips}</span>
            </div>
            <a href="/dashboard/admin/perdin" class="flex items-center justify-between gap-3 px-5 py-3.5 hover:bg-[#F4F5F7] transition-colors">
                <div class="min-w-0">
                    <span class="block text-xs font-medium text-[#475569]">Menunggu verifikasi</span>
                    <span class="block text-[11px] text-[#64748B]">Siap diperiksa dan dipilih GUP/LS</span>
                </div>
                <span class="font-mono text-2xl font-medium text-[#111827] tabular-nums shrink-0">{totalPendingVerification}</span>
            </a>
            <div class="flex items-center justify-between gap-3 px-5 py-3.5">
                <div class="min-w-0">
                    <span class="block text-xs font-medium text-[#475569]">Laporan tertunda</span>
                    <span class="block text-[11px] text-[#64748B]">Belum melengkapi berkas</span>
                </div>
                <span class="font-mono text-2xl font-medium text-[#475569] tabular-nums shrink-0">{pendingReports}</span>
            </div>
        </div>
    {:else}
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-5 w-full">
            <StatCard 
                title="Total Perjalanan" 
                value={totalTrips} 
                description="Kegiatan tercatat tahun ini" 
                iconColor="blue"
                textColorClass="text-slate-900 font-mono tabular-nums"
            >
                <div slot="icon">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8" />
                    </svg>
                </div>
            </StatCard>

            <StatCard 
                title="Sedang Berjalan" 
                value={activeTrips} 
                description="Tim aktif di lapangan" 
                iconColor="amber"
                textColorClass="text-slate-900 font-mono tabular-nums"
            >
                <div slot="icon">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                </div>
            </StatCard>

            <StatCard
                title="Laporan Tertunda"
                value={pendingReports}
                description="Menunggu kelengkapan dokumen"
                iconColor="purple"
                textColorClass="text-slate-900 font-mono tabular-nums"
            >
                <div slot="icon">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                    </svg>
                </div>
            
                <div slot="action">
                    {#if pendingReports > 0}
                    <a href="/dashboard/laporan?from=notif" class="inline-flex items-center justify-center px-3 py-1.5 text-[10px] font-bold tracking-wide text-violet-700 bg-violet-50 hover:bg-violet-100 border border-violet-200/80 rounded-lg transition-colors">
                        LIHAT <span class="sr-only">Laporan Pending</span>
                    </a>
                    {/if}
                </div>
            </StatCard>
        </div>
    {/if}

    <!-- 2.3 Quick Direct Verification Card (Admin, Tim Keuangan & Kasubag) -->
    {#if isFinanceOrAdmin}
        <QuickVerificationCard
            {luarKotaGroups}
            {luarNegeriGroups}
            {dalkotRows}
            userRole={$userStore.role || ''}
            on:verified={handleQuickVerified}
        />
    {:else}
        <!-- Staff Dashboard: Full-Width Interactive Travel History Map Card (Click Pin for Details) -->
        <TravelRouteMapCard
            luarKotaGroups={mapLuarKotaGroups}
            luarNegeriGroups={mapLuarNegeriGroups}
            dalkotRows={mapDalkotRows}
            isAdmin={false}
        />
    {/if}

    <!-- 2.5 Paired Charts Row: Status Pengajuan/Laporan (4 cols) + Analisis & Tren (8 cols) -->
    {#if isFinanceOrAdmin && (hasChartData || hasSpendingAnalytics || dalkotRows.length > 0)}
        <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-stretch">
            {#if hasChartData}
                <section class="{hasSpendingAnalytics || dalkotRows.length > 0 ? 'lg:col-span-4' : 'lg:col-span-12'} rounded-xl border border-[#DDE1EA] bg-white shadow-[0_1px_2px_rgba(28,25,23,0.04)] overflow-hidden flex flex-col">
                    <div class="px-5 py-4 border-b border-slate-100 space-y-3">
                        <div class="flex items-start justify-between gap-2">
                            <div>
                                <h3 class="text-[15px] font-semibold text-slate-900">
                                    {activeStatusChart === 'pengajuan' ? 'Status Pengajuan' : 'Status Laporan'}
                                </h3>
                                <p class="text-xs text-slate-500 mt-0.5">
                                    {activeStatusChart === 'pengajuan'
                                        ? 'Progres verifikasi & pembayaran'
                                        : 'Kelengkapan berkas & laporan'}
                                </p>
                            </div>
                        </div>
                        <div class="grid grid-cols-2 rounded-lg border border-slate-200 bg-slate-100/80 p-0.5">
                            <button
                                type="button"
                                on:click={() => (activeStatusChart = 'pengajuan')}
                                class="rounded-md px-2.5 py-1.5 text-xs font-semibold transition-colors cursor-pointer {activeStatusChart === 'pengajuan'
                                    ? 'bg-white text-[#111827] shadow-xs'
                                    : 'text-slate-600 hover:text-slate-900'}"
                            >
                                Pengajuan ({totalStatusCount})
                            </button>
                            <button
                                type="button"
                                on:click={() => (activeStatusChart = 'laporan')}
                                class="rounded-md px-2.5 py-1.5 text-xs font-semibold transition-colors cursor-pointer {activeStatusChart === 'laporan'
                                    ? 'bg-white text-[#111827] shadow-xs'
                                    : 'text-slate-600 hover:text-slate-900'}"
                            >
                                Laporan ({stats.reportCompleted}/{totalReportCount})
                            </button>
                        </div>
                    </div>
                    <div class="p-5 flex-1 flex flex-col justify-center">
                        <PieChart
                            embedded={true}
                            layout="vertical"
                            data={activeStatusChartData}
                        />
                    </div>
                </section>
            {/if}

            {#if hasSpendingAnalytics || dalkotRows.length > 0}
                <div class="{hasChartData ? 'lg:col-span-8' : 'lg:col-span-12'}">
                    <SpendingTrendCard
                        breakdown={stats.spendingBreakdown || []}
                        monthlyTrend={stats.monthlyTrend || []}
                        topDestinations={stats.topDestinations || []}
                        {dalkotRows}
                    />
                </div>
            {/if}
        </div>
    {/if}

    <!-- 3. Unified Aktivitas Terbaru (Admin & Finance Only — Removed from Staff Dashboard) -->
    {#if isFinanceOrAdmin}
    <section class="rounded-xl border border-[#DDE1EA] bg-white shadow-[0_1px_2px_rgba(28,25,23,0.04)] overflow-hidden">
        <div class="flex flex-col gap-3 px-4 sm:px-5 py-4 border-b border-[#EAEDF2]">
            <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                    <h3 class="text-[15px] font-semibold text-[#111827]">
                        {!isFinanceOrAdmin ? 'Riwayat terbaru' : 'Aktivitas terbaru'}
                    </h3>
                    <p class="text-xs text-[#64748B] mt-0.5">
                        {#if activeActivityTab === 'luar_kota'}
                            Catatan terakhir perjalanan dinas luar kota
                        {:else if activeActivityTab === 'luar_negeri'}
                            Catatan terakhir perjalanan dinas luar negeri
                        {:else}
                            Catatan terakhir perjalanan dinas dalam kota
                        {/if}
                    </p>
                </div>

                {#if isFinanceOrAdmin}
                    <a
                        href={`/dashboard/admin/perdin?type=${activeActivityTab}`}
                        class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-[#DDE1EA] bg-white hover:bg-[#EAEDF2] px-3 py-1.5 text-xs font-medium text-[#111827] transition-colors whitespace-nowrap"
                    >
                        Lihat semua →
                    </a>
                {:else if activeActivityTab === 'luar_kota'}
                    <a
                        href="/dashboard/pengajuan"
                        class="inline-flex shrink-0 items-center rounded-lg border border-[#DDE1EA] bg-white hover:bg-[#EAEDF2] px-3 py-1.5 text-xs font-medium text-[#111827] transition-colors whitespace-nowrap"
                    >
                        Lihat semua
                    </a>
                {:else if activeActivityTab === 'luar_negeri'}
                    <a
                        href="/dashboard/luar-negeri"
                        class="inline-flex shrink-0 items-center rounded-lg border border-[#DDE1EA] bg-white hover:bg-[#EAEDF2] px-3 py-1.5 text-xs font-medium text-[#111827] transition-colors whitespace-nowrap"
                    >
                        Lihat semua
                    </a>
                {:else}
                    <a
                        href="/dashboard/dalkot"
                        class="inline-flex shrink-0 items-center rounded-lg border border-[#DDE1EA] bg-white hover:bg-[#EAEDF2] px-3 py-1.5 text-xs font-medium text-[#111827] transition-colors whitespace-nowrap"
                    >
                        Lihat semua
                    </a>
                {/if}
            </div>

            <div class="grid grid-cols-3 sm:inline-flex sm:self-start rounded-lg border border-[#DDE1EA] bg-[#EAEDF2] p-0.5 gap-0.5">
                <button
                    type="button"
                    on:click={() => (activeActivityTab = 'luar_kota')}
                    class="rounded-md px-2 sm:px-3 py-1.5 text-[11px] sm:text-xs font-medium transition-colors cursor-pointer whitespace-nowrap text-center {activeActivityTab === 'luar_kota'
                        ? 'bg-white text-[#111827] shadow-[0_1px_2px_rgba(28,25,23,0.05)]'
                        : 'text-[#475569] hover:text-[#111827]'}"
                >
                    Luar Kota <span class="font-mono text-[10px] opacity-75">({luarKotaGroups.length})</span>
                </button>
                <button
                    type="button"
                    on:click={() => (activeActivityTab = 'luar_negeri')}
                    class="rounded-md px-2 sm:px-3 py-1.5 text-[11px] sm:text-xs font-medium transition-colors cursor-pointer whitespace-nowrap text-center {activeActivityTab === 'luar_negeri'
                        ? 'bg-white text-[#111827] shadow-[0_1px_2px_rgba(28,25,23,0.05)]'
                        : 'text-[#475569] hover:text-[#111827]'}"
                >
                    Luar Negeri <span class="font-mono text-[10px] opacity-75">({luarNegeriGroups.length})</span>
                </button>
                <button
                    type="button"
                    on:click={() => (activeActivityTab = 'dalkot')}
                    class="rounded-md px-2 sm:px-3 py-1.5 text-[11px] sm:text-xs font-medium transition-colors cursor-pointer whitespace-nowrap text-center {activeActivityTab === 'dalkot'
                        ? 'bg-white text-[#111827] shadow-[0_1px_2px_rgba(28,25,23,0.05)]'
                        : 'text-[#475569] hover:text-[#111827]'}"
                >
                    Dalam Kota <span class="font-mono text-[10px] opacity-75">({dalkotRows.length})</span>
                </button>
            </div>
        </div>

        {#if activeActivityTab === 'luar_kota' || activeActivityTab === 'luar_negeri'}
            {@const tabRows = activeActivityTab === 'luar_negeri' ? recentLuarNegeriRows : recentLuarKotaRows}
            <div class="overflow-x-auto">
                <table class="min-w-[720px] w-full text-xs">
                    <thead class="bg-[#F4F5F7] text-left text-xs font-medium text-[#475569] border-b border-[#DDE1EA]">
                        <tr>
                            <th class="min-w-[124px] px-4 py-3 font-medium">Kode &amp; tanggal</th>
                            <th class="min-w-[220px] px-4 py-3 font-medium">Tujuan &amp; agenda</th>
                            <th class="min-w-[170px] px-4 py-3 font-medium">Pimpinan &amp; tim</th>
                            {#if isFinanceOrAdmin}
                                <th class="min-w-[132px] px-4 py-3 text-right font-medium">Total biaya</th>
                            {/if}
                            <th class="min-w-[128px] px-4 py-3 text-right font-medium">Status</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-[#EAEDF2]">
                        {#each tabRows as item (item.spd || item.id)}
                            {@const badge = getStatusBadge(item)}
                            {@const targetHref = isFinanceOrAdmin
                                ? `/dashboard/admin/perdin?type=${activeActivityTab}&search=${encodeURIComponent(item.spd || '')}`
                                : `/dashboard/laporan/${encodeURIComponent(item.spd || '')}`}
                            <tr class="hover:bg-[#F4F5F7]/70 transition-colors bg-white">
                                <td class="px-4 py-3.5 align-top whitespace-nowrap">
                                    <a href={targetHref} class="font-mono text-[13px] font-semibold text-[#111827] hover:underline tabular-nums">
                                        {item.spd || '-'}
                                    </a>
                                    <div class="font-mono text-[11px] text-[#64748B] mt-0.5 tabular-nums">
                                        {formatDalkotDate(item.startDate)}
                                    </div>
                                    {#if item.endDate && formatDalkotDate(item.endDate) !== formatDalkotDate(item.startDate)}
                                        <div class="font-mono text-[10px] text-[#64748B]/80 tabular-nums">
                                            s/d {formatDalkotDate(item.endDate)}
                                        </div>
                                    {/if}
                                </td>
                                <td class="px-4 py-3.5 align-top max-w-[280px]">
                                    <div class="font-medium text-[#111827] text-[13px] leading-snug line-clamp-2">{formatLocations(item)}</div>
                                    <div class="text-[11px] text-[#64748B] mt-1 truncate">
                                        {item.agenda || item.purpose || '-'}
                                    </div>
                                </td>
                                <td class="px-4 py-3.5 align-top max-w-[200px]">
                                    <div class="text-[#111827] truncate">{item.stakeholder || 'Tanpa pimpinan'}</div>
                                    <div class="text-[11px] text-[#64748B] mt-0.5">
                                        {formatParticipantCount(item.employeesList || [item])}
                                    </div>
                                </td>
                                {#if isFinanceOrAdmin}
                                    <td class="px-4 py-3.5 align-top text-right whitespace-nowrap font-mono tabular-nums">
                                        <div class="font-medium text-[#111827]">{formatIDR(item.totalSpdCost || item.totalCost || 0)}</div>
                                        {#if item.budgetSource}
                                            <span class="inline-flex mt-1 items-center rounded bg-[#EDF1FF] px-1.5 py-0.5 text-[10px] font-medium text-[#111827]">
                                                {item.budgetSource}
                                            </span>
                                        {:else}
                                            <div class="text-[11px] font-sans text-[#64748B] mt-0.5">Belum dipilih</div>
                                        {/if}
                                    </td>
                                {/if}
                                <td class="px-4 py-3.5 align-top text-right whitespace-nowrap">
                                    <span class="inline-flex items-center gap-1.5 text-xs font-medium {item.paymentStatus === 'Paid' ? 'text-emerald-700' : item.status === 'Approved' ? 'text-[#111827]' : item.status === 'Rejected' ? 'text-red-700' : 'text-[#475569]'}">
                                        <span class="h-1.5 w-1.5 rounded-full {item.paymentStatus === 'Paid' ? 'bg-emerald-600' : item.status === 'Approved' ? 'bg-[#1F3FBF]' : item.status === 'Rejected' ? 'bg-red-600' : 'bg-amber-500'}"></span>
                                        {badge.label}
                                    </span>
                                </td>
                            </tr>
                        {/each}
                        {#if tabRows.length === 0}
                            <tr>
                                <td colspan={isFinanceOrAdmin ? 5 : 4} class="px-6 py-10 text-center text-[#64748B]">
                                    Belum ada perjalanan dinas {activeActivityTab === 'luar_negeri' ? 'luar negeri' : 'luar kota'}
                                </td>
                            </tr>
                        {/if}
                    </tbody>
                </table>
            </div>
        {:else}
            <div class="overflow-x-auto">
                <table class="min-w-[720px] w-full text-xs">
                    <thead class="bg-[#F4F5F7] text-left text-xs font-medium text-[#475569] border-b border-[#DDE1EA]">
                        <tr>
                            <th class="min-w-[124px] px-4 py-3 font-medium">Kode &amp; tanggal</th>
                            <th class="min-w-[220px] px-4 py-3 font-medium">Kegiatan &amp; wilayah</th>
                            <th class="min-w-[140px] px-4 py-3 font-medium">Kategori</th>
                            <th class="min-w-[132px] px-4 py-3 text-right font-medium">Total biaya</th>
                            <th class="min-w-[136px] px-4 py-3 text-right font-medium">Status</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-[#EAEDF2]">
                        {#each recentDalkotRows as item (item.id)}
                            {@const dalkotHref = isFinanceOrAdmin
                                ? `/dashboard/admin/perdin?type=dalkot&search=${encodeURIComponent(item.businessId || '')}`
                                : `/dashboard/dalkot/laporan/${encodeURIComponent(item.id)}`}
                            <tr class="hover:bg-[#F4F5F7]/70 transition-colors bg-white">
                                <td class="px-4 py-3.5 align-top whitespace-nowrap">
                                    <a href={dalkotHref} class="font-mono text-[13px] font-semibold text-[#111827] hover:underline tabular-nums">
                                        {item.businessId}
                                    </a>
                                    <div class="font-mono text-[11px] text-[#64748B] mt-0.5 tabular-nums">{formatDalkotDate(item.serviceDate)}</div>
                                </td>
                                <td class="px-4 py-3.5 align-top max-w-[280px]">
                                    <div class="font-medium text-[#111827] text-[13px] leading-snug line-clamp-2">{item.activityName}</div>
                                    <div class="text-[11px] text-[#64748B] mt-1 truncate">
                                        {item.location} • {item.accompaniedOfficial || 'Tanpa pimpinan'}
                                    </div>
                                </td>
                                <td class="px-4 py-3.5 align-top whitespace-nowrap text-[#475569]">
                                    {item.category}
                                </td>
                                <td class="px-4 py-3.5 align-top text-right whitespace-nowrap font-mono tabular-nums">
                                    <div class="font-medium text-[#111827]">{formatIDR(Number(item.totalSPJAmount || 0) + Number(item.totalRiilAmount || 0))}</div>
                                    <div class="text-[11px] text-[#64748B] mt-0.5">
                                        {#if item.budgetSource}
                                            <span class="font-medium text-[#111827]">{item.budgetSource}</span>
                                        {:else}
                                            <span class="font-sans">Belum dipilih</span>
                                        {/if}
                                    </div>
                                </td>
                                <td class="px-4 py-3.5 align-top text-right whitespace-nowrap">
                                    <span class="inline-flex items-center gap-1.5 text-xs font-medium {item.status === 'Sukses'
                                        ? 'text-emerald-700'
                                        : item.status === 'Ditolak'
                                        ? 'text-red-700'
                                        : item.status === 'Pending'
                                        ? 'text-amber-700'
                                        : 'text-[#64748B]'}">
                                        <span class="h-1.5 w-1.5 rounded-full {item.status === 'Sukses'
                                            ? 'bg-emerald-600'
                                            : item.status === 'Ditolak'
                                            ? 'bg-red-600'
                                            : item.status === 'Pending'
                                            ? 'bg-amber-500'
                                            : 'bg-[#a8a29e]'}"></span>
                                        {item.status === 'Pending'
                                            ? 'Menunggu persetujuan'
                                            : item.status === 'Sukses' && item.paymentStatus === 'Paid'
                                            ? 'Lunas'
                                            : item.status === 'Sukses'
                                            ? 'Disetujui'
                                            : item.status === 'Ditolak'
                                            ? 'Ditolak'
                                            : item.status === 'Draft'
                                            ? 'Draf'
                                            : item.status}
                                    </span>
                                </td>
                            </tr>
                        {/each}
                        {#if recentDalkotRows.length === 0}
                            <tr>
                                <td colspan="5" class="px-6 py-10 text-center text-[#64748B]">
                                    Belum ada perjalanan dinas dalam kota
                                </td>
                            </tr>
                        {/if}
                    </tbody>
                </table>
            </div>
        {/if}
    </section>

    <!-- 3.5 Admin Dashboard: Full-Width Interactive Travel History Map Card at the Bottom -->
    <TravelRouteMapCard
        luarKotaGroups={mapLuarKotaGroups}
        luarNegeriGroups={mapLuarNegeriGroups}
        dalkotRows={mapDalkotRows}
        isAdmin={true}
    />
    {/if}

        <!-- 4. Timeline Calendar (Protokol User) -->
        {#if !isFinanceOrAdmin}
            <div class="pt-2">
                <TimelineCalendar records={myCalendarTrips} />
            </div>
        {/if}

        <!-- Modal Atur Pagu Anggaran per Jenis Perjalanan -->
        {#if paguModalOpen}
            <!-- svelte-ignore a11y-click-events-have-key-events -->
            <!-- svelte-ignore a11y-no-static-element-interactions -->
            <div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4" on:click={() => !savingPagu && (paguModalOpen = false)}>
                <div class="w-full max-w-md rounded-xl border border-slate-200 bg-white shadow-xl overflow-hidden" on:click|stopPropagation>
                    <div class="flex items-center justify-between px-5 py-4 border-b border-slate-100">
                        <div>
                            <h3 class="text-base font-semibold text-slate-900">Atur Pagu Anggaran {filterYear}</h3>
                            <p class="text-xs text-slate-500 mt-0.5">Tetapkan pagu tahunan untuk masing-masing jenis perjalanan dinas.</p>
                        </div>
                        <button
                            type="button"
                            class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 transition-colors cursor-pointer"
                            on:click={() => !savingPagu && (paguModalOpen = false)}
                            aria-label="Tutup modal pagu"
                        >
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                            </svg>
                        </button>
                    </div>
                    <div class="p-5 space-y-4">
                        <div class="space-y-1.5">
                            <label for="pagu-dalkot" class="block text-xs font-semibold text-slate-700">Pagu Anggaran Dalkot</label>
                            <div class="relative">
                                <span class="absolute left-3 top-2.5 text-xs font-medium text-slate-400">Rp</span>
                                <input
                                    id="pagu-dalkot"
                                    type="text"
                                    value={formatRupiahPlain(paguForm.dalkot)}
                                    on:input={(e) => (paguForm.dalkot = parseRupiahInput(e.currentTarget.value))}
                                    placeholder="0"
                                    class="w-full rounded-lg border border-slate-200 bg-slate-50 pl-9 pr-3 py-2 text-sm font-mono text-slate-900 focus:bg-white focus:border-[#1F3FBF] focus:outline-none"
                                />
                            </div>
                        </div>

                        <div class="space-y-1.5">
                            <label for="pagu-luarkota" class="block text-xs font-semibold text-slate-700">Pagu Anggaran Luar Kota</label>
                            <div class="relative">
                                <span class="absolute left-3 top-2.5 text-xs font-medium text-slate-400">Rp</span>
                                <input
                                    id="pagu-luarkota"
                                    type="text"
                                    value={formatRupiahPlain(paguForm.luarKota)}
                                    on:input={(e) => (paguForm.luarKota = parseRupiahInput(e.currentTarget.value))}
                                    placeholder="0"
                                    class="w-full rounded-lg border border-slate-200 bg-slate-50 pl-9 pr-3 py-2 text-sm font-mono text-slate-900 focus:bg-white focus:border-[#1F3FBF] focus:outline-none"
                                />
                            </div>
                        </div>

                        <div class="space-y-1.5">
                            <label for="pagu-luarnegeri" class="block text-xs font-semibold text-slate-700">Pagu Anggaran Luar Negeri</label>
                            <div class="relative">
                                <span class="absolute left-3 top-2.5 text-xs font-medium text-slate-400">Rp</span>
                                <input
                                    id="pagu-luarnegeri"
                                    type="text"
                                    value={formatRupiahPlain(paguForm.luarNegeri)}
                                    on:input={(e) => (paguForm.luarNegeri = parseRupiahInput(e.currentTarget.value))}
                                    placeholder="0"
                                    class="w-full rounded-lg border border-slate-200 bg-slate-50 pl-9 pr-3 py-2 text-sm font-mono text-slate-900 focus:bg-white focus:border-[#1F3FBF] focus:outline-none"
                                />
                            </div>
                        </div>

                        <div class="flex items-center justify-between rounded-lg bg-slate-50 border border-slate-200/80 px-3.5 py-2.5">
                            <span class="text-xs font-medium text-slate-600">Total Pagu Tahun {filterYear}</span>
                            <span class="text-sm font-mono font-semibold text-slate-900 tabular-nums">
                                {formatIDR(Number(paguForm.dalkot || 0) + Number(paguForm.luarKota || 0) + Number(paguForm.luarNegeri || 0))}
                            </span>
                        </div>
                    </div>
                    <div class="flex items-center justify-end gap-2 px-5 py-3.5 border-t border-slate-100 bg-slate-50/60">
                        <button
                            type="button"
                            class="rounded-lg border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 transition-colors cursor-pointer"
                            on:click={() => (paguModalOpen = false)}
                            disabled={savingPagu}
                        >
                            Batal
                        </button>
                        <button
                            type="button"
                            class="rounded-lg bg-[#1F3FBF] hover:bg-[#173199] px-4 py-2 text-xs font-semibold text-white transition-colors disabled:opacity-50 cursor-pointer"
                            on:click={savePaguSettings}
                            disabled={savingPagu}
                        >
                            {savingPagu ? 'Menyimpan...' : 'Simpan Pagu'}
                        </button>
                    </div>
                </div>
            </div>
        {/if}
</div>

<svelte:window on:click={handleClickOutside} />

<style>
    :global(.budget-dropdown-wrapper) {
        position: relative;
    }

    :global(.budget-pill) {
        display: inline-flex;
        align-items: center;
        gap: 0.35rem;
        background: #f8fafc;
        border: 1px solid #cbd5e1;
        border-radius: 0.5rem;
        padding: 0.28rem 0.65rem;
        font-size: 0.7rem;
        font-weight: 600;
        color: #1e293b;
        cursor: pointer;
        outline: none;
        transition: all 0.18s cubic-bezier(0.4, 0, 0.2, 1);
        white-space: nowrap;
        letter-spacing: 0.01em;
    }

    :global(.budget-pill:hover) {
        background: #ecfdf5;
        border-color: #6ee7b7;
        color: #047857;
    }

    :global(.budget-pill:active) {
        transform: scale(0.97);
    }

    :global(.budget-dropdown-panel) {
        position: absolute;
        top: calc(100% + 6px);
        left: 0;
        z-index: 50;
        min-width: 195px;
        background: #ffffff;
        border: 1px solid #e2e8f0;
        border-radius: 0.75rem;
        padding: 0.45rem;
        box-shadow: 0 12px 32px rgba(15, 23, 42, 0.12), 0 2px 6px rgba(15, 23, 42, 0.06);
        animation: dropdownSlideIn 0.15s cubic-bezier(0.16, 1, 0.3, 1);
    }

    :global(.budget-dropdown-panel-sm) {
        min-width: 88px;
    }

    :global(.budget-dropdown-grid) {
        display: grid;
        grid-template-columns: repeat(4, 1fr);
        gap: 3px;
    }

    :global(.budget-dropdown-item) {
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 0.38rem 0.25rem;
        font-size: 0.7rem;
        font-weight: 500;
        color: #475569;
        border-radius: 0.4rem;
        cursor: pointer;
        transition: all 0.15s ease;
        border: none;
        background: transparent;
        white-space: nowrap;
    }

    :global(.budget-dropdown-item:hover) {
        background: #f1f5f9;
        color: #0f172a;
    }

    :global(.budget-dropdown-item.active) {
        background: #059669;
        color: #ffffff;
        font-weight: 700;
    }

    :global(.budget-dropdown-item-row) {
        display: flex;
        align-items: center;
        width: 100%;
        padding: 0.4rem 0.75rem;
        font-size: 0.72rem;
        font-weight: 500;
        color: #475569;
        border-radius: 0.4rem;
        cursor: pointer;
        transition: all 0.15s ease;
        border: none;
        background: transparent;
    }

    :global(.budget-dropdown-item-row:hover) {
        background: #f1f5f9;
        color: #0f172a;
    }

    :global(.budget-dropdown-item-row.active) {
        background: #059669;
        color: #ffffff;
        font-weight: 700;
    }

    :global(.budget-filter-reset) {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 1.5rem;
        height: 1.5rem;
        border-radius: 0.45rem;
        background: #f1f5f9;
        border: 1px solid #cbd5e1;
        color: #475569;
        cursor: pointer;
        transition: all 0.18s ease;
        padding: 0;
    }

    :global(.budget-filter-reset:hover) {
        background: #fee2e2;
        border-color: #fca5a5;
        color: #dc2626;
    }

    :global(.rotate-180) {
        transform: rotate(180deg);
    }

    @keyframes -global-dropdownSlideIn {
        from {
            opacity: 0;
            transform: translateY(-4px) scale(0.96);
        }
        to {
            opacity: 1;
            transform: translateY(0) scale(1);
        }
    }
</style>
