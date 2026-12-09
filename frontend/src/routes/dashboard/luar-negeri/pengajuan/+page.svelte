<script lang="ts">
    import { onMount } from 'svelte';
    import { goto, invalidateAll } from '$app/navigation';
    import { ArrowLeft, Edit3, FileText, Globe, RefreshCw, Upload, X } from 'lucide-svelte';

    import { api } from '$lib/shared/api';
    import type { SuratTugasEntry } from '$lib/shared/api/types';
    import { userStore } from '$lib/features/auth/store';
    import { addRecord } from '$lib/features/pengajuan/store';
    import {
        stakeholdersStore,
        stakeholderPendampingMapStore,
        isTeamOperatorAccount,
        inferDefaultStakeholderForUser,
        findLoggedInOfficer,
        prioritizeLoggedInOfficer,
        findPimpinanOfficer
    } from '$lib/shared/stores/master-data';
    import {
        SBM_LUAR_NEGERI_REGIONS,
        LUAR_NEGERI_GOLONGAN_META,
        DEFAULT_USD_TO_IDR_RATE,
        DEFAULT_USD_RATE_SOURCE,
        fetchCurrentUsdToIdrRate,
        fetchLiveUsdToIdrOnly,
        saveUsdToIdrSettings,
        findLuarNegeriRate,
        inferLuarNegeriGolongan,
        type LuarNegeriGolongan
    } from '$lib/shared/stores/sbm-luar-negeri';
    import { toast } from '$lib/shared/stores/toast';
    import { startLoading, stopLoading } from '$lib/shared/stores/loading';
    import { ConfirmationModal } from '$lib/shared/ui/confirmation-modal';

    import ProposalForm from '$lib/features/pengajuan/ui/ProposalForm.svelte';
    import ProposalSidebar from '$lib/features/pengajuan/ui/ProposalSidebar.svelte';
    import StakeholderCard from '$lib/features/pengajuan/ui/StakeholderCard.svelte';
    import EmployeeSelectorCard from '$lib/features/pengajuan/ui/EmployeeSelectorCard.svelte';
    import SuratTugasListCard from '$lib/features/pengajuan/ui/SuratTugasListCard.svelte';

    const GOLONGAN_LIST: LuarNegeriGolongan[] = ['A', 'B', 'C', 'D'];

    let loading = true;
    let saving = false;
    let isConfirmOpen = false;

    let protokolOfficers: any[] = [];
    let selectedEmployees: string[] = [];
    let showAllOfficers = false;
    let previousStakeholder = '';
    let hasAutoSelectedSelf = false;
    let includePimpinanInSpj = true;
    let fileInput: HTMLInputElement | null = null;
    let kursUsdToIdr = DEFAULT_USD_TO_IDR_RATE;
    let kursSource = DEFAULT_USD_RATE_SOURCE;
    let kursMode: 'auto' | 'manual' = 'auto';
    let kursUpdatedAt = '';
    let kursUpdatedBy = '';
    let isFetchingKurs = true;
    let showKursEditor = false;
    let editKursMode: 'auto' | 'manual' = 'auto';
    let editKursRateInput = '';
    let savingKurs = false;
    let fetchingLivePreview = false;

    $: canManageKurs = ['super_admin', 'tim_keuangan'].includes(($userStore?.role || '').toLowerCase());

    let form = {
        startDate: '',
        endDate: '',
        country: '',
        city: '',
        activityName: '',
        accompaniedOfficial: '',
        assignmentLetterNumber: '',
        assignmentLetterDate: '',
        reportContent: '',
        document: null as File | null
    };

    let suratTugasList: SuratTugasEntry[] = [
        {
            id: 'st-ln-1',
            label: 'Surat Tugas 1',
            roleScope: 'all',
            number: '',
            date: '',
            purpose: '',
            employeeIds: [],
            file: null
        }
    ];

    $: stakeholderList = $stakeholdersStore || [];
    $: loggedInOfficer = findLoggedInOfficer($userStore, protokolOfficers);

    // Otomatis centang user yang sedang login (mis. Katon) saat daftar petugas & profil siap
    $: if (!loading && !hasAutoSelectedSelf && protokolOfficers.length > 0 && ($userStore?.id || $userStore?.email)) {
        if (isTeamOperatorAccount($userStore)) {
            const inferred = inferDefaultStakeholderForUser($userStore, $stakeholdersStore || []);
            if (inferred && !form.accompaniedOfficial) {
                form.accompaniedOfficial = inferred;
            }
            hasAutoSelectedSelf = true;
        } else if (loggedInOfficer) {
            if (selectedEmployees.length === 0) {
                selectedEmployees = [loggedInOfficer.id];
            }
            hasAutoSelectedSelf = true;
        } else {
            hasAutoSelectedSelf = true;
        }
    }

    $: if (
        !loading &&
        isTeamOperatorAccount($userStore) &&
        !form.accompaniedOfficial &&
        ($stakeholdersStore || []).length > 0
    ) {
        const inferred = inferDefaultStakeholderForUser($userStore, $stakeholdersStore || []);
        if (inferred) {
            form.accompaniedOfficial = inferred;
        }
    }

    $: hasFilterActive = Boolean(
        form.accompaniedOfficial &&
            $stakeholderPendampingMapStore[form.accompaniedOfficial]?.length
    );

    $: displayedOfficers = (() => {
        let list = protokolOfficers;
        if (form.accompaniedOfficial && !showAllOfficers) {
            const allowed = $stakeholderPendampingMapStore[form.accompaniedOfficial];
            if (allowed && allowed.length > 0) {
                list = protokolOfficers.filter(
                    (o) =>
                        allowed.some((name) => (o.name || '').toLowerCase().includes(name.toLowerCase())) ||
                        (loggedInOfficer && String(o.id) === String(loggedInOfficer.id))
                );
            }
        }
        return prioritizeLoggedInOfficer(list, loggedInOfficer);
    })();

    $: if (form.accompaniedOfficial !== previousStakeholder) {
        if (previousStakeholder && form.accompaniedOfficial && !showAllOfficers) {
            const allowed = $stakeholderPendampingMapStore[form.accompaniedOfficial] || [];
            if (allowed.length > 0) {
                selectedEmployees = selectedEmployees.filter((id) => {
                    if (loggedInOfficer && String(id) === String(loggedInOfficer.id)) return true;
                    const emp = protokolOfficers.find((o) => o.id === id);
                    return emp && allowed.some((name) => (emp.name || '').toLowerCase().includes(name.toLowerCase()));
                });
            }
        }
        previousStakeholder = form.accompaniedOfficial;
    }

    $: days = (() => {
        if (!form.startDate || !form.endDate) return 0;
        const s = Date.parse(form.startDate);
        const e = Date.parse(form.endDate);
        if (isNaN(s) || isNaN(e) || e < s) return 0;
        return Math.floor((e - s) / (1000 * 60 * 60 * 24)) + 1;
    })();

    $: countryRate = findLuarNegeriRate(form.country);
    $: kurs = Math.max(0, Number(kursUsdToIdr || DEFAULT_USD_TO_IDR_RATE));
    $: effectiveDays = days > 0 ? days : 1;

    // Pimpinan yang didampingi otomatis dibuatkan record terpisah (Laporan & Rincian Biaya Pimpinan)
    $: selectedPimpinanOfficer = findPimpinanOfficer(form.accompaniedOfficial, protokolOfficers);
    $: effectiveEmployeeIds = (() => {
        const ids = [...selectedEmployees];
        if (
            includePimpinanInSpj &&
            selectedPimpinanOfficer &&
            !ids.some((id) => String(id) === String(selectedPimpinanOfficer.id))
        ) {
            ids.unshift(selectedPimpinanOfficer.id);
        }
        return ids;
    })();

    // Golongan otomatis terdeteksi dari profil setiap petugas yang dipilih (termasuk Pimpinan)
    $: selectedOfficerBreakdown = effectiveEmployeeIds
        .map((id) => {
            const emp = protokolOfficers.find((u) => u.id === id);
            if (!emp) return null;
            const gol: LuarNegeriGolongan = inferLuarNegeriGolongan(emp);
            const rateUsd = countryRate ? countryRate.rates[gol] : 0;
            const totalUsd = rateUsd * effectiveDays;
            const rateIdr = Math.round(rateUsd * kurs);
            const totalIdr = Math.round(totalUsd * kurs);
            const isPimpinan =
                (emp.role || '').toLowerCase() === 'pimpinan' ||
                (selectedPimpinanOfficer && String(emp.id) === String(selectedPimpinanOfficer.id));
            return { id, emp, golongan: gol, rateUsd, totalUsd, rateIdr, totalIdr, isPimpinan };
        })
        .filter((x): x is NonNullable<typeof x> => x !== null);

    $: activeGolongans = new Set(selectedOfficerBreakdown.map((item) => item.golongan));
    $: officerCount = selectedOfficerBreakdown.length;
    $: grandTotalUsd = selectedOfficerBreakdown.reduce((acc, item) => acc + item.totalUsd, 0);
    $: grandTotalIdr = selectedOfficerBreakdown.reduce((acc, item) => acc + item.totalIdr, 0);

    onMount(async () => {
        loading = true;
        isFetchingKurs = true;

        // Ambil kurs USD -> IDR terkini secara paralel tanpa memblokir form
        fetchCurrentUsdToIdrRate()
            .then((res) => {
                kursUsdToIdr = res.rate;
                kursSource = res.source;
                kursMode = res.mode;
                kursUpdatedAt = res.updatedAt || '';
                kursUpdatedBy = res.updatedBy || '';
            })
            .finally(() => {
                isFetchingKurs = false;
            });

        try {
            if (typeof window !== 'undefined' && localStorage.getItem('auth_token')) {
                const users = await api.getUsers();
                protokolOfficers = (users || []).filter(
                    (u) =>
                        ['protokol', 'staf', 'pimpinan'].includes((u.role || '').toLowerCase()) &&
                        !isTeamOperatorAccount(u)
                );
            }
        } catch (err) {
            console.error('Gagal memuat daftar petugas:', err);
            toast.error('Gagal memuat daftar petugas.');
        } finally {
            loading = false;
        }
    });

    function formatKursTimestamp(iso?: string): string {
        if (!iso) return '';
        const d = new Date(iso);
        if (Number.isNaN(d.getTime())) return '';
        return new Intl.DateTimeFormat('id-ID', {
            day: '2-digit',
            month: 'short',
            year: 'numeric',
            hour: '2-digit',
            minute: '2-digit'
        }).format(d);
    }

    function parseKursDigits(raw: string): number {
        return parseInt(String(raw || '').replace(/[^0-9]/g, ''), 10) || 0;
    }

    function formatKursInputText(raw: string): string {
        const digits = String(raw || '').replace(/[^0-9]/g, '');
        if (!digits) return '';
        return parseInt(digits, 10).toLocaleString('id-ID');
    }

    async function refreshLiveKurs() {
        if (isFetchingKurs) return;
        isFetchingKurs = true;
        try {
            const res = await fetchCurrentUsdToIdrRate({ forceRefresh: true });
            kursUsdToIdr = res.rate;
            kursSource = res.source;
            kursMode = res.mode;
            kursUpdatedAt = res.updatedAt || '';
            kursUpdatedBy = res.updatedBy || '';
            if (res.mode === 'manual') {
                toast.info(`Kurs saat ini dikunci manual di ${formatRupiah(res.rate)}.`);
            } else {
                toast.success(`Kurs live diperbarui: 1 US$ = ${formatRupiah(res.rate)}`);
            }
        } catch {
            toast.error('Gagal memperbarui kurs live.');
        } finally {
            isFetchingKurs = false;
        }
    }

    function openKursEditor() {
        editKursMode = kursMode;
        editKursRateInput = Math.round(kurs).toLocaleString('id-ID');
        showKursEditor = !showKursEditor;
    }

    async function pullLiveRateIntoEditor() {
        if (fetchingLivePreview) return;
        fetchingLivePreview = true;
        try {
            const res = await fetchLiveUsdToIdrOnly();
            editKursRateInput = Math.round(res.rate).toLocaleString('id-ID');
            toast.success(`Kurs live terbaru: 1 US$ = ${formatRupiah(res.rate)}`);
        } catch {
            toast.error('Gagal mengambil kurs live dari internet.');
        } finally {
            fetchingLivePreview = false;
        }
    }

    async function handleSaveKurs() {
        if (savingKurs || !canManageKurs) return;
        const numericRate = parseKursDigits(editKursRateInput);
        if (editKursMode === 'manual' && (numericRate < 5000 || numericRate > 100000)) {
            toast.error('Masukkan nominal kurs antara Rp 5.000 hingga Rp 100.000 per US$.');
            return;
        }
        savingKurs = true;
        try {
            const updatedByName = ($userStore?.name || $userStore?.role || '').trim();
            const res = await saveUsdToIdrSettings({
                mode: editKursMode,
                rate: numericRate,
                updatedBy: updatedByName
            });
            kursUsdToIdr = res.rate;
            kursSource = res.source;
            kursMode = res.mode;
            kursUpdatedAt = res.updatedAt || '';
            kursUpdatedBy = res.updatedBy || '';
            showKursEditor = false;
            toast.success(
                res.mode === 'manual'
                    ? `Kurs manual berhasil disimpan: 1 US$ = ${formatRupiah(res.rate)}`
                    : `Mode kurs otomatis diaktifkan (1 US$ = ${formatRupiah(res.rate)})`
            );
        } catch (err: any) {
            toast.error(err?.message || 'Gagal menyimpan pengaturan kurs USD/IDR.');
        } finally {
            savingKurs = false;
        }
    }

    function toggleEmployee(event: CustomEvent<string>) {
        if (saving) return;
        const employeeId = event.detail;
        if (selectedEmployees.includes(employeeId)) {
            selectedEmployees = selectedEmployees.filter((id) => id !== employeeId);
        } else {
            selectedEmployees = [...selectedEmployees, employeeId];
        }
    }

    function handleDocumentChange(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const file = input.files?.[0] ?? null;
        if (!file) {
            form.document = null;
            return;
        }
        const allowedTypes = ['application/pdf', 'image/jpeg', 'image/png'];
        const ext = (file.name.split('.').pop() || '').toLowerCase();
        const allowedExt = ['pdf', 'jpg', 'jpeg', 'png'];
        if ((file.type && !allowedTypes.includes(file.type)) || !allowedExt.includes(ext)) {
            toast.error('Format berkas harus PDF, JPG, JPEG, atau PNG.');
            input.value = '';
            form.document = null;
            return;
        }
        if (file.size > 5 * 1024 * 1024) {
            toast.error('Ukuran berkas maksimal 5 MB.');
            input.value = '';
            form.document = null;
            return;
        }
        form.document = file;
    }

    function formatRupiah(value: number): string {
        return new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            maximumFractionDigits: 0
        }).format(Number(value || 0));
    }

    function formatUsd(value: number): string {
        return `US$ ${new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 }).format(Number(value || 0))}`;
    }

    function handleRequestSubmit() {
        if (saving) return;
        if (!form.startDate || !form.endDate) {
            toast.error('Tanggal Mulai dan Tanggal Selesai wajib diisi.');
            return;
        }
        const startTs = Date.parse(form.startDate);
        const endTs = Date.parse(form.endDate);
        if (Number.isNaN(startTs) || Number.isNaN(endTs) || endTs < startTs) {
            toast.error('Tanggal tidak valid atau Tanggal Selesai mendahului Tanggal Mulai.');
            return;
        }
        if (!form.country.trim()) {
            toast.error('Negara Tujuan wajib dipilih.');
            return;
        }
        const missingPurposeIndex = suratTugasList.findIndex((st) => !(st.purpose || '').trim());
        if (missingPurposeIndex !== -1) {
            toast.error(`Tujuan perjalanan pada Surat Tugas #${missingPurposeIndex + 1} wajib diisi.`);
            return;
        }
        if (effectiveEmployeeIds.length === 0) {
            toast.error('Pilih minimal 1 petugas perjalanan dinas.');
            return;
        }
        if (effectiveEmployeeIds.length > 20) {
            toast.warning('Maksimal 20 petugas (termasuk Pimpinan) dalam satu pengajuan.');
            return;
        }
        if (suratTugasList.length > 1) {
            const emptyIdx = suratTugasList.findIndex((st) => !st.employeeIds || st.employeeIds.length === 0);
            if (emptyIdx !== -1) {
                toast.error(`Pilih minimal 1 petugas untuk ${suratTugasList[emptyIdx].label || `Surat Tugas #${emptyIdx + 1}`}.`);
                return;
            }
            const missingOfficer = selectedOfficerBreakdown.find(
                (item) => !suratTugasList.some((st) => st.employeeIds.some((id) => String(id) === String(item.id)))
            );
            if (missingOfficer) {
                toast.error(`Petugas "${missingOfficer.emp.name}" belum dimasukkan ke Surat Tugas mana pun.`);
                return;
            }
        }
        isConfirmOpen = true;
    }

    async function processSubmit() {
        if (saving) return;
        saving = true;
        startLoading();
        try {
            const selectedUsers = selectedOfficerBreakdown.map((item) => item.emp);

            let uploadedSuratTugasPath: string | null = null;
            if (form.document) {
                try {
                    const res = await api.uploadFile(form.document);
                    uploadedSuratTugasPath = res.path;
                } catch (err: any) {
                    toast.error(err?.message || 'Gagal mengunggah berkas pendukung.');
                    isConfirmOpen = false;
                    return;
                }
            }

            const uploadedPathsByStId: Record<string, string> = {};
            for (let i = 0; i < suratTugasList.length; i++) {
                const st = suratTugasList[i];
                if (!st.file) continue;
                try {
                    const res = await api.uploadFile(st.file);
                    uploadedPathsByStId[st.id] = res.path;
                } catch (err: any) {
                    toast.error(err?.message || `Gagal mengunggah berkas Surat Tugas #${i + 1}.`);
                    isConfirmOpen = false;
                    return;
                }
            }

            const effectiveIdStrings = selectedUsers.map((u) => String(u.id));
            const suratTugasGroups = suratTugasList.map((st) => ({
                label: (st.label || '').trim() || 'Surat Tugas',
                suratTugasNumber: (st.number || '').trim(),
                suratTugasDate: st.date || undefined,
                suratTugasPath: uploadedPathsByStId[st.id] || uploadedSuratTugasPath || '',
                purpose: (st.purpose || '').trim(),
                agenda: (st.purpose || '').trim(),
                employeeIds: suratTugasList.length === 1 ? effectiveIdStrings : st.employeeIds.map((id) => String(id))
            }));
            const firstSt = suratTugasGroups[0];
            const uniquePurposes = Array.from(new Set(suratTugasGroups.map((g) => g.purpose).filter(Boolean)));
            const uniqueNumbers = Array.from(new Set(suratTugasGroups.map((g) => g.suratTugasNumber).filter(Boolean)));

            const country = form.country.trim();
            const city = form.city.trim();
            const firstItem = selectedOfficerBreakdown[0];

            const tripData: any = {
                spd: '',
                email: $userStore?.email || '',
                startDate: form.startDate,
                endDate: form.endDate,
                suratTugasPath: firstSt?.suratTugasPath || uploadedSuratTugasPath || null,
                suratTugasNumber: uniqueNumbers.join(' ; '),
                suratTugasDate: firstSt?.suratTugasDate || undefined,
                suratTugasGroups,
                locations: [
                    {
                        location: city || country,
                        province: country,
                        startDate: form.startDate,
                        endDate: form.endDate
                    }
                ],
                location: city || country,
                province: country,
                purpose: uniquePurposes.join(' / '),
                stakeholder: form.accompaniedOfficial || '',
                agenda: uniquePurposes.join(' / '),
                employees: selectedUsers,
                type: 'luar_negeri',
                totalCost: firstItem ? firstItem.totalIdr : 0,
                costs: {
                    transportMode: 'pesawat',
                    dailyAllowanceDays: effectiveDays,
                    dailyAllowanceRate: firstItem ? firstItem.rateIdr : 0,
                    ticketGo: 0,
                    ticketBack: 0,
                    hotelDays: 0,
                    hotelRate: 0,
                    localTransport: 0,
                    regionalTransport: 0,
                    otherCost: 0,
                    otherCostDesc: firstItem
                        ? `Uang Harian LN Gol. ${firstItem.golongan} (${formatUsd(firstItem.rateUsd)}/OH × ${effectiveDays} hari, kurs ${formatRupiah(kurs)})`
                        : ''
                }
            };

            if (form.reportContent.trim()) {
                tripData.reportData = {
                    text: form.reportContent.trim()
                };
            }

            const created = await addRecord(tripData);

            // Jika petugas memiliki golongan berbeda-beda (mis. Gol. B dan Gol. D), simpan tarif masing-masing secara tepat secara berurutan
            if (Array.isArray(created) && created.length > 0) {
                for (const rec of created) {
                    const match = selectedOfficerBreakdown.find((b) => String(b.id) === String(rec.employeeId));
                    if (!match || !firstItem || match.totalIdr === firstItem.totalIdr) continue;
                    await api.updateRecord(rec.id, {
                        totalCost: match.totalIdr,
                        costs: {
                            transportMode: 'pesawat',
                            dailyAllowanceDays: effectiveDays,
                            dailyAllowanceRate: match.rateIdr,
                            ticketGo: 0,
                            ticketBack: 0,
                            hotelDays: 0,
                            hotelRate: 0,
                            localTransport: 0,
                            regionalTransport: 0,
                            otherCost: 0,
                            otherCostDesc: `Uang Harian LN Gol. ${match.golongan} (${formatUsd(match.rateUsd)}/OH × ${effectiveDays} hari, kurs ${formatRupiah(kurs)})`
                        }
                    });
                }
            }

            toast.success('Pengajuan Perjalanan Dinas Luar Negeri berhasil disimpan.');
            isConfirmOpen = false;
            await invalidateAll();
            await goto('/dashboard/luar-negeri');
        } catch (err: any) {
            toast.error(err?.message || 'Gagal menyimpan pengajuan Luar Negeri.');
        } finally {
            saving = false;
            stopLoading();
        }
    }
</script>

<svelte:head>
    <title>Pengajuan Dinas Luar Negeri | SIPERDIN</title>
</svelte:head>

<div class="w-full space-y-6 pb-20">
    <!-- Top Bar -->
    <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
            <button
                type="button"
                class="inline-flex items-center px-4 py-2 text-sm font-medium text-slate-700 bg-white border border-slate-200 rounded-lg hover:bg-slate-50 transition-colors shadow-xs cursor-pointer"
                on:click={() => goto('/dashboard/luar-negeri')}
            >
                <ArrowLeft size={15} class="mr-2" />
                Kembali ke Daftar
            </button>
            <div class="h-7 w-px bg-slate-200 hidden sm:block"></div>
            <span class="text-sm font-semibold text-[#14378c] bg-blue-50 px-3 py-1.5 rounded-lg border border-blue-100">
                Luar Negeri
            </span>
        </div>
    </div>

    <!-- Header -->
    <div class="rounded-xl border border-[#e6e3dc] bg-white px-6 py-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <h1 class="text-xl sm:text-2xl font-bold text-slate-900 tracking-tight">
            Pengajuan Perjalanan Dinas Luar Negeri
        </h1>
        <p class="text-sm text-slate-500 mt-1">
            Isi data kegiatan, negara tujuan, pimpinan bila ikut serta, dan daftar petugas
        </p>
    </div>

    {#if loading}
        <section class="flex min-h-80 items-center justify-center rounded-xl border border-[#e6e3dc] bg-white text-sm text-slate-500">
            Memuat Form Pengajuan Luar Negeri...
        </section>
    {:else}
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
            <ProposalForm>
                <!-- 1. Informasi Pelaksanaan & Surat Tugas -->
                <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
                    <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50">
                        <h3 class="font-semibold text-slate-800">Informasi Pelaksanaan &amp; Surat Tugas</h3>
                    </div>
                    <div class="p-6 space-y-5">
                        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div class="space-y-1.5">
                                <label for="lnStartDate" class="block text-sm font-medium text-slate-700">Tanggal Mulai *</label>
                                <input
                                    id="lnStartDate"
                                    bind:value={form.startDate}
                                    type="date"
                                    required
                                    disabled={saving}
                                    class="w-full h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-800 focus:border-[#14378c] focus:outline-none"
                                />
                            </div>
                            <div class="space-y-1.5">
                                <label for="lnEndDate" class="block text-sm font-medium text-slate-700">Tanggal Selesai *</label>
                                <input
                                    id="lnEndDate"
                                    bind:value={form.endDate}
                                    min={form.startDate || ''}
                                    type="date"
                                    required
                                    disabled={saving}
                                    class="w-full h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-800 focus:border-[#14378c] focus:outline-none"
                                />
                            </div>
                        </div>

                        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div class="space-y-1.5">
                                <label for="lnCountry" class="block text-sm font-medium text-slate-700">Negara Tujuan (SBM PMK) *</label>
                                <div class="relative">
                                    <Globe size={15} class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
                                    <select
                                        id="lnCountry"
                                        bind:value={form.country}
                                        required
                                        disabled={saving}
                                        class="w-full h-10 rounded-lg border border-slate-200 bg-white pl-9 pr-3 text-sm text-slate-800 focus:border-[#14378c] focus:outline-none"
                                    >
                                        <option value="">Pilih Negara Tujuan (97 Negara)</option>
                                        {#each SBM_LUAR_NEGERI_REGIONS as group}
                                            <optgroup label={group.region}>
                                                {#each group.items as item}
                                                    <option value={item.country}>{item.no}. {item.country}</option>
                                                {/each}
                                            </optgroup>
                                        {/each}
                                    </select>
                                </div>
                            </div>
                            <div class="space-y-1.5">
                                <label for="lnCity" class="block text-sm font-medium text-slate-700">Kota / Lokasi Tujuan</label>
                                <input
                                    id="lnCity"
                                    bind:value={form.city}
                                    type="text"
                                    placeholder="Contoh: Jenewa, Tokyo, Singapura..."
                                    disabled={saving}
                                    class="w-full h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-800 focus:border-[#14378c] focus:outline-none"
                                />
                            </div>
                        </div>

                    </div>
                </div>

                <!-- 1b. Daftar Surat Tugas & Tujuan Perjalanan (Multi-ST) -->
                <SuratTugasListCard
                    bind:entries={suratTugasList}
                    officers={selectedOfficerBreakdown.map((b) => b.emp)}
                    pimpinanOfficer={includePimpinanInSpj ? selectedPimpinanOfficer : null}
                    mode="luar_negeri"
                    readonly={saving}
                />

                <!-- 2. Kategori Biaya Luar Negeri (Hanya Uang Harian — Otomatis sesuai Golongan Petugas) -->
                <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
                    <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50 flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <h3 class="font-semibold text-slate-800">Kategori Biaya: Uang Harian Luar Negeri (OH)</h3>
                            <p class="text-xs text-slate-500 mt-0.5">
                                Golongan dan tarif uang harian langsung mengikuti profil jabatan serta pangkat petugas
                            </p>
                        </div>
                        {#if countryRate}
                            <span class="text-[11px] font-semibold px-2.5 py-1 rounded-full bg-blue-50 text-[#14378c] border border-blue-200">
                                {countryRate.region} • {countryRate.country}
                            </span>
                        {/if}
                    </div>
                    <div class="p-6 space-y-5">
                        <!-- Info Kurs USD -> IDR (Otomatis Live / Manual Admin & Tim Keuangan) -->
                        <div class="rounded-xl border border-slate-200 bg-slate-50 px-4 py-3 space-y-3">
                            <div class="flex flex-wrap items-center justify-between gap-3">
                                <div class="min-w-0">
                                    <div class="flex flex-wrap items-center gap-2">
                                        <p class="text-xs font-semibold text-slate-800">Kurs Konversi USD ke Rupiah</p>
                                        <span
                                            class="inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-bold border {kursMode === 'manual'
                                                ? 'bg-amber-50 text-amber-800 border-amber-200'
                                                : 'bg-emerald-50 text-emerald-700 border-emerald-200'}"
                                        >
                                            {kursMode === 'manual' ? 'Manual (Keuangan / Admin)' : 'Otomatis (Live)'}
                                        </span>
                                    </div>
                                    <p class="text-[11px] text-slate-500 mt-0.5">
                                        {#if isFetchingKurs}
                                            Menyesuaikan kurs terkini...
                                        {:else}
                                            {kursSource}{#if kursUpdatedAt} • {formatKursTimestamp(kursUpdatedAt)}{/if}{#if kursMode === 'manual' && kursUpdatedBy} oleh {kursUpdatedBy}{/if}
                                        {/if}
                                    </p>
                                </div>
                                <div class="flex flex-wrap items-center gap-2">
                                    <span class="inline-flex items-center rounded-lg bg-white px-3 py-1.5 text-sm font-bold text-[#14378c] border border-slate-200 font-mono tabular-nums">
                                        1 US$ = {formatRupiah(kurs)}
                                    </span>
                                    {#if kursMode === 'auto'}
                                        <button
                                            type="button"
                                            disabled={isFetchingKurs || saving}
                                            on:click={refreshLiveKurs}
                                            class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100 transition-colors cursor-pointer disabled:opacity-50"
                                            title="Ambil ulang kurs live terbaru"
                                        >
                                            <RefreshCw size={12} class={isFetchingKurs ? 'animate-spin' : ''} />
                                            Segarkan
                                        </button>
                                    {/if}
                                    {#if canManageKurs}
                                        <button
                                            type="button"
                                            disabled={saving}
                                            on:click={openKursEditor}
                                            class="inline-flex items-center gap-1 rounded-lg border border-blue-200 bg-blue-50 px-2.5 py-1.5 text-xs font-semibold text-[#14378c] hover:bg-blue-100 transition-colors cursor-pointer disabled:opacity-50"
                                        >
                                            <Edit3 size={12} />
                                            {showKursEditor ? 'Tutup' : 'Ubah Kurs'}
                                        </button>
                                    {/if}
                                </div>
                            </div>

                            {#if showKursEditor && canManageKurs}
                                <div class="rounded-lg border border-blue-200 bg-white p-3.5 space-y-3">
                                    <div class="flex flex-wrap items-center justify-between gap-2">
                                        <span class="text-xs font-semibold text-slate-700">Mode Penetapan Kurs USD ke IDR</span>
                                        <div class="inline-flex rounded-lg bg-slate-100 p-0.5 border border-slate-200">
                                            <button
                                                type="button"
                                                on:click={() => (editKursMode = 'auto')}
                                                class="px-3 py-1 rounded-md text-xs font-semibold transition-colors cursor-pointer {editKursMode === 'auto'
                                                    ? 'bg-white text-emerald-700 shadow-xs'
                                                    : 'text-slate-600 hover:text-slate-800'}"
                                            >
                                                Otomatis (Live API)
                                            </button>
                                            <button
                                                type="button"
                                                on:click={() => (editKursMode = 'manual')}
                                                class="px-3 py-1 rounded-md text-xs font-semibold transition-colors cursor-pointer {editKursMode === 'manual'
                                                    ? 'bg-white text-amber-800 shadow-xs'
                                                    : 'text-slate-600 hover:text-slate-800'}"
                                            >
                                                Manual (Tetap)
                                            </button>
                                        </div>
                                    </div>

                                    {#if editKursMode === 'manual'}
                                        <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-end">
                                            <div class="sm:col-span-7">
                                                <label for="inline_kurs_input" class="block text-[11px] font-semibold text-slate-600 mb-1">
                                                    Nominal Kurs Manual (1 US$ dalam Rupiah)
                                                </label>
                                                <div class="relative">
                                                    <span class="absolute left-3 top-1/2 -translate-y-1/2 text-xs font-semibold text-slate-400">Rp</span>
                                                    <input
                                                        id="inline_kurs_input"
                                                        type="text"
                                                        inputmode="numeric"
                                                        value={editKursRateInput}
                                                        on:input={(e) => (editKursRateInput = formatKursInputText(e.currentTarget.value))}
                                                        placeholder="Contoh: 18.390"
                                                        class="w-full h-9 rounded-lg border border-slate-300 bg-white pl-9 pr-3 text-sm font-mono font-bold text-slate-800 focus:border-[#14378c] focus:outline-none"
                                                    />
                                                </div>
                                            </div>
                                            <div class="sm:col-span-5">
                                                <button
                                                    type="button"
                                                    disabled={fetchingLivePreview}
                                                    on:click={pullLiveRateIntoEditor}
                                                    class="w-full h-9 inline-flex items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-slate-50 px-3 text-xs font-semibold text-slate-700 hover:bg-slate-100 transition-colors cursor-pointer disabled:opacity-50"
                                                >
                                                    <RefreshCw size={12} class={fetchingLivePreview ? 'animate-spin' : ''} />
                                                    {fetchingLivePreview ? 'Mengambil...' : 'Ambil Kurs Live'}
                                                </button>
                                            </div>
                                        </div>
                                        <p class="text-[11px] text-slate-500">
                                            Kurs manual akan berlaku global untuk seluruh pengajuan &amp; rincian Dinas Luar Negeri hingga diubah kembali ke mode Otomatis.
                                        </p>
                                    {:else}
                                        <p class="text-[11px] text-slate-500">
                                            Pada mode <strong>Otomatis (Live API)</strong>, sistem menyinkronkan nilai tukar USD ke Rupiah secara otomatis dari layanan kurs terkini.
                                        </p>
                                    {/if}

                                    <div class="flex justify-end gap-2 pt-1 border-t border-slate-100">
                                        <button
                                            type="button"
                                            disabled={savingKurs}
                                            on:click={() => (showKursEditor = false)}
                                            class="px-3 py-1.5 rounded-lg border border-slate-200 bg-white text-xs font-semibold text-slate-600 hover:bg-slate-50 cursor-pointer"
                                        >
                                            Batal
                                        </button>
                                        <button
                                            type="button"
                                            disabled={savingKurs}
                                            on:click={handleSaveKurs}
                                            class="px-3.5 py-1.5 rounded-lg bg-[#14378c] hover:bg-[#0f2b70] text-xs font-semibold text-white cursor-pointer disabled:opacity-50"
                                        >
                                            {savingKurs ? 'Menyimpan...' : 'Simpan Kurs'}
                                        </button>
                                    </div>
                                </div>
                            {/if}
                        </div>

                        <!-- Rincian Otomatis Golongan & Uang Harian per Petugas -->
                        {#if !countryRate}
                            <div class="rounded-xl border border-dashed border-slate-300 bg-slate-50 px-4 py-5 text-center text-xs text-slate-500">
                                Pilih <strong>Negara Tujuan</strong> terlebih dahulu untuk menghitung Uang Harian otomatis (dalam US$ &amp; IDR) bagi setiap petugas.
                            </div>
                        {:else}
                            {#if selectedOfficerBreakdown.length > 0}
                                <div class="space-y-2.5">
                                    <div class="flex items-center justify-between gap-2">
                                        <p class="text-xs font-semibold text-slate-700">Rincian Uang Harian Otomatis per Petugas</p>
                                        <span class="text-[11px] text-slate-500">{effectiveDays} hari • {officerCount} petugas</span>
                                    </div>
                                    <div class="divide-y divide-slate-100 rounded-xl border border-slate-200 bg-white overflow-hidden">
                                        {#each selectedOfficerBreakdown as item (item.id)}
                                            <div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 text-xs">
                                                <div class="min-w-0">
                                                    <div class="flex items-center gap-2">
                                                        <p class="font-semibold text-slate-800 truncate">{item.emp.name}</p>
                                                        {#if item.isPimpinan}
                                                            <span class="shrink-0 rounded-full bg-slate-900 px-2 py-0.5 text-[10px] font-bold text-white">
                                                                Pimpinan
                                                            </span>
                                                        {/if}
                                                        <span class="shrink-0 rounded-full bg-blue-50 px-2 py-0.5 text-[10px] font-bold text-[#14378c] border border-blue-200">
                                                            Golongan {item.golongan}
                                                        </span>
                                                    </div>
                                                    <p class="text-[11px] text-slate-500 truncate mt-0.5">
                                                        {item.emp.jabatan || 'Staf / Pelaksana'}
                                                        {item.emp.golongan && item.emp.golongan !== '-' ? ` • ${item.emp.golongan}` : ''}
                                                        • {formatUsd(item.rateUsd)}/OH × {effectiveDays} hari
                                                    </p>
                                                </div>
                                                <div class="text-right font-mono tabular-nums shrink-0">
                                                    <div class="font-bold text-[#14378c]">{formatUsd(item.totalUsd)}</div>
                                                    <div class="text-[11px] text-slate-500">{formatRupiah(item.totalIdr)}</div>
                                                </div>
                                            </div>
                                        {/each}
                                    </div>
                                </div>
                            {:else}
                                <div class="rounded-xl border border-dashed border-slate-300 bg-slate-50 px-4 py-4 text-center text-xs text-slate-500">
                                    Pilih petugas pada panel kanan — golongan dan tarif Uang Harian akan terhitung otomatis.
                                </div>
                            {/if}

                            <!-- Referensi Tarif SBM Negara Terpilih (Informasi Read-Only) -->
                            <div class="pt-3 border-t border-slate-100 space-y-2">
                                <p class="text-[11px] font-semibold  text-slate-500">
                                    Acuan Tarif SBM {countryRate.country} (US$ / OH)
                                </p>
                                <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
                                    {#each GOLONGAN_LIST as gol}
                                        {@const isUsed = activeGolongans.has(gol)}
                                        <div
                                            class="rounded-lg border px-3 py-2.5 {isUsed
                                                ? 'border-[#14378c] bg-blue-50/50'
                                                : 'border-slate-200 bg-slate-50/60'}"
                                        >
                                            <div class="flex items-center justify-between">
                                                <span class="text-[11px] font-bold {isUsed ? 'text-[#14378c]' : 'text-slate-700'}">Gol. {gol}</span>
                                                {#if isUsed}
                                                    <span class="text-[9px] font-bold uppercase text-[#14378c]">Aktif</span>
                                                {/if}
                                            </div>
                                            <p class="mt-1 font-mono text-sm font-bold text-slate-900 tabular-nums">
                                                {formatUsd(countryRate.rates[gol])}
                                            </p>
                                            <p class="font-mono text-[10px] text-slate-500 tabular-nums">
                                                ≈ {formatRupiah(Math.round(countryRate.rates[gol] * kurs))}
                                            </p>
                                        </div>
                                    {/each}
                                </div>
                                <div class="text-[11px] text-slate-500 pt-1 grid grid-cols-1 sm:grid-cols-2 gap-x-4 gap-y-0.5">
                                    {#each GOLONGAN_LIST as gol}
                                        <p><strong class="text-slate-700">Gol. {gol}:</strong> {LUAR_NEGERI_GOLONGAN_META[gol].desc}</p>
                                    {/each}
                                </div>
                            </div>
                        {/if}
                    </div>
                </div>

                <!-- 3. Laporan & Berkas Pendukung (Opsional saat pengajuan) -->
                <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
                    <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50 flex items-center justify-between gap-2">
                        <h3 class="font-semibold text-slate-800 flex items-center gap-2">
                            <FileText size={16} class="text-[#14378c]" />
                            Laporan &amp; Berkas Pendukung
                        </h3>
                        <span class="text-[11px] font-medium px-2 py-0.5 rounded-full bg-slate-100 text-slate-600 border border-slate-200">
                            Opsional saat pengajuan
                        </span>
                    </div>
                    <div class="p-6 space-y-5">
                        <div class="space-y-1.5">
                            <label for="lnReportContent" class="block text-sm font-medium text-slate-700">Isi Laporan Kegiatan</label>
                            <textarea
                                id="lnReportContent"
                                bind:value={form.reportContent}
                                rows="4"
                                placeholder="Boleh dikosongkan saat pengajuan dan dilengkapi pada menu Dinas Luar Negeri > Laporan & Berkas..."
                                disabled={saving}
                                class="w-full rounded-lg border border-slate-200 bg-white p-3 text-sm text-slate-800 focus:border-[#14378c] focus:outline-none resize-y"
                            ></textarea>
                        </div>

                        <div class="space-y-1.5">
                            <span class="block text-sm font-medium text-slate-700">Surat Tugas / Berkas Pendukung</span>
                            <label class="flex cursor-pointer flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed border-slate-300 bg-slate-50 px-5 py-6 text-center hover:border-[#14378c] transition-colors">
                                <Upload size={22} class="text-slate-400" />
                                <span class="text-sm font-semibold text-slate-700">
                                    {#if form.document}
                                        {form.document.name}
                                    {:else}
                                        Pilih JPG, PNG, atau PDF
                                    {/if}
                                </span>
                                <span class="text-xs text-slate-500">Maksimal 5 MB</span>
                                <input bind:this={fileInput} type="file" accept=".pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png" class="hidden" on:change={handleDocumentChange} disabled={saving} />
                            </label>
                            {#if form.document}
                                <button
                                    type="button"
                                    class="mt-2 inline-flex items-center gap-1.5 text-xs font-semibold text-red-600 hover:underline cursor-pointer"
                                    on:click={() => {
                                        form.document = null;
                                        if (fileInput) fileInput.value = '';
                                    }}
                                >
                                    <X size={14} /> Hapus berkas terpilih
                                </button>
                            {/if}
                        </div>
                    </div>
                </div>
            </ProposalForm>

            <!-- Right Sidebar: Persis Sama dengan Dalkot & Luar Kota -->
            <ProposalSidebar>
                <StakeholderCard
                    stakeholders={stakeholderList}
                    bind:selectedStakeholder={form.accompaniedOfficial}
                    readonly={saving}
                />

                {#if selectedPimpinanOfficer}
                    <div class="rounded-xl border border-blue-200 bg-blue-50/70 px-4 py-3 text-xs text-slate-700 space-y-2">
                        <div class="flex items-center justify-between gap-2">
                            <span class="font-bold text-[#14378c]">Perjalanan Dengan Pimpinan</span>
                            <span class="rounded-full bg-[#14378c] px-2 py-0.5 text-[10px] font-semibold text-white">Terpisah</span>
                        </div>
                        <p class="leading-relaxed">
                            <strong>{selectedPimpinanOfficer.name}</strong> dapat dibuatkan <strong>Laporan Pimpinan</strong> dan <strong>Rincian Biaya</strong> terpisah dari staf.
                        </p>
                        <label class="flex items-center gap-2 pt-1 border-t border-blue-200/70 cursor-pointer select-none font-medium text-slate-800">
                            <input
                                type="checkbox"
                                bind:checked={includePimpinanInSpj}
                                disabled={saving}
                                class="h-4 w-4 rounded border-slate-300 text-[#14378c] focus:ring-[#14378c]"
                            />
                            <span>Sertakan Pimpinan dalam pengajuan &amp; SPJ ini</span>
                        </label>
                    </div>
                {/if}

                <EmployeeSelectorCard
                    employees={displayedOfficers}
                    selectedEmployees={selectedEmployees}
                    disabledIds={[]}
                    isLoading={loading}
                    readonly={saving}
                    hasFilterActive={hasFilterActive}
                    currentUserId={loggedInOfficer?.id ?? null}
                    bind:showAllOfficers
                    on:toggle={toggleEmployee}
                    on:submit={handleRequestSubmit}
                />

                <!-- Estimasi Biaya Luar Negeri (Hanya Uang Harian) -->
                {#if officerCount > 0}
                    <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
                        <div class="px-5 py-3.5 bg-slate-900 text-white flex items-center justify-between">
                            <h3 class="text-xs font-bold tracking-wider uppercase">Estimasi Biaya</h3>
                            <span class="text-[10px] font-bold text-slate-300  bg-white/10 px-2 py-0.5 rounded">Luar Negeri</span>
                        </div>
                        <div class="p-5 space-y-3">
                            <div class="flex items-center justify-between text-xs text-slate-600">
                                <span>Kategori</span>
                                <span class="font-semibold text-slate-900">Uang Harian</span>
                            </div>
                            <div class="flex items-center justify-between text-xs text-slate-600">
                                <span>Negara</span>
                                <span class="font-semibold text-slate-900">{form.country || '-'}</span>
                            </div>
                            <div class="flex items-center justify-between text-xs text-slate-600">
                                <span>Durasi</span>
                                <span class="font-semibold text-slate-900">{days > 0 ? `${days} Hari` : '-'}</span>
                            </div>
                            <div class="flex items-center justify-between text-xs text-slate-600">
                                <span>Jumlah Petugas</span>
                                <span class="font-semibold text-slate-900">{officerCount} Orang</span>
                            </div>
                            <div class="border-t border-slate-100 pt-3 space-y-1.5">
                                <div class="flex items-center justify-between text-xs">
                                    <span class="text-slate-600">Total Uang Harian (US$)</span>
                                    <span class="font-mono font-bold text-slate-900 tabular-nums">{formatUsd(grandTotalUsd)}</span>
                                </div>
                                <div class="flex items-center justify-between text-[11px] text-slate-500">
                                    <span>Kurs Konversi</span>
                                    <span class="font-mono tabular-nums">1 US$ = {formatRupiah(kurs)}</span>
                                </div>
                            </div>
                            <div class="pt-3 border-t border-slate-100">
                                <div class="rounded-xl bg-[#14378c] p-4 text-white">
                                    <span class="block text-[10px] font-bold  text-blue-200">Total Estimasi (IDR)</span>
                                    <span class="mt-1 block font-mono text-xl font-bold tabular-nums">{formatRupiah(grandTotalIdr)}</span>
                                    <span class="mt-0.5 block font-mono text-xs text-blue-100 tabular-nums">{formatUsd(grandTotalUsd)}</span>
                                </div>
                                <p class="mt-3 text-[11px] text-slate-500 leading-relaxed">
                                    Pengajuan akan tercatat pada menu <strong>Dinas Luar Negeri</strong> untuk proses persetujuan dan pengisian laporan.
                                </p>
                            </div>
                        </div>
                    </div>
                {/if}
            </ProposalSidebar>
        </div>
    {/if}
</div>

<ConfirmationModal
    bind:open={isConfirmOpen}
    title="Konfirmasi Pengajuan Luar Negeri"
    description="Kirim pengajuan Luar Negeri ke {form.city ? `${form.city}, ${form.country}` : form.country} ({days} hari) kategori Uang Harian untuk {officerCount} petugas dengan total {formatUsd(grandTotalUsd)} ({formatRupiah(grandTotalIdr)})?"
    confirmText={saving ? 'Menyimpan...' : 'Ya, Kirim Pengajuan'}
    cancelText="Periksa Kembali"
    onConfirm={processSubmit}
/>
