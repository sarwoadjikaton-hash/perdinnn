<script>
    import { onMount } from 'svelte';
    import { api } from '$lib/shared/api';
    import { userStore } from '$lib/features/auth/store';
    import {
        provincesStore,
        stakeholdersStore,
        stakeholderPendampingMapStore,
        isTeamOperatorAccount,
        inferDefaultStakeholderForUser,
        findLoggedInOfficer,
        prioritizeLoggedInOfficer,
        inferUangRepresentasi,
        findPimpinanOfficer
    } from '$lib/shared/stores/master-data';
    import { recordsStore, addRecord, loadRecords } from '$lib/features/pengajuan/store';
    import { loadingStore, startLoading, stopLoading } from '$lib/shared/stores/loading';
    import { toast } from '$lib/shared/stores/toast';
    import { calculateMultiLocationBreakdown, summarizeLocations } from '$lib/shared/utils/utils';
    import { goto, invalidateAll } from '$app/navigation';
    import { page } from '$app/stores';
    import { browser } from '$app/environment';
    
    // Components
    import ProposalHeader from '$lib/features/pengajuan/ui/ProposalHeader.svelte';
    import ProposalForm from '$lib/features/pengajuan/ui/ProposalForm.svelte';
    import ProposalSidebar from '$lib/features/pengajuan/ui/ProposalSidebar.svelte';
    
    import BasicInfoCard from '$lib/features/pengajuan/ui/BasicInfoCard.svelte';
    import LocationCard from '$lib/features/pengajuan/ui/LocationCard.svelte';
    import SuratTugasListCard from '$lib/features/pengajuan/ui/SuratTugasListCard.svelte';
    import StakeholderCard from '$lib/features/pengajuan/ui/StakeholderCard.svelte';
    import EmployeeSelectorCard from '$lib/features/pengajuan/ui/EmployeeSelectorCard.svelte';
    import CostEstimateCard from '$lib/features/pengajuan/ui/CostEstimateCard.svelte';
    
    import { ConfirmationModal } from '$lib/shared/ui/confirmation-modal';

    const ALLOWED_TRAVEL_TYPES = ['dalam_kota', 'luar_kota', 'luar_negeri'];
    $: rawType = $page.url.searchParams.get('type') || '';
    $: selectedType = ALLOWED_TRAVEL_TYPES.includes(rawType) ? rawType : '';

    // Fetch users for employee selection (Protokol role only)
    /** @type {any[]} */
    let protokolOfficers = [];
    let isFetchingOfficers = true;

    // Form State
    /** 
     * @type {{
     *   locations: Array<{
     *     startDate: string,
     *     endDate: string,
     *     location: string,
     *     province: string
     *   }>,
     *   suratTugas: File | null,
     *   suratTugasNumber: string,
     *   spdNumberInput: string,
     *   purpose: string,
     *   stakeholder: string,
     *   agenda: string,
     *   selectedEmployees: any[]
     * }} 
     */
    let formData = {
        locations: [
            {
                startDate: '',
                endDate: '',
                location: '',
                province: ''
            }
        ],
        suratTugas: null,
        suratTugasNumber: '',
        spdNumberInput: '',
        purpose: '',
        stakeholder: '',
        agenda: '',
        selectedEmployees: []
    };

    function addLocation() {
        formData.locations = [
            ...formData.locations,
            { startDate: '', endDate: '', location: '', province: '' }
        ];
    }

    /** @param {number} index */
    function removeLocation(index) {
        if (formData.locations.length <= 1) return;
        formData.locations = formData.locations.filter((_, i) => i !== index);
    }

    let isReadOnly = false;
    let isSuccessfullySubmitted = false;
    let isSubmitting = false;

    let isConfirmOpen = false;
    let includePimpinanInSpj = true;

    /** @type {import('$lib/shared/api/types').SuratTugasEntry[]} */
    let suratTugasList = [
        {
            id: 'st-initial',
            label: 'Surat Tugas 1',
            roleScope: 'all',
            number: '',
            date: '',
            purpose: '',
            employeeIds: [],
            file: null
        }
    ];

    // Helper to get overall start/end dates
    $: minStartDate = formData.locations.reduce((min, loc) => {
        if (!loc.startDate) return min;
        if (!min || loc.startDate < min) return loc.startDate;
        return min;
    }, '');

    $: maxEndDate = formData.locations.reduce((max, loc) => {
        if (!loc.endDate) return max;
        if (!max || loc.endDate > max) return loc.endDate;
        return max;
    }, '');

    // Cost Calculations (Multi-Provinsi dengan deduplikasi hari transisi & pencocokan provinsi case-insensitive)
    $: multiLocBreakdown = calculateMultiLocationBreakdown(formData.locations, $provincesStore);
    $: days = multiLocBreakdown.totalDays;
    $: totalCost = multiLocBreakdown.totalSbm;
    $: costBreakdown = multiLocBreakdown.byProvince;
    $: hasTransitionOverlap = multiLocBreakdown.hasTransitionOverlap;

    // Pimpinan yang didampingi otomatis dibuatkan record tersendiri (Rincian Biaya, Representasi & Laporan terpisah dari staf)
    $: selectedPimpinanOfficer = findPimpinanOfficer(formData.stakeholder, protokolOfficers);
    $: effectiveEmployeeIds = (() => {
        const ids = [...formData.selectedEmployees];
        if (
            includePimpinanInSpj &&
            selectedPimpinanOfficer &&
            !ids.some((id) => String(id) === String(selectedPimpinanOfficer.id))
        ) {
            ids.push(selectedPimpinanOfficer.id);
        }
        return ids;
    })();
    $: selectedEffectiveOfficers = effectiveEmployeeIds
        .map((id) => protokolOfficers.find((u) => String(u.id) === String(id)))
        .filter(Boolean);

    // Uang Representasi (SBM 28.2) otomatis untuk Pejabat Negara/Wamen, Eselon I, Eselon II (termasuk Pimpinan yang didampingi)
    $: representationBreakdown =
        days > 0 && selectedType !== 'luar_negeri'
            ? effectiveEmployeeIds
                  .map((id) => {
                      const emp = protokolOfficers.find((u) => u.id === id);
                      if (!emp) return null;
                      const rep = inferUangRepresentasi(emp, selectedType || 'luar_kota');
                      if (!rep) return null;
                      return {
                          name: emp.name,
                          label: rep.label,
                          rate: rep.rate,
                          days,
                          total: rep.rate * days
                      };
                  })
                  .filter(Boolean)
            : [];
    $: totalRepresentationCost = representationBreakdown.reduce((sum, item) => sum + (item ? item.total : 0), 0);
    
    /** @type {string[]} */
    let disabledEmployeeIds = []; // We rely on backend validation for overlapping employees instead of checking on the frontend.

    // Sesuaikan daftar pendamping/petugas berdasarkan Pimpinan/Stakeholder yang dipilih
    let showAllOfficers = false;
    let hasAutoSelectedSelf = false;
    $: loggedInOfficer = findLoggedInOfficer($userStore, protokolOfficers);

    // Otomatis centang user yang sedang login (mis. Katon) saat daftar petugas & profil siap
    $: if (!isFetchingOfficers && !hasAutoSelectedSelf && protokolOfficers.length > 0 && ($userStore?.id || $userStore?.email)) {
        if (isTeamOperatorAccount($userStore)) {
            if (!formData.stakeholder) {
                const inferred = inferDefaultStakeholderForUser($userStore, $stakeholdersStore);
                if (inferred) {
                    formData.stakeholder = inferred;
                }
            }
            hasAutoSelectedSelf = true;
        } else if (loggedInOfficer) {
            if (formData.selectedEmployees.length === 0) {
                formData.selectedEmployees = [loggedInOfficer.id];
            }
            hasAutoSelectedSelf = true;
        } else {
            hasAutoSelectedSelf = true;
        }
    }

    $: if (
        !isFetchingOfficers &&
        isTeamOperatorAccount($userStore) &&
        !formData.stakeholder &&
        ($stakeholdersStore || []).length > 0
    ) {
        const inferred = inferDefaultStakeholderForUser($userStore, $stakeholdersStore);
        if (inferred) {
            formData.stakeholder = inferred;
        }
    }

    $: hasFilterActive = Boolean(formData.stakeholder && $stakeholderPendampingMapStore[formData.stakeholder]?.length);

    $: displayedOfficers = (() => {
        let list = protokolOfficers;
        if (formData.stakeholder && !showAllOfficers) {
            const allowed = $stakeholderPendampingMapStore[formData.stakeholder];
            if (allowed && allowed.length > 0) {
                list = protokolOfficers.filter(
                    o =>
                        allowed.some(name => (o.name || '').toLowerCase().includes(name.toLowerCase())) ||
                        (loggedInOfficer && String(o.id) === String(loggedInOfficer.id))
                );
            }
        }
        return prioritizeLoggedInOfficer(list, loggedInOfficer);
    })();

    let previousStakeholder = '';
    $: if (formData.stakeholder !== previousStakeholder) {
        if (previousStakeholder && formData.stakeholder && !showAllOfficers) {
            const allowed = $stakeholderPendampingMapStore[formData.stakeholder] || [];
            if (allowed.length > 0) {
                formData.selectedEmployees = formData.selectedEmployees.filter(id => {
                    if (loggedInOfficer && String(id) === String(loggedInOfficer.id)) return true;
                    const emp = protokolOfficers.find(o => o.id === id);
                    return emp && allowed.some(name => (emp.name || '').toLowerCase().includes(name.toLowerCase()));
                });
            }
        }
        previousStakeholder = formData.stakeholder;
    }

    $: {
        if (!$loadingStore && !isSuccessfullySubmitted && minStartDate && maxEndDate && disabledEmployeeIds.length > 0) {
            const conflicts = formData.selectedEmployees.filter(id => disabledEmployeeIds.includes(id));
            if (conflicts.length > 0) {
                 formData.selectedEmployees = formData.selectedEmployees.filter(id => !disabledEmployeeIds.includes(id));
                 toast.warning('Beberapa petugas yang dipilih telah dihapus karena jadwal bentrok.');
            }
        }
    }

    /** @param {CustomEvent} event */
    function toggleEmployee(event) {
        if (isReadOnly) return;
        const employeeId = event.detail;
        if (disabledEmployeeIds.includes(employeeId)) {
             toast.error('Petugas ini sedang bertugas pada rentang tanggal tersebut.');
             return;
        }
        if (formData.selectedEmployees.includes(employeeId)) {
            formData.selectedEmployees = formData.selectedEmployees.filter(id => id !== employeeId);
        } else {
            formData.selectedEmployees = [...formData.selectedEmployees, employeeId];
        }
    }

    function handleSubmit() {
        if (isSubmitting) return;

        if (effectiveEmployeeIds.length > 20) {
            toast.warning('Maksimal 20 Petugas (termasuk Pimpinan) yang diperbolehkan dalam satu pengajuan.');
            return;
        }

        if (formData.locations.some(loc => !loc.startDate || !loc.endDate || !loc.province) || effectiveEmployeeIds.length === 0) {
            toast.error('Harap lengkapi semua field wajib di setiap lokasi dan pilih minimal satu pegawai.');
            return;
        }
        if (formData.locations.some(loc => {
            const start = Date.parse(loc.startDate);
            const end = Date.parse(loc.endDate);
            return Number.isNaN(start) || Number.isNaN(end) || end < start;
        })) {
            toast.error('Ada tanggal yang tidak valid atau tanggal selesai mendahului tanggal mulai.');
            return;
        }

        const rawSpd = String(formData.spdNumberInput || '').trim();
        if (rawSpd) {
            const spdInt = Number(rawSpd);
            if (!/^\d+$/.test(rawSpd) || !Number.isInteger(spdInt) || spdInt < 1 || spdInt > 999999) {
                toast.error('Nomor Urut SPD harus berupa bilangan bulat positif antara 1 sampai 999999.');
                return;
            }
        }

        const missingPurposeIndex = suratTugasList.findIndex((st) => !(st.purpose || '').trim());
        if (missingPurposeIndex !== -1) {
            toast.error(`Tujuan perjalanan pada Surat Tugas #${missingPurposeIndex + 1} wajib diisi.`);
            return;
        }
        if (suratTugasList.length > 1) {
            const emptyOfficerIndex = suratTugasList.findIndex((st) => !st.employeeIds || st.employeeIds.length === 0);
            if (emptyOfficerIndex !== -1) {
                toast.error(`Pilih minimal satu pegawai untuk ${suratTugasList[emptyOfficerIndex].label || `Surat Tugas #${emptyOfficerIndex + 1}`}.`);
                return;
            }
            const missingOfficer = selectedEffectiveOfficers.find(
                (o) => !suratTugasList.some((st) => st.employeeIds.some((id) => String(id) === String(o.id)))
            );
            if (missingOfficer) {
                toast.error(`Pegawai "${missingOfficer.name}" belum dimasukkan ke Surat Tugas mana pun.`);
                return;
            }
        }

        isConfirmOpen = true;
    }

    async function processSubmit() {
        if (isSubmitting) return;
        isSubmitting = true;
        startLoading();
        // Gabungkan staf terpilih + Pimpinan yang didampingi (jika dicentang) agar Pimpinan mendapat
        // record Rincian Biaya, Uang Representasi, dan Laporan tersendiri terpisah dari staf
        const selectedUsers = effectiveEmployeeIds
            .map(id => protokolOfficers.find(u => u.id === id))
            .filter(Boolean);

        /** @type {Record<string, string>} */
        const uploadedPathsByStId = {};
        for (let i = 0; i < suratTugasList.length; i++) {
            const st = suratTugasList[i];
            if (!st.file) continue;
            try {
                const res = await api.uploadFile(st.file);
                uploadedPathsByStId[st.id] = res.path;
            } catch (e) {
                const err = /** @type {Error} */ (e);
                toast.error(err?.message || `Gagal mengunggah berkas Surat Tugas #${i + 1}.`);
                isConfirmOpen = false;
                isSubmitting = false;
                stopLoading();
                return;
            }
        }

        let finalSpd = "";
        const rawSpd = String(formData.spdNumberInput || '').trim();
        if (rawSpd) {
            const paddedNumber = rawSpd.padStart(3, '0');
            finalSpd = `ID-SPJ-${paddedNumber}`;
        }

        const effectiveIdStrings = effectiveEmployeeIds.map((id) => String(id));
        const suratTugasGroups = suratTugasList.map((st) => ({
            label: (st.label || '').trim() || 'Surat Tugas',
            suratTugasNumber: (st.number || '').trim(),
            suratTugasDate: st.date || undefined,
            suratTugasPath: uploadedPathsByStId[st.id] || '',
            purpose: (st.purpose || '').trim(),
            agenda: formData.agenda,
            employeeIds: suratTugasList.length === 1 ? effectiveIdStrings : st.employeeIds.map((id) => String(id))
        }));
        const firstSt = suratTugasGroups[0];
        const uniquePurposes = Array.from(new Set(suratTugasGroups.map((g) => g.purpose).filter(Boolean)));
        const uniqueNumbers = Array.from(new Set(suratTugasGroups.map((g) => g.suratTugasNumber).filter(Boolean)));

        const locSummary = summarizeLocations(formData.locations);
        const dailyRateApprox = days > 0 ? Math.round(totalCost / days) : 0;
        const tripData = {
            spd: finalSpd, // Use the manually crafted SPD if provided, else empty
            email: $userStore?.email || '',
            startDate: minStartDate,
            endDate: maxEndDate,
            suratTugasPath: firstSt?.suratTugasPath || null,
            suratTugasNumber: uniqueNumbers.join(' ; '),
            suratTugasDate: firstSt?.suratTugasDate || undefined,
            suratTugasGroups,
            locations: formData.locations, // Multi-lokasi / multi-provinsi
            // Ringkasan gabungan semua lokasi & provinsi (kompatibel pencarian, notifikasi, tabel)
            location: locSummary.locationSummary || formData.locations[0].location,
            province: locSummary.provinceSummary || formData.locations[0].province,
            purpose: uniquePurposes.join(' / ') || formData.purpose || '',
            stakeholder: formData.stakeholder || '',
            agenda: formData.agenda,
            employees: selectedUsers,
            type: selectedType, // Save the type as well
            totalCost: totalCost, // Set calculated cost (per orang)
            ...(selectedType !== 'luar_negeri'
                ? {
                      costs: {
                          transportMode: 'pesawat',
                          dailyAllowanceDays: days,
                          dailyAllowanceRate: dailyRateApprox,
                          ticketGo: 0,
                          ticketBack: 0,
                          hotelDays: 0,
                          hotelRate: 0,
                          localTransport: 0,
                          regionalTransport: 0,
                          otherCost: 0,
                          otherCostDesc: ''
                      }
                  }
                : {})
        };
        
        try {
            const created = await addRecord(tripData);

            // Inisialisasi otomatis Uang Representasi (SBM 28.2) secara berurutan pada finance_report_meta
            if (selectedType !== 'luar_negeri' && Array.isArray(created) && created.length > 0 && days > 0) {
                for (const rec of created) {
                    const emp = selectedUsers.find((u) => String(u.id) === String(rec.employeeId));
                    const rep = inferUangRepresentasi(emp, selectedType || 'luar_kota');
                    if (!rep) continue;
                    await api.updateFinanceReportMeta(rec.id, {
                        representationRate: rep.rate,
                        representationDays: days,
                        updateCosts: false
                    });
                    await api.updateRecord(rec.id, {
                        totalCost: totalCost + rep.rate * days
                    });
                }
            }

            isSuccessfullySubmitted = true; // Set flag to prevent reactive conflict check
            isConfirmOpen = false;
            toast.success('Pengajuan Berhasil Disimpan.');
            
            // WA Notification is now handled automatically by the backend via Fonnte API.
            
            await invalidateAll();
            
            goto(selectedType === 'luar_negeri' ? '/dashboard/luar-negeri' : '/dashboard/pengajuan');
        } catch (e) {
            const err = /** @type {Error} */ (e);
            toast.error(err.message || 'Gagal menyimpan pengajuan.');
        } finally {
            isSubmitting = false;
            stopLoading();
        }
    }

    /** @param {string} type */
    function getLabel(type) {
        if (type === 'dalam_kota') return 'Dalam Kota';
        if (type === 'luar_kota') return 'Luar Kota';
        if (type === 'luar_negeri') return 'Luar Negeri';
        return '';
    }
    onMount(async () => {
        if (typeof window === 'undefined') return;

        if (localStorage.getItem('auth_token')) {
            try {
                const users = await api.getUsers();
                // Saring akun operator tim (Pendamping Sekjen/Stafsus/Sahli) agar hanya pegawai riil yang bisa dipilih berangkat
                protokolOfficers = (users || []).filter(u =>
                    (u.role === 'protokol' || u.role === 'staf' || u.role === 'pimpinan') &&
                    !isTeamOperatorAccount(u)
                );
            } catch (e) {
                console.error("Failed to load initial data", e);
            } finally {
                isFetchingOfficers = false;
            }
        } else {
            isFetchingOfficers = false;
        }
    });
</script>

<div class="w-full space-y-8 pb-20">
    {#if !selectedType}
        <!-- Back Button -->
        <div class="w-full mb-4">
            <a href="/dashboard/pengajuan" class="inline-flex items-center px-4 py-2 text-sm font-medium text-slate-700 bg-white border border-slate-200 rounded-lg hover:bg-slate-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors shadow-xs">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 mr-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" />
                </svg>
                Kembali
            </a>
        </div>

        <!-- Selection Screen -->
        <div class="flex flex-col items-center justify-center min-h-[50vh] md:min-h-[60vh] py-6 md:py-0">
            <div class="text-center mb-8 md:mb-10 space-y-2 px-4">
                <h2 class="text-2xl md:text-3xl font-bold text-slate-900 tracking-tight">Pengajuan Perjalanan Dinas</h2>
                <p class="text-sm md:text-base text-slate-500 max-w-md mx-auto">Silakan pilih jenis perjalanan dinas yang akan diajukan.</p>
            </div>
            
            <div class="grid grid-cols-1 md:grid-cols-3 gap-4 md:gap-6 w-full max-w-5xl px-0 md:px-4">
                <!-- Card Dalam Kota -->
                <a href="/dashboard/dalkot/pengajuan" class="group relative flex flex-col items-center p-6 md:p-7 bg-white rounded-xl border border-slate-200 hover:border-[#14378c] hover:shadow-md  transition-colors duration-200">
                    <div class="h-16 w-16 bg-emerald-50 border border-emerald-100 rounded-full flex items-center justify-center mb-5 group-hover:bg-emerald-100 transition-colors">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-8 w-8 text-emerald-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
                        </svg>
                    </div>
                    <h3 class="text-lg font-bold text-slate-900 mb-2 group-hover:text-[#14378c]">Dalam Kota</h3>
                    <p class="text-xs md:text-sm text-slate-500 text-center leading-relaxed">
                        Perjalanan dinas dalam kota (Dalkot) untuk kategori uang harian, transport, atau keduanya.
                    </p>
                </a>

                <!-- Card Luar Kota -->
                <a href="?type=luar_kota" class="group relative flex flex-col items-center p-6 md:p-7 bg-white rounded-xl border border-slate-200 hover:border-[#14378c] hover:shadow-md  transition-colors duration-200">
                    <div class="h-16 w-16 bg-blue-50 border border-blue-100 rounded-full flex items-center justify-center mb-5 group-hover:bg-blue-100 transition-colors">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-8 w-8 text-[#14378c]" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 20l-5.447-2.724A1 1 0 013 16.382V5.618a1 1 0 011.447-.894L9 7m0 13l6-3m-6 3V7m6 10l4.553 2.276A1 1 0 0021 18.382V7.618a1 1 0 00-.553-.894L15 4m0 13V4m0 0L9 7" />
                        </svg>
                    </div>
                    <h3 class="text-lg font-bold text-slate-900 mb-2 group-hover:text-[#14378c]">Luar Kota</h3>
                    <p class="text-xs md:text-sm text-slate-500 text-center leading-relaxed">
                        Perjalanan dinas ke luar kota/kabupaten atau lintas provinsi di dalam negeri.
                    </p>
                </a>

                <!-- Card Luar Negeri -->
                <a href="/dashboard/luar-negeri/pengajuan" class="group relative flex flex-col items-center p-6 md:p-7 bg-white rounded-xl border border-slate-200 hover:border-[#14378c] hover:shadow-md  transition-colors duration-200">
                    <div class="h-16 w-16 bg-indigo-50 border border-indigo-100 rounded-full flex items-center justify-center mb-5 group-hover:bg-indigo-100 transition-colors">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-8 w-8 text-indigo-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                        </svg>
                    </div>
                    <h3 class="text-lg font-bold text-slate-900 mb-2 group-hover:text-[#14378c]">Luar Negeri</h3>
                    <p class="text-xs md:text-sm text-slate-500 text-center leading-relaxed">
                        Perjalanan dinas ke luar negeri untuk tugas negara, konferensi internasional, atau kunjungan kerja.
                    </p>
                </a>
            </div>
        </div>
    {:else}
        <!-- Back Button & Form -->
        <div class="flex items-center mb-6 gap-3">
            <a href="/dashboard/pengajuan/new" class="inline-flex items-center px-4 py-2 text-sm font-medium text-slate-700 bg-white border border-slate-200 rounded-lg hover:bg-slate-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors shadow-xs">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 mr-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" />
                </svg>
                Kembali ke Pilihan
            </a>
            <div class="h-8 w-px bg-slate-200"></div>
            <span class="text-sm font-semibold text-indigo-700 bg-indigo-50 px-3 py-1.5 rounded-lg border border-indigo-100">
                {getLabel(selectedType)}
            </span>
        </div>

        <ProposalHeader />
        
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
            <ProposalForm>
                <BasicInfoCard 
                    email={$userStore.email} 
                    bind:suratTugas={formData.suratTugas}
                    bind:suratTugasNumber={formData.suratTugasNumber}
                    bind:spdNumberInput={formData.spdNumberInput}
                    readonly={isReadOnly}
                    hideSuratTugas={true}
                />
                
                <LocationCard 
                    bind:locations={formData.locations}
                    bind:purpose={formData.purpose}
                    bind:agenda={formData.agenda}
                    provinces={$provincesStore}
                    travelType={selectedType}
                    readonly={isReadOnly}
                    hidePurpose={true}
                    on:add={addLocation}
                    on:remove={(e) => removeLocation(e.detail)}
                />

                <SuratTugasListCard
                    bind:entries={suratTugasList}
                    officers={selectedEffectiveOfficers}
                    pimpinanOfficer={includePimpinanInSpj ? selectedPimpinanOfficer : null}
                    mode="luar_kota"
                    readonly={isReadOnly}
                />
            </ProposalForm>

            <ProposalSidebar>
                <StakeholderCard 
                    stakeholders={$stakeholdersStore}
                    bind:selectedStakeholder={formData.stakeholder}
                    readonly={isReadOnly}
                />

                {#if selectedPimpinanOfficer}
                    <div class="rounded-xl border border-blue-200 bg-blue-50/70 px-4 py-3 text-xs text-slate-700 space-y-2">
                        <div class="flex items-center justify-between gap-2">
                            <span class="font-bold text-[#14378c]">Perjalanan Dengan Pimpinan</span>
                            <span class="rounded-full bg-[#14378c] px-2 py-0.5 text-[10px] font-semibold text-white">Terpisah</span>
                        </div>
                        <p class="leading-relaxed">
                            <strong>{selectedPimpinanOfficer.name}</strong> dapat dibuatkan <strong>Laporan Pimpinan</strong> dan <strong>Rincian Biaya + Uang Representasi</strong> terpisah dari staf.
                        </p>
                        <label class="flex items-center gap-2 pt-1 border-t border-blue-200/70 cursor-pointer select-none font-medium text-slate-800">
                            <input
                                type="checkbox"
                                bind:checked={includePimpinanInSpj}
                                disabled={isReadOnly}
                                class="h-4 w-4 rounded border-slate-300 text-[#14378c] focus:ring-[#14378c]"
                            />
                            <span>Sertakan Pimpinan dalam pengajuan &amp; SPJ ini</span>
                        </label>
                    </div>
                {/if}
                
                <EmployeeSelectorCard disabledIds={disabledEmployeeIds}
                    employees={displayedOfficers}
                    selectedEmployees={formData.selectedEmployees}
                    isLoading={isFetchingOfficers}
                    readonly={isReadOnly}
                    hasFilterActive={hasFilterActive}
                    currentUserId={loggedInOfficer?.id ?? null}
                    bind:showAllOfficers
                    on:toggle={toggleEmployee}
                    on:submit={handleSubmit}
                />
                {#if days > 0 && effectiveEmployeeIds.length > 0 && selectedType !== 'luar_negeri'}
                    <CostEstimateCard
                        breakdown={costBreakdown}
                        employeeCount={effectiveEmployeeIds.length}
                        totalCost={totalCost * effectiveEmployeeIds.length + totalRepresentationCost}
                        representationBreakdown={representationBreakdown}
                        hasTransitionOverlap={hasTransitionOverlap}
                        readonly={isReadOnly}
                    />
                {:else if days > 0 && effectiveEmployeeIds.length > 0 && selectedType === 'luar_negeri'}
                    <div class="bg-white rounded-xl shadow-sm border border-slate-200 p-5 space-y-2.5">
                        <div class="flex items-center justify-between">
                            <span class="text-xs font-semibold  text-slate-500">Ringkasan Perjalanan</span>
                            <span class="text-xs font-semibold px-2.5 py-0.5 rounded-full bg-indigo-50 text-indigo-700 border border-indigo-200">Luar Negeri</span>
                        </div>
                        <div class="flex items-center justify-between text-sm">
                            <span class="text-slate-500">Durasi Perjalanan</span>
                            <span class="font-semibold text-slate-900">{days} Hari</span>
                        </div>
                        <div class="flex items-center justify-between text-sm">
                            <span class="text-slate-500">Jumlah Petugas</span>
                            <span class="font-semibold text-slate-900">{effectiveEmployeeIds.length} Orang</span>
                        </div>
                        <p class="text-[11px] text-slate-500 pt-1 border-t border-slate-100">
                            Rincian biaya perjalanan luar negeri (tiket, akomodasi, uang harian valas/rupiah) dilengkapi pada menu <strong>Dinas Luar Negeri &gt; Laporan &amp; Berkas</strong>.
                        </p>
                    </div>
                {/if}
            </ProposalSidebar>
        </div>

        <ConfirmationModal 
            bind:open={isConfirmOpen}
            title="Simpan Pengajuan"
            description="Apakah Anda yakin data pengajuan ini sudah benar? Setelah disimpan, data akan masuk ke sistem."
            confirmText="Ya, Simpan"
            onConfirm={processSubmit}
        />
    {/if}
</div>



