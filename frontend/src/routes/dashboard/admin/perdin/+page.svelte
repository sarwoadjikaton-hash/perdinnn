<script>
    import { paginatedRecordsStore, paginatedMetadataStore, loadPaginatedRecords, updateRecord, updateMultipleRecords, isFetchingRecords } from '$lib/features/pengajuan/store';
    import LottieLoader from '$lib/shared/ui/loader/LottieLoader.svelte';
    import { userStore } from '$lib/features/auth/store';
    import { provincesStore, isPimpinanRecord, inferUangRepresentasi, formatParticipantCount, formatDalkotParticipantCount } from '$lib/shared/stores/master-data';
    import { findLuarNegeriRate, inferLuarNegeriGolongan, fetchCurrentUsdToIdrRate, getEffectiveUsdToIdrRate } from '$lib/shared/stores/sbm-luar-negeri';
    import { loadingStore, startLoading, stopLoading } from '$lib/shared/stores/loading';
    import { onMount, onDestroy } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { toast } from '$lib/shared/stores/toast';
    import { getStatusBadge, toTitleCase, formatLocations, formatCurrency, calculateMultiLocationBreakdown } from '$lib/shared/utils/utils';
    import { api } from '$lib/shared/api';
    
    // Components
    import AdminHeader from '$lib/features/admin/ui/AdminHeader.svelte';
    import AdminTableFilters from '$lib/features/admin/ui/AdminTableFilters.svelte';

    import AdminTable from '$lib/features/admin/ui/AdminTable.svelte';
    import AdminTableRow from '$lib/features/admin/ui/AdminTableRow.svelte';
    import CostModal from '$lib/features/admin/ui/CostModal.svelte';
    import DalkotVerifyModal from '$lib/features/admin/ui/DalkotVerifyModal.svelte';
    
    // UI Helpers
    import { ConfirmationModal } from '$lib/shared/ui/confirmation-modal';

    export let data;

    $: if (data?.recordsResponse) {
        paginatedRecordsStore.set(data.recordsResponse.data || []);
        paginatedMetadataStore.set({
            totalItems: data.recordsResponse.totalItems,
            totalRecords: data.recordsResponse.totalRecords,
            nextCursor: data.recordsResponse.nextCursor || null,
            limit: data.recordsResponse.limit
        });
    }

    // Filter & Sort State
    let searchQuery = '';
    let typeFilter = 'all'; // 'all' | 'dalkot' | 'luar_kota' | 'luar_negeri'
    let statusFilter = 'all';
    let sortOption = 'spj-desc';
    let startDate = '';
    let endDate = '';

    const typeFilterTabs = [
        { value: 'all', label: 'Semua Tipe' },
        { value: 'dalkot', label: 'Dalam Kota' },
        { value: 'luar_kota', label: 'Luar Kota' },
        { value: 'luar_negeri', label: 'Luar Negeri' }
    ];

    let statusOptions = [
        { value: 'all', label: 'Semua Status' },
        { value: 'Submitted', label: 'Menunggu Persetujuan' },
        { value: 'Approved', label: 'Disetujui' },
        { value: 'Paid', label: 'Lunas / Selesai' },
        { value: 'Rejected', label: 'Ditolak' },
        { value: 'Draft', label: 'Draf' }
    ];

    $: canMutateFinance = $userStore.role === 'super_admin' || $userStore.role === 'tim_keuangan';

    // Dalkot state (Dalam Kota)
    let dalkotRows = [];
    let isFetchingDalkot = false;
    let isDalkotModalOpen = false;
    let selectedDalkotRecord = null;
    let isDalkotPaidConfirmOpen = false;
    let dalkotToPay = null;

    async function loadDalkotRows() {
        isFetchingDalkot = true;
        try {
            const res = await api.getDalkotList();
            dalkotRows = res?.rows || [];
        } catch (err) {
            console.error('Gagal memuat data Dalkot:', err);
        } finally {
            isFetchingDalkot = false;
        }
    }

    function openDalkotVerifyModal(dalkotRec) {
        selectedDalkotRecord = dalkotRec;
        isDalkotModalOpen = true;
    }

    function handleDalkotUpdated(event) {
        const updated = event.detail;
        if (updated?.id) {
            dalkotRows = dalkotRows.map((r) => (r.id === updated.id ? updated : r));
        } else {
            loadDalkotRows();
        }
    }

    function markDalkotAsPaid(dalkotRec) {
        dalkotToPay = dalkotRec;
        isDalkotPaidConfirmOpen = true;
    }

    async function processDalkotPaid() {
        if (!dalkotToPay) return;
        startLoading();
        try {
            const updated = await api.verifyDalkot(dalkotToPay.id, {
                status: 'Sukses',
                paymentStatus: 'Paid'
            });
            dalkotRows = dalkotRows.map((r) => (r.id === updated.id ? updated : r));
            toast.success(`Dana Dalkot ${dalkotToPay.businessId} berhasil dicairkan.`);
        } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal mencairkan dana Dalkot.');
        } finally {
            stopLoading();
            isDalkotPaidConfirmOpen = false;
            dalkotToPay = null;
        }
    }

    function getTravelTypeBadge(type) {
        const t = String(type || '').toLowerCase();
        if (t === 'dalkot' || t === 'dalam_kota') {
            return { label: 'Dalam Kota', class: 'bg-sky-50 text-sky-700 border-sky-200' };
        }
        if (t === 'luar_negeri') {
            return { label: 'Luar Negeri', class: 'bg-violet-50 text-violet-700 border-violet-200' };
        }
        return { label: 'Luar Kota', class: 'bg-amber-50 text-amber-700 border-amber-200' };
    }

    function getDalkotStatusBadge(row) {
        if (row.status === 'Sukses' && row.paymentStatus === 'Paid') {
            return { label: 'Lunas / Selesai', class: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
        }
        if (row.status === 'Sukses') {
            return { label: 'Disetujui', class: 'bg-blue-50 text-blue-700 border-blue-200' };
        }
        if (row.status === 'Ditolak') {
            return { label: 'Ditolak', class: 'bg-red-50 text-red-700 border-red-200' };
        }
        if (row.status === 'Draft') {
            return { label: 'Draf', class: 'bg-slate-100 text-slate-600 border-slate-200' };
        }
        return { label: 'Menunggu Persetujuan', class: 'bg-amber-50 text-amber-700 border-amber-200' };
    }

    function getUniqueDalkotOfficers(row) {
        if (!row?.officers) return [];
        const map = new Map();
        for (const off of row.officers) {
            const key = off.employeeId || String(off.name || '').toLowerCase().trim();
            if (!map.has(key)) {
                const isPim = isPimpinanRecord({
                    stakeholder: row.accompaniedOfficial || '',
                    employee: { name: off.name || '', position: off.position || '' }
                });
                map.set(key, {
                    name: off.name || '-',
                    position: off.position || '-',
                    grade: off.grade || '-',
                    isPimpinan: isPim,
                    spj: 0,
                    riil: 0
                });
            }
            const item = map.get(key);
            if (String(off.officerGroup || '').toUpperCase() === 'SPJ') {
                item.spj += Number(off.amount || 0);
            } else {
                item.riil += Number(off.amount || 0);
            }
        }
        return [...map.values()].sort((a, b) => Number(b.isPimpinan) - Number(a.isPimpinan));
    }

    /** @type {ReturnType<typeof setTimeout>} */
    let debounceTimer;
    let isInitialMount = true;
    let isModalOpen = false;
    let selectedRecord = null;
    let editingCosts = {};
    let allRecordsInSelectedSpd = [];
    $: if (selectedRecord) {
        allRecordsInSelectedSpd = $paginatedRecordsStore.filter(r => r.spd === selectedRecord.spd);
    } else {
        allRecordsInSelectedSpd = [];
    }

    let pendingGrandTotal = 0; // To store calculation result for confirmation
    let pendingOtherUpdatesToSave = []; // From split hotel feature
    let pendingSpdToSave = '';
    let pendingBudgetSource = '';
    let pendingFinanceSourceId = '';

    let isConfirmOpen = false;
    let isRejectConfirmOpen = false;
    let isPaidConfirmOpen = false;
    let recordToPay = null;

    // Admin Report Reminder Modal State
    let isRemindModalOpen = false;
    let recordToRemind = null;
    let remindMessage = '';
    let isSendingReminder = false;

    function openRemindModal(empRecord) {
        recordToRemind = empRecord;
        const empName = empRecord.employee?.name || 'Pegawai';
        const spdLabel = empRecord.spd || 'Perjadin';
        const tujuan = empRecord.purpose || formatLocations(empRecord) || '-';
        remindMessage = `Halo ${empName}, mohon segera menyelesaikan laporan dan melengkapi berkas perjalanan dinas ${spdLabel} (${tujuan}).`;
        isRemindModalOpen = true;
    }

    async function processSendReminder() {
        if (!recordToRemind || isSendingReminder) return;
        isSendingReminder = true;
        try {
            const res = await api.sendReportReminder(recordToRemind.id, remindMessage.trim());
            toast.success(res?.message || 'Peringatan laporan berhasil dikirim ke akun staff.');
            isRemindModalOpen = false;
            recordToRemind = null;
            remindMessage = '';
        } catch (err) {
            toast.error(err?.message || 'Gagal mengirim peringatan ke akun staff.');
        } finally {
            isSendingReminder = false;
        }
    }

    let expandedGroups = {};

    function toggleGroup(spd) {
        expandedGroups[spd] = !expandedGroups[spd];
        expandedGroups = expandedGroups; // Trigger reactivity
    }

    let limit = 50;
    let currentCursor = '';

    // Reactively refetch when filters change (Resetting)
    function handleFiltersChanged() {
        if (typeof window !== 'undefined') {
            if (isInitialMount && data?.recordsResponse) {
                isInitialMount = false;
                return;
            }
            isInitialMount = false;

            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(() => {
                currentCursor = '';
                fetchRecords(false);
            }, 300);
        }
    }
    $: searchQuery, typeFilter, statusFilter, sortOption, startDate, endDate, handleFiltersChanged();

    function fetchRecords(append = false) {
        if (typeFilter === 'dalkot') {
            return;
        }
        let statusParam = statusFilter === 'all' || statusFilter === 'Paid' ? undefined : statusFilter;
        let paymentStatusParam = statusFilter === 'Paid' ? 'Paid' : undefined;
        let sortByParam = sortOption;

        let startIso, endIso;
        if (startDate) {
            const start = new Date(startDate);
            start.setHours(0,0,0,0);
            startIso = start.toISOString();
        }
        if (endDate) {
            const end = new Date(endDate);
            end.setHours(23,59,59,999);
            endIso = end.toISOString();
        }

        const params = {
            limit,
            search: searchQuery,
            status: statusParam,
            payment_status: paymentStatusParam,
            sort_by: sortByParam,
            start_date: startIso,
            end_date: endIso,
            ...(typeFilter === 'luar_kota' || typeFilter === 'luar_negeri' ? { type: typeFilter } : {})
        };

        if (append && currentCursor) {
            params.cursor = currentCursor;
        }

        loadPaginatedRecords(params, append);
    }

    // Grouping is now extremely cheap because the store only contains the current page (~10 SPDs max)
    $: groupedRecordsMap = $paginatedRecordsStore.reduce((acc, record) => {
        if (!acc[record.spd]) {
            acc[record.spd] = { ...record, employeesList: [record] };
        } else {
            acc[record.spd].employeesList.push(record);
            acc[record.spd].employeesList.sort((a,b) => (a.sequenceNumber || 0) - (b.sequenceNumber || 0));
        }
        return acc;
    }, {});

    // Maintain the order of SPDs exactly as returned by Postgres pagination query
    $: uniqueSPDs = [...new Set($paginatedRecordsStore.map(r => r.spd))];
    $: uniqueRecords = uniqueSPDs.map(spd => groupedRecordsMap[spd]).filter(Boolean);

    // Filter Dalam Kota records client-side using the same filters
    $: filteredDalkotRows = (dalkotRows || []).filter((row) => {
        if (typeFilter !== 'all' && typeFilter !== 'dalkot') return false;
        if (statusFilter !== 'all') {
            if (statusFilter === 'Submitted' && row.status !== 'Pending') return false;
            if (statusFilter === 'Approved' && row.status !== 'Sukses') return false;
            if (statusFilter === 'Paid' && (row.status !== 'Sukses' || row.paymentStatus !== 'Paid')) return false;
            if (statusFilter === 'Rejected' && row.status !== 'Ditolak') return false;
            if (statusFilter === 'Draft' && row.status !== 'Draft') return false;
        }
        if (searchQuery && searchQuery.trim() !== '') {
            const q = searchQuery.toLowerCase().trim();
            const officerMatch = (row.officers || []).some((o) => String(o.name || '').toLowerCase().includes(q));
            const hay = `${row.businessId || ''} ${row.location || ''} ${row.activityName || ''} ${row.accompaniedOfficial || ''} ${row.category || ''}`.toLowerCase();
            if (!hay.includes(q) && !officerMatch) return false;
        }
        if (startDate && row.serviceDate && String(row.serviceDate).slice(0, 10) < startDate) return false;
        if (endDate && row.serviceDate && String(row.serviceDate).slice(0, 10) > endDate) return false;
        return true;
    });

    $: filteredTravelGroups = uniqueRecords.filter((rec) => {
        const t = String(rec.type || 'luar_kota').toLowerCase();
        if (typeFilter === 'dalkot') return false;
        if (typeFilter === 'luar_kota') return t !== 'luar_negeri';
        if (typeFilter === 'luar_negeri') return t === 'luar_negeri';
        return true;
    });

    function extractNumericCode(key) {
        const match = String(key || '').match(/([0-9]+)$/);
        return match ? parseInt(match[1], 10) : 0;
    }

    $: unifiedItems = (() => {
        const items = [];
        for (const rec of filteredTravelGroups) {
            const t = String(rec.type || 'luar_kota').toLowerCase() === 'luar_negeri' ? 'luar_negeri' : 'luar_kota';
            const total = (rec.employeesList || []).reduce((sum, e) => sum + Number(e.totalCost || 0), 0);
            items.push({
                kind: 'travel',
                key: rec.spd,
                travelType: t,
                sortDate: new Date(rec.startDate || 0).getTime(),
                totalCost: total,
                budgetSource: rec.budgetSource || '',
                record: rec
            });
        }
        for (const row of filteredDalkotRows) {
            const total = Number(row.totalSPJAmount || 0) + Number(row.totalRiilAmount || 0);
            items.push({
                kind: 'dalkot',
                key: row.businessId,
                travelType: 'dalkot',
                sortDate: new Date(`${String(row.serviceDate || '').slice(0, 10)}T00:00:00`).getTime() || 0,
                totalCost: total,
                budgetSource: row.budgetSource || '',
                record: row
            });
        }
        items.sort((a, b) => {
            if (sortOption === 'cost-desc') return b.totalCost - a.totalCost;
            if (sortOption === 'cost-asc') return a.totalCost - b.totalCost;
            if (sortOption === 'date-asc') return a.sortDate - b.sortDate;
            if (sortOption === 'date-desc') return b.sortDate - a.sortDate;
            if (a.kind === b.kind) {
                const diff = extractNumericCode(a.key) - extractNumericCode(b.key);
                if (diff !== 0) return sortOption === 'spj-asc' ? diff : -diff;
            }
            return sortOption === 'spj-asc' ? a.sortDate - b.sortDate : b.sortDate - a.sortDate;
        });
        return items;
    })();

    $: tabCounts = {
        all: uniqueRecords.length + filteredDalkotRows.length,
        dalkot: filteredDalkotRows.length,
        luar_kota: uniqueRecords.filter((r) => String(r.type || '').toLowerCase() !== 'luar_negeri').length,
        luar_negeri: uniqueRecords.filter((r) => String(r.type || '').toLowerCase() === 'luar_negeri').length
    };

    function handleWindowScroll() {
        if (typeof window === 'undefined' || $isFetchingRecords || typeFilter === 'dalkot') return;
        const scrollY = window.scrollY;
        const innerHeight = window.innerHeight;
        const scrollHeight = document.body.scrollHeight;
        if (scrollHeight - scrollY - innerHeight < 400) {
            if ($paginatedMetadataStore.nextCursor) {
                currentCursor = $paginatedMetadataStore.nextCursor;
                fetchRecords(true);
            }
        }
    }

    async function openEditModal(record) {
        selectedRecord = record;
        editingCosts = { ...record.costs }; // Clone costs as fallback
        
        startLoading('Memuat detail...');
        try {
            const fullRecord = await api.getRecordById(record.id);
            if (fullRecord) {
                selectedRecord = fullRecord;
                editingCosts = { ...fullRecord.costs };
            }
        } catch (e) {
            console.error("Gagal memuat detail record:", e);
            toast.error("Gagal memuat detail secara penuh. Beberapa foto mungkin tidak tampil.");
        } finally {
            stopLoading();
        }

        pendingOtherUpdatesToSave = []; // Reset
        pendingSpdToSave = selectedRecord.spd || ''; // Reset pending SPD
        pendingBudgetSource = selectedRecord.budgetSource || '';
        pendingFinanceSourceId = selectedRecord.financeSourceId || '';
        isModalOpen = true;
    }

    function handleModalSave(event) {
        const {
            editingCosts: newCosts,
            grandTotal,
            pendingOtherUpdates,
            spd,
            budgetSource,
            financeSourceId
        } = event.detail;

        // Store temp state for confirmation
        editingCosts = newCosts;
        pendingGrandTotal = grandTotal;
        pendingOtherUpdatesToSave = pendingOtherUpdates || [];
        pendingSpdToSave = spd || selectedRecord.spd;
        pendingBudgetSource = budgetSource || '';
        pendingFinanceSourceId = financeSourceId && financeSourceId !== '00000000-0000-0000-0000-000000000000' ? financeSourceId : '';
        isConfirmOpen = true;
    }

    function recalculateSiblingTotalCost(targetRecord, newTargetCosts) {
        const isLn = String(targetRecord?.type || '').trim().toLowerCase() === 'luar_negeri';
        const locs = targetRecord?.locations?.length
            ? targetRecord.locations
            : [{ startDate: targetRecord?.startDate, endDate: targetRecord?.endDate, province: targetRecord?.province, location: targetRecord?.location }];
        const breakdown = calculateMultiLocationBreakdown(locs, $provincesStore);

        let total = (newTargetCosts?.details || []).reduce((acc, detail, idx) => {
            const locItem = breakdown.perLocation[idx];
            const effDays = locItem ? locItem.effectiveDays : 0;
            let rate = locItem ? locItem.rate : 0;
            if (rate <= 0) {
                const savedRate = Number(newTargetCosts?.dailyAllowanceRate || targetRecord?.costs?.dailyAllowanceRate || 0);
                if (savedRate > 0) {
                    rate = savedRate;
                } else if (isLn) {
                    const cInfo = findLuarNegeriRate(locItem?.province || targetRecord?.province || '');
                    if (cInfo) {
                        const gol = inferLuarNegeriGolongan(targetRecord?.employee);
                        rate = Math.round(cInfo.rates[gol] * getEffectiveUsdToIdrRate());
                    }
                }
            }
            const sbmTotal = rate * effDays;
            const addCosts = Array.isArray(detail?.additionalCosts) ? detail.additionalCosts : [];
            const hotel = ((Number(detail?.hotelDays) || 0) * (Number(detail?.hotelRate) || 0)) +
                addCosts.reduce((sum, c) => c?.name === 'Extend Penginapan' ? sum + (Number(c.amount) || 0) : sum, 0);
            const isCarMode = detail?.transportMode === 'Mobil';
            const mainTransport = isCarMode
                ? addCosts.reduce((sum, c) => c?.category === 'mobil' ? sum + (Number(c.amount) || 0) : sum, 0)
                : (Number(detail?.ticketGo || 0) + Number(detail?.ticketBack || 0)) +
                  addCosts.reduce((sum, c) => c?.name === 'Extend Tiket'
                      ? sum + (Number(c.ticketGo) || 0) + (Number(c.ticketBack) || 0) + (Number(c.amount) || 0)
                      : sum, 0);
            const isAtCost = detail?.regionalTransportType === 'at_cost' || detail?.regionalTransportType === 'add_cost';
            const regional = isAtCost
                ? addCosts.reduce((sum, c) => c && c.name !== 'Extend Tiket' && c.name !== 'Extend Penginapan' && c.category !== 'mobil' ? sum + (Number(c.amount) || 0) : sum, 0)
                : Number(detail?.transportAmount || 0);
            return acc + sbmTotal + hotel + mainTransport + regional;
        }, 0);

        if (!isLn) {
            let jabatan = targetRecord?.employee?.jabatan || '';
            if (!jabatan && isPimpinanRecord(targetRecord) && targetRecord?.stakeholder) {
                const m = String(targetRecord.stakeholder).match(/\(([^)]+)\)/);
                if (m && m[1]) jabatan = m[1].trim();
            }
            const rep = inferUangRepresentasi(
                { tingkatBiaya: targetRecord?.employee?.tingkatBiaya, jabatan, role: targetRecord?.employee?.role },
                'luar_kota'
            );
            if (rep) {
                total += rep.rate * Math.max(0, breakdown.totalDays);
            }
        }
        return total;
    }

    async function processSave() {
        if (!selectedRecord) return;

        startLoading();
        try {
            const updates = [];
            const primaryPayload = {
                spd: pendingSpdToSave,
                costs: { ...editingCosts },
                totalCost: pendingGrandTotal,
                budgetSource: pendingBudgetSource,
                status: 'Approved'
            };
            if (pendingFinanceSourceId) {
                primaryPayload.financeSourceId = pendingFinanceSourceId;
            }

            // 1. Primary update (backend syncs budgetSource & financeSourceId across entire SPD atomically)
            updates.push({
                id: selectedRecord.id,
                data: primaryPayload
            });

            // 2. Additional updates from split hotel feature
            if (pendingOtherUpdatesToSave.length > 0) {
                for (const updateInfo of pendingOtherUpdatesToSave) {
                    const targetRecord = $paginatedRecordsStore.find(r => r.id === updateInfo.empId);
                    if (!targetRecord) continue;

                    let fullTargetRecord = null;
                    try {
                        fullTargetRecord = await api.getRecordById(updateInfo.empId);
                    } catch (err) {
                        console.error("Gagal load fullTargetRecord", err);
                    }
                    
                    if (!fullTargetRecord) fullTargetRecord = targetRecord;

                    let newTargetCosts = JSON.parse(JSON.stringify(fullTargetRecord.costs || {}));
                    if (!Array.isArray(newTargetCosts.details)) newTargetCosts.details = [];
                    
                    const targetLocCount = targetRecord.locations?.length || 1;
                    while (newTargetCosts.details.length < targetLocCount) {
                        newTargetCosts.details.push({
                            transportMode: 'Pesawat/Kendaraan Umum',
                            ticketGo: 0, ticketBack: 0,
                            hotelDays: 0, hotelRate: 0,
                            transportAmount: 0,
                            additionalCosts: [],
                            boardingPassFiles: []
                        });
                    }
                    
                    if (newTargetCosts.details[updateInfo.locationIndex]) {
                        if (updateInfo.isExtend) {
                            if (!newTargetCosts.details[updateInfo.locationIndex].additionalCosts) {
                                newTargetCosts.details[updateInfo.locationIndex].additionalCosts = [];
                            }
                            let targetExtendIdx = newTargetCosts.details[updateInfo.locationIndex].additionalCosts.findIndex(c => c.name === 'Extend Penginapan');
                            if (targetExtendIdx === -1) {
                                newTargetCosts.details[updateInfo.locationIndex].additionalCosts.push({
                                    name: 'Extend Penginapan',
                                    hotelRate: updateInfo.hotelRate,
                                    hotelDays: updateInfo.hotelDays,
                                    amount: updateInfo.hotelRate * updateInfo.hotelDays,
                                    file: updateInfo.hotelFile ? { ...updateInfo.hotelFile } : null,
                                    hotelOriginalRate: updateInfo.hotelOriginalRate || null,
                                    hotelSplitWith: updateInfo.hotelSplitWith || []
                                });
                            } else {
                                const targetCost = newTargetCosts.details[updateInfo.locationIndex].additionalCosts[targetExtendIdx];
                                targetCost.hotelRate = updateInfo.hotelRate;
                                targetCost.hotelDays = updateInfo.hotelDays;
                                targetCost.amount = updateInfo.hotelRate * updateInfo.hotelDays;
                                if (updateInfo.hotelOriginalRate) targetCost.hotelOriginalRate = updateInfo.hotelOriginalRate;
                                if (updateInfo.hotelSplitWith) targetCost.hotelSplitWith = updateInfo.hotelSplitWith;
                                if (updateInfo.hotelFile) {
                                    targetCost.file = { ...updateInfo.hotelFile };
                                }
                            }
                        } else {
                            newTargetCosts.details[updateInfo.locationIndex].hotelRate = updateInfo.hotelRate;
                            newTargetCosts.details[updateInfo.locationIndex].hotelDays = updateInfo.hotelDays;
                            if (updateInfo.hotelOriginalRate) {
                                newTargetCosts.details[updateInfo.locationIndex].hotelOriginalRate = updateInfo.hotelOriginalRate;
                            }
                            if (updateInfo.hotelSplitWith) {
                                newTargetCosts.details[updateInfo.locationIndex].hotelSplitWith = updateInfo.hotelSplitWith;
                            }
                            if (updateInfo.hotelFile) {
                                newTargetCosts.details[updateInfo.locationIndex].hotelFile = updateInfo.hotelFile;
                            }
                        }
                    }

                    const recalculatedGrandTotal = recalculateSiblingTotalCost(fullTargetRecord, newTargetCosts);
                    const splitPayload = {
                        costs: newTargetCosts,
                        totalCost: recalculatedGrandTotal,
                        budgetSource: pendingBudgetSource,
                        status: 'Approved'
                    };
                    if (pendingFinanceSourceId) {
                        splitPayload.financeSourceId = pendingFinanceSourceId;
                    }

                    updates.push({
                        id: updateInfo.empId,
                        data: splitPayload
                    });
                }
            }

            await updateMultipleRecords(updates);
            
            toast.success(`Rincian biaya berhasil disimpan dengan anggaran ${pendingBudgetSource}`);
            isModalOpen = false;
            isConfirmOpen = false;
            fetchRecords();
        } catch (e) {
            console.error('Gagal menyimpan rincian biaya:', e);
            toast.error(
                e instanceof Error
                    ? e.message
                    : 'Gagal menyimpan perubahan.'
            );
            isConfirmOpen = false;
            fetchRecords();
        } finally {
            stopLoading();
        }
    }

    function handleModalReject(event) {
        // Just open confirmation
        isRejectConfirmOpen = true;
    }

    async function processReject() {
        if (!selectedRecord) return;
        startLoading();
        try {
            await updateMultipleRecords([{
                id: selectedRecord.id,
                data: {
                    status: 'Rejected'
                }
            }]);
            toast.success('Pengajuan berhasil ditolak.');
            isModalOpen = false;
            isRejectConfirmOpen = false;
            fetchRecords();
        } catch (e) {
            toast.error(e instanceof Error ? e.message : 'Gagal menolak pengajuan.');
            isRejectConfirmOpen = false;
        } finally {
            stopLoading();
        }
    }

    function markAsPaid(record) {
        recordToPay = record;
        isPaidConfirmOpen = true;
    }

    async function processPaid() {
        if (!recordToPay) return;
        startLoading();
        try {
            await updateMultipleRecords([{
                id: recordToPay.id,
                data: {
                    paymentStatus: 'Paid'
                }
            }]);
            toast.success('Dana berhasil dicairkan. Status menjadi Completed.');
            fetchRecords();
        } catch (e) {
            toast.error(e instanceof Error ? e.message : 'Gagal memproses pencairan dana.');
        } finally {
            stopLoading();
            isPaidConfirmOpen = false;
            recordToPay = null;
        }
    }

    function generateSPD(record) {
        window.open(`/print?type=spd&id=${record.id}&spd=${encodeURIComponent(record.spd)}`, '_blank');
    }

    function generateRincian(record) {
        window.open(`/print?type=rincian&id=${record.id}&spd=${encodeURIComponent(record.spd)}`, '_blank');
    }
    let isExportingExcel = false;

    async function handleQuickExportExcel(layout) {
        isExportingExcel = true;
        try {
            const { blob, filename } = await api.exportFinanceReportExcel({
                layout,
                status: statusFilter !== 'all' && statusFilter !== 'Paid' ? statusFilter : undefined,
                search: searchQuery?.trim() || undefined,
                ...(startDate ? { year: new Date(startDate).getFullYear() } : {})
            });
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = filename;
            document.body.appendChild(a);
            a.click();
            a.remove();
            URL.revokeObjectURL(url);
            toast.success(`Berhasil mengunduh ${filename}`);
        } catch (err) {
            toast.error(err?.message || 'Gagal mengunduh laporan Excel');
        } finally {
            isExportingExcel = false;
        }
    }

    onMount(() => {
        if ($userStore.role !== 'super_admin' && $userStore.role !== 'kasubag' && $userStore.role !== 'tim_keuangan') {
            goto('/dashboard');
            return;
        }
        const urlType = ($page.url.searchParams.get('type') || '').toLowerCase().trim();
        if (urlType === 'dalkot' || urlType === 'dalam_kota') {
            typeFilter = 'dalkot';
        } else if (urlType === 'luar_kota') {
            typeFilter = 'luar_kota';
        } else if (urlType === 'luar_negeri') {
            typeFilter = 'luar_negeri';
        }
        const urlSearch = ($page.url.searchParams.get('search') || '').trim();
        if (urlSearch) {
            searchQuery = urlSearch;
        }
        loadDalkotRows();
        fetchCurrentUsdToIdrRate().catch(() => {});
    });

    onDestroy(() => {
        clearTimeout(debounceTimer);
    });
