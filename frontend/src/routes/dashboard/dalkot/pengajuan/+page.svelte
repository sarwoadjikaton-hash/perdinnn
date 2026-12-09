<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import {
        ArrowLeft,
        Check,
        FileText,
        MapPin,
        Upload,
        X
    } from 'lucide-svelte';
    import { api } from '$lib/shared/api';
    import type {
        DalkotCategory,
        DalkotMasterData,
        DalkotRecord,
        SuratTugasEntry
    } from '$lib/shared/api/types';
    import { toast } from '$lib/shared/stores/toast';
    import { userStore } from '$lib/features/auth/store';
    import {
        stakeholdersStore,
        stakeholderPendampingMapStore,
        isTeamOperatorAccount,
        inferDefaultStakeholderForUser,
        findLoggedInOfficer,
        prioritizeLoggedInOfficer,
        inferUangRepresentasi,
        findPimpinanOfficer
    } from '$lib/shared/stores/master-data';

    // Reusable Pengajuan components (persis sama seperti form Luar Kota)
    import ProposalForm from '$lib/features/pengajuan/ui/ProposalForm.svelte';
    import ProposalSidebar from '$lib/features/pengajuan/ui/ProposalSidebar.svelte';
    import StakeholderCard from '$lib/features/pengajuan/ui/StakeholderCard.svelte';
    import EmployeeSelectorCard from '$lib/features/pengajuan/ui/EmployeeSelectorCard.svelte';
    import SuratTugasListCard from '$lib/features/pengajuan/ui/SuratTugasListCard.svelte';
    import { ConfirmationModal } from '$lib/shared/ui/confirmation-modal';

    type FormState = {
        serviceDate: string;
        category: DalkotCategory;
        accompaniedOfficial: string;
        assignmentLetterNumber: string;
        assignmentLetterDate: string;
        activityName: string;
        location: string;
        reportContent: string;
        pimpinanReportContent: string;
        status: 'Draft' | 'Pending' | 'Sukses' | 'Ditolak';
        document: File | null;
    };

    const CATEGORY_CARDS: Array<{
        value: DalkotCategory;
        label: string;
        subtitle: string;
        amount: number;
    }> = [
        {
            value: 'Uang Harian',
            label: 'Uang Harian',
            subtitle: 'Uang harian dalam kota (1 hari)',
            amount: 210000
        },
        {
            value: 'Transport',
            label: 'Transport',
            subtitle: 'Biaya transport dalam kota (SPJ)',
            amount: 170000
        },
        {
            value: 'Uang Harian + Transport',
            label: 'Uang Harian + Transport',
            subtitle: 'Rp 210.000 + Rp 170.000 / orang',
            amount: 380000
        }
    ];

    const emptyMaster = (): DalkotMasterData => ({
        users: [],
        categories: CATEGORY_CARDS.map((c) => ({ value: c.value, label: c.label, amount: c.amount })),
        officials: [],
        locations: [
            { value: 'Jakarta Pusat', label: 'Jakarta Pusat' },
            { value: 'Jakarta Utara', label: 'Jakarta Utara' },
            { value: 'Jakarta Selatan', label: 'Jakarta Selatan' },
            { value: 'Jakarta Timur', label: 'Jakarta Timur' },
            { value: 'Jakarta Barat', label: 'Jakarta Barat' }
        ],
        spjAmount: 170000,
        transportAmount: 170000,
        uangHarianAmount: 210000,
        uangHarianTransportAmount: 380000,
        jamKerjaAmount: 100000,
        overtimeAmount: 150000,
        hariLiburAmount: 250000
    });

    const emptyForm = (): FormState => ({
        serviceDate: '',
        category: 'Uang Harian + Transport',
        accompaniedOfficial: '',
        assignmentLetterNumber: '',
        assignmentLetterDate: '',
        activityName: '',
        location: '',
        reportContent: '',
        pimpinanReportContent: '',
        status: 'Pending',
        document: null
    });

    let master = emptyMaster();
    let form = emptyForm();
    let editingId = '';
    let existingDetail: DalkotRecord | null = null;

    let selectedEmployees: string[] = [];
    let showAllOfficers = false;
    let previousStakeholder = '';
    let hasAutoSelectedSelf = false;
    let includePimpinanInSpj = true;
    let fileInput: HTMLInputElement | null = null;
    let suratTugasList: SuratTugasEntry[] = [
        {
            id: 'st-dalkot-1',
            label: 'Surat Tugas 1',
            roleScope: 'all',
            number: '',
            date: '',
            purpose: '',
            employeeIds: [],
            file: null
        }
    ];

    let loading = true;
    let saving = false;
    let loadError = '';
    let isConfirmOpen = false;

    // Prioritaskan daftar resmi master.officials (sesuai validasi Dalkot backend), fallback ke stakeholdersStore
    $: stakeholderList = (() => {
        const fromMaster = (master.officials || []).map((o) => o.value).filter(Boolean);
        const fromStore = ($stakeholdersStore || []).filter(Boolean);
        if (fromMaster.length > 0) return fromMaster;
        return fromStore;
    })();

    // Normalisasi user ke format yang dibaca EmployeeSelectorCard (kecualikan akun operator tim Pendamping ...)
    $: protocolOfficers = (master.users || [])
        .filter(
            (u) =>
                ['protokol', 'staf', 'pimpinan'].includes((u.role || '').toLowerCase()) &&
                u.isActive !== false &&
                !isTeamOperatorAccount({ name: u.name, email: u.email })
        )
        .map((u) => ({
            id: u.id,
            name: u.name,
            email: u.email,
            nip: u.nip,
            jabatan: u.position || '',
            golongan: u.grade || '',
            pangkat: '',
            role: u.role
        }));

    $: loggedInOfficer = findLoggedInOfficer($userStore, protocolOfficers);

    // Otomatis centang user yang sedang login (mis. Katon) saat membuat pengajuan baru
    $: if (!loading && !editingId && !hasAutoSelectedSelf && protocolOfficers.length > 0 && ($userStore?.id || $userStore?.email)) {
        if (isTeamOperatorAccount($userStore)) {
            const candidateStakeholders =
                (master.officials || []).map((o) => o.value).filter(Boolean).length > 0
                    ? (master.officials || []).map((o) => o.value).filter(Boolean)
                    : $stakeholdersStore || [];
            const inferred = inferDefaultStakeholderForUser($userStore, candidateStakeholders);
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

    // Auto-filter pendamping berdasarkan pimpinan yang dipilih (sama persis Luar Kota)
    $: hasFilterActive = Boolean(
        form.accompaniedOfficial &&
            $stakeholderPendampingMapStore[form.accompaniedOfficial]?.length
    );

    $: displayedOfficers = (() => {
        let list = protocolOfficers;
        if (form.accompaniedOfficial && !showAllOfficers) {
            const allowed = $stakeholderPendampingMapStore[form.accompaniedOfficial];
            if (allowed && allowed.length > 0) {
                list = protocolOfficers.filter(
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
                    const emp = protocolOfficers.find((o) => o.id === id);
                    return emp && allowed.some((name) => (emp.name || '').toLowerCase().includes(name.toLowerCase()));
                });
            }
        }
        previousStakeholder = form.accompaniedOfficial;
    }

    // Pimpinan yang didampingi dapat disertakan agar mendapat Laporan & Rincian Biaya + Representasi terpisah dari staf
    $: selectedPimpinanOfficer = findPimpinanOfficer(form.accompaniedOfficial, protocolOfficers);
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
    $: selectedEffectiveOfficers = effectiveEmployeeIds
        .map((id) => protocolOfficers.find((o) => String(o.id) === String(id)))
        .filter((x): x is NonNullable<typeof x> => Boolean(x));

    // Tarif aktif dari master (fallback ke konstanta standar PMK)
    $: transportRate = Number(master.transportAmount || master.spjAmount || 170000);
    $: uangHarianRate = Number(master.uangHarianAmount || 210000);
    $: officerCount = effectiveEmployeeIds.length;

    $: hasTransportComponent =
        form.category === 'Transport' || form.category === 'Uang Harian + Transport';
    $: hasUangHarianComponent =
        form.category === 'Uang Harian' || form.category === 'Uang Harian + Transport';

    $: totalTransportAmount = hasTransportComponent ? officerCount * transportRate : 0;
    $: totalUangHarianAmount = hasUangHarianComponent ? officerCount * uangHarianRate : 0;
    $: dalkotRepresentationBreakdown = hasUangHarianComponent
        ? effectiveEmployeeIds
              .map((id) => {
                  const emp = protocolOfficers.find((o) => o.id === id);
                  if (!emp) return null;
                  const rep = inferUangRepresentasi(emp, 'dalam_kota');
                  if (!rep) return null;
                  return { name: emp.name, label: rep.label, rate: rep.rate };
              })
              .filter((x): x is NonNullable<typeof x> => x !== null)
        : [];
    $: totalRepresentationDalkot = dalkotRepresentationBreakdown.reduce((sum, item) => sum + item.rate, 0);
    $: grandTotalEstimate = totalTransportAmount + totalUangHarianAmount + totalRepresentationDalkot;

    onMount(loadPage);

    async function loadPage() {
        loading = true;
        loadError = '';

        try {
            master = await api.getDalkotMaster();

            const id = new URLSearchParams(window.location.search).get('id');
            if (id) {
                editingId = id;
                existingDetail = await api.getDalkotById(id);
                fillEditForm(existingDetail);
            }
        } catch (error) {
            loadError =
                error instanceof Error
                    ? error.message
                    : 'Form Pengajuan Dalkot gagal dimuat.';
            toast.error(loadError);
        } finally {
            loading = false;
        }
    }

    function fillEditForm(detail: DalkotRecord) {
        const validNewCategories: DalkotCategory[] = [
            'Uang Harian',
            'Transport',
            'Uang Harian + Transport'
        ];
        const normalizedCategory: DalkotCategory = validNewCategories.includes(detail.category)
            ? detail.category
            : detail.totalSPJAmount > 0 && detail.totalRiilAmount > 0
            ? 'Uang Harian + Transport'
            : detail.totalSPJAmount > 0
            ? 'Transport'
            : 'Uang Harian';

        form = {
            serviceDate: detail.serviceDate?.slice(0, 10) ?? '',
            category: normalizedCategory,
            accompaniedOfficial: detail.accompaniedOfficial ?? '',
            assignmentLetterNumber: detail.assignmentLetterNumber ?? '',
            assignmentLetterDate: detail.assignmentLetterDate?.slice(0, 10) ?? '',
            activityName: detail.activityName ?? '',
            location: detail.location ?? '',
            reportContent: detail.reportContent ?? '',
            pimpinanReportContent: detail.pimpinanReportContent ?? '',
            status: detail.status ?? 'Pending',
            document: null
        };
        previousStakeholder = form.accompaniedOfficial;

        const uniqueIds = Array.from(
            new Set(
                (detail.officers || [])
                    .map((officer) => officer.employeeId ?? '')
                    .filter(Boolean)
            )
        );
        selectedEmployees = uniqueIds;
        const mappedOfficers = (master.users || [])
            .filter(
                (u) =>
                    ['protokol', 'staf', 'pimpinan'].includes((u.role || '').toLowerCase()) &&
                    u.isActive !== false &&
                    !isTeamOperatorAccount({ name: u.name, email: u.email })
            )
            .map((u) => ({
                id: u.id,
                name: u.name,
                email: u.email,
                nip: u.nip,
                jabatan: u.position || '',
                golongan: u.grade || '',
                pangkat: '',
                role: u.role
            }));
        const pimOfficer = findPimpinanOfficer(detail.accompaniedOfficial || '', mappedOfficers);
        if (pimOfficer && !uniqueIds.some((id) => String(id) === String(pimOfficer.id))) {
            includePimpinanInSpj = false;
        } else {
            includePimpinanInSpj = true;
        }

        if (form.accompaniedOfficial && uniqueIds.length > 0) {
            const allowed = $stakeholderPendampingMapStore[form.accompaniedOfficial] || [];
            const hasOutside = uniqueIds.some((id) => {
                const u = master.users.find((x) => x.id === id);
                return u && allowed.length > 0 && !allowed.some((n) => u.name.toLowerCase().includes(n.toLowerCase()));
            });
            if (hasOutside) showAllOfficers = true;
        }

        if (Array.isArray(detail.assignmentLetters) && detail.assignmentLetters.length > 0) {
            suratTugasList = detail.assignmentLetters.map((item, idx) => ({
                id: `st-dalkot-edit-${idx}`,
                label: item.label || `Surat Tugas ${idx + 1}`,
                roleScope:
                    detail.assignmentLetters && detail.assignmentLetters.length === 1
                        ? 'all'
                        : item.roleScope === 'pimpinan' || item.roleScope === 'pendamping'
                          ? item.roleScope
                          : 'custom',
                number: item.number || '',
                date: item.date ? item.date.slice(0, 10) : '',
                purpose: item.purpose || '',
                employeeIds: (item.employeeIds || []).map((id) => String(id)),
                file: null,
                documentFilename: item.documentFilename,
                documentOriginalName: item.documentOriginalName,
                documentUrl: item.documentUrl
            }));
        } else {
            suratTugasList = [
                {
                    id: 'st-dalkot-1',
                    label: 'Surat Tugas 1',
                    roleScope: 'all',
                    number: detail.assignmentLetterNumber || '',
                    date: detail.assignmentLetterDate ? detail.assignmentLetterDate.slice(0, 10) : '',
                    purpose: detail.activityName || '',
                    employeeIds: uniqueIds,
                    file: null
                }
            ];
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

    function selectCategory(value: DalkotCategory) {
        form.category = value;
    }

    function handleDocumentChange(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const file = input.files?.[0] ?? null;

        if (!file) {
            form.document = null;
            return;
        }

        const allowedTypes = ['application/pdf', 'image/jpeg', 'image/png'];
        const allowedExt = /\.(pdf|jpe?g|png)$/i;
        if ((file.type && !allowedTypes.includes(file.type)) || !allowedExt.test(file.name)) {
            toast.error('Dokumentasi hanya boleh PDF, JPG, JPEG, atau PNG.');
            input.value = '';
            form.document = null;
            return;
        }

        if (file.size > 5 * 1024 * 1024) {
            toast.error('Ukuran dokumentasi maksimal 5 MB.');
            input.value = '';
            form.document = null;
            return;
        }

        form.document = file;
    }

    function validateForm(): boolean {
        if (!form.serviceDate) {
            toast.error('Tanggal Pelaksanaan Dinas wajib diisi.');
            return false;
        }
        if (!form.category) {
            toast.error('Kategori Dalkot wajib dipilih.');
            return false;
        }
        const missingPurposeIndex = suratTugasList.findIndex((st) => !(st.purpose || '').trim());
        if (missingPurposeIndex !== -1) {
            toast.error(`Tujuan perjalanan / nama kegiatan pada Surat Tugas #${missingPurposeIndex + 1} wajib diisi.`);
            return false;
        }
        if (!form.location) {
            toast.error('Lokasi wajib dipilih.');
            return false;
        }
        if (effectiveEmployeeIds.length === 0) {
            toast.error('Pilih minimal satu petugas perjalanan dinas.');
            return false;
        }
        if (effectiveEmployeeIds.length > 20) {
            toast.warning('Maksimal 20 petugas (termasuk Pimpinan) dalam satu pengajuan.');
            return false;
        }
        if (suratTugasList.length > 1) {
            const emptyOfficerIdx = suratTugasList.findIndex((st) => !st.employeeIds || st.employeeIds.length === 0);
            if (emptyOfficerIdx !== -1) {
                toast.error(`Pilih minimal satu petugas untuk ${suratTugasList[emptyOfficerIdx].label || `Surat Tugas #${emptyOfficerIdx + 1}`}.`);
                return false;
            }
            const missingOfficer = selectedEffectiveOfficers.find(
                (o) => !suratTugasList.some((st) => st.employeeIds.some((id) => String(id) === String(o.id)))
            );
            if (missingOfficer) {
                toast.error(`Petugas "${missingOfficer.name}" belum dimasukkan ke Surat Tugas mana pun.`);
                return false;
            }
        }

        if (
            !isTeamOperatorAccount($userStore) &&
            ['protokol', 'staf', 'pimpinan'].includes(($userStore.role || '').toLowerCase())
        ) {
            const currentUserId = String($userStore.id ?? '');
            if (currentUserId && !effectiveEmployeeIds.some((id) => String(id) === currentUserId)) {
                toast.error('Nama Anda wajib dipilih sebagai salah satu petugas perjalanan dinas.');
                return false;
            }
        }

        return true;
    }

    function handleRequestSubmit() {
        if (saving) return;
        if (!validateForm()) return;
        isConfirmOpen = true;
    }

    function buildFormData(): FormData {
        const data = new FormData();
        const submitStatus = editingId
            ? existingDetail?.status === 'Ditolak'
                ? 'Pending'
                : form.status || 'Pending'
            : 'Pending';

        const effectiveIdStrings = effectiveEmployeeIds.map((id) => String(id));
        const normalizedLetters = suratTugasList.map((st, idx) => ({
            label: (st.label || '').trim() || `Surat Tugas ${idx + 1}`,
            roleScope: st.roleScope === 'all' ? undefined : st.roleScope,
            number: (st.number || '').trim(),
            date: st.date || '',
            purpose: (st.purpose || '').trim(),
            employeeIds:
                suratTugasList.length === 1
                    ? effectiveIdStrings
                    : st.employeeIds.map((id) => String(id)),
            ...(st.documentFilename ? { documentFilename: st.documentFilename } : {}),
            ...(st.documentOriginalName ? { documentOriginalName: st.documentOriginalName } : {}),
            ...(st.documentUrl ? { documentUrl: st.documentUrl } : {})
        }));
        const uniquePurposes = Array.from(new Set(normalizedLetters.map((l) => l.purpose).filter(Boolean)));
        const uniqueNumbers = Array.from(new Set(normalizedLetters.map((l) => l.number).filter(Boolean)));
        const firstDate = normalizedLetters.find((l) => l.date)?.date || '';

        data.append('serviceDate', form.serviceDate);
        data.append('category', form.category);
        data.append('accompaniedOfficial', form.accompaniedOfficial || '');
        data.append('assignmentLetterNumber', uniqueNumbers.join(' ; '));
        data.append('assignmentLetterDate', firstDate);
        data.append('activityName', uniquePurposes.join(' / '));
        data.append('assignmentLetters', JSON.stringify(normalizedLetters));
        suratTugasList.forEach((st, idx) => {
            if (st.file) {
                data.append(`assignmentLetterFile_${idx}`, st.file, st.file.name);
            }
        });
        data.append('location', form.location);
        data.append('reportContent', form.reportContent.trim());
        if (editingId || form.pimpinanReportContent.trim()) {
            data.append('pimpinanReportContent', form.pimpinanReportContent.trim());
        }
        data.append('status', submitStatus);
        data.append('officerIds', JSON.stringify(effectiveEmployeeIds));
        // Kirim juga mapping SPJ/RIIL eksplisit sesuai kategori agar kompatibel penuh
        data.append('spjOfficerIds', JSON.stringify(hasTransportComponent ? effectiveEmployeeIds : []));
        data.append('riilOfficerIds', JSON.stringify(hasUangHarianComponent ? effectiveEmployeeIds : []));

        if (form.document) {
            data.append('document', form.document, form.document.name);
        }
        return data;
    }

    async function processSubmit() {
        if (saving) return;
        saving = true;
        try {
            if (editingId) {
                const updated = await api.updateDalkot(editingId, buildFormData());
                if (updated.status === 'Sukses') {
                    toast.success('Pengajuan Dalkot berhasil diperbarui.');
                } else {
                    toast.success('Pengajuan Dalkot berhasil diperbarui dan menunggu persetujuan.');
                }
            } else {
                await api.createDalkot(buildFormData());
                toast.success('Pengajuan Dalkot berhasil dikirim untuk verifikasi persetujuan.');
            }
            isConfirmOpen = false;
            await goto('/dashboard/dalkot');
        } catch (error) {
            toast.error(
                error instanceof Error
                    ? error.message
                    : 'Pengajuan Dalkot gagal disimpan.'
            );
        } finally {
            saving = false;
        }
    }

    function formatRupiah(value: number): string {
        return new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            maximumFractionDigits: 0
        }).format(Number(value || 0));
    }
</script>

<svelte:head>
    <title>{editingId ? 'Edit Pengajuan Dalkot' : 'Pengajuan Dalkot'} | SIPERDIN</title>
</svelte:head>

<div class="w-full space-y-6 pb-20">
    <!-- Top Bar -->
    <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
            <button
                type="button"
                class="inline-flex items-center px-4 py-2 text-sm font-medium text-slate-700 bg-white border border-slate-200 rounded-lg hover:bg-slate-50 transition-colors shadow-xs cursor-pointer"
                on:click={() => goto('/dashboard/dalkot')}
            >
                <ArrowLeft size={15} class="mr-2" />
                Kembali ke Daftar
            </button>
            <div class="h-7 w-px bg-slate-200 hidden sm:block"></div>
            <span class="text-sm font-semibold text-[#14378c] bg-blue-50 px-3 py-1.5 rounded-lg border border-blue-100">
                Dalam Kota (Dalkot)
            </span>
        </div>
    </div>

    <!-- Header -->
    <div class="rounded-xl border border-[#e6e3dc] bg-white px-6 py-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <h1 class="text-xl sm:text-2xl font-bold text-slate-900 tracking-tight">
            {editingId ? 'Edit Pengajuan Perjadin Dalam Kota' : 'Pengajuan Perjalanan Dinas Dalam Kota'}
        </h1>
        <p class="text-sm text-slate-500 mt-1">
            Isi data kegiatan, kategori biaya, pimpinan bila ikut serta, dan daftar petugas
        </p>
    </div>

    {#if loadError}
        <section class="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">{loadError}</section>
    {/if}

    {#if existingDetail?.status === 'Ditolak' && existingDetail?.rejectionReason}
        <section class="rounded-xl border border-red-200 bg-red-50/90 p-4 text-sm text-red-800">
            <p class="font-semibold">Alasan Penolakan Sebelumnya:</p>
            <p class="mt-1">{existingDetail.rejectionReason}</p>
        </section>
    {/if}

    {#if loading}
        <section class="flex min-h-80 items-center justify-center rounded-xl border border-[#e6e3dc] bg-white text-sm text-slate-500">
            Memuat Form Pengajuan Dalkot...
        </section>
    {:else}
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
            <ProposalForm>
                <!-- 1. Informasi Kegiatan & Surat Tugas -->
                <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
                    <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50">
                        <h3 class="font-semibold text-slate-800">Informasi Pelaksanaan &amp; Surat Tugas</h3>
                    </div>
                    <div class="p-6 space-y-5">
                        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div class="space-y-1.5">
                                <label for="serviceDate" class="block text-sm font-medium text-slate-700">Tanggal Pelaksanaan Dinas *</label>
                                <input
                                    id="serviceDate"
                                    bind:value={form.serviceDate}
                                    type="date"
                                    required
                                    disabled={saving}
                                    class="w-full h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-800 focus:border-[#14378c] focus:outline-none"
                                />
                            </div>
                            <div class="space-y-1.5">
                                <label for="location" class="block text-sm font-medium text-slate-700">Wilayah / Lokasi *</label>
                                <div class="relative">
                                    <MapPin size={15} class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
                                    <select
                                        id="location"
                                        bind:value={form.location}
                                        required
                                        disabled={saving}
                                        class="w-full h-10 rounded-lg border border-slate-200 bg-white pl-9 pr-3 text-sm text-slate-800 focus:border-[#14378c] focus:outline-none"
                                    >
                                        <option value="">Pilih Wilayah Jakarta</option>
                                        {#each master.locations as item}
                                            <option value={item.value}>{item.label}</option>
                                        {/each}
                                    </select>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>

                <!-- 1b. Daftar Surat Tugas & Tujuan Perjalanan (Multi-ST) -->
                <SuratTugasListCard
                    bind:entries={suratTugasList}
                    officers={selectedEffectiveOfficers}
                    pimpinanOfficer={includePimpinanInSpj ? selectedPimpinanOfficer : null}
                    mode="dalkot"
                    readonly={saving}
                    autoSplitPimpinan={!editingId}
                />

                <!-- 2. Kategori Biaya Dalkot (Uang Harian | Transport | Uang Harian + Transport) -->
                <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
                    <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50">
                        <h3 class="font-semibold text-slate-800">Kategori Biaya Dalkot *</h3>
                        <p class="text-xs text-slate-500 mt-0.5">Pilih komponen biaya yang diajukan untuk seluruh petugas pada kegiatan ini.</p>
                    </div>
                    <div class="p-6">
                        <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                            {#each CATEGORY_CARDS as cat}
                                {@const active = form.category === cat.value}
                                <button
                                    type="button"
                                    aria-pressed={active}
                                    disabled={saving}
                                    on:click={() => selectCategory(cat.value)}
                                    class="relative rounded-xl border-2 p-4 text-left transition-colors cursor-pointer {active
                                        ? 'border-[#14378c] bg-blue-50/60'
                                        : 'border-slate-200 bg-white hover:border-slate-300 hover:bg-slate-50'}"
                                >
                                    {#if active}
                                        <span class="absolute right-3 top-3 flex h-6 w-6 items-center justify-center rounded-full bg-[#14378c] text-white">
                                            <Check size={14} />
                                        </span>
                                    {/if}
                                    <p class="text-sm font-semibold text-slate-900 pr-7">{cat.label}</p>
                                    <p class="mt-2 font-mono text-base font-bold text-[#14378c] tabular-nums">
                                        {formatRupiah(cat.amount)}
                                        <span class="font-sans text-[11px] font-normal text-slate-500">/ orang</span>
                                    </p>
                                    <p class="mt-1.5 text-xs text-slate-500 leading-snug">{cat.subtitle}</p>
                                </button>
                            {/each}
                        </div>
                    </div>
                </div>

                <!-- 3. Laporan & Dokumentasi (Opsional saat pengajuan) -->
                <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
                    <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50 flex items-center justify-between gap-2">
                        <h3 class="font-semibold text-slate-800 flex items-center gap-2">
                            <FileText size={16} class="text-[#14378c]" />
                            Laporan &amp; Dokumentasi
                        </h3>
                        <span class="text-[11px] font-medium px-2 py-0.5 rounded-full bg-slate-100 text-slate-600 border border-slate-200">
                            Opsional saat pengajuan
                        </span>
                    </div>
                    <div class="p-6 space-y-5">
                        <div class="space-y-1.5">
                            <label for="reportContent" class="block text-sm font-medium text-slate-700">Isi Laporan Kegiatan</label>
                            <textarea
                                id="reportContent"
                                bind:value={form.reportContent}
                                rows="4"
                                placeholder="Boleh dikosongkan saat pengajuan dan dilengkapi setelah kegiatan selesai..."
                                disabled={saving}
                                class="w-full rounded-lg border border-slate-200 bg-white p-3 text-sm text-slate-800 focus:border-[#14378c] focus:outline-none resize-y"
                            ></textarea>
                        </div>

                        <div class="space-y-1.5">
                            <span class="block text-sm font-medium text-slate-700">Dokumentasi / Berkas Pendukung</span>
                            <label class="flex cursor-pointer flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed border-slate-300 bg-slate-50 px-5 py-6 text-center hover:border-[#14378c] transition-colors">
                                <Upload size={22} class="text-slate-400" />
                                <span class="text-sm font-semibold text-slate-700">
                                    {#if form.document}
                                        {form.document.name}
                                    {:else if existingDetail?.documentOriginalName}
                                        Dokumen tersimpan: {existingDetail.documentOriginalName}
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

            <!-- Right Sidebar: Persis Sama dengan Form Pengajuan Luar Kota -->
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
                            <strong>{selectedPimpinanOfficer.name}</strong> dapat dibuatkan <strong>Laporan Pimpinan</strong> dan <strong>Rincian Biaya + Uang Representasi</strong> terpisah dari staf.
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

                <!-- Estimasi Biaya Dalkot -->
                {#if officerCount > 0}
                    <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
                        <div class="px-5 py-3.5 bg-slate-900 text-white flex items-center justify-between">
                            <h3 class="text-xs font-bold tracking-wider uppercase">Estimasi Biaya</h3>
                            <span class="text-[10px] font-bold text-slate-300  bg-white/10 px-2 py-0.5 rounded">Dalam Kota</span>
                        </div>
                        <div class="p-5 space-y-3">
                            <div class="flex items-center justify-between text-xs text-slate-600">
                                <span>Kategori</span>
                                <span class="font-semibold text-slate-900">{form.category}</span>
                            </div>
                            <div class="flex items-center justify-between text-xs text-slate-600">
                                <span>Jumlah Petugas</span>
                                <span class="font-semibold text-slate-900">{officerCount} Orang</span>
                            </div>
                            <div class="border-t border-slate-100 pt-3 space-y-2">
                                {#if hasUangHarianComponent}
                                    <div class="flex items-center justify-between text-xs">
                                        <span class="text-slate-600">Uang Harian ({officerCount} × {formatRupiah(uangHarianRate)})</span>
                                        <span class="font-mono font-semibold text-slate-900 tabular-nums">{formatRupiah(totalUangHarianAmount)}</span>
                                    </div>
                                {/if}
                                {#if hasTransportComponent}
                                    <div class="flex items-center justify-between text-xs">
                                        <span class="text-slate-600">Transport ({officerCount} × {formatRupiah(transportRate)})</span>
                                        <span class="font-mono font-semibold text-slate-900 tabular-nums">{formatRupiah(totalTransportAmount)}</span>
                                    </div>
                                {/if}
                                {#if dalkotRepresentationBreakdown.length > 0}
                                    <div class="rounded-lg bg-blue-50/70 border border-blue-100 p-2.5 space-y-1">
                                        <div class="text-[10px] font-bold  text-[#14378c]">
                                            Hak Uang Representasi &gt; 8 Jam (SBM 28.2)
                                        </div>
                                        {#each dalkotRepresentationBreakdown as rep}
                                            <div class="flex items-center justify-between gap-2 text-[11px]">
                                                <span class="text-slate-700 truncate">{rep.name} ({rep.label})</span>
                                                <span class="font-mono font-semibold text-[#14378c] shrink-0">+{formatRupiah(rep.rate)}</span>
                                            </div>
                                        {/each}
                                        <div class="flex items-center justify-between text-[11px] font-bold text-[#14378c] pt-1 border-t border-blue-100">
                                            <span>Subtotal Representasi</span>
                                            <span class="font-mono">{formatRupiah(totalRepresentationDalkot)}</span>
                                        </div>
                                    </div>
                                {/if}
                            </div>
                            <div class="pt-3 border-t border-slate-100">
                                <div class="rounded-xl bg-[#14378c] p-4 text-white">
                                    <span class="block text-[10px] font-bold  text-blue-200">Total Estimasi</span>
                                    <span class="mt-1 block font-mono text-xl font-bold tabular-nums">{formatRupiah(grandTotalEstimate)}</span>
                                </div>
                                <p class="mt-3 text-[11px] text-slate-500 leading-relaxed">
                                    Pengajuan akan berstatus <strong class="text-amber-700">Menunggu Persetujuan</strong> sampai diverifikasi oleh Tim Keuangan / Kasubag / Super Admin.
                                </p>
                            </div>
                        </div>
                    </div>
                {/if}
            </ProposalSidebar>
        </div>

        <ConfirmationModal
            bind:open={isConfirmOpen}
            title={editingId ? 'Simpan Perubahan Dalkot' : 'Kirim Pengajuan Dalkot'}
            description="Apakah Anda yakin data pengajuan Dalkot ini sudah benar? Setelah dikirim, pengajuan akan menunggu verifikasi persetujuan."
            confirmText={saving ? 'Menyimpan...' : 'Ya, Kirim Pengajuan'}
            onConfirm={processSubmit}
        />
    {/if}
</div>