</script>

<svelte:window on:scroll|passive={handleWindowScroll} />

<div class="space-y-6 pb-20">
    <div class="flex flex-col lg:flex-row justify-between items-start lg:items-center gap-4 bg-white px-6 py-5 rounded-xl border border-[#e6e3dc] shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <div>
            <p class="text-xs text-[#78716c]">Perjalanan dinas • Keuangan</p>
            <h1 class="mt-1 text-2xl font-medium text-[#1c1917] tracking-[-0.015em]">Verifikasi &amp; rekap biaya</h1>
            <p class="text-sm text-[#57534e] mt-1">Periksa rincian biaya perjalanan dinas, pilih sumber dana GUP/LS, lalu unduh rekap Excel</p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
            <a
                href="/dashboard/keuangan/laporan"
                class="inline-flex h-9 items-center gap-1.5 rounded-lg border border-[#e6e3dc] bg-white px-3.5 text-xs font-medium text-[#1c1917] hover:bg-[#f2f0eb] transition-colors"
            >
                Laporan keuangan
            </a>
            <button
                type="button"
                disabled={isExportingExcel}
                on:click={() => handleQuickExportExcel('single')}
                class="inline-flex h-9 items-center gap-1.5 rounded-lg border border-[#e6e3dc] bg-white hover:bg-[#f2f0eb] px-3.5 text-xs font-medium text-[#1c1917] transition-colors disabled:opacity-60"
            >
                {isExportingExcel ? 'Menyiapkan...' : 'Excel (1 sheet)'}
            </button>
            <button
                type="button"
                disabled={isExportingExcel}
                on:click={() => handleQuickExportExcel('split')}
                class="inline-flex h-9 items-center gap-1.5 rounded-lg bg-[#14378c] hover:bg-[#0f2b70] px-3.5 text-xs font-medium text-white transition-colors disabled:opacity-60"
            >
                Excel (2 sheet)
            </button>
        </div>
    </div>

    <div class="bg-white rounded-xl shadow-[0_1px_2px_rgba(28,25,23,0.04)] border border-[#e6e3dc] p-4 mb-6 space-y-3.5">
        <!-- Filter Tipe Perjalanan Dinas -->
        <div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-[#f2f0eb]">
            <div class="inline-flex flex-wrap items-center gap-1 rounded-lg border border-[#e6e3dc] bg-[#f2f0eb] p-0.5">
                {#each typeFilterTabs as tab}
                    <button
                        type="button"
                        on:click={() => { typeFilter = tab.value; }}
                        class="inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer {typeFilter === tab.value
                            ? 'bg-white text-[#14378c] shadow-[0_1px_2px_rgba(28,25,23,0.05)]'
                            : 'text-[#57534e] hover:text-[#1c1917]'}"
                    >
                        <span>{tab.label}</span>
                        {#if typeFilter === 'all' || typeFilter === tab.value}
                            <span class="font-mono text-[11px] {typeFilter === tab.value ? 'text-[#14378c]' : 'text-[#78716c]'}">
                                {tabCounts[tab.value] ?? 0}
                            </span>
                        {/if}
                    </button>
                {/each}
            </div>
            <span class="text-xs text-[#78716c]">
                <strong class="font-mono font-medium text-[#1c1917]">{unifiedItems.length}</strong> perjalanan ditampilkan
            </span>
        </div>

        <AdminTableFilters
            bind:searchQuery
            bind:statusFilter
            bind:sortOption
            bind:startDate
            bind:endDate
            statusOptions={statusOptions}
        />
    </div>
    {#if $userStore.role === 'super_admin' || $userStore.role === 'kasubag' || $userStore.role === 'tim_keuangan'}

        <div class="bg-white rounded-xl shadow-[0_1px_2px_rgba(28,25,23,0.04)] border border-[#e6e3dc] overflow-hidden">
            <div class="hidden lg:block overflow-x-auto w-full relative">
                <table class="w-full text-left text-sm border-collapse min-w-[900px] relative">
                    <thead class="bg-[#f8f7f4] border-b border-[#e6e3dc] text-xs font-medium text-[#57534e] sticky top-0 z-10">
                        <tr>
                            <th class="px-6 py-3.5 whitespace-nowrap w-[14%] font-medium">Kode</th>
                            <th class="px-6 py-3.5 whitespace-nowrap w-[28%] font-medium">Lokasi &amp; kegiatan</th>
                            <th class="px-6 py-3.5 whitespace-nowrap w-[19%] font-medium">Tanggal</th>
                            <th class="px-6 py-3.5 whitespace-nowrap text-right w-[23%] font-medium">Total biaya</th>
                            <th class="px-6 py-3.5 whitespace-nowrap text-center w-[16%] font-medium">Status</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-100">
                        {#if unifiedItems.length === 0}
                            {#if $isFetchingRecords || isFetchingDalkot}
                                {#each Array(5) as _}
                                    <tr class="bg-white border-b border-slate-100 animate-pulse">
                                        <td class="px-6 py-4 whitespace-nowrap"><div class="h-4 bg-slate-200 rounded w-20"></div></td>
                                        <td class="px-6 py-4">
                                            <div class="h-4 bg-slate-200 rounded w-48 mb-2"></div>
                                            <div class="h-3 bg-slate-100 rounded w-32"></div>
                                        </td>
                                        <td class="px-6 py-4 whitespace-nowrap"><div class="h-4 bg-slate-200 rounded w-32"></div></td>
                                        <td class="px-6 py-4 whitespace-nowrap text-right"><div class="h-6 bg-slate-200 rounded-lg w-24 ml-auto"></div></td>
                                        <td class="px-6 py-4 whitespace-nowrap text-center"><div class="h-5 bg-slate-200 rounded-full w-20 mx-auto"></div></td>
                                    </tr>
                                {/each}
                            {:else}
                                <tr>
                                    <td colspan="5" class="p-12 text-center text-slate-500 bg-slate-50/50">
                                        Belum ada pengajuan yang sesuai filter.
                                    </td>
                                </tr>
                            {/if}
                        {:else}
                            {#each unifiedItems as item (item.key)}
                                {@const typeBadge = getTravelTypeBadge(item.travelType)}
                                {#if item.kind === 'travel'}
                                    {@const record = item.record}
                                    <!-- Group Header Row (Luar Kota / Luar Negeri) -->
                                    <tr class="bg-slate-50/80 border-b border-slate-200 cursor-pointer hover:bg-slate-100 transition-colors select-none" on:click={() => toggleGroup(record.spd)}>
                                        <td class="px-6 py-3 whitespace-nowrap">
                                            <div class="flex items-center gap-2.5">
                                                <button class="p-1 rounded-md hover:bg-slate-200 transition-colors focus:outline-none shrink-0" aria-label="Toggle details">
                                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-slate-500 transition-transform duration-200 {expandedGroups[record.spd] ? 'rotate-180' : ''}" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                                                    </svg>
                                                </button>
                                                <div class="flex flex-col gap-1">
                                                    <span class="inline-flex items-center font-mono text-[13px] font-bold tracking-widest text-slate-700">{record.spd}</span>
                                                    <span class="inline-flex w-fit items-center rounded-full px-2 py-0.5 text-[10px] font-bold border {typeBadge.class}">
                                                        {typeBadge.label}
                                                    </span>
                                                </div>
                                            </div>
                                        </td>
                                        <td class="px-6 py-3">
                                            <div class="text-sm text-slate-800 font-medium line-clamp-1" title={formatLocations(record)}>{formatLocations(record)}</div>
                                            <div class="text-xs text-slate-400 line-clamp-1 mt-0.5">{record.stakeholder || 'Tanpa Pimpinan'} • {formatParticipantCount(record.employeesList)}</div>
                                        </td>
                                        <td class="px-6 py-3 whitespace-nowrap">
                                            <div class="text-xs text-slate-500 flex items-center gap-1.5">
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-slate-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                                                </svg>
                                                <span>{new Date(record.startDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric'})} &mdash; {new Date(record.endDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric'})}</span>
                                            </div>
                                        </td>
                                        <td class="px-6 py-3 whitespace-nowrap text-right">
                                            <div class="inline-flex items-center gap-1.5">
                                                {#if record.budgetSource}
                                                    <span class="inline-flex items-center rounded-md border border-blue-200 bg-white px-2 py-1 text-[10px] font-bold text-[#14378c]">
                                                        {record.budgetSource}
                                                    </span>
                                                {/if}
                                                <div class="px-3 py-1 inline-flex bg-blue-50 text-blue-700 font-mono font-bold text-xs rounded-lg border border-blue-100">
                                                    {formatCurrency(item.totalCost)}
                                                </div>
                                            </div>
                                        </td>
                                        <td class="px-6 py-3 whitespace-nowrap text-center">
                                            <span class="inline-flex items-center rounded-full px-2.5 py-1 text-[10px] font-bold  border {getStatusBadge(record).class}">
                                                {getStatusBadge(record).label}
                                            </span>
                                        </td>
                                    </tr>
                                    <!-- Employee Rows -->
                                    {#if expandedGroups[record.spd]}
                                        <tr>
                                            <td colspan="5" class="p-0 border-b border-slate-200">
                                                <table class="w-full text-left text-sm border-collapse bg-white">
                                                    <thead class="bg-slate-100/50 border-y border-slate-200 text-[11px]  font-semibold text-slate-500 shadow-inner">
                                                        <tr>
                                                            <th class="px-6 py-3 text-left font-semibold w-[12%]">NO. SPD</th>
                                                            <th class="px-6 py-3 text-left font-semibold w-[28%]">Nama Pegawai & Kontak</th>
                                                            <th class="px-6 py-3 text-left font-semibold w-[20%]">Kelengkapan</th>
                                                            <th class="px-6 py-3 text-right font-semibold w-[25%]">Total Biaya</th>
                                                            <th class="px-6 py-3 text-center font-semibold w-[15%]">Aksi</th>
                                                        </tr>
                                                    </thead>
                                                    <tbody class="divide-y divide-slate-100">
                                                        {#each record.employeesList as empRecord}
                                                            <tr class="hover:bg-slate-50/50 transition-colors">
                                                                <td class="px-6 py-4 align-middle">
                                                                    <div class="flex items-center gap-3 pl-2">
                                                                        <div class="w-2 h-2 rounded-full bg-slate-300 shrink-0"></div>
                                                                        <div class="font-mono font-bold text-slate-700">{String(empRecord.sequenceNumber || 0).padStart(3, '0')}</div>
                                                                    </div>
                                                                </td>
                                                                <td class="px-6 py-4 align-middle">
                                                                    <div class="font-medium text-slate-900">{empRecord.employee?.name || '-'}</div>
                                                                    <div class="text-xs text-slate-500 mb-1">
                                                                        {#if empRecord.employee?.jabatan && empRecord.employee.jabatan !== '-'}
                                                                            <div class="font-medium text-slate-600">{empRecord.employee.jabatan}</div>
                                                                        {/if}
                                                                        {#if empRecord.employee?.pangkat && empRecord.employee.pangkat !== '-' && empRecord.employee?.golongan && empRecord.employee.golongan !== '-'}
                                                                            <div class="mt-0.5">{empRecord.employee.pangkat} ({empRecord.employee.golongan})</div>
                                                                        {:else if empRecord.employee?.pangkat && empRecord.employee.pangkat !== '-'}
                                                                            <div class="mt-0.5">{empRecord.employee.pangkat}</div>
                                                                        {:else if empRecord.employee?.golongan && empRecord.employee.golongan !== '-'}
                                                                            <div class="mt-0.5">{empRecord.employee.golongan}</div>
                                                                        {:else if empRecord.employee?.rank && empRecord.employee.rank !== '-'}
                                                                            <div class="mt-0.5">{empRecord.employee.rank}</div>
                                                                        {/if}
                                                                    </div>
                                                                    <div class="flex items-center gap-1.5 text-sm text-slate-600">
                                                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-slate-400" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z" /></svg>
                                                                        <span class="text-xs">{empRecord.employee?.nomorHp || '-'}</span>
                                                                    </div>
                                                                </td>
                                                                <td class="px-6 py-4 align-middle text-left">
                                                                    <span class="inline-flex items-center rounded-full px-2.5 py-1 text-[10px] font-bold  border {empRecord.status === 'Rejected' ? 'bg-red-50 text-red-700 border-red-200' : empRecord.status === 'Draft' ? 'bg-yellow-50 text-yellow-700 border-yellow-200' : 'bg-emerald-50 text-emerald-700 border-emerald-200'}">
                                                                        {empRecord.status === 'Rejected' ? 'Rejected' : empRecord.status === 'Draft' ? 'Belum Lengkap' : 'Lengkap'}
                                                                    </span>
                                                                </td>
                                                                <td class="px-6 py-4 align-middle text-right font-mono font-medium text-blue-600">
                                                                    {formatCurrency(empRecord.totalCost || 0)}
                                                                </td>
                                                                <td class="px-6 py-4 align-middle pr-6">
                                                                    <div class="flex items-center justify-center gap-2">
                                                                        {#if empRecord.reportStatus !== 'Completed' && empRecord.status !== 'Rejected'}
                                                                            <button
                                                                                type="button"
                                                                                class="inline-flex items-center gap-1 bg-amber-50 border border-amber-200 text-amber-700 hover:bg-amber-100 px-2.5 py-1.5 rounded-md text-xs font-semibold transition-colors whitespace-nowrap cursor-pointer"
                                                                                title="Kirim notifikasi peringatan ke akun pegawai ini"
                                                                                on:click={(e) => { e.stopPropagation(); openRemindModal(empRecord); }}
                                                                            >
                                                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                                                                    <path stroke-linecap="round" stroke-linejoin="round" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
                                                                                </svg>
                                                                                Ingatkan
                                                                            </button>
                                                                        {/if}
                                                                        {#if canMutateFinance && empRecord.status === 'Approved' && empRecord.paymentStatus !== 'Paid'}
                                                                            <button class="bg-emerald-600 text-white hover:bg-emerald-700 px-3 py-1.5 rounded-lg text-xs font-medium transition-colors whitespace-nowrap" on:click={(e) => { e.stopPropagation(); markAsPaid(empRecord); }}>
                                                                                Cairkan Dana
                                                                            </button>
                                                                        {/if}
                                                                        <button class="bg-white border {empRecord.status === 'Approved' ? 'border-emerald-200 text-emerald-600 hover:bg-emerald-50' : 'border-slate-200 text-blue-600 hover:bg-blue-50'} px-3 py-1.5 rounded-md text-xs font-medium transition-colors shadow-sm whitespace-nowrap" on:click={(e) => { e.stopPropagation(); openEditModal(empRecord); }}>
                                                                            {empRecord.status === 'Approved' ? 'Detail & Edit' : 'Review'}
                                                                        </button>
                                                                    </div>
                                                                </td>
                                                            </tr>
                                                        {/each}
                                                    </tbody>
                                                </table>
                                            </td>
                                        </tr>
                                    {/if}
                                {:else}
                                    {@const dalkot = item.record}
                                    {@const dalkotBadge = getDalkotStatusBadge(dalkot)}
                                    {@const dalkotOfficers = getUniqueDalkotOfficers(dalkot)}
                                    <!-- Group Header Row (Dalam Kota) -->
                                    <tr class="bg-slate-50/80 border-b border-slate-200 cursor-pointer hover:bg-slate-100 transition-colors select-none" on:click={() => toggleGroup(dalkot.businessId)}>
                                        <td class="px-6 py-3 whitespace-nowrap">
                                            <div class="flex items-center gap-2.5">
                                                <button class="p-1 rounded-md hover:bg-slate-200 transition-colors focus:outline-none shrink-0" aria-label="Toggle details">
                                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-slate-500 transition-transform duration-200 {expandedGroups[dalkot.businessId] ? 'rotate-180' : ''}" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                                                    </svg>
                                                </button>
                                                <div class="flex flex-col gap-1">
                                                    <span class="inline-flex items-center font-mono text-[13px] font-bold tracking-widest text-slate-700">{dalkot.businessId}</span>
                                                    <span class="inline-flex w-fit items-center rounded-full px-2 py-0.5 text-[10px] font-bold border {typeBadge.class}">
                                                        {typeBadge.label}
                                                    </span>
                                                </div>
                                            </div>
                                        </td>
                                        <td class="px-6 py-3">
                                            <div class="text-sm text-slate-800 font-medium line-clamp-1" title={dalkot.activityName}>{dalkot.location} — {dalkot.activityName}</div>
                                            <div class="text-xs text-slate-400 line-clamp-1 mt-0.5">{dalkot.category} • {dalkot.accompaniedOfficial || 'Tanpa Pimpinan'} • {formatDalkotParticipantCount(dalkot.officers, dalkot.accompaniedOfficial)}</div>
                                        </td>
                                        <td class="px-6 py-3 whitespace-nowrap">
                                            <div class="text-xs text-slate-500 flex items-center gap-1.5">
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-slate-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                                                </svg>
                                                <span>{new Date(`${String(dalkot.serviceDate).slice(0, 10)}T00:00:00`).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric'})}</span>
                                            </div>
                                        </td>
                                        <td class="px-6 py-3 whitespace-nowrap text-right">
                                            <div class="inline-flex items-center gap-1.5">
                                                {#if dalkot.budgetSource}
                                                    <span class="inline-flex items-center rounded-md border border-blue-200 bg-white px-2 py-1 text-[10px] font-bold text-[#14378c]">
                                                        {dalkot.budgetSource}
                                                    </span>
                                                {/if}
                                                <div class="px-3 py-1 inline-flex bg-sky-50 text-sky-700 font-mono font-bold text-xs rounded-lg border border-sky-100">
                                                    {formatCurrency(item.totalCost)}
                                                </div>
                                            </div>
                                        </td>
                                        <td class="px-6 py-3 whitespace-nowrap text-center">
                                            <span class="inline-flex items-center rounded-full px-2.5 py-1 text-[10px] font-bold  border {dalkotBadge.class}">
                                                {dalkotBadge.label}
                                            </span>
                                        </td>
                                    </tr>
                                    {#if expandedGroups[dalkot.businessId]}
                                        <tr>
                                            <td colspan="5" class="p-0 border-b border-slate-200 bg-white">
                                                <div class="flex flex-wrap items-center justify-between gap-3 px-6 py-3 bg-sky-50/40 border-b border-slate-200">
                                                    <div class="text-xs text-slate-600">
                                                        Transport (SPJ): <strong class="font-mono text-slate-900">{formatCurrency(dalkot.totalSPJAmount || 0)}</strong>
                                                        <span class="mx-1.5 text-slate-300">•</span>
                                                        Uang Harian (Riil): <strong class="font-mono text-slate-900">{formatCurrency(dalkot.totalRiilAmount || 0)}</strong>
                                                        {#if dalkot.budgetSource}
                                                            <span class="mx-1.5 text-slate-300">•</span>
                                                            Anggaran: <strong class="text-[#14378c]">{dalkot.budgetSource}</strong>
                                                        {/if}
                                                    </div>
                                                    <div class="flex flex-wrap items-center gap-2">
                                                        <a
                                                            href={`/dashboard/dalkot/laporan/${encodeURIComponent(dalkot.id)}`}
                                                            class="inline-flex items-center rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 transition-colors"
                                                            on:click|stopPropagation
                                                        >
                                                            Lihat Laporan
                                                        </a>
                                                        {#if canMutateFinance && dalkot.status === 'Sukses' && dalkot.paymentStatus !== 'Paid'}
                                                            <button
                                                                type="button"
                                                                class="bg-emerald-600 text-white hover:bg-emerald-700 px-3 py-1.5 rounded-lg text-xs font-medium transition-colors whitespace-nowrap cursor-pointer"
                                                                on:click={(e) => { e.stopPropagation(); markDalkotAsPaid(dalkot); }}
                                                            >
                                                                Cairkan Dana
                                                            </button>
                                                        {/if}
                                                        <button
                                                            type="button"
                                                            class="bg-white border {dalkot.status === 'Sukses' ? 'border-emerald-200 text-emerald-700 hover:bg-emerald-50' : 'border-blue-200 text-[#14378c] hover:bg-blue-50'} px-3 py-1.5 rounded-md text-xs font-semibold transition-colors shadow-sm whitespace-nowrap cursor-pointer"
                                                            on:click={(e) => { e.stopPropagation(); openDalkotVerifyModal(dalkot); }}
                                                        >
                                                            {dalkot.status === 'Sukses' ? 'Detail & Ubah Anggaran' : 'Review & Verifikasi'}
                                                        </button>
                                                    </div>
                                                </div>
                                                <table class="w-full text-left text-xs border-collapse bg-white">
                                                    <thead class="bg-slate-100/50 border-b border-slate-200 text-[10.5px]  font-semibold text-slate-500">
                                                        <tr>
                                                            <th class="px-6 py-2.5 w-[12%]">NO.</th>
                                                            <th class="px-6 py-2.5 w-[38%]">Nama Petugas</th>
                                                            <th class="px-6 py-2.5 text-right w-[16%]">Transport (SPJ)</th>
                                                            <th class="px-6 py-2.5 text-right w-[16%]">Uang Harian</th>
                                                            <th class="px-6 py-2.5 text-right w-[18%]">Subtotal</th>
                                                        </tr>
                                                    </thead>
                                                    <tbody class="divide-y divide-slate-100">
                                                        {#each dalkotOfficers as off, idx}
                                                            <tr class="hover:bg-slate-50/50">
                                                                <td class="px-6 py-3 font-mono font-bold text-slate-600">{String(idx + 1).padStart(2, '0')}</td>
                                                                <td class="px-6 py-3">
                                                                    <div class="flex items-center gap-1.5">
                                                                        <span class="font-medium text-slate-900">{off.name}</span>
                                                                        {#if off.isPimpinan}
                                                                            <span class="rounded bg-amber-50 border border-amber-200 px-1.5 py-0.5 text-[9px] font-bold uppercase text-amber-700">Pimpinan</span>
                                                                        {/if}
                                                                    </div>
                                                                    <div class="text-[11px] text-slate-400">{off.position}</div>
                                                                </td>
                                                                <td class="px-6 py-3 text-right font-mono text-slate-700">{formatCurrency(off.spj)}</td>
                                                                <td class="px-6 py-3 text-right font-mono text-slate-700">{formatCurrency(off.riil)}</td>
                                                                <td class="px-6 py-3 text-right font-mono font-semibold text-sky-700">{formatCurrency(off.spj + off.riil)}</td>
                                                            </tr>
                                                        {/each}
                                                    </tbody>
                                                </table>
                                            </td>
                                        </tr>
                                    {/if}
                                {/if}
                            {/each}
                        
                        {#if $isFetchingRecords && currentCursor}
                            <tr>
                                <td colspan="5" class="p-4 text-center">
                                    <div class="flex items-center justify-center gap-1">
                                        <LottieLoader size="32px" />
                                        <span class="text-sm text-slate-500">Memuat data selanjutnya...</span>
                                    </div>
                                </td>
                            </tr>
                        {/if}
                        {/if}
                    </tbody>
                </table>
            </div>

            <!-- Mobile Stacked/Card View -->
            <div class="lg:hidden flex flex-col divide-y divide-slate-100 bg-slate-50">
                {#each unifiedItems as item (item.key)}
                    {@const typeBadge = getTravelTypeBadge(item.travelType)}
                    {#if item.kind === 'travel'}
                        {@const record = item.record}
                        <div class="flex flex-col">
                            <!-- Group Header (Mobile) -->
                            <div role="button" tabindex="0" class="p-4 bg-slate-100/80 border-b border-slate-200 cursor-pointer hover:bg-slate-200 transition-colors select-none" on:click={() => toggleGroup(record.spd)} on:keydown={(e) => e.key === 'Enter' && toggleGroup(record.spd)}>
                                <div class="flex justify-between items-start mb-2 gap-2">
                                    <div class="flex items-center flex-wrap gap-2">
                                        <span class="inline-flex items-center font-mono text-[13px] font-bold tracking-widest text-slate-700">{record.spd}</span>
                                        <span class="inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-bold border {typeBadge.class}">
                                            {typeBadge.label}
                                        </span>
                                        {#if record.budgetSource}
                                            <span class="inline-flex items-center rounded border border-blue-200 bg-white px-1.5 py-0.5 text-[10px] font-bold text-[#14378c]">{record.budgetSource}</span>
                                        {/if}
                                    </div>
                                    <button class="p-1 rounded-md bg-white border border-slate-200 shadow-sm hover:bg-slate-50 transition-colors focus:outline-none" aria-label="Toggle details">
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-slate-500 transition-transform duration-200 {expandedGroups[record.spd] ? 'rotate-180' : ''}" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                                        </svg>
                                    </button>
                                </div>
                                <div class="text-sm font-semibold text-slate-800 leading-tight mb-2 pr-6">{record.purpose}</div>
                                <div class="flex flex-col gap-1 text-xs text-slate-600">
                                    <div class="flex items-center gap-1.5">
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-slate-400 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
                                        </svg>
                                        <span class="truncate">{formatLocations(record)}</span>
                                    </div>
                                    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-1.5 sm:gap-0 mt-1">
                                        <div class="flex items-center gap-1.5 text-slate-500 min-w-0">
                                            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                                            </svg>
                                            <span class="truncate">{new Date(record.startDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric'})} &mdash; {new Date(record.endDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric'})}</span>
                                        </div>
                                        <span class="font-semibold text-[10px] text-slate-500  shrink-0">{formatParticipantCount(record.employeesList)}</span>
                                    </div>
                                </div>
                            </div>

                            {#if expandedGroups[record.spd]}
                                <div class="flex flex-col divide-y divide-slate-100 bg-white">
                                    {#each record.employeesList as empRecord}
                                        <div class="p-4 flex flex-col gap-3">
                                            <div class="flex justify-between items-center text-[10px] font-semibold text-slate-400 ">
                                                <span>NO. SPD: {String(empRecord.sequenceNumber || 0).padStart(3, '0')}</span>
                                                <span class="inline-flex items-center rounded-full px-2 py-0.5 text-[9px] font-bold  border {getStatusBadge(empRecord).class}">
                                                    {getStatusBadge(empRecord).label}
                                                </span>
                                            </div>
                                            <div class="flex justify-between items-end gap-2">
                                                <div class="flex flex-col min-w-0">
                                                    <span class="text-[10px] font-semibold text-slate-400  mb-0.5">Pegawai</span>
                                                    <div class="font-medium text-sm text-slate-900 leading-tight truncate">{empRecord.employee?.name || '-'}</div>
                                                </div>
                                                <div class="flex flex-wrap gap-1.5 justify-end">
                                                    {#if empRecord.reportStatus !== 'Completed' && empRecord.status !== 'Rejected'}
                                                        <button
                                                            type="button"
                                                            class="bg-amber-50 border border-amber-200 text-amber-700 hover:bg-amber-100 px-2.5 py-1.5 rounded-md text-[10px] font-bold uppercase transition-colors whitespace-nowrap"
                                                            on:click={(e) => { e.stopPropagation(); openRemindModal(empRecord); }}
                                                        >
                                                            Ingatkan
                                                        </button>
                                                    {/if}
                                                    {#if canMutateFinance && empRecord.status === 'Approved' && empRecord.paymentStatus !== 'Paid'}
                                                        <button class="bg-emerald-600 text-white hover:bg-emerald-700 px-3 py-1.5 rounded-lg text-xs font-medium transition-colors whitespace-nowrap" on:click={(e) => { e.stopPropagation(); markAsPaid(empRecord); }}>
                                                            Cairkan Dana
                                                        </button>
                                                    {/if}
                                                    <button 
                                                        class="bg-white border {empRecord.status === 'Approved' ? 'border-emerald-200 text-emerald-600 hover:bg-emerald-50' : 'border-slate-200 text-blue-600 hover:bg-blue-50'} px-3 py-1.5 rounded-md text-[10px] font-bold uppercase transition-colors shadow-sm whitespace-nowrap" 
                                                        on:click={(e) => { e.stopPropagation(); openEditModal(empRecord); }}
                                                    >
                                                        {empRecord.status === 'Approved' ? 'Edit' : 'Review'}
                                                    </button>
                                                </div>
                                            </div>
                                        </div>
                                    {/each}
                                </div>
                            {/if}
                        </div>
                    {:else}
                        {@const dalkot = item.record}
                        {@const dalkotBadge = getDalkotStatusBadge(dalkot)}
                        <div class="p-4 bg-white space-y-2.5">
                            <div class="flex items-start justify-between gap-2">
                                <div class="flex items-center flex-wrap gap-1.5">
                                    <span class="font-mono text-[13px] font-bold text-slate-800">{dalkot.businessId}</span>
                                    <span class="inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-bold border {typeBadge.class}">{typeBadge.label}</span>
                                    {#if dalkot.budgetSource}
                                        <span class="inline-flex items-center rounded border border-blue-200 bg-blue-50 px-1.5 py-0.5 text-[10px] font-bold text-[#14378c]">{dalkot.budgetSource}</span>
                                    {/if}
                                </div>
                                <span class="inline-flex items-center rounded-full px-2 py-0.5 text-[9px] font-bold uppercase border {dalkotBadge.class}">
                                    {dalkotBadge.label}
                                </span>
                            </div>
                            <div class="text-sm font-semibold text-slate-900 leading-snug">{dalkot.activityName}</div>
                            <div class="text-xs text-slate-500">{dalkot.location} • {dalkot.category} • {formatCurrency(item.totalCost)}</div>
                            <div class="flex flex-wrap justify-end gap-2 pt-1">
                                {#if canMutateFinance && dalkot.status === 'Sukses' && dalkot.paymentStatus !== 'Paid'}
                                    <button type="button" class="bg-emerald-600 text-white px-3 py-1.5 rounded-lg text-xs font-medium" on:click={() => markDalkotAsPaid(dalkot)}>
                                        Cairkan Dana
                                    </button>
                                {/if}
                                <button type="button" class="bg-white border border-blue-200 text-[#14378c] px-3 py-1.5 rounded-lg text-xs font-semibold" on:click={() => openDalkotVerifyModal(dalkot)}>
                                    {dalkot.status === 'Sukses' ? 'Detail & Anggaran' : 'Review & Verifikasi'}
                                </button>
                            </div>
                        </div>
                    {/if}
                {/each}
                {#if unifiedItems.length === 0}
                    {#if $isFetchingRecords || isFetchingDalkot}
                        {#each Array(4) as _}
                            <div class="p-4 bg-white border-b border-slate-200 animate-pulse flex flex-col gap-3">
                                <div class="flex justify-between items-start">
                                    <div class="flex items-center gap-2">
                                        <div class="h-5 bg-slate-200 rounded w-24"></div>
                                        <div class="h-4 bg-slate-200 rounded-full w-16"></div>
                                    </div>
                                    <div class="h-6 bg-slate-200 rounded w-6"></div>
                                </div>
                                <div class="h-4 bg-slate-200 rounded w-3/4"></div>
                                <div class="flex flex-col gap-2 mt-1">
                                    <div class="h-3 bg-slate-200 rounded w-full"></div>
                                    <div class="flex justify-between items-center">
                                        <div class="h-3 bg-slate-200 rounded w-1/2"></div>
                                        <div class="h-3 bg-slate-200 rounded w-16"></div>
                                    </div>
                                </div>
                            </div>
                        {/each}
                    {:else}
                        <div class="p-12 text-center text-slate-500 bg-white">
                            Belum ada pengajuan yang sesuai filter.
                        </div>
                    {/if}
                {/if}
            </div>

            <!-- Removed Pagination Footer -->
        </div>
    {:else}
        <div class="flex flex-col items-center justify-center p-12 text-center border-2 border-dashed border-slate-200 rounded-xl bg-slate-50">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-12 w-12 text-slate-300 mb-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
            </svg>
            <h3 class="text-lg font-medium text-slate-900">Akses Dibatasi</h3>
            <p class="text-slate-500 max-w-sm mt-1">Halaman ini khusus untuk Admin.</p>
        </div>
    {/if}

    <DalkotVerifyModal
        bind:open={isDalkotModalOpen}
        record={selectedDalkotRecord}
        on:updated={handleDalkotUpdated}
    />
    <ConfirmationModal
        bind:open={isDalkotPaidConfirmOpen}
        title="Cairkan Dana Dalam Kota"
        description={`Apakah Anda yakin dana perjalanan dinas dalam kota ${dalkotToPay?.businessId || ''} sudah dicairkan? Status pembayaran akan berubah menjadi Lunas.`}
        confirmText="Ya, Tandai Lunas"
        confirmButtonClass="bg-emerald-600 hover:bg-emerald-700 focus:ring-emerald-500"
        onConfirm={processDalkotPaid}
    />
    <CostModal
        bind:open={isModalOpen}
        record={selectedRecord}
        allRecordsInSpd={allRecordsInSelectedSpd}
        bind:editingCosts={editingCosts}
        on:close={() => isModalOpen = false}
        on:save={handleModalSave}
        on:reject={handleModalReject}
    />
    <ConfirmationModal
        bind:open={isConfirmOpen}
        title="Simpan Rincian Biaya"
        description={`Apakah Anda yakin data rincian biaya ini sudah sesuai? Sumber anggaran: ${pendingBudgetSource || '-'}. Status akan diubah menjadi Approved.`}
        confirmText="Ya, Simpan & Approve"
        onConfirm={processSave}
    />
    <ConfirmationModal
        bind:open={isRejectConfirmOpen}
        title="Tolak Pengajuan"
        description="Apakah Anda yakin ingin menolak pengajuan ini? Status akan dikembalikan dan ditandai sebagai Rejected."
        confirmText="Ya, Tolak Pengajuan"
        confirmButtonClass="bg-red-600 hover:bg-red-700 focus:ring-red-500"
        onConfirm={processReject}
    />
    <ConfirmationModal
        bind:open={isPaidConfirmOpen}
        title="Cairkan Dana"
        description="Apakah Anda yakin dana untuk pegawai ini sudah dicairkan? Status akan berubah menjadi Completed."
        confirmText="Ya, Tandai Lunas"
        confirmButtonClass="bg-emerald-600 hover:bg-emerald-700 focus:ring-emerald-500"
        onConfirm={processPaid}
    />

    <!-- Modal Kirim Pengingat / Peringatan Laporan ke Staff -->
    {#if isRemindModalOpen && recordToRemind}
        <div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 ">
            <div class="w-full max-w-md rounded-2xl bg-white border border-slate-200 shadow-[0_8px_24px_rgba(28,25,23,0.10)] overflow-hidden">
                <div class="px-6 py-4 bg-amber-600 text-white flex items-center justify-between">
                    <div class="flex items-center gap-2.5">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
                        </svg>
                        <h3 class="text-sm font-bold">Kirim Peringatan Laporan ke Staff</h3>
                    </div>
                    <button
                        type="button"
                        on:click={() => { isRemindModalOpen = false; recordToRemind = null; }}
                        class="rounded-lg p-1 text-white/80 hover:text-white hover:bg-white/10 transition-colors cursor-pointer"
                        aria-label="Tutup modal"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                    </button>
                </div>

                <div class="p-6 space-y-4">
                    <div class="rounded-xl bg-slate-50 border border-slate-200/80 p-3.5 text-xs space-y-1">
                        <div class="flex items-center justify-between gap-2">
                            <span class="text-slate-500">Pegawai Tujuan</span>
                            <span class="font-bold text-slate-900">{recordToRemind.employee?.name || '-'}</span>
                        </div>
                        <div class="flex items-center justify-between gap-2">
                            <span class="text-slate-500">ID SPJ / SPD</span>
                            <span class="font-mono font-bold text-blue-700">{recordToRemind.spd || '-'}</span>
                        </div>
                    </div>

                    <div class="space-y-1.5">
                        <label for="admin-remind-msg" class="block text-xs font-semibold text-slate-700">
                            Pesan Peringatan
                        </label>
                        <textarea
                            id="admin-remind-msg"
                            rows="4"
                            bind:value={remindMessage}
                            placeholder="Tulis pesan peringatan untuk pegawai..."
                            class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 py-2.5 text-xs text-slate-800 focus:bg-white focus:border-blue-600 focus:ring-4 focus:ring-blue-600/10 outline-none transition-colors"
                        ></textarea>
                        <p class="text-[11px] text-slate-400">
                            Notifikasi akan langsung muncul sebagai peringatan pada akun SIPERDIN pegawai tersebut.
                        </p>
                    </div>

                    <div class="flex items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            disabled={isSendingReminder}
                            on:click={() => { isRemindModalOpen = false; recordToRemind = null; }}
                            class="rounded-xl border border-slate-200 bg-white hover:bg-slate-50 px-4 py-2 text-xs font-semibold text-slate-600 transition-colors cursor-pointer"
                        >
                            Batal
                        </button>
                        <button
                            type="button"
                            disabled={isSendingReminder}
                            on:click={processSendReminder}
                            class="inline-flex items-center gap-1.5 rounded-xl bg-amber-600 hover:bg-amber-700 px-4 py-2 text-xs font-semibold text-white transition-colors disabled:opacity-60 cursor-pointer"
                        >
                            {isSendingReminder ? 'Mengirim...' : 'Kirim Peringatan'}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}
</div>
