<script lang="ts">
    import { onMount } from 'svelte';
    import SkeletonPage from '$lib/shared/ui/loader/SkeletonPage.svelte';
    import TravelDatePicker from '$lib/shared/ui/date-picker/TravelDatePicker.svelte';
    import { page } from '$app/stores';
    import { goto } from '$app/navigation';
    import {
        ArrowLeft,
        Calendar,
        CheckCircle2,
        Download,
        FileText,
        MapPin,
        Printer,
        ReceiptText,
        Settings2,
        Upload,
        X
    } from 'lucide-svelte';

    import { api } from '$lib/shared/api';
    import type {
        DalkotAdditionalCostItem,
        DalkotFileRef,
        DalkotHotelExtendItem,
        DalkotOfficerCostExtra,
        DalkotRecord,
        DalkotReportMeta
    } from '$lib/shared/api/types';
    import { userStore } from '$lib/features/auth/store';
    import {
        isTeamOperatorAccount,
        inferUangRepresentasi,
        isPimpinanRecord,
        extractPimpinanName,
        findPimpinanOfficer,
        formatDalkotParticipantCount
    } from '$lib/shared/stores/master-data';
    import { toast } from '$lib/shared/stores/toast';
    import { settingsStore } from '$lib/shared/stores/settings';
    import {
        DEFAULT_DALKOT_SIGNATORIES,
        preloadDalkotSettings,
        printDaftarPenerimaan,
        printDpr,
        printLaporanDalkot,
        printRincianBiaya
    } from '$lib/features/dalkot/print';
    import { startLoading, stopLoading } from '$lib/shared/stores/loading';
    import {
        compressImage,
        formatSuratTugasKemnaker,
        generateThumbnailUrl,
        getBlobUrl,
        getInitials
    } from '$lib/shared/utils/utils';

    import Button from '$lib/shared/ui/button/Button.svelte';
    import Dialog from '$lib/shared/ui/dialog/Dialog.svelte';
    import DocumentViewer from '$lib/shared/ui/document-viewer/DocumentViewer.svelte';
    import Input from '$lib/shared/ui/input/Input.svelte';
    import Label from '$lib/shared/ui/label/Label.svelte';
    import WordEditor from '$lib/shared/ui/rich-editor/WordEditor.svelte';
    import { countReportWords, extractPlainText } from '$lib/shared/ui/rich-editor/utils';
    import { ConfirmationModal } from '$lib/shared/ui/confirmation-modal';

    let dalkotId = '';
    $: dalkotId = $page.params.id || '';
    let activeTab: 'laporan' | 'rincian' = 'laporan';
    $: if ($page.url.searchParams.get('tab') === 'rincian') {
        activeTab = 'rincian';
    }
    let activeReportScope: 'pimpinan' | 'staff' = 'staff';

    let detail: DalkotRecord | null = null;
    let loading = true;
    let saving = false;
    let modifyingPimpinan = false;
    let isDeletePimpinanOpen = false;
    let loadError = '';

    // Form fields (terpisah: Laporan Staf/Pendamping vs Laporan Pimpinan)
    let reportText = '';
    let pimpinanReportText = '';
    let staffDocsFiles: DalkotFileRef[] = [];
    let pimpinanDocsFiles: DalkotFileRef[] = [];
    let staffReportStatus: 'Pending' | 'Draft' | 'Completed' = 'Pending';
    let pimpinanReportStatus: 'Pending' | 'Draft' | 'Completed' = 'Pending';

    let assignmentLetterNumber = '';
    let assignmentLetterDate = '';
    let newDocument: File | null = null;
    let isDragging = false;

    type OfficerDocState = {
        suratTugasNumber: string;
        suratTugasDate: string;
        sppdFile: DalkotFileRef | null;
        suratTugasFile: DalkotFileRef | null;
        saving: boolean;
        dirty: boolean;
    };

    let officerDocs: Record<string, OfficerDocState> = {};
    let officerCostExtras: Record<string, DalkotOfficerCostExtra> = {};

    // Preview Modal State
    let isPreviewOpen = false;
    let previewFile: DalkotFileRef | null = null;

    // Pengaturan Akun Daftar Penerimaan di Tab Rincian Biaya (khusus Super Admin & Tim Keuangan)
    let dalkotAkunInput = '';
    let dalkotAkunInitialized = false;
    let savingDalkotAkun = false;
    $: canManageDalkotAkun = ['super_admin', 'tim_keuangan'].includes(
        ($userStore?.role || '').toLowerCase()
    );
    $: if (!dalkotAkunInitialized && $settingsStore.isLoaded) {
        dalkotAkunInput = ($settingsStore.dalkot_akun || '').trim() || DEFAULT_DALKOT_SIGNATORIES.akun;
        dalkotAkunInitialized = true;
    }

    async function saveDalkotAkunSetting() {
        if (!canManageDalkotAkun || savingDalkotAkun) return;
        const cleanAkun = dalkotAkunInput.trim();
        if (!cleanAkun) {
            toast.error('Nama / kode akun Daftar Penerimaan wajib diisi.');
            return;
        }
        savingDalkotAkun = true;
        try {
            await api.updateSettings({ dalkot_akun: cleanAkun });
            settingsStore.update((prev) => ({ ...prev, dalkot_akun: cleanAkun, isLoaded: true }));
            toast.success('Nama / kode akun Daftar Penerimaan berhasil disimpan.');
        } catch (err: any) {
            toast.error(err?.message || 'Gagal menyimpan akun Daftar Penerimaan.');
        } finally {
            savingDalkotAkun = false;
        }
    }

    type AggregatedOfficer = {
        id: string;
        employeeId: string;
        name: string;
        nip: string;
        position: string;
        grade: string;
        spjAmount: number;
        riilAmount: number;
        isPimpinan: boolean;
        repLabel: string;
        repRate: number;
    };

    function getDisplayName(name?: string): string {
        if (!name) return '';
        const parts = name.split('/');
        const cleanName = parts[parts.length - 1];
        if (cleanName.length > 36 && cleanName.includes('_')) {
            const splitName = cleanName.split('_');
            if (splitName[0].length === 36 || splitName[0].length === 32) {
                return 'Surat_Tugas_' + splitName.slice(1).join('_');
            }
        }
        return cleanName;
    }

    function inferMimeFromUrlOrName(urlOrName?: string): string {
        const lower = String(urlOrName || '').toLowerCase();
        if (lower.endsWith('.pdf')) return 'application/pdf';
        if (lower.endsWith('.png')) return 'image/png';
        if (lower.endsWith('.webp')) return 'image/webp';
        return 'image/jpeg';
    }

    function buildFilePreviewUrl(file: DalkotFileRef | null | undefined): string {
        if (!file) return '';
        if (file.data) return file.data;
        if (file.url) return file.url;
        if (file.blobUrl && !file.blobUrl.startsWith('blob:')) return file.blobUrl;
        if (file.path) {
            const clean = file.path.trim();
            if (clean.startsWith('/')) return clean;
            return '/uploads/' + clean.replace(/^\/?uploads\//, '');
        }
        return file.blobUrl || '';
    }

    function normalizeDalkotFile(raw: any): DalkotFileRef | null {
        if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return null;
        if (!raw.path && !raw.url && !raw.data && !raw.name) return null;
        const type = raw.type || inferMimeFromUrlOrName(raw.path || raw.url || raw.name);
        const path = raw.path || raw.url || '';
        return {
            ...raw,
            name: raw.name || getDisplayName(path) || 'Dokumen',
            type,
            path,
            url: raw.url || (path ? buildFilePreviewUrl({ name: raw.name || 'Dokumen', type, path }) : ''),
            blobUrl: raw.blobUrl || (path ? getBlobUrl({ path }) : '')
        };
    }

    function stripEphemeralFileFields(raw: DalkotFileRef | null | undefined): DalkotFileRef | null {
        if (!raw) return null;
        return {
            name: raw.name,
            type: raw.type,
            ...(raw.path ? { path: raw.path } : {}),
            ...(raw.url ? { url: raw.url } : {}),
            ...(raw.source ? { source: raw.source } : {}),
            ...(raw.timestamp ? { timestamp: raw.timestamp } : {})
        };
    }

    function buildOfficersFromRecord(rec: DalkotRecord | null): AggregatedOfficer[] {
        if (!rec?.officers?.length) return [];
        const rawCat = String(rec.category || '');
        const hasUH =
            rawCat === 'Uang Harian' ||
            rawCat === 'Uang Harian + Transport' ||
            rawCat === 'RIIL';
        const map = new Map<string, AggregatedOfficer>();
        for (const o of rec.officers) {
            const key = String(o.employeeId || o.name || o.id);
            const cur = map.get(key) || {
                id: o.id,
                employeeId: String(o.employeeId || ''),
                name: o.name,
                nip: o.nip || '-',
                position: o.position || '-',
                grade: o.grade || '-',
                spjAmount: 0,
                riilAmount: 0,
                isPimpinan: false,
                repLabel: '',
                repRate: 0
            };
            if (o.officerGroup === 'SPJ') {
                cur.spjAmount += Number(o.amount || 0);
            } else {
                cur.riilAmount += Number(o.amount || 0);
            }
            map.set(key, cur);
        }

        return Array.from(map.values()).map((item) => {
            const pim = isPimpinanRecord({
                stakeholder: rec.accompaniedOfficial,
                employee: { name: item.name, jabatan: item.position }
            });
            let jabForRep = item.position && item.position !== '-' ? item.position : '';
            if (!jabForRep && pim && rec.accompaniedOfficial) {
                const m = rec.accompaniedOfficial.match(/\(([^)]+)\)/);
                if (m && m[1]) jabForRep = m[1].trim();
            }
            const rep = hasUH ? inferUangRepresentasi({ jabatan: jabForRep }, 'dalam_kota') : null;
            return {
                ...item,
                isPimpinan: pim,
                repLabel: rep?.label || '',
                repRate: rep?.rate || 0
            };
        });
    }

    $: uniqueOfficers = buildOfficersFromRecord(detail);

    $: pimpinanOfficers = uniqueOfficers.filter((o) => o.isPimpinan);
    $: staffOfficers = uniqueOfficers.filter((o) => !o.isPimpinan);
    $: orderedOfficers = [...pimpinanOfficers, ...staffOfficers];
    $: hasSeparatePimpinan = pimpinanOfficers.length > 0;
    $: stakeholderPimpinanName = extractPimpinanName(detail?.accompaniedOfficial);
    $: hasStakeholderWithoutPimpinan = Boolean(
        detail && stakeholderPimpinanName && pimpinanOfficers.length === 0
    );

    $: if (hasSeparatePimpinan && staffOfficers.length === 0 && activeReportScope !== 'pimpinan') {
        activeReportScope = 'pimpinan';
    } else if (!hasSeparatePimpinan && activeReportScope !== 'staff') {
        activeReportScope = 'staff';
    }

    $: isAssignedInRecord = uniqueOfficers.some((o) => isOfficerSelf(o));

    $: canEdit = (() => {
        const role = ($userStore?.role || '').toLowerCase();
        if (role === 'kasubag') return false;
        if (role === 'super_admin' || role === 'tim_keuangan') return true;
        if (isTeamOperatorAccount($userStore)) return true;
        return isAssignedInRecord;
    })();

    $: activeDocFiles = activeReportScope === 'pimpinan' ? pimpinanDocsFiles : staffDocsFiles;
    $: sppdUploadedCount = orderedOfficers.filter((o) => Boolean(officerDocs[getOfficerKey(o)]?.sppdFile)).length;
    $: stUploadedCount = orderedOfficers.filter((o) => Boolean(officerDocs[getOfficerKey(o)]?.suratTugasFile)).length;

    $: hasStaffReportText = Boolean(extractPlainText(reportText).trim());
    $: hasPimpinanReportText = Boolean(extractPlainText(pimpinanReportText).trim());
    $: hasReportText = hasSeparatePimpinan
        ? hasStaffReportText || hasPimpinanReportText
        : hasStaffReportText;
    $: hasDocumentationFiles = Boolean(
        staffDocsFiles.length > 0 ||
            pimpinanDocsFiles.length > 0 ||
            newDocument ||
            detail?.documentFilename ||
            detail?.documentOriginalName
    );
    $: allStUploaded =
        orderedOfficers.length > 0
            ? stUploadedCount === orderedOfficers.length
            : Boolean(assignmentLetterNumber.trim() || detail?.documentFilename);
    $: allSppdUploaded = orderedOfficers.length > 0 ? sppdUploadedCount === orderedOfficers.length : false;
    $: isVerified = detail?.status === 'Sukses';
    $: checklistItems = (() => {
        const totalEmp = orderedOfficers.length;
        const selfOff = orderedOfficers.find((o) => isOfficerSelf(o));
        const selfKey = selfOff ? getOfficerKey(selfOff) : '';
        const selfMissingSt = selfKey ? !officerDocs[selfKey]?.suratTugasFile : false;
        const selfMissingSppd = selfKey ? !officerDocs[selfKey]?.sppdFile : false;

        return [
            {
                key: 'verified',
                label: 'Verifikasi Pengajuan (Tim Keuangan / Superadmin)',
                done: isVerified,
                detail: isVerified
                    ? 'Pengajuan telah diverifikasi'
                    : 'Menunggu verifikasi Tim Keuangan / Superadmin'
            },
            {
                key: 'surat_tugas',
                label: 'Unggah Berkas Surat Tugas',
                done: allStUploaded,
                detail:
                    totalEmp === 0
                        ? 'Belum ada pegawai'
                        : allStUploaded
                            ? `Semua berkas Surat Tugas tersedia (${stUploadedCount}/${totalEmp})`
                            : `${stUploadedCount} dari ${totalEmp} pegawai mengunggah Surat Tugas${selfMissingSt ? ' (Akun Saya belum unggah)' : ''}`
            },
            {
                key: 'sppd',
                label: 'Unggah Berkas SPPD / SPD Bertanda Tangan',
                done: allSppdUploaded,
                detail:
                    totalEmp === 0
                        ? 'Belum ada pegawai'
                        : allSppdUploaded
                            ? `Semua berkas SPPD tersedia (${sppdUploadedCount}/${totalEmp})`
                            : `${sppdUploadedCount} dari ${totalEmp} pegawai mengunggah SPPD${selfMissingSppd ? ' (Akun Saya belum unggah)' : ''}`
            },
            {
                key: 'report_text',
                label: 'Isi Laporan Pelaksanaan Perjadin',
                done: hasReportText,
                detail: hasReportText
                    ? 'Laporan pelaksanaan sudah diisi'
                    : 'Laporan pelaksanaan belum diisi'
            },
            {
                key: 'documentation',
                label: 'Unggah Foto / Dokumentasi Kegiatan',
                done: hasDocumentationFiles,
                detail: hasDocumentationFiles
                    ? 'Dokumentasi kegiatan tersedia'
                    : 'Foto / dokumentasi kegiatan belum diunggah'
            }
        ];
    })();
    $: completedChecks = checklistItems.filter((i) => i.done).length;
    $: totalChecks = checklistItems.length;
    $: checkPercent = totalChecks > 0 ? Math.round((completedChecks / totalChecks) * 100) : 0;

    function getOfficerAdditionalTotal(officer: AggregatedOfficer, extrasMap: Record<string, DalkotOfficerCostExtra>): number {
        const key = getOfficerKey(officer);
        const list = extrasMap[key]?.additionalCosts || [];
        return list.reduce((s, item) => s + Number(item?.amount || 0), 0);
    }

    function getOfficerHotelTotal(officer: AggregatedOfficer, extrasMap: Record<string, DalkotOfficerCostExtra>): number {
        const key = getOfficerKey(officer);
        const ex = extrasMap[key];
        const days = Math.max(0, Number(ex?.hotelDays || 0));
        const rate = Math.max(0, Number(ex?.hotelRate || 0));
        const extendSum = (ex?.hotelExtends || []).reduce(
            (s, ext) => s + Math.max(0, Number(ext?.hotelDays || 0)) * Math.max(0, Number(ext?.hotelRate || 0)),
            0
        );
        return days * rate + extendSum;
    }

    $: totalPimpinanBase = pimpinanOfficers.reduce(
        (s, o) =>
            s +
            o.riilAmount +
            o.spjAmount +
            getOfficerHotelTotal(o, officerCostExtras) +
            getOfficerAdditionalTotal(o, officerCostExtras),
        0
    );
    $: totalPimpinanRep = pimpinanOfficers.reduce((s, o) => s + o.repRate, 0);
    $: totalPimpinanAll = totalPimpinanBase + totalPimpinanRep;
    $: totalStaffBase = staffOfficers.reduce(
        (s, o) =>
            s +
            o.riilAmount +
            o.spjAmount +
            getOfficerHotelTotal(o, officerCostExtras) +
            getOfficerAdditionalTotal(o, officerCostExtras),
        0
    );
    $: grandTotalAll = totalPimpinanAll + totalStaffBase;

    let expandedOfficers: Record<string, boolean> = {};

    function getOfficerKey(officer: AggregatedOfficer): string {
        return String(officer.employeeId || officer.name || officer.id);
    }

    function isOfficerSelf(officer: AggregatedOfficer): boolean {
        return Boolean(
            ($userStore?.id && officer.employeeId && String(officer.employeeId) === String($userStore.id)) ||
                ($userStore?.name && officer.name && officer.name.toLowerCase() === String($userStore.name).toLowerCase())
        );
    }

    function canEditOfficer(officer: AggregatedOfficer): boolean {
        const role = ($userStore?.role || '').toLowerCase();
        if (role === 'kasubag') return false;
        if (role === 'super_admin' || role === 'tim_keuangan') return true;
        if (isTeamOperatorAccount($userStore) && isAssignedInRecord) return true;
        if (officer.isPimpinan) return canEdit;
        return isOfficerSelf(officer) && canEdit;
    }

    function canEditOfficerDocs(officer: AggregatedOfficer): boolean {
        return canEditOfficer(officer);
    }

    function openPreview(file: DalkotFileRef | null | undefined) {
        if (!file) return;
        previewFile = file;
        isPreviewOpen = true;
    }

    function toggleOfficerCard(key: string) {
        expandedOfficers = {
            ...expandedOfficers,
            [key]: !expandedOfficers[key]
        };
    }

    function toggleAllOfficerCards(expand: boolean) {
        const next: Record<string, boolean> = {};
        for (const officer of orderedOfficers) {
            next[getOfficerKey(officer)] = expand;
        }
        expandedOfficers = next;
    }

    $: if (orderedOfficers.length > 0 && Object.keys(expandedOfficers).length === 0) {
        const init: Record<string, boolean> = {};
        orderedOfficers.forEach((o, idx) => {
            init[getOfficerKey(o)] = orderedOfficers.length <= 2 || idx === 0 || isOfficerSelf(o);
        });
        expandedOfficers = init;
    }

    function switchReportScope(scope: 'pimpinan' | 'staff') {
        activeReportScope = scope;
    }

    async function hydrateMetaFromDetail(rec: DalkotRecord, preserveLocal = false) {
        const meta: DalkotReportMeta =
            typeof rec.reportMeta === 'string'
                ? (() => {
                      try {
                          return JSON.parse(rec.reportMeta);
                      } catch {
                          return {};
                      }
                  })()
                : rec.reportMeta || {};

        staffReportStatus = meta.reportStatus || (rec.reportContent?.trim() ? 'Completed' : 'Pending');
        pimpinanReportStatus =
            meta.pimpinanReportStatus || (rec.pimpinanReportContent?.trim() ? 'Completed' : 'Pending');

        const rawStaffFiles = Array.isArray(meta.documentationFiles) ? meta.documentationFiles : [];
        const rawPimFiles = Array.isArray(meta.pimpinanDocumentationFiles)
            ? meta.pimpinanDocumentationFiles
            : [];

        const hydrateDocArray = async (arr: DalkotFileRef[]) => {
            const out: DalkotFileRef[] = [];
            for (const f of arr) {
                const norm = normalizeDalkotFile(f);
                if (!norm) continue;
                out.push({
                    ...norm,
                    thumbnailUrl: await generateThumbnailUrl({
                        path: norm.path || norm.url,
                        type: norm.type
                    })
                });
            }
            return out;
        };

        if (!preserveLocal || staffDocsFiles.length === 0) {
            staffDocsFiles = await hydrateDocArray(rawStaffFiles);
        }
        if (!preserveLocal || pimpinanDocsFiles.length === 0) {
            pimpinanDocsFiles = await hydrateDocArray(rawPimFiles);
        }

        const agg = buildOfficersFromRecord(rec);
        const storedDocs = meta.officerDocs || {};
        const letters = Array.isArray(rec.assignmentLetters) ? rec.assignmentLetters : [];

        const nextOfficerDocs: Record<string, OfficerDocState> = {};
        const nextExtras: Record<string, DalkotOfficerCostExtra> = {};
        const storedExtras = meta.officerCostExtras || {};

        for (const officer of agg) {
            const key = getOfficerKey(officer);
            const curLocal = officerDocs[key];
            if (preserveLocal && curLocal?.dirty) {
                nextOfficerDocs[key] = curLocal;
            } else {
                const sDoc = storedDocs[key];
                const matchedLetter = letters.find((item) =>
                    (item.employeeIds || []).some(
                        (id) =>
                            (officer.employeeId && String(id) === officer.employeeId) ||
                            String(id) === key
                    )
                );

                const defaultNo =
                    sDoc?.suratTugasNumber ?? matchedLetter?.number ?? rec.assignmentLetterNumber ?? '';
                const defaultDateRaw =
                    sDoc?.suratTugasDate ?? matchedLetter?.date ?? rec.assignmentLetterDate ?? '';
                const defaultDate = defaultDateRaw ? String(defaultDateRaw).slice(0, 10) : '';

                let resolvedStFile: DalkotFileRef | null = null;
                if (sDoc && 'suratTugasFile' in sDoc) {
                    resolvedStFile = normalizeDalkotFile(sDoc.suratTugasFile);
                } else if (matchedLetter?.documentUrl) {
                    resolvedStFile = normalizeDalkotFile({
                        name: matchedLetter.documentOriginalName || 'Surat_Tugas.pdf',
                        type: inferMimeFromUrlOrName(
                            matchedLetter.documentOriginalName || matchedLetter.documentUrl
                        ),
                        url: matchedLetter.documentUrl,
                        path: matchedLetter.documentUrl,
                        source: 'pengajuan'
                    });
                } else if (letters.length <= 1 && rec.documentUrl) {
                    resolvedStFile = normalizeDalkotFile({
                        name: rec.documentOriginalName || 'Surat_Tugas.pdf',
                        type: rec.documentMime || inferMimeFromUrlOrName(rec.documentOriginalName || rec.documentUrl),
                        url: rec.documentUrl,
                        path: rec.documentUrl,
                        source: 'pengajuan'
                    });
                }

                nextOfficerDocs[key] = {
                    suratTugasNumber: defaultNo,
                    suratTugasDate: defaultDate,
                    sppdFile: sDoc ? normalizeDalkotFile(sDoc.sppdFile) : null,
                    suratTugasFile: resolvedStFile,
                    saving: false,
                    dirty: false
                };
            }

            const existingExtra = preserveLocal ? officerCostExtras[key] : undefined;
            const savedExtra = existingExtra || storedExtras[key] || {};
            nextExtras[key] = {
                transportMode: savedExtra.transportMode || 'Kendaraan Umum / Online',
                transportFile: normalizeDalkotFile(savedExtra.transportFile),
                hotelDays: Math.max(0, Number(savedExtra.hotelDays || 0)),
                hotelRate: Math.max(0, Number(savedExtra.hotelRate || 0)),
                hotelFile: normalizeDalkotFile(savedExtra.hotelFile),
                hotelExtends: Array.isArray(savedExtra.hotelExtends)
                    ? savedExtra.hotelExtends.map((ext: any) => {
                          const extDays = Math.max(0, Number(ext?.hotelDays || 0));
                          const extRate = Math.max(0, Number(ext?.hotelRate || 0));
                          return {
                              hotelDays: extDays,
                              hotelRate: extRate,
                              amount: extDays * extRate,
                              file: normalizeDalkotFile(ext?.file)
                          };
                      })
                    : [],
                additionalCosts: Array.isArray(savedExtra.additionalCosts)
                    ? savedExtra.additionalCosts.map((c) => ({
                          name: String(c?.name || ''),
                          amount: Number(c?.amount || 0),
                          file: normalizeDalkotFile(c?.file)
                      }))
                    : []
            };
        }

        officerDocs = nextOfficerDocs;
        officerCostExtras = nextExtras;
    }

    onMount(() => {
        preloadDalkotSettings();
        loadDetail();
    });

    async function loadDetail() {
        if (!dalkotId) return;
        loading = true;
        loadError = '';
        try {
            const fetched = await api.getDalkotById(dalkotId);
            detail = fetched;
            reportText = fetched.reportContent || '';
            pimpinanReportText = fetched.pimpinanReportContent || '';
            assignmentLetterNumber = fetched.assignmentLetterNumber || '';
            assignmentLetterDate = fetched.assignmentLetterDate
                ? fetched.assignmentLetterDate.slice(0, 10)
                : '';
            newDocument = null;
            await hydrateMetaFromDetail(fetched, false);
        } catch (err: any) {
            loadError = err?.message || 'Gagal memuat detail laporan Dalam Kota.';
            toast.error(loadError);
        } finally {
            loading = false;
        }
    }

    async function uploadAndGetPath(file: File): Promise<string | null> {
        startLoading();
        try {
            const res = await api.uploadFile(file);
            return res.path;
        } catch (err: any) {
            toast.error(err?.message || 'Gagal mengupload berkas.');
            return null;
        } finally {
            stopLoading();
        }
    }

    function buildDalkotReportMetaSnapshot(overrides?: Partial<DalkotReportMeta>): DalkotReportMeta {
        const cleanOfficerDocs: NonNullable<DalkotReportMeta['officerDocs']> = {};
        for (const [k, v] of Object.entries(officerDocs)) {
            cleanOfficerDocs[k] = {
                suratTugasNumber: (v.suratTugasNumber || '').trim(),
                suratTugasDate: v.suratTugasDate || '',
                sppdFile: stripEphemeralFileFields(v.sppdFile),
                suratTugasFile: stripEphemeralFileFields(v.suratTugasFile)
            };
        }

        const cleanExtras: NonNullable<DalkotReportMeta['officerCostExtras']> = {};
        for (const [k, v] of Object.entries(officerCostExtras)) {
            cleanExtras[k] = {
                transportMode: v.transportMode || 'Kendaraan Umum / Online',
                transportFile: stripEphemeralFileFields(v.transportFile),
                hotelDays: Math.max(0, Number(v.hotelDays || 0)),
                hotelRate: Math.max(0, Number(v.hotelRate || 0)),
                hotelFile: stripEphemeralFileFields(v.hotelFile),
                hotelExtends: (v.hotelExtends || []).map((ext) => {
                    const extDays = Math.max(0, Number(ext?.hotelDays || 0));
                    const extRate = Math.max(0, Number(ext?.hotelRate || 0));
                    return {
                        hotelDays: extDays,
                        hotelRate: extRate,
                        amount: extDays * extRate,
                        file: stripEphemeralFileFields(ext?.file)
                    };
                }),
                additionalCosts: (v.additionalCosts || []).map((c) => ({
                    name: String(c?.name || ''),
                    amount: Number(c?.amount || 0),
                    file: stripEphemeralFileFields(c?.file)
                }))
            };
        }

        return {
            reportStatus: overrides?.reportStatus ?? staffReportStatus,
            pimpinanReportStatus: overrides?.pimpinanReportStatus ?? pimpinanReportStatus,
            documentationFiles: (overrides?.documentationFiles ?? staffDocsFiles)
                .map((f) => stripEphemeralFileFields(f))
                .filter((f): f is DalkotFileRef => Boolean(f)),
            pimpinanDocumentationFiles: (overrides?.pimpinanDocumentationFiles ?? pimpinanDocsFiles)
                .map((f) => stripEphemeralFileFields(f))
                .filter((f): f is DalkotFileRef => Boolean(f)),
            officerDocs: cleanOfficerDocs,
            officerCostExtras: cleanExtras
        };
    }

    function handleDocumentChange(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const file = input.files?.[0] ?? null;
        if (!file) {
            newDocument = null;
            return;
        }
        const allowed = ['application/pdf', 'image/jpeg', 'image/png'];
        if (!allowed.includes(file.type)) {
            toast.error('Dokumentasi hanya boleh PDF, JPG, atau PNG.');
            input.value = '';
            return;
        }
        if (file.size > 5 * 1024 * 1024) {
            toast.error('Ukuran berkas maksimal 5 MB.');
            input.value = '';
            return;
        }
        newDocument = file;
    }

    function handleDownloadDocument() {
        if (!detail) return;
        const url =
            detail.documentUrl ||
            (detail.documentFilename ? `/uploads/dalkot/${detail.documentFilename}` : '');
        if (!url) {
            toast.error('Berkas dokumentasi tidak ditemukan.');
            return;
        }
        const a = document.createElement('a');
        a.href = url;
        a.target = '_blank';
        a.rel = 'noopener noreferrer';
        a.download = detail.documentOriginalName || `Berkas_${detail.businessId}`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
    }

    function buildDalkotFormData(
        overrideOfficerIds?: string[],
        overridePimpinanReport?: string,
        metaOverride?: DalkotReportMeta,
        stOverrides?: { number?: string; date?: string }
    ): FormData {
        const fd = new FormData();
        if (!detail) return fd;

        const rawCategory = String(detail.category || '');
        const hasTransport =
            rawCategory === 'Transport' ||
            rawCategory === 'Uang Harian + Transport' ||
            rawCategory === 'SPJ';
        const hasUH =
            rawCategory === 'Uang Harian' ||
            rawCategory === 'Uang Harian + Transport' ||
            rawCategory === 'RIIL';

        const legacySpjIds = Array.from(
            new Set(
                (detail.officers || [])
                    .filter((o) => o.employeeId && o.officerGroup === 'SPJ')
                    .map((o) => String(o.employeeId))
            )
        );
        const legacyRiilIds = Array.from(
            new Set(
                (detail.officers || [])
                    .filter((o) => o.employeeId && o.officerGroup === 'RIIL')
                    .map((o) => String(o.employeeId))
            )
        );
        const hasLegacySplit =
            !overrideOfficerIds &&
            legacySpjIds.length > 0 &&
            legacyRiilIds.length > 0 &&
            rawCategory !== 'Uang Harian + Transport';

        const currentIds = Array.from(
            new Set(
                (detail.officers || [])
                    .filter((o) => o.employeeId)
                    .map((o) => String(o.employeeId))
            )
        );
        const allIds = overrideOfficerIds ? Array.from(new Set(overrideOfficerIds)) : currentIds;

        const resolvedStNumber = stOverrides?.number !== undefined ? stOverrides.number : assignmentLetterNumber.trim();
        const resolvedStDate = stOverrides?.date !== undefined ? stOverrides.date : assignmentLetterDate || '';

        fd.append('serviceDate', detail.serviceDate ? detail.serviceDate.slice(0, 10) : '');
        fd.append('category', detail.category);
        fd.append('accompaniedOfficial', detail.accompaniedOfficial || '');
        fd.append('assignmentLetterNumber', resolvedStNumber);
        fd.append('assignmentLetterDate', resolvedStDate);
        fd.append('activityName', detail.activityName);
        fd.append('location', detail.location);
        fd.append('reportContent', reportText);
        fd.append(
            'pimpinanReportContent',
            overridePimpinanReport !== undefined ? overridePimpinanReport : pimpinanReportText
        );
        fd.append('status', detail.status || 'Pending');
        fd.append('officerIds', JSON.stringify(allIds));
        fd.append(
            'spjOfficerIds',
            JSON.stringify(hasLegacySplit ? legacySpjIds : hasTransport ? allIds : [])
        );
        fd.append(
            'riilOfficerIds',
            JSON.stringify(hasLegacySplit ? legacyRiilIds : hasUH ? allIds : [])
        );
        fd.append('reportMeta', JSON.stringify(metaOverride || buildDalkotReportMetaSnapshot()));

        if (newDocument) {
            fd.append('document', newDocument, newDocument.name);
        }
        return fd;
    }

    function updateOfficerDocField(officerKey: string, patch: Partial<OfficerDocState>) {
        const prev = officerDocs[officerKey] || {
            suratTugasNumber: '',
            suratTugasDate: '',
            sppdFile: null,
            suratTugasFile: null,
            saving: false,
            dirty: false
        };
        officerDocs = {
            ...officerDocs,
            [officerKey]: {
                ...prev,
                ...patch
            }
        };
    }

    async function saveEmployeeDocs(
        officer: AggregatedOfficer,
        { silent = false, successMessage = '' } = {}
    ): Promise<boolean> {
        if (!detail || !canEditOfficerDocs(officer)) return false;
        const key = getOfficerKey(officer);
        const cur = officerDocs[key];
        if (!cur) return false;

        updateOfficerDocField(key, { saving: true });
        try {
            // Jika hanya ada 1 ST di record ini, sinkronkan nomor/tanggal ST utama untuk backward compatibility cetak daftar
            const allStNums = Array.from(
                new Set(
                    Object.values(officerDocs)
                        .map((d) => (d.suratTugasNumber || '').trim())
                        .filter(Boolean)
                )
            );
            if (allStNums.length > 0) {
                assignmentLetterNumber = allStNums.join(' ; ');
            }
            if (!assignmentLetterDate && cur.suratTugasDate) {
                assignmentLetterDate = cur.suratTugasDate;
            }

            const metaSnapshot = buildDalkotReportMetaSnapshot();
            const updated = await api.updateDalkot(
                detail.id,
                buildDalkotFormData(undefined, undefined, metaSnapshot)
            );
            detail = updated;
            updateOfficerDocField(key, { saving: false, dirty: false });
            await hydrateMetaFromDetail(updated, true);

            if (!silent) {
                toast.success(
                    successMessage || `Data Surat Tugas & SPPD ${officer.name} berhasil disimpan.`
                );
            }
            return true;
        } catch (err: any) {
            updateOfficerDocField(key, { saving: false });
            if (!silent) {
                toast.error(err?.message || 'Gagal menyimpan berkas Surat Tugas / SPPD.');
            }
            return false;
        }
    }

    async function handleEmpSppdFileChange(officer: AggregatedOfficer, event: Event) {
        if (!canEditOfficerDocs(officer)) return;
        const input = event.currentTarget as HTMLInputElement;
        let file = input.files?.[0];
        if (!file) return;
        if (file.size > 10 * 1024 * 1024) {
            toast.error('File SPPD terlalu besar. Maksimal 10MB.');
            input.value = '';
            return;
        }
        file = await compressImage(file);
        const path = await uploadAndGetPath(file);
        if (path) {
            const key = getOfficerKey(officer);
            const nextSppd: DalkotFileRef = {
                name: file.name,
                type: file.type || inferMimeFromUrlOrName(file.name),
                path,
                url: buildFilePreviewUrl({ name: file.name, type: file.type, path }),
                blobUrl: getBlobUrl({ path }),
                source: 'manual',
                timestamp: new Date(file.lastModified).toISOString()
            };
            updateOfficerDocField(key, { sppdFile: nextSppd, dirty: true });
            await saveEmployeeDocs(officer, {
                successMessage: `SPPD ${officer.name} berhasil diunggah.`
            });
        }
        input.value = '';
    }

    async function removeEmpSppdFile(officer: AggregatedOfficer) {
        if (!canEditOfficerDocs(officer)) return;
        const key = getOfficerKey(officer);
        updateOfficerDocField(key, { sppdFile: null, dirty: true });
        await saveEmployeeDocs(officer, {
            successMessage: `Berkas SPPD ${officer.name} berhasil dihapus.`
        });
    }

    async function handleEmpSuratTugasFileChange(officer: AggregatedOfficer, event: Event) {
        if (!canEditOfficerDocs(officer)) return;
        const input = event.currentTarget as HTMLInputElement;
        let file = input.files?.[0];
        if (!file) return;
        if (file.size > 10 * 1024 * 1024) {
            toast.error('File Surat Tugas terlalu besar. Maksimal 10MB.');
            input.value = '';
            return;
        }
        file = await compressImage(file);
        const path = await uploadAndGetPath(file);
        if (path) {
            const key = getOfficerKey(officer);
            const nextSt: DalkotFileRef = {
                name: file.name,
                type: file.type || inferMimeFromUrlOrName(file.name),
                path,
                url: buildFilePreviewUrl({ name: file.name, type: file.type, path }),
                blobUrl: getBlobUrl({ path }),
                source: 'manual',
                timestamp: new Date(file.lastModified).toISOString()
            };
            updateOfficerDocField(key, { suratTugasFile: nextSt, dirty: true });
            await saveEmployeeDocs(officer, {
                successMessage: `Surat Tugas ${officer.name} berhasil diunggah.`
            });
        }
        input.value = '';
    }

    async function removeEmpSuratTugasFile(officer: AggregatedOfficer) {
        if (!canEditOfficerDocs(officer)) return;
        const key = getOfficerKey(officer);
        updateOfficerDocField(key, { suratTugasFile: null, dirty: true });
        await saveEmployeeDocs(officer, {
            successMessage: `Berkas Surat Tugas ${officer.name} berhasil dihapus.`
        });
    }

    async function processDocumentationFiles(files: File[]) {
        const currentList = activeReportScope === 'pimpinan' ? pimpinanDocsFiles : staffDocsFiles;
        if (currentList.length + files.length > 6) {
            toast.error('Maksimal 6 foto dokumentasi per laporan.');
            return;
        }
        const added: DalkotFileRef[] = [];
        for (let file of files) {
            if (file.size > 10 * 1024 * 1024) {
                toast.error(`File ${file.name} terlalu besar. Maksimal 10MB.`);
                continue;
            }
            if (!file.type.startsWith('image/')) {
                toast.error(`File ${file.name} tidak didukung. Unggah gambar (JPG/PNG) untuk dokumentasi kegiatan.`);
                continue;
            }
            file = await compressImage(file);
            const path = await uploadAndGetPath(file);
            if (path) {
                const thumbUrl = await generateThumbnailUrl({ path, type: file.type });
                added.push({
                    name: file.name,
                    type: file.type,
                    path,
                    url: buildFilePreviewUrl({ name: file.name, type: file.type, path }),
                    blobUrl: getBlobUrl({ path }),
                    thumbnailUrl: thumbUrl,
                    timestamp: new Date(file.lastModified).toISOString()
                });
            }
        }
        if (added.length > 0) {
            if (activeReportScope === 'pimpinan') {
                pimpinanDocsFiles = [...pimpinanDocsFiles, ...added];
            } else {
                staffDocsFiles = [...staffDocsFiles, ...added];
            }
        }
    }

    function handleDocsFileChange(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const selected = Array.from(input.files || []);
        if (selected.length > 0) processDocumentationFiles(selected);
        input.value = '';
    }

    function handleDragOver(e: DragEvent) {
        e.preventDefault();
        isDragging = true;
    }

    function handleDragLeave(e: DragEvent) {
        e.preventDefault();
        isDragging = false;
    }

    function handleDrop(e: DragEvent) {
        e.preventDefault();
        isDragging = false;
        if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
            processDocumentationFiles(Array.from(e.dataTransfer.files));
        }
    }

    function removeDocFile(index: number) {
        if (activeReportScope === 'pimpinan') {
            pimpinanDocsFiles = pimpinanDocsFiles.filter((_, i) => i !== index);
        } else {
            staffDocsFiles = staffDocsFiles.filter((_, i) => i !== index);
        }
    }

    async function flushDirtyOfficerDocs() {
        for (const officer of orderedOfficers) {
            const key = getOfficerKey(officer);
            if (officerDocs[key]?.dirty && canEditOfficerDocs(officer)) {
                updateOfficerDocField(key, { dirty: false });
            }
        }
        const allStNums = Array.from(
            new Set(
                Object.values(officerDocs)
                    .map((d) => (d.suratTugasNumber || '').trim())
                    .filter(Boolean)
            )
        );
        if (allStNums.length > 0) {
            assignmentLetterNumber = allStNums.join(' ; ');
        }
    }

    async function saveDraftLaporan() {
        if (!detail || !canEdit || saving) return;

        const activeText = activeReportScope === 'pimpinan' ? pimpinanReportText : reportText;
        const words = countReportWords(activeText);
        if (words > 2000) {
            toast.error(`Laporan terlalu panjang (${words} kata). Maksimal 2.000 kata.`);
            return;
        }

        saving = true;
        startLoading();
        try {
            await flushDirtyOfficerDocs();
            const metaPatch: Partial<DalkotReportMeta> =
                activeReportScope === 'pimpinan'
                    ? { pimpinanReportStatus: 'Draft' }
                    : { reportStatus: 'Draft' };
            const updated = await api.updateDalkot(
                detail.id,
                buildDalkotFormData(undefined, undefined, buildDalkotReportMetaSnapshot(metaPatch))
            );
            detail = updated;
            reportText = updated.reportContent || '';
            pimpinanReportText = updated.pimpinanReportContent || '';
            assignmentLetterNumber = updated.assignmentLetterNumber || '';
            assignmentLetterDate = updated.assignmentLetterDate
                ? updated.assignmentLetterDate.slice(0, 10)
                : '';
            newDocument = null;
            await hydrateMetaFromDetail(updated, false);

            const label = hasSeparatePimpinan
                ? activeReportScope === 'pimpinan'
                    ? 'Laporan Pimpinan'
                    : 'Laporan Staf / Pendamping'
                : 'Laporan Kegiatan';
            toast.success(`Draf ${label} berhasil disimpan.`);
        } catch (err: any) {
            toast.error(err?.message || 'Gagal menyimpan draf laporan Dalam Kota.');
        } finally {
            saving = false;
            stopLoading();
        }
    }

    async function submitLaporan() {
        if (!detail || !canEdit || saving) return;

        const activeText = activeReportScope === 'pimpinan' ? pimpinanReportText : reportText;
        if (!extractPlainText(activeText)) {
            toast.error('Isi laporan tidak boleh kosong.');
            return;
        }
        const words = countReportWords(activeText);
        if (words > 2000) {
            toast.error(`Laporan terlalu panjang (${words} kata). Maksimal 2.000 kata.`);
            return;
        }

        if (activeDocFiles.length === 0 && !newDocument && !detail.documentFilename) {
            toast.error('Harap unggah minimal 1 foto/dokumentasi kegiatan.');
            return;
        }

        saving = true;
        startLoading();
        try {
            await flushDirtyOfficerDocs();
            const metaPatch: Partial<DalkotReportMeta> =
                activeReportScope === 'pimpinan'
                    ? { pimpinanReportStatus: 'Completed' }
                    : { reportStatus: 'Completed' };
            const updated = await api.updateDalkot(
                detail.id,
                buildDalkotFormData(undefined, undefined, buildDalkotReportMetaSnapshot(metaPatch))
            );
            detail = updated;
            reportText = updated.reportContent || '';
            pimpinanReportText = updated.pimpinanReportContent || '';
            assignmentLetterNumber = updated.assignmentLetterNumber || '';
            assignmentLetterDate = updated.assignmentLetterDate
                ? updated.assignmentLetterDate.slice(0, 10)
                : '';
            newDocument = null;
            await hydrateMetaFromDetail(updated, false);

            if (hasSeparatePimpinan) {
                const otherStillPending =
                    activeReportScope === 'pimpinan'
                        ? staffOfficers.length > 0 && staffReportStatus !== 'Completed'
                        : pimpinanReportStatus !== 'Completed';
                const doneLabel =
                    activeReportScope === 'pimpinan'
                        ? 'Laporan Pimpinan'
                        : 'Laporan Staf / Pendamping';
                const nextLabel =
                    activeReportScope === 'pimpinan'
                        ? 'Laporan Staf / Pendamping'
                        : 'Laporan Pimpinan';
                if (otherStillPending) {
                    toast.success(`${doneLabel} berhasil dikirim! Anda juga dapat melengkapi ${nextLabel}.`);
                    return;
                }
            }

            toast.success('Laporan Kegiatan Dalam Kota berhasil disimpan.');
        } catch (err: any) {
            toast.error(err?.message || 'Gagal mengirim laporan Dalam Kota.');
        } finally {
            saving = false;
            stopLoading();
        }
    }

    // Rincian Biaya helpers (transport mode, bukti transport, hotel, extend hotel, bagi biaya, biaya tambahan)
    function ensureExtraEntry(officerKey: string): DalkotOfficerCostExtra {
        if (!officerCostExtras[officerKey]) {
            officerCostExtras = {
                ...officerCostExtras,
                [officerKey]: {
                    transportMode: 'Kendaraan Umum / Online',
                    transportFile: null,
                    hotelDays: 0,
                    hotelRate: 0,
                    hotelFile: null,
                    hotelExtends: [],
                    additionalCosts: []
                }
            };
        }
        return officerCostExtras[officerKey];
    }

    function addOfficerHotelExtend(officerKey: string) {
        const cur = ensureExtraEntry(officerKey);
        const nextExtends: DalkotHotelExtendItem[] = [
            ...(cur.hotelExtends || []),
            { hotelDays: 0, hotelRate: 0, amount: 0, file: null }
        ];
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, hotelExtends: nextExtends }
        };
    }

    function removeOfficerHotelExtend(officerKey: string, extendIdx: number) {
        const cur = ensureExtraEntry(officerKey);
        const nextExtends = (cur.hotelExtends || []).filter((_, i) => i !== extendIdx);
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, hotelExtends: nextExtends }
        };
    }

    function updateOfficerHotelExtend(
        officerKey: string,
        extendIdx: number,
        field: 'hotelDays' | 'hotelRate',
        rawInput: string
    ) {
        const val = Math.max(0, parseInt(String(rawInput || '').replace(/[^0-9]/g, ''), 10) || 0);
        const cur = ensureExtraEntry(officerKey);
        const nextExtends = (cur.hotelExtends || []).map((ext, i) => {
            if (i !== extendIdx) return ext;
            const updated = { ...ext, [field]: val };
            updated.amount = (updated.hotelDays || 0) * (updated.hotelRate || 0);
            return updated;
        });
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, hotelExtends: nextExtends }
        };
    }

    async function handleOfficerHotelExtendFileSelect(
        officer: AggregatedOfficer,
        extendIdx: number,
        event: Event
    ) {
        if (!canEditOfficer(officer)) return;
        const input = event.currentTarget as HTMLInputElement;
        let file = input.files?.[0];
        if (!file) return;
        if (file.size > 10 * 1024 * 1024) {
            toast.error('Ukuran berkas melebihi 10MB.');
            input.value = '';
            return;
        }
        file = await compressImage(file);
        const path = await uploadAndGetPath(file);
        if (path) {
            const key = getOfficerKey(officer);
            const cur = ensureExtraEntry(key);
            const nextFile: DalkotFileRef = {
                name: file.name,
                type: file.type || inferMimeFromUrlOrName(file.name),
                path,
                url: buildFilePreviewUrl({ name: file.name, type: file.type, path }),
                blobUrl: getBlobUrl({ path })
            };
            const nextExtends = (cur.hotelExtends || []).map((ext, i) =>
                i === extendIdx ? { ...ext, file: nextFile } : ext
            );
            officerCostExtras = {
                ...officerCostExtras,
                [key]: { ...cur, hotelExtends: nextExtends }
            };
        }
        input.value = '';
    }

    function removeOfficerHotelExtendFile(officer: AggregatedOfficer, extendIdx: number) {
        if (!canEditOfficer(officer)) return;
        const key = getOfficerKey(officer);
        const cur = ensureExtraEntry(key);
        const nextExtends = (cur.hotelExtends || []).map((ext, i) =>
            i === extendIdx ? { ...ext, file: null } : ext
        );
        officerCostExtras = {
            ...officerCostExtras,
            [key]: { ...cur, hotelExtends: nextExtends }
        };
    }

    // Split Hotel Modal State (disamakan dengan Luar Kota)
    let showSplitHotelModal = false;
    let splitHotelData: {
        sourceOfficerKey: string;
        totalBill: number;
        days: number;
        selectedOfficerKeys: string[];
        isExtend: boolean;
        extendIdx: number;
    } = {
        sourceOfficerKey: '',
        totalBill: 0,
        days: 0,
        selectedOfficerKeys: [],
        isExtend: false,
        extendIdx: -1
    };

    function openSplitHotelModal(officerKey: string, isExtend = false, extendIdx = -1) {
        const extra = ensureExtraEntry(officerKey);
        let totalBill = 0;
        let days = 0;
        if (isExtend && extendIdx > -1) {
            const ext = extra.hotelExtends?.[extendIdx];
            days = Math.max(0, Number(ext?.hotelDays || 0));
            totalBill = days * Math.max(0, Number(ext?.hotelRate || 0));
        } else {
            days = Math.max(0, Number(extra.hotelDays || 0));
            totalBill = days * Math.max(0, Number(extra.hotelRate || 0));
        }
        splitHotelData = {
            sourceOfficerKey: officerKey,
            totalBill,
            days,
            selectedOfficerKeys: [officerKey],
            isExtend,
            extendIdx
        };
        showSplitHotelModal = true;
    }

    function toggleSplitOfficer(officerKey: string) {
        if (splitHotelData.selectedOfficerKeys.includes(officerKey)) {
            splitHotelData.selectedOfficerKeys = splitHotelData.selectedOfficerKeys.filter(
                (k) => k !== officerKey
            );
        } else {
            splitHotelData.selectedOfficerKeys = [...splitHotelData.selectedOfficerKeys, officerKey];
        }
    }

    function applySplitHotel() {
        const totalPeople = splitHotelData.selectedOfficerKeys.length;
        if (totalPeople === 0) {
            toast.error('Minimal 1 orang dipilih.');
            return;
        }
        if (splitHotelData.days <= 0) {
            toast.error('Durasi malam tidak boleh 0.');
            return;
        }
        const ratePerNightPerPerson = Math.round(
            splitHotelData.totalBill / totalPeople / splitHotelData.days
        );
        const amountPerPerson = ratePerNightPerPerson * splitHotelData.days;
        const sourceExtra = ensureExtraEntry(splitHotelData.sourceOfficerKey);
        const nextExtras = { ...officerCostExtras };

        if (splitHotelData.isExtend && splitHotelData.extendIdx > -1) {
            const sourceExtend = sourceExtra.hotelExtends?.[splitHotelData.extendIdx];
            const sourceFile = sourceExtend?.file ? { ...sourceExtend.file } : null;

            const updatedSourceExtends = (sourceExtra.hotelExtends || []).map((ext, i) => {
                if (i !== splitHotelData.extendIdx) return ext;
                if (splitHotelData.selectedOfficerKeys.includes(splitHotelData.sourceOfficerKey)) {
                    return {
                        ...ext,
                        hotelDays: splitHotelData.days,
                        hotelRate: ratePerNightPerPerson,
                        amount: amountPerPerson
                    };
                }
                return { ...ext, hotelDays: 0, hotelRate: 0, amount: 0 };
            });
            nextExtras[splitHotelData.sourceOfficerKey] = {
                ...sourceExtra,
                hotelExtends: updatedSourceExtends
            };

            for (const key of splitHotelData.selectedOfficerKeys) {
                if (key === splitHotelData.sourceOfficerKey) continue;
                const cur = nextExtras[key] || {
                    transportMode: 'Kendaraan Umum / Online',
                    transportFile: null,
                    hotelDays: 0,
                    hotelRate: 0,
                    hotelFile: null,
                    hotelExtends: [],
                    additionalCosts: []
                };
                const existingExtends = [...(cur.hotelExtends || [])];
                if (existingExtends.length === 0) {
                    existingExtends.push({
                        hotelDays: splitHotelData.days,
                        hotelRate: ratePerNightPerPerson,
                        amount: amountPerPerson,
                        file: sourceFile ? { ...sourceFile } : null
                    });
                } else {
                    existingExtends[0] = {
                        ...existingExtends[0],
                        hotelDays: splitHotelData.days,
                        hotelRate: ratePerNightPerPerson,
                        amount: amountPerPerson,
                        ...(sourceFile ? { file: { ...sourceFile } } : {})
                    };
                }
                nextExtras[key] = { ...cur, hotelExtends: existingExtends };
            }
        } else {
            const sourceFile = sourceExtra.hotelFile ? { ...sourceExtra.hotelFile } : null;
            if (splitHotelData.selectedOfficerKeys.includes(splitHotelData.sourceOfficerKey)) {
                nextExtras[splitHotelData.sourceOfficerKey] = {
                    ...sourceExtra,
                    hotelDays: splitHotelData.days,
                    hotelRate: ratePerNightPerPerson
                };
            } else {
                nextExtras[splitHotelData.sourceOfficerKey] = {
                    ...sourceExtra,
                    hotelDays: 0,
                    hotelRate: 0
                };
            }

            for (const key of splitHotelData.selectedOfficerKeys) {
                if (key === splitHotelData.sourceOfficerKey) continue;
                const cur = nextExtras[key] || {
                    transportMode: 'Kendaraan Umum / Online',
                    transportFile: null,
                    hotelDays: 0,
                    hotelRate: 0,
                    hotelFile: null,
                    hotelExtends: [],
                    additionalCosts: []
                };
                nextExtras[key] = {
                    ...cur,
                    hotelDays: splitHotelData.days,
                    hotelRate: ratePerNightPerPerson,
                    ...(sourceFile ? { hotelFile: { ...sourceFile } } : {})
                };
            }
        }

        officerCostExtras = nextExtras;
        showSplitHotelModal = false;
        toast.success(`Biaya penginapan dibagi ke ${totalPeople} orang.`);
    }

    function setOfficerHotelDays(officerKey: string, rawInput: string) {
        const days = Math.max(0, parseInt(String(rawInput || '').replace(/[^0-9]/g, ''), 10) || 0);
        const cur = ensureExtraEntry(officerKey);
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, hotelDays: days }
        };
    }

    function setOfficerHotelRate(officerKey: string, rawInput: string) {
        const rate = Math.max(0, parseInt(String(rawInput || '').replace(/[^0-9]/g, ''), 10) || 0);
        const cur = ensureExtraEntry(officerKey);
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, hotelRate: rate }
        };
    }

    async function handleOfficerHotelFileSelect(officer: AggregatedOfficer, event: Event) {
        if (!canEditOfficer(officer)) return;
        const input = event.currentTarget as HTMLInputElement;
        let file = input.files?.[0];
        if (!file) return;
        if (file.size > 10 * 1024 * 1024) {
            toast.error('Ukuran berkas melebihi 10MB.');
            input.value = '';
            return;
        }
        file = await compressImage(file);
        const path = await uploadAndGetPath(file);
        if (path) {
            const key = getOfficerKey(officer);
            const cur = ensureExtraEntry(key);
            officerCostExtras = {
                ...officerCostExtras,
                [key]: {
                    ...cur,
                    hotelFile: {
                        name: file.name,
                        type: file.type || inferMimeFromUrlOrName(file.name),
                        path,
                        url: buildFilePreviewUrl({ name: file.name, type: file.type, path }),
                        blobUrl: getBlobUrl({ path })
                    }
                }
            };
        }
        input.value = '';
    }

    function removeOfficerHotelFile(officer: AggregatedOfficer) {
        if (!canEditOfficer(officer)) return;
        const key = getOfficerKey(officer);
        const cur = ensureExtraEntry(key);
        officerCostExtras = {
            ...officerCostExtras,
            [key]: { ...cur, hotelFile: null }
        };
    }

    function getLiveDetailForPrint(): DalkotRecord | null {
        if (!detail) return null;
        return {
            ...detail,
            reportContent: reportText,
            pimpinanReportContent: pimpinanReportText,
            assignmentLetterNumber: assignmentLetterNumber.trim() || detail.assignmentLetterNumber,
            assignmentLetterDate: assignmentLetterDate || detail.assignmentLetterDate,
            reportMeta: buildDalkotReportMetaSnapshot()
        };
    }

    function setOfficerTransportMode(officerKey: string, mode: string) {
        const cur = ensureExtraEntry(officerKey);
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, transportMode: mode }
        };
    }

    async function handleOfficerTransportFileSelect(officer: AggregatedOfficer, event: Event) {
        if (!canEditOfficer(officer)) return;
        const input = event.currentTarget as HTMLInputElement;
        let file = input.files?.[0];
        if (!file) return;
        if (file.size > 10 * 1024 * 1024) {
            toast.error('Ukuran berkas melebihi 10MB.');
            input.value = '';
            return;
        }
        file = await compressImage(file);
        const path = await uploadAndGetPath(file);
        if (path) {
            const key = getOfficerKey(officer);
            const cur = ensureExtraEntry(key);
            officerCostExtras = {
                ...officerCostExtras,
                [key]: {
                    ...cur,
                    transportFile: {
                        name: file.name,
                        type: file.type || inferMimeFromUrlOrName(file.name),
                        path,
                        url: buildFilePreviewUrl({ name: file.name, type: file.type, path }),
                        blobUrl: getBlobUrl({ path })
                    }
                }
            };
        }
        input.value = '';
    }

    function removeOfficerTransportFile(officer: AggregatedOfficer) {
        if (!canEditOfficer(officer)) return;
        const key = getOfficerKey(officer);
        const cur = ensureExtraEntry(key);
        officerCostExtras = {
            ...officerCostExtras,
            [key]: { ...cur, transportFile: null }
        };
    }

    function addOfficerAdditionalCost(officerKey: string) {
        const cur = ensureExtraEntry(officerKey);
        const nextList: DalkotAdditionalCostItem[] = [
            ...(cur.additionalCosts || []),
            { name: '', amount: 0, file: null }
        ];
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, additionalCosts: nextList }
        };
    }

    function removeOfficerAdditionalCost(officerKey: string, idx: number) {
        const cur = ensureExtraEntry(officerKey);
        const nextList = (cur.additionalCosts || []).filter((_, i) => i !== idx);
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, additionalCosts: nextList }
        };
    }

    function updateOfficerAdditionalName(officerKey: string, idx: number, val: string) {
        const cur = ensureExtraEntry(officerKey);
        const nextList = (cur.additionalCosts || []).map((item, i) =>
            i === idx ? { ...item, name: val } : item
        );
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, additionalCosts: nextList }
        };
    }

    function updateOfficerAdditionalAmount(officerKey: string, idx: number, rawInput: string) {
        const num = parseInt(rawInput.replace(/[^0-9]/g, ''), 10) || 0;
        const cur = ensureExtraEntry(officerKey);
        const nextList = (cur.additionalCosts || []).map((item, i) =>
            i === idx ? { ...item, amount: num } : item
        );
        officerCostExtras = {
            ...officerCostExtras,
            [officerKey]: { ...cur, additionalCosts: nextList }
        };
    }

    async function handleAdditionalFileSelect(officer: AggregatedOfficer, idx: number, event: Event) {
        if (!canEditOfficer(officer)) return;
        const input = event.currentTarget as HTMLInputElement;
        let file = input.files?.[0];
        if (!file) return;
        if (file.size > 10 * 1024 * 1024) {
            toast.error('Ukuran berkas melebihi 10MB.');
            input.value = '';
            return;
        }
        file = await compressImage(file);
        const path = await uploadAndGetPath(file);
        if (path) {
            const key = getOfficerKey(officer);
            const cur = ensureExtraEntry(key);
            const nextFile: DalkotFileRef = {
                name: file.name,
                type: file.type || inferMimeFromUrlOrName(file.name),
                path,
                url: buildFilePreviewUrl({ name: file.name, type: file.type, path }),
                blobUrl: getBlobUrl({ path })
            };
            const nextList = (cur.additionalCosts || []).map((item, i) =>
                i === idx ? { ...item, file: nextFile } : item
            );
            officerCostExtras = {
                ...officerCostExtras,
                [key]: { ...cur, additionalCosts: nextList }
            };
        }
        input.value = '';
    }

    function removeOfficerAdditionalFile(officer: AggregatedOfficer, idx: number) {
        if (!canEditOfficer(officer)) return;
        const key = getOfficerKey(officer);
        const cur = ensureExtraEntry(key);
        const nextList = (cur.additionalCosts || []).map((item, i) =>
            i === idx ? { ...item, file: null } : item
        );
        officerCostExtras = {
            ...officerCostExtras,
            [key]: { ...cur, additionalCosts: nextList }
        };
    }

    async function saveRincian(isDraft = false) {
        if (!detail || saving) return;
        const hasEditable = orderedOfficers.some((o) => canEditOfficer(o));
        if (!hasEditable) {
            toast.error('Tidak ada data rincian biaya yang dapat Anda ubah.');
            return;
        }
        saving = true;
        startLoading();
        try {
            const updated = await api.updateDalkot(
                detail.id,
                buildDalkotFormData(undefined, undefined, buildDalkotReportMetaSnapshot())
            );
            detail = updated;
            await hydrateMetaFromDetail(updated, false);
            toast.success(
                isDraft
                    ? 'Draf rincian & bukti biaya Dalam Kota berhasil disimpan.'
                    : 'Rincian biaya & bukti pendukung Dalam Kota berhasil disimpan.'
            );
        } catch (err: any) {
            toast.error(err?.message || 'Gagal menyimpan rincian biaya Dalam Kota.');
        } finally {
            saving = false;
            stopLoading();
        }
    }

    async function attachPimpinanToDalkot() {
        if (!detail || !stakeholderPimpinanName || modifyingPimpinan) return;
        modifyingPimpinan = true;
        startLoading();
        try {
            const master = await api.getDalkotMaster();
            const officers = (master.users || []).map((u) => ({
                id: u.id,
                name: u.name,
                role: u.role,
                jabatan: u.position || ''
            }));
            const pimUser = findPimpinanOfficer(detail.accompaniedOfficial, officers);
            if (!pimUser) {
                toast.error(`Akun Pimpinan "${stakeholderPimpinanName}" tidak ditemukan di Manajemen Pengguna.`);
                return;
            }
            const existingIds = uniqueOfficers.map((o) => o.employeeId).filter(Boolean);
            const nextIds = [String(pimUser.id), ...existingIds];
            const updated = await api.updateDalkot(detail.id, buildDalkotFormData(nextIds));
            detail = updated;
            reportText = updated.reportContent || '';
            pimpinanReportText = updated.pimpinanReportContent || '';
            await hydrateMetaFromDetail(updated, true);
            toast.success(`Biaya & Laporan terpisah untuk ${pimUser.name} berhasil ditambahkan.`);
        } catch (err: any) {
            toast.error(err?.message || 'Gagal menambahkan biaya Pimpinan.');
        } finally {
            modifyingPimpinan = false;
            stopLoading();
        }
    }

    async function confirmDeletePimpinanDalkot() {
        if (!detail || modifyingPimpinan) return;
        const staffOnlyIds = staffOfficers.map((o) => o.employeeId).filter(Boolean);
        if (staffOnlyIds.length === 0) {
            toast.error('Tidak dapat menghapus karena tidak ada petugas staf tersisa.');
            isDeletePimpinanOpen = false;
            return;
        }
        modifyingPimpinan = true;
        startLoading();
        try {
            const updated = await api.updateDalkot(detail.id, buildDalkotFormData(staffOnlyIds, ''));
            detail = updated;
            reportText = updated.reportContent || '';
            pimpinanReportText = updated.pimpinanReportContent || '';
            activeReportScope = 'staff';
            isDeletePimpinanOpen = false;
            await hydrateMetaFromDetail(updated, false);
            toast.success('Biaya & laporan Pimpinan berhasil dihapus.');
        } catch (err: any) {
            toast.error(err?.message || 'Gagal menghapus biaya Pimpinan.');
        } finally {
            modifyingPimpinan = false;
            stopLoading();
        }
    }

    function formatInputNumber(val: number | string | undefined): string {
        if (val === undefined || val === null || val === '') return '';
        const clean = String(val).replace(/[^0-9]/g, '');
        if (!clean) return '';
        return parseInt(clean, 10).toLocaleString('id-ID');
    }

    function formatDate(dateStr?: string | null): string {
        if (!dateStr) return '-';
        const d = new Date(dateStr);
        if (isNaN(d.getTime())) return dateStr;
        return d.toLocaleDateString('id-ID', {
            day: '2-digit',
            month: 'long',
            year: 'numeric'
        });
    }

    function formatRupiah(amount: number): string {
        return new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            maximumFractionDigits: 0
        }).format(Number(amount || 0));
    }
</script>

<svelte:head>
    <title>Laporan Dalam Kota {detail?.businessId || ''} | SIPERDIN</title>
</svelte:head>

<div class="w-full space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
            <h2 class="text-2xl sm:text-3xl font-bold tracking-tight text-slate-900">
                Form {activeTab === 'laporan' ? 'Laporan Kegiatan' : 'Rincian Biaya'} Dalam Kota
            </h2>
            <p class="text-sm sm:text-base text-slate-500">
                {activeTab === 'laporan'
                    ? 'Isi detail laporan, lengkapi SPPD & Surat Tugas per petugas, dan unggah dokumentasi kegiatan Dalam Kota.'
                    : 'Isi rincian biaya dan bukti pengeluaran perjalanan Dalam Kota untuk masing-masing petugas.'}
            </p>
        </div>
        <Button
            variant="outline"
            class="w-full sm:w-auto border-slate-200 text-slate-600 hover:text-slate-900"
            on:click={() => goto('/dashboard/dalkot/laporan')}
        >
            <ArrowLeft size={15} class="mr-2" />
            Kembali
        </Button>
    </div>

    {#if loading}
        <SkeletonPage variant="form" />
    {:else if loadError || !detail}
        <div class="rounded-xl border border-red-200 bg-red-50 p-6 text-sm text-red-700">
            {loadError || 'Data perjalanan dinas Dalam Kota tidak ditemukan.'}
        </div>
    {:else}
        <!-- Tab Switcher & Document Actions -->
        <div class="bg-white rounded-xl border border-slate-200 p-3 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-3 shadow-xs">
            <div class="inline-flex items-center gap-1 p-1 bg-slate-100 rounded-lg border border-slate-200/80 w-full sm:w-fit shrink-0">
                <button
                    type="button"
                    on:click={() => (activeTab = 'laporan')}
                    class="flex-1 sm:flex-none px-4 py-2 rounded-md text-xs sm:text-sm font-semibold transition-colors cursor-pointer {activeTab === 'laporan'
                        ? 'bg-white text-blue-600 shadow-xs ring-1 ring-slate-200/80'
                        : 'text-slate-600 hover:text-slate-900'}"
                >
                    Laporan Kegiatan
                </button>
                <button
                    type="button"
                    on:click={() => (activeTab = 'rincian')}
                    class="flex-1 sm:flex-none px-4 py-2 rounded-md text-xs sm:text-sm font-semibold transition-colors cursor-pointer {activeTab === 'rincian'
                        ? 'bg-white text-[#111827] shadow-xs ring-1 ring-slate-200/80'
                        : 'text-slate-600 hover:text-slate-900'}"
                >
                    Rincian Biaya
                </button>
            </div>
            <div class="flex flex-wrap items-center gap-2">
                <button
                    type="button"
                    on:click={() => {
                        const live = getLiveDetailForPrint();
                        if (live) printLaporanDalkot(live, activeReportScope);
                    }}
                    class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-blue-50 hover:border-blue-200 hover:text-blue-700 transition-colors cursor-pointer"
                >
                    <Printer size={13} class="text-blue-600" />
                    Cetak Laporan
                </button>
                <button
                    type="button"
                    on:click={() => {
                        const live = getLiveDetailForPrint();
                        if (live) printRincianBiaya(live);
                    }}
                    class="inline-flex items-center gap-1.5 rounded-lg border border-blue-200 bg-blue-50/70 px-3 py-1.5 text-xs font-semibold text-[#111827] hover:bg-blue-100 transition-colors cursor-pointer"
                >
                    <ReceiptText size={13} />
                    Cetak Rincian Biaya
                </button>
                <button
                    type="button"
                    on:click={() => {
                        const live = getLiveDetailForPrint();
                        if (live) {
                            const akunOverride = canManageDalkotAkun && dalkotAkunInput.trim()
                                ? { akun: dalkotAkunInput.trim() }
                                : undefined;
                            printDaftarPenerimaan(live, akunOverride);
                        }
                    }}
                    class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 hover:text-[#111827] transition-colors cursor-pointer"
                >
                    <FileText size={13} />
                    Daftar Penerimaan
                </button>
                <button
                    type="button"
                    on:click={() => {
                        const live = getLiveDetailForPrint();
                        if (live) printDpr(live);
                    }}
                    class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 hover:text-emerald-700 transition-colors cursor-pointer"
                >
                    <Printer size={13} />
                    Cetak DPR
                </button>
                <span class="font-mono text-xs font-bold text-slate-700 bg-slate-100 px-2.5 py-1 rounded-md">
                    {detail.businessId}
                </span>
                <span
                    class="rounded-full px-2.5 py-0.5 text-[11px] font-semibold border {detail.status === 'Sukses'
                        ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                        : detail.status === 'Ditolak'
                            ? 'bg-red-50 text-red-700 border-red-200'
                            : 'bg-amber-50 text-amber-700 border-amber-200'}"
                >
                    {detail.status === 'Sukses'
                        ? 'Disetujui'
                        : detail.status === 'Ditolak'
                            ? 'Ditolak'
                            : 'Menunggu Persetujuan'}
                </span>
            </div>
        </div>

        <!-- Status Kelengkapan Berkas & Tahapan (5 item selaras Luar Kota) -->
        <div class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5 shadow-sm">
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 mb-3">
                <div>
                    <h3 class="text-sm font-bold text-slate-900">
                        Status Kelengkapan Berkas &amp; Tahapan
                    </h3>
                    <p class="text-xs text-slate-500 mt-0.5">
                        Progres kelengkapan saat ini: {completedChecks} dari {totalChecks} item ({checkPercent}%).
                    </p>
                </div>
                <span class="inline-flex items-center self-start px-2.5 py-1 rounded-md text-xs font-semibold bg-slate-100 text-slate-700">
                    {checkPercent}% Lengkap
                </span>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
                {#each checklistItems as item}
                    <div
                        class="flex items-start gap-2 rounded-lg border px-3 py-2 text-xs {item.done
                            ? 'border-emerald-200 bg-emerald-50/50 text-emerald-800'
                            : 'border-amber-200 bg-white text-slate-700'}"
                    >
                        <span class="mt-0.5 font-bold">{item.done ? '✓' : '!'}</span>
                        <div>
                            <div class="font-semibold">{item.label}</div>
                            <div class="text-[11px] opacity-80">{item.detail}</div>
                        </div>
                    </div>
                {/each}
            </div>
        </div>

        {#if activeTab === 'laporan'}
            <div class="bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
                <div class="p-4 sm:p-6 space-y-6">
                    <!-- Summary Header Grid -->
                    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 pb-6 border-b border-slate-100">
                        <div class="flex flex-col justify-between gap-4 bg-slate-50/50 rounded-2xl p-5 border border-slate-200/60">
                            <div class="flex items-start gap-4">
                                <div class="p-3 bg-blue-50 text-blue-600 rounded-xl shrink-0 border border-blue-100">
                                    <FileText size={22} />
                                </div>
                                <div class="min-w-0 flex-1 space-y-1">
                                    <span class="block text-xs font-bold text-slate-400">ID DALKOT</span>
                                    <div class="text-xl font-mono font-bold tracking-widest text-slate-800">
                                        {detail.businessId}
                                    </div>
                                    <p class="text-sm font-semibold text-slate-800 pt-1">
                                        {detail.activityName}
                                    </p>
                                    {#if detail.accompaniedOfficial}
                                        <p class="text-xs text-slate-600">
                                            Mendampingi: <strong>{detail.accompaniedOfficial}</strong>
                                        </p>
                                    {/if}
                                </div>
                            </div>

                            <div class="flex flex-wrap items-center gap-2 pt-3 border-t border-slate-200/70">
                                <span
                                    class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-semibold {sppdUploadedCount === orderedOfficers.length && orderedOfficers.length > 0
                                        ? 'border-emerald-200 bg-emerald-50 text-emerald-700'
                                        : 'border-amber-200 bg-amber-50 text-amber-800'}"
                                >
                                    SPPD: {sppdUploadedCount}/{orderedOfficers.length} Pegawai
                                </span>
                                <span
                                    class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-semibold {stUploadedCount === orderedOfficers.length && orderedOfficers.length > 0
                                        ? 'border-emerald-200 bg-emerald-50 text-emerald-700'
                                        : 'border-amber-200 bg-amber-50 text-amber-800'}"
                                >
                                    Surat Tugas: {stUploadedCount}/{orderedOfficers.length} Pegawai
                                </span>
                            </div>
                        </div>

                        <div class="bg-slate-50/50 rounded-2xl p-5 border border-slate-200/60 flex flex-col justify-center space-y-4">
                            <div class="flex items-start gap-3">
                                <div class="p-2 bg-white rounded-lg shadow-xs text-red-500 border border-slate-100 shrink-0">
                                    <MapPin size={18} />
                                </div>
                                <div>
                                    <span class="block text-xs font-bold text-slate-400 mb-0.5">Lokasi Tujuan</span>
                                    <span class="text-base font-bold text-slate-800">DKI Jakarta · {detail.location || '-'}</span>
                                </div>
                            </div>
                            <div class="flex items-start gap-3 pt-3 border-t border-slate-200">
                                <div class="p-2 bg-white rounded-lg shadow-xs text-indigo-500 border border-slate-100 shrink-0">
                                    <Calendar size={18} />
                                </div>
                                <div>
                                    <span class="block text-xs font-bold text-slate-400 mb-0.5">Tanggal Pelaksanaan</span>
                                    <span class="text-sm font-semibold text-slate-900">{formatDate(detail.serviceDate)}</span>
                                </div>
                            </div>
                            {#if detail.assignmentLetters && detail.assignmentLetters.length > 1}
                                <div class="pt-2 border-t border-slate-200">
                                    <span class="text-[11px] font-bold text-[#111827]">
                                        Memiliki {detail.assignmentLetters.length} Kelompok Surat Tugas dari Pengajuan
                                    </span>
                                </div>
                            {/if}
                        </div>
                    </div>

                    <!-- Daftar Pegawai & Berkas ST / SPPD (Per Individu, sama dengan Luar Kota) -->
                    <div>
                        <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
                            <h4 class="text-sm font-bold text-slate-800 flex items-center gap-2">
                                <div class="w-1 h-5 bg-blue-500 rounded-full"></div>
                                Daftar Pegawai &amp; Berkas ST / SPPD ({orderedOfficers.length})
                            </h4>
                            <p class="text-xs text-slate-500">
                                Setiap pegawai mengunggah SPPD &amp; Surat Tugas pada kartu bertanda <strong class="text-blue-700">Akun Saya</strong>.
                            </p>
                        </div>

                        <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
                            {#each orderedOfficers as officer (getOfficerKey(officer))}
                                {@const officerKey = getOfficerKey(officer)}
                                {@const isOffSelf = isOfficerSelf(officer)}
                                {@const canEditDocs = canEditOfficerDocs(officer)}
                                {@const docState = officerDocs[officerKey] || {
                                    suratTugasNumber: '',
                                    suratTugasDate: '',
                                    sppdFile: null,
                                    suratTugasFile: null,
                                    saving: false,
                                    dirty: false
                                }}
                                {@const userRoleLower = ($userStore?.role || '').toLowerCase()}
                                {@const showPendampingHelperBadge =
                                    officer.isPimpinan &&
                                    !isOffSelf &&
                                    canEditDocs &&
                                    userRoleLower !== 'super_admin' &&
                                    userRoleLower !== 'tim_keuangan'}
                                {@const stFromPengajuan = Boolean(
                                    docState.suratTugasFile && docState.suratTugasFile.source === 'pengajuan'
                                )}
                                <div
                                    class="flex flex-col gap-4 p-4 rounded-xl border transition-colors bg-white shadow-sm {isOffSelf
                                        ? 'border-blue-400 ring-2 ring-blue-100 bg-blue-50/20'
                                        : officer.isPimpinan
                                            ? 'border-indigo-200 bg-indigo-50/15'
                                            : 'border-slate-200'}"
                                >
                                    <!-- Card Header -->
                                    <div class="flex items-start justify-between gap-3">
                                        <div class="flex items-center gap-3 min-w-0">
                                            <div
                                                class="w-10 h-10 rounded-full font-bold flex items-center justify-center border shadow-xs shrink-0 {isOffSelf
                                                    ? 'bg-[#1F3FBF] text-white border-[#1F3FBF]'
                                                    : officer.isPimpinan
                                                        ? 'bg-[#1F3FBF] text-white border-[#1F3FBF]'
                                                        : 'bg-slate-100 text-slate-600 border-slate-200'}"
                                            >
                                                {getInitials(officer.name)}
                                            </div>
                                            <div class="min-w-0">
                                                <div class="text-sm font-bold text-slate-900 truncate leading-tight mb-1">
                                                    {officer.name}
                                                </div>
                                                <div class="text-xs text-slate-500 flex items-center gap-1.5 flex-wrap">
                                                    <span
                                                        class="px-2 py-0.5 rounded text-[10px] font-semibold border {officer.isPimpinan
                                                            ? 'bg-blue-50 text-[#111827] border-blue-200'
                                                            : 'bg-slate-50 text-slate-600 border-slate-200'}"
                                                    >
                                                        {officer.isPimpinan ? 'Pimpinan' : 'Staf / Pendamping'}
                                                    </span>
                                                    {#if isOffSelf}
                                                        <span class="inline-flex items-center px-2 py-0.5 rounded text-[10px] font-bold bg-[#1F3FBF] text-white shadow-xs">
                                                            Akun Saya
                                                        </span>
                                                    {:else if showPendampingHelperBadge}
                                                        <span class="inline-flex items-center px-2 py-0.5 rounded text-[10px] font-semibold bg-indigo-50 text-[#111827] border border-indigo-200">
                                                            Dapat dilengkapi pendamping
                                                        </span>
                                                    {:else if !canEditDocs}
                                                        <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-semibold bg-slate-100 text-slate-500 border border-slate-200">
                                                            Hanya Lihat
                                                        </span>
                                                    {/if}
                                                </div>
                                            </div>
                                        </div>

                                        <button
                                            type="button"
                                            on:click={() => {
                                                const live = getLiveDetailForPrint();
                                                if (live) printDpr(live, [officerKey]);
                                            }}
                                            class="inline-flex items-center gap-1 px-2 py-1 rounded-md border border-slate-200 bg-white text-[10px] font-semibold text-slate-700 hover:bg-slate-50 cursor-pointer shrink-0"
                                            title="Cetak DPR petugas ini"
                                        >
                                            <Printer size={11} />
                                            DPR
                                        </button>
                                    </div>

                                    <!-- Nomor & Tanggal Surat Tugas per Pegawai -->
                                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-3 border-t border-slate-100">
                                        <div>
                                            <div class="flex justify-between items-center mb-1">
                                                <span class="text-[11px] font-semibold text-slate-500">Nomor Surat Tugas</span>
                                                {#if canEditDocs && docState.suratTugasNumber && !docState.suratTugasNumber.includes('/UM.06.02/')}
                                                    <button
                                                        type="button"
                                                        class="text-[10px] text-blue-600 hover:underline font-semibold"
                                                        on:click={() => {
                                                            const formatted = formatSuratTugasKemnaker(
                                                                docState.suratTugasNumber,
                                                                docState.suratTugasDate || detail?.serviceDate
                                                            );
                                                            updateOfficerDocField(officerKey, {
                                                                suratTugasNumber: formatted,
                                                                dirty: true
                                                            });
                                                        }}
                                                    >
                                                        Format 2026
                                                    </button>
                                                {/if}
                                            </div>
                                            {#if canEditDocs}
                                                <input
                                                    type="text"
                                                    value={docState.suratTugasNumber}
                                                    on:input={(e) =>
                                                        updateOfficerDocField(officerKey, {
                                                            suratTugasNumber: e.currentTarget.value,
                                                            dirty: true
                                                        })}
                                                    on:blur={() => {
                                                        const cur = (officerDocs[officerKey]?.suratTugasNumber || '').trim();
                                                        if (cur && /^\d+$/.test(cur)) {
                                                            updateOfficerDocField(officerKey, {
                                                                suratTugasNumber: formatSuratTugasKemnaker(
                                                                    cur,
                                                                    officerDocs[officerKey]?.suratTugasDate || detail?.serviceDate
                                                                ),
                                                                dirty: true
                                                            });
                                                        }
                                                    }}
                                                    placeholder="Cth: 45 atau 1/ 45 /UM.06.02/XII/2026"
                                                    class="font-mono text-xs text-slate-800 bg-white px-2.5 py-1.5 rounded-lg border border-slate-200 focus:ring-2 focus:ring-blue-100 focus:border-blue-400 outline-none w-full"
                                                />
                                            {:else}
                                                <div class="text-xs font-mono text-slate-700 bg-slate-50 px-2.5 py-1.5 rounded-lg border border-slate-100 truncate">
                                                    {docState.suratTugasNumber || '-'}
                                                </div>
                                            {/if}
                                        </div>

                                        <div>
                                            <span class="block text-[11px] font-semibold text-slate-500 mb-1">Tanggal Surat Tugas</span>
                                            {#if canEditDocs}
                                                <div class="flex items-center gap-2">
                                                    <TravelDatePicker
                                                        mode="single"
                                                        compact={true}
                                                        label="Tanggal Surat Tugas"
                                                        placeholder="Pilih tanggal ST"
                                                        value={docState.suratTugasDate}
                                                        on:change={(e) =>
                                                            updateOfficerDocField(officerKey, {
                                                                suratTugasDate: e.detail.value,
                                                                dirty: true
                                                            })}
                                                        class="flex-1 min-w-0"
                                                    />
                                                    {#if docState.dirty}
                                                        <button
                                                            type="button"
                                                            disabled={docState.saving}
                                                            on:click={() => saveEmployeeDocs(officer)}
                                                            class="px-2.5 py-1.5 rounded-lg bg-[#1F3FBF] hover:bg-[#173199] text-white text-[11px] font-semibold shrink-0 disabled:opacity-50"
                                                        >
                                                            {docState.saving ? '...' : 'Simpan ST'}
                                                        </button>
                                                    {/if}
                                                </div>
                                            {:else}
                                                <div class="text-xs font-medium text-slate-700 bg-slate-50 px-2.5 py-1.5 rounded-lg border border-slate-100">
                                                    {docState.suratTugasDate ? formatDate(docState.suratTugasDate) : '-'}
                                                </div>
                                            {/if}
                                        </div>
                                    </div>

                                    <!-- Upload SPPD & Surat Tugas per Pegawai -->
                                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2">
                                        <!-- Slot SPPD -->
                                        <div class="space-y-1">
                                            <span class="block text-[11px] font-semibold text-slate-500">Berkas SPPD (PDF/Gambar)</span>
                                            {#if docState.sppdFile}
                                                <div class="flex items-center justify-between gap-2 p-2.5 border border-emerald-200 rounded-lg bg-emerald-50/40">
                                                    <div class="flex items-center gap-2 min-w-0 flex-1">
                                                        <div class="w-7 h-7 rounded bg-blue-100 flex items-center justify-center shrink-0">
                                                            <FileText size={14} class="text-blue-600" />
                                                        </div>
                                                        <p class="text-xs font-medium text-slate-700 truncate" title={docState.sppdFile.name}>
                                                            {docState.sppdFile.name}
                                                        </p>
                                                    </div>
                                                    <div class="flex items-center gap-1 shrink-0">
                                                        <button
                                                            type="button"
                                                            title="Lihat berkas SPPD"
                                                            class="p-1.5 text-blue-600 hover:bg-blue-100 rounded-md transition-colors"
                                                            on:click={() => openPreview(docState.sppdFile)}
                                                        >
                                                            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                                                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                                                            </svg>
                                                        </button>
                                                        {#if canEditDocs}
                                                            <button
                                                                type="button"
                                                                title="Hapus berkas SPPD"
                                                                class="p-1.5 text-red-500 hover:bg-red-100 rounded-md transition-colors"
                                                                on:click={() => removeEmpSppdFile(officer)}
                                                            >
                                                                <X size={14} />
                                                            </button>
                                                        {/if}
                                                    </div>
                                                </div>
                                            {:else if canEditDocs}
                                                <label class="flex items-center justify-center gap-2 p-2.5 border border-dashed border-slate-300 rounded-lg cursor-pointer hover:bg-blue-50/50 hover:border-blue-400 transition-colors text-xs font-semibold text-slate-600 hover:text-blue-700">
                                                    <Upload size={14} class="text-blue-600 shrink-0" />
                                                    Unggah SPPD
                                                    <input
                                                        type="file"
                                                        accept="image/*,application/pdf"
                                                        class="hidden"
                                                        on:change={(e) => handleEmpSppdFileChange(officer, e)}
                                                    />
                                                </label>
                                            {:else}
                                                <div class="flex items-center justify-center p-2.5 border border-slate-200 rounded-lg bg-slate-50 text-[11px] text-slate-400">
                                                    Belum diunggah
                                                </div>
                                            {/if}
                                        </div>

                                        <!-- Slot Surat Tugas -->
                                        <div class="space-y-1">
                                            <div class="flex items-center justify-between gap-2">
                                                <span class="block text-[11px] font-semibold text-slate-500">Berkas Surat Tugas (PDF/Gambar)</span>
                                                {#if stFromPengajuan}
                                                    <span class="inline-flex items-center rounded px-1.5 py-0.5 text-[9px] font-bold bg-emerald-50 text-emerald-700 border border-emerald-200">
                                                        Dari Pengajuan
                                                    </span>
                                                {/if}
                                            </div>
                                            {#if docState.suratTugasFile}
                                                <div class="flex items-center justify-between gap-2 p-2.5 border border-emerald-200 rounded-lg bg-emerald-50/40">
                                                    <div class="flex items-center gap-2 min-w-0 flex-1">
                                                        <div class="w-7 h-7 rounded bg-emerald-100 flex items-center justify-center shrink-0">
                                                            <FileText size={14} class="text-emerald-600" />
                                                        </div>
                                                        <p class="text-xs font-medium text-slate-700 truncate" title={getDisplayName(docState.suratTugasFile.name)}>
                                                            {getDisplayName(docState.suratTugasFile.name)}
                                                        </p>
                                                    </div>
                                                    <div class="flex items-center gap-1 shrink-0">
                                                        <button
                                                            type="button"
                                                            title="Lihat berkas Surat Tugas"
                                                            class="p-1.5 text-blue-600 hover:bg-blue-100 rounded-md transition-colors"
                                                            on:click={() => openPreview(docState.suratTugasFile)}
                                                        >
                                                            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                                                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                                                            </svg>
                                                        </button>
                                                        {#if canEditDocs}
                                                            <button
                                                                type="button"
                                                                title="Hapus berkas Surat Tugas"
                                                                class="p-1.5 text-red-500 hover:bg-red-100 rounded-md transition-colors"
                                                                on:click={() => removeEmpSuratTugasFile(officer)}
                                                            >
                                                                <X size={14} />
                                                            </button>
                                                        {/if}
                                                    </div>
                                                </div>
                                            {:else if canEditDocs}
                                                <label class="flex items-center justify-center gap-2 p-2.5 border border-dashed border-slate-300 rounded-lg cursor-pointer hover:bg-blue-50/50 hover:border-blue-400 transition-colors text-xs font-semibold text-slate-600 hover:text-blue-700">
                                                    <Upload size={14} class="text-blue-600 shrink-0" />
                                                    Unggah Surat Tugas
                                                    <input
                                                        type="file"
                                                        accept="image/*,application/pdf"
                                                        class="hidden"
                                                        on:change={(e) => handleEmpSuratTugasFileChange(officer, e)}
                                                    />
                                                </label>
                                            {:else}
                                                <div class="flex items-center justify-center p-2.5 border border-slate-200 rounded-lg bg-slate-50 text-[11px] text-slate-400">
                                                    Belum diunggah
                                                </div>
                                            {/if}
                                        </div>
                                    </div>
                                </div>
                            {/each}
                        </div>
                    </div>

                    {#if !canEdit}
                        <div class="rounded-xl border border-slate-200 bg-slate-100/80 px-4 py-3 text-xs text-slate-600">
                            Mode <strong>Hanya Lihat</strong>. Akun staf hanya dapat mengedit laporan perjalanan dinas yang menugaskan Anda sendiri.
                        </div>
                    {/if}

                    <!-- Banner 1-klik untuk Dalkot lama dengan Pimpinan -->
                    {#if hasStakeholderWithoutPimpinan && canEdit}
                        <div class="rounded-xl border border-blue-200 bg-blue-50/70 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                            <div class="text-xs text-slate-700 space-y-0.5">
                                <p class="font-bold text-[#111827]">
                                    Perjalanan ini mendampingi {stakeholderPimpinanName}
                                </p>
                                <p>
                                    Belum ada form terpisah untuk Laporan Pimpinan &amp; Rincian Biaya Pimpinan (+ Uang Representasi).
                                </p>
                            </div>
                            <Button
                                type="button"
                                disabled={modifyingPimpinan}
                                on:click={attachPimpinanToDalkot}
                                class="bg-[#1F3FBF] hover:bg-[#173199] text-white text-xs px-4 py-2 shrink-0"
                            >
                                {modifyingPimpinan ? 'Menambahkan...' : '+ Tambahkan Form Pimpinan'}
                            </Button>
                        </div>
                    {/if}

                    <!-- Switcher Laporan Terpisah: Pimpinan vs Staf / Pendamping -->
                    {#if hasSeparatePimpinan}
                        <div class="rounded-xl border border-blue-200 bg-blue-50/40 p-4 space-y-3">
                            <div class="flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <h4 class="text-sm font-bold text-slate-900">
                                        Laporan Terpisah: Pimpinan &amp; Staf / Pendamping
                                    </h4>
                                    <p class="text-xs text-slate-600 mt-0.5">
                                        Isi laporan pelaksanaan kegiatan dan dokumentasi foto untuk <strong>Pimpinan</strong> dan <strong>Staf / Pendamping</strong> secara terpisah (staf dapat mengisi &amp; mengedit bersama).
                                    </p>
                                </div>
                                <button
                                    type="button"
                                    on:click={() => detail && printLaporanDalkot(detail, activeReportScope)}
                                    class="inline-flex items-center gap-1.5 rounded-lg border border-blue-200 bg-white px-3 py-1.5 text-xs font-semibold text-[#111827] hover:bg-blue-50 transition-colors cursor-pointer"
                                >
                                    Cetak {activeReportScope === 'pimpinan' ? 'Laporan Pimpinan' : 'Laporan Staf'}
                                </button>
                            </div>
                            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                                <button
                                    type="button"
                                    on:click={() => switchReportScope('pimpinan')}
                                    class="flex items-center justify-between gap-3 rounded-xl border-2 px-4 py-3 text-left transition-colors cursor-pointer {activeReportScope === 'pimpinan'
                                        ? 'border-[#1F3FBF] bg-white shadow-xs'
                                        : 'border-slate-200 bg-white/70 hover:border-slate-300'}"
                                >
                                    <div class="min-w-0">
                                        <div class="flex items-center gap-2">
                                            <span class="text-xs font-bold text-slate-900">Laporan Pimpinan</span>
                                            <span class="rounded-full px-2 py-0.5 text-[10px] font-semibold {pimpinanReportStatus === 'Completed' || hasPimpinanReportText ? 'bg-emerald-50 text-emerald-700 border border-emerald-200' : pimpinanReportStatus === 'Draft' ? 'bg-sky-50 text-sky-700 border border-sky-200' : 'bg-amber-50 text-amber-700 border border-amber-200'}">
                                                {pimpinanReportStatus === 'Completed' ? 'Selesai' : pimpinanReportStatus === 'Draft' ? 'Draf' : hasPimpinanReportText ? 'Terisi' : 'Belum diisi'}
                                            </span>
                                        </div>
                                        <p class="text-[11px] text-slate-500 truncate mt-0.5">
                                            {pimpinanOfficers[0]?.name || 'Pimpinan'}
                                        </p>
                                    </div>
                                </button>

                                {#if staffOfficers.length > 0}
                                    <button
                                        type="button"
                                        on:click={() => switchReportScope('staff')}
                                        class="flex items-center justify-between gap-3 rounded-xl border-2 px-4 py-3 text-left transition-colors cursor-pointer {activeReportScope === 'staff'
                                            ? 'border-[#1F3FBF] bg-white shadow-xs'
                                            : 'border-slate-200 bg-white/70 hover:border-slate-300'}"
                                    >
                                        <div class="min-w-0">
                                            <div class="flex items-center gap-2">
                                                <span class="text-xs font-bold text-slate-900">Laporan Staf / Pendamping</span>
                                                <span class="rounded-full px-2 py-0.5 text-[10px] font-semibold {staffReportStatus === 'Completed' || hasStaffReportText ? 'bg-emerald-50 text-emerald-700 border border-emerald-200' : staffReportStatus === 'Draft' ? 'bg-sky-50 text-sky-700 border border-sky-200' : 'bg-amber-50 text-amber-700 border border-amber-200'}">
                                                    {staffReportStatus === 'Completed' ? 'Selesai' : staffReportStatus === 'Draft' ? 'Draf' : hasStaffReportText ? 'Terisi' : 'Belum diisi'}
                                                </span>
                                            </div>
                                            <p class="text-[11px] text-slate-500 truncate mt-0.5">
                                                {staffOfficers.length} Staf ({staffOfficers.map((o) => o.name).join(', ')})
                                            </p>
                                        </div>
                                    </button>
                                {/if}
                            </div>
                        </div>
                    {/if}

                    <!-- Isi Laporan Kegiatan (WordEditor) -->
                    <div class="space-y-3">
                        <div class="flex flex-wrap justify-between items-center gap-2 border-b border-slate-100 pb-2">
                            <div class="flex flex-wrap items-center gap-2.5">
                                <Label class="text-lg font-bold text-slate-800">
                                    {hasSeparatePimpinan
                                        ? activeReportScope === 'pimpinan'
                                            ? 'Isi Laporan Kegiatan — Pimpinan'
                                            : 'Isi Laporan Kegiatan — Staf / Pendamping'
                                        : 'Isi Laporan Kegiatan'}
                                </Label>
                                <span class="inline-flex items-center rounded-full bg-blue-50 border border-blue-200 px-2.5 py-0.5 text-[11px] font-semibold text-blue-700">
                                    Diisi &amp; diedit bersama tim
                                </span>
                            </div>
                            <span class="text-xs text-slate-600 font-semibold px-2.5 py-1 bg-slate-50 rounded-full border border-slate-200 tabular-nums">
                                {countReportWords(activeReportScope === 'pimpinan' ? pimpinanReportText : reportText)} Kata
                            </span>
                        </div>
                        {#if hasSeparatePimpinan && activeReportScope === 'pimpinan'}
                            <WordEditor
                                bind:value={pimpinanReportText}
                                placeholder="Tulis hasil pelaksanaan kegiatan perjalanan dinas Pimpinan di sini..."
                                disabled={!canEdit || saving}
                            />
                        {:else}
                            <WordEditor
                                bind:value={reportText}
                                placeholder="Tulis hasil pelaksanaan kegiatan perjalanan dinas dalam kota di sini..."
                                disabled={!canEdit || saving}
                            />
                        {/if}
                    </div>

                    <!-- Dokumentasi Kegiatan Multi-Foto (selaras Luar Kota) -->
                    <div class="space-y-4 pt-4 border-t border-slate-100">
                        <div class="flex justify-between items-center border-b border-slate-100 pb-3">
                            <Label class="text-lg font-bold text-slate-800">Dokumentasi Kegiatan</Label>
                            <span class="text-xs text-slate-400">Maks. 6 Foto (JPG/PNG), Maks. 10 MB</span>
                        </div>

                        {#if canEdit}
                            <label
                                class="flex flex-col items-center justify-center w-full h-32 border-2 border-dashed rounded-xl cursor-pointer transition-colors group relative {isDragging
                                    ? 'border-blue-500 bg-blue-50'
                                    : 'border-slate-300 bg-slate-50 hover:bg-slate-100 hover:border-blue-400'}"
                                on:dragover={handleDragOver}
                                on:dragleave={handleDragLeave}
                                on:drop={handleDrop}
                            >
                                <div class="flex flex-col items-center justify-center pt-5 pb-6 pointer-events-none">
                                    <Upload size={26} class="mb-2 text-slate-400 group-hover:text-blue-500 transition-colors" />
                                    <p class="mb-1 text-sm text-slate-500">
                                        <span class="font-semibold text-blue-600">Klik untuk unggah</span> atau seret foto ke sini
                                    </p>
                                    <p class="text-xs text-slate-400">PNG, JPG (Maks. 10 MB)</p>
                                </div>
                                <input type="file" multiple accept="image/*" class="hidden" on:change={handleDocsFileChange} disabled={saving} />
                            </label>
                        {/if}

                        {#if activeDocFiles.length > 0}
                            <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-4 mt-4">
                                {#each activeDocFiles as file, i}
                                    <div class="group relative aspect-square bg-slate-100 rounded-lg overflow-hidden border border-slate-200 shadow-xs">
                                        <img
                                            decoding="async"
                                            src={file.thumbnailUrl || file.blobUrl || buildFilePreviewUrl(file)}
                                            alt={file.name}
                                            class="object-cover w-full h-full"
                                        />
                                        <div class="absolute top-2 right-2 flex flex-col gap-1.5 z-10">
                                            <button
                                                type="button"
                                                class="bg-white/95 text-slate-700 p-1.5 rounded-full hover:bg-white hover:text-blue-600 shadow-xs transition-colors"
                                                on:click={() => openPreview(file)}
                                                title="Lihat"
                                            >
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                                                </svg>
                                            </button>
                                            {#if canEdit}
                                                <button
                                                    type="button"
                                                    class="bg-white/95 text-slate-700 p-1.5 rounded-full hover:bg-red-500 hover:text-white shadow-xs transition-colors"
                                                    on:click={() => removeDocFile(i)}
                                                    title="Hapus"
                                                >
                                                    <X size={14} />
                                                </button>
                                            {/if}
                                        </div>
                                        {#if file.timestamp}
                                            <div class="absolute bottom-2 right-2 bg-black/75 text-white text-[9px] px-1.5 py-0.5 rounded pointer-events-none">
                                                {new Date(file.timestamp).toLocaleDateString()}
                                            </div>
                                        {/if}
                                    </div>
                                {/each}
                            </div>
                        {/if}

                        <!-- Lampiran Berkas Utama (kompatibel berkas pengajuan tunggal) -->
                        {#if detail.documentFilename || detail.documentOriginalName}
                            <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-slate-50 px-4 py-3 mt-3">
                                <div class="flex items-center gap-2.5 min-w-0">
                                    <FileText size={18} class="text-[#111827] shrink-0" />
                                    <div class="min-w-0">
                                        <p class="text-sm font-semibold text-slate-800 truncate">
                                            {detail.documentOriginalName || detail.documentFilename}
                                        </p>
                                        <p class="text-[11px] text-slate-500">Lampiran berkas utama tersimpan saat pengajuan</p>
                                    </div>
                                </div>
                                <div class="flex items-center gap-2">
                                    <button
                                        type="button"
                                        on:click={() =>
                                            openPreview({
                                                name: detail?.documentOriginalName || detail?.documentFilename || 'Lampiran',
                                                type:
                                                    detail?.documentMime ||
                                                    inferMimeFromUrlOrName(detail?.documentOriginalName || detail?.documentFilename),
                                                url:
                                                    detail?.documentUrl ||
                                                    `/uploads/dalkot/${detail?.documentFilename}`,
                                                path:
                                                    detail?.documentUrl ||
                                                    `/uploads/dalkot/${detail?.documentFilename}`
                                            })}
                                        class="inline-flex items-center gap-1.5 rounded-lg border border-blue-200 bg-white px-3 py-1.5 text-xs font-semibold text-[#111827] hover:bg-blue-50 cursor-pointer"
                                    >
                                        Pratinjau
                                    </button>
                                    <button
                                        type="button"
                                        on:click={handleDownloadDocument}
                                        class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 cursor-pointer"
                                    >
                                        <Download size={14} /> Unduh
                                    </button>
                                </div>
                            </div>
                        {/if}

                        {#if canEdit}
                            <div class="flex flex-wrap items-center gap-3 pt-1">
                                <label class="inline-flex items-center gap-1.5 text-xs font-semibold text-blue-700 hover:underline cursor-pointer">
                                    <Upload size={13} />
                                    {newDocument ? `Ganti lampiran: ${newDocument.name}` : 'Unggah / Ganti Lampiran PDF Utama (Opsional)'}
                                    <input
                                        type="file"
                                        accept=".pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png"
                                        class="hidden"
                                        on:change={handleDocumentChange}
                                        disabled={saving}
                                    />
                                </label>
                                {#if newDocument}
                                    <button
                                        type="button"
                                        class="text-xs font-semibold text-red-600 hover:underline cursor-pointer"
                                        on:click={() => (newDocument = null)}
                                    >
                                        Batal
                                    </button>
                                {/if}
                            </div>
                        {/if}
                    </div>
                </div>

                {#if canEdit}
                    <div class="bg-slate-50 border-t border-slate-100 p-4 sm:p-6 flex flex-col sm:flex-row justify-end gap-3">
                        <Button
                            variant="outline"
                            size="lg"
                            disabled={saving}
                            class="border-blue-200 text-blue-700 hover:bg-blue-50 px-6 w-full sm:w-auto"
                            on:click={saveDraftLaporan}
                        >
                            Simpan Draf
                        </Button>
                        <Button
                            size="lg"
                            disabled={saving}
                            class="bg-[#1F3FBF] hover:bg-[#173199] text-white px-7 w-full sm:w-auto"
                            on:click={submitLaporan}
                        >
                            {saving
                                ? 'Menyimpan...'
                                : hasSeparatePimpinan
                                    ? activeReportScope === 'pimpinan'
                                        ? 'Kirim Laporan Pimpinan'
                                        : 'Kirim Laporan Staf / Pendamping'
                                    : 'Kirim Laporan Kegiatan'}
                        </Button>
                    </div>
                {/if}
            </div>
        {:else}
            <!-- Tab Rincian Biaya Dalam Kota (Disamakan Formatnya dengan Dinas Luar Kota) -->
            <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden mt-6">
                <div class="p-4 sm:p-6 md:p-8 space-y-4">
                    {#if canManageDalkotAkun}
                        <div class="rounded-xl border border-slate-200 bg-slate-50/70 p-4 space-y-2.5">
                            <div class="flex flex-wrap items-center justify-between gap-2">
                                <div class="flex items-center gap-2">
                                    <Settings2 size={15} class="text-[#111827]" />
                                    <h4 class="text-xs sm:text-sm font-bold text-slate-800">
                                        Nama / Kode Akun Daftar Penerimaan Dalam Kota
                                    </h4>
                                </div>
                                <span class="rounded-full border border-blue-200 bg-blue-50 px-2.5 py-0.5 text-[10px] font-semibold text-[#111827]">
                                    Khusus Admin / Tim Keuangan
                                </span>
                            </div>
                            <form
                                class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2.5"
                                on:submit|preventDefault={saveDalkotAkunSetting}
                            >
                                <div class="relative flex-1">
                                    <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs font-bold text-slate-400">
                                        AKUN :
                                    </span>
                                    <input
                                        id="dalkotAkunRincianInput"
                                        type="text"
                                        bind:value={dalkotAkunInput}
                                        disabled={savingDalkotAkun}
                                        placeholder="Contoh: 026.2158.EBA.994.002.I.524113"
                                        class="w-full h-9 rounded-lg border border-slate-300 bg-white pl-16 pr-3 text-xs sm:text-sm font-mono text-slate-800 focus:border-[#1F3FBF] focus:outline-none disabled:opacity-60"
                                    />
                                </div>
                                <Button
                                    type="submit"
                                    disabled={savingDalkotAkun}
                                    class="h-9 bg-[#1F3FBF] hover:bg-[#173199] text-white text-xs px-4 shrink-0"
                                >
                                    {savingDalkotAkun ? 'Menyimpan...' : 'Simpan Akun'}
                                </Button>
                            </form>
                            <p class="text-[11px] text-slate-500">
                                Langsung ditampilkan pada bagian <strong>AKUN : ...</strong> saat mencetak Daftar Penerimaan Dalam Kota.
                            </p>
                        </div>
                    {/if}

                    {#if hasStakeholderWithoutPimpinan && canEdit}
                        <div class="rounded-xl border border-blue-200 bg-blue-50/70 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                            <div class="text-xs text-slate-700 space-y-0.5">
                                <p class="font-bold text-[#111827]">
                                    Perjalanan ini mendampingi {stakeholderPimpinanName}
                                </p>
                                <p>
                                    Belum ada form terpisah untuk Rincian Biaya &amp; Uang Representasi Pimpinan pada perjalanan ini.
                                </p>
                            </div>
                            <Button
                                type="button"
                                disabled={modifyingPimpinan}
                                on:click={attachPimpinanToDalkot}
                                class="bg-[#1F3FBF] hover:bg-[#173199] text-white text-xs px-4 py-2 shrink-0"
                            >
                                {modifyingPimpinan ? 'Menambahkan...' : '+ Tambahkan Rincian Biaya Pimpinan'}
                            </Button>
                        </div>
                    {/if}

                    {#if orderedOfficers.length > 0}
                        <div class="flex flex-wrap items-center justify-between gap-2 pb-1">
                            <p class="text-xs text-slate-500">
                                Format rincian biaya per pelaksana ({formatDalkotParticipantCount(detail.officers, detail.accompaniedOfficial)} • {detail.category})
                            </p>
                            {#if orderedOfficers.length > 1}
                                <div class="flex items-center gap-2">
                                    <button
                                        type="button"
                                        on:click={() => toggleAllOfficerCards(true)}
                                        class="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-semibold text-slate-600 hover:bg-slate-50 cursor-pointer"
                                    >
                                        Buka Semua
                                    </button>
                                    <button
                                        type="button"
                                        on:click={() => toggleAllOfficerCards(false)}
                                        class="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-semibold text-slate-600 hover:bg-slate-50 cursor-pointer"
                                    >
                                        Tutup Semua
                                    </button>
                                </div>
                            {/if}
                        </div>
                    {/if}

                    {#each orderedOfficers as officer, index (getOfficerKey(officer))}
                        {@const officerKey = getOfficerKey(officer)}
                        {@const isExpanded = Boolean(expandedOfficers[officerKey])}
                        {@const isOffEditable = canEditOfficer(officer)}
                        {@const isOffReadOnly = !isOffEditable}
                        {@const isOffSelf = isOfficerSelf(officer)}
                        {@const extraState = officerCostExtras[officerKey] || {
                            transportMode: 'Kendaraan Umum / Online',
                            transportFile: null,
                            hotelDays: 0,
                            hotelRate: 0,
                            hotelFile: null,
                            additionalCosts: []
                        }}
                        {@const hotelSum = getOfficerHotelTotal(officer, officerCostExtras)}
                        {@const additionalSum = getOfficerAdditionalTotal(officer, officerCostExtras)}
                        {@const officerSubtotal = officer.riilAmount + officer.spjAmount + officer.repRate + hotelSum + additionalSum}
                        {@const showPimpinanSectionHeader = hasSeparatePimpinan && index === 0 && officer.isPimpinan}
                        {@const showStaffSectionHeader = hasSeparatePimpinan && !officer.isPimpinan && index === pimpinanOfficers.length}

                        {#if showPimpinanSectionHeader}
                            <div class="flex flex-wrap items-center justify-between gap-2 pb-1">
                                <div class="flex items-center gap-2">
                                    <span class="h-5 w-1 rounded-full bg-[#1F3FBF]"></span>
                                    <h3 class="text-sm font-bold text-slate-900">
                                        Rincian Biaya Pimpinan ({pimpinanOfficers.length})
                                    </h3>
                                </div>
                                <div class="flex flex-wrap items-center gap-2">
                                    <span class="text-[11px] font-semibold text-[#111827] bg-blue-50 border border-blue-200 px-2.5 py-0.5 rounded-full">
                                        Terpisah dari Staf + Uang Representasi
                                    </span>
                                    {#if canEdit && staffOfficers.length > 0}
                                        <button
                                            type="button"
                                            disabled={modifyingPimpinan}
                                            on:click={() => (isDeletePimpinanOpen = true)}
                                            class="inline-flex items-center gap-1 rounded-lg border border-red-200 bg-red-50 px-2.5 py-1 text-[11px] font-semibold text-red-700 hover:bg-red-100 transition-colors cursor-pointer disabled:opacity-50"
                                        >
                                            Hapus Biaya Pimpinan
                                        </button>
                                    {/if}
                                </div>
                            </div>
                        {/if}

                        {#if showStaffSectionHeader}
                            <div class="flex flex-wrap items-center justify-between gap-2 pt-4 mt-2 border-t border-slate-200 pb-1">
                                <div class="flex items-center gap-2">
                                    <span class="h-5 w-1 rounded-full bg-slate-500"></span>
                                    <h3 class="text-sm font-bold text-slate-800">
                                        Rincian Biaya Staf / Pendamping ({staffOfficers.length})
                                    </h3>
                                </div>
                            </div>
                        {/if}

                        <div
                            id="dalkot-rincian-{officerKey}"
                            class="bg-white rounded-xl shadow-xs overflow-hidden border {isOffReadOnly
                                ? 'border-slate-200'
                                : officer.isPimpinan
                                    ? 'border-blue-300'
                                    : 'border-indigo-200'}"
                        >
                            <button
                                type="button"
                                class="w-full flex items-center justify-between p-4 transition-colors font-semibold text-left cursor-pointer {isExpanded
                                    ? 'rounded-t-xl'
                                    : 'rounded-xl'} {isOffReadOnly
                                    ? 'bg-slate-100 hover:bg-slate-200/80 text-slate-700'
                                    : officer.isPimpinan
                                        ? 'bg-[#1F3FBF] hover:bg-[#173199] text-white'
                                        : 'bg-[#1F3FBF] hover:bg-[#173199] text-white'}"
                                on:click={() => toggleOfficerCard(officerKey)}
                            >
                                <div class="flex items-center gap-2.5 min-w-0">
                                    <span class="text-sm truncate">{officer.name}</span>
                                    {#if officer.isPimpinan}
                                        <span class="inline-flex items-center rounded-md bg-white/20 px-2 py-0.5 text-[10px] font-bold text-white shrink-0">
                                            Pimpinan
                                        </span>
                                    {/if}
                                    {#if isOffSelf}
                                        <span class="inline-flex items-center rounded-md {isOffReadOnly ? 'bg-[#1F3FBF] text-white' : 'bg-white/20 text-white'} px-2 py-0.5 text-[10px] font-bold shrink-0">
                                            Akun Saya
                                        </span>
                                    {:else if isOffReadOnly}
                                        <span class="inline-flex items-center gap-1 rounded-md bg-white border border-slate-200 px-2 py-0.5 text-[10px] font-semibold text-slate-500 shrink-0">
                                            Hanya Lihat
                                        </span>
                                    {/if}
                                </div>
                                <div class="flex items-center gap-3 shrink-0">
                                    <span class="text-xs sm:text-sm font-mono font-bold tabular-nums">
                                        {formatRupiah(officerSubtotal)}
                                    </span>
                                    <svg
                                        xmlns="http://www.w3.org/2000/svg"
                                        class="h-5 w-5 shrink-0 transform transition-transform duration-200 {isExpanded ? 'rotate-180' : ''}"
                                        viewBox="0 0 20 20"
                                        fill="currentColor"
                                    >
                                        <path fill-rule="evenodd" d="M5.293 7.293a1 1 0 011.414 0L10 10.586l3.293-3.293a1 1 0 111.414 1.414l-4 4a1 1 0 01-1.414 0l-4-4a1 1 0 010-1.414z" clip-rule="evenodd" />
                                    </svg>
                                </div>
                            </button>

                            {#if isExpanded}
                                <div class="p-4 md:p-6 bg-slate-50/30 grid grid-cols-1 md:grid-cols-2 gap-4 md:gap-6 border-t border-slate-200">
                                    <!-- Bar Lokasi & Aksi Cetak Per Petugas -->
                                    <div class="col-span-1 md:col-span-2 flex flex-wrap items-center justify-between gap-3">
                                        <div class="space-y-1.5">
                                            <span class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block">
                                                Lokasi &amp; Pelaksana
                                            </span>
                                            <div class="flex flex-wrap items-center gap-2">
                                                <span class="px-3.5 py-1.5 rounded-lg text-xs sm:text-sm font-semibold bg-[#1F3FBF] text-white shadow-xs">
                                                    DKI Jakarta · {detail.location || '-'}
                                                </span>
                                                <span class="px-2.5 py-1 rounded-md text-xs font-semibold bg-white border border-slate-200 text-slate-700">
                                                    {detail.category}
                                                </span>
                                                <span class="text-xs text-slate-500 font-mono">
                                                    NIP. {officer.nip}{officer.position && officer.position !== '-' ? ` • ${officer.position}` : ''}
                                                </span>
                                            </div>
                                        </div>
                                        <div class="flex flex-wrap items-center gap-2">
                                            <button
                                                type="button"
                                                on:click={() => {
                                                    const live = getLiveDetailForPrint();
                                                    if (live) printRincianBiaya(live, [officerKey]);
                                                }}
                                                class="inline-flex items-center gap-1.5 rounded-lg border border-blue-200 bg-white px-3 py-1.5 text-xs font-semibold text-[#111827] hover:bg-blue-50 transition-colors cursor-pointer"
                                            >
                                                <ReceiptText size={13} />
                                                Cetak Rincian Biaya
                                            </button>
                                            <button
                                                type="button"
                                                on:click={() => {
                                                    const live = getLiveDetailForPrint();
                                                    if (live) printDpr(live, [officerKey]);
                                                }}
                                                class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 hover:text-emerald-700 transition-colors cursor-pointer"
                                            >
                                                <Printer size={13} />
                                                Cetak DPR
                                            </button>
                                        </div>
                                    </div>

                                    <!-- Uang Harian (SBM) -->
                                    <div class="p-3 md:p-4 bg-blue-50/50 rounded-xl border border-blue-100 space-y-2.5 md:space-y-3 w-full">
                                        <div class="flex flex-wrap justify-between items-center gap-2 border-b border-blue-200 pb-2 mb-2">
                                            <h4 class="text-xs md:text-sm font-semibold text-blue-800 flex items-center gap-1.5">
                                                Uang Harian (SBM)
                                            </h4>
                                            <span class="text-base md:text-lg font-bold text-blue-700 font-mono">
                                                {formatRupiah(officer.riilAmount)}
                                            </span>
                                        </div>
                                        <div class="bg-white p-3 rounded-lg border border-blue-100 shadow-xs space-y-2">
                                            {#if officer.riilAmount > 0}
                                                <div class="flex flex-wrap md:flex-nowrap items-center gap-2 md:gap-3 text-xs text-slate-600">
                                                    <div class="flex-none pr-2 border-r border-slate-100">
                                                        <span class="block text-[9px] text-slate-400 font-semibold mb-0.5">Durasi</span>
                                                        <span class="font-medium whitespace-nowrap">1 Hari</span>
                                                    </div>
                                                    <div class="flex-1 min-w-0">
                                                        <span class="block text-[9px] text-slate-400 font-semibold mb-0.5">Tarif SBM Dalam Kota</span>
                                                        <span class="font-medium font-mono">
                                                            {formatRupiah(officer.riilAmount)}
                                                            <span class="text-[9px] font-sans text-slate-400 font-normal">/ hari</span>
                                                        </span>
                                                    </div>
                                                </div>
                                            {:else}
                                                <p class="text-xs text-slate-400 italic">Tidak termasuk komponen Uang Harian pada kategori {detail.category}.</p>
                                            {/if}
                                        </div>
                                    </div>

                                    <!-- Transport Dalam Kota (SPJ) + Moda & Bukti Transport -->
                                    <div class="p-3 md:p-4 bg-white rounded-xl border border-slate-200 shadow-xs space-y-2.5 md:space-y-3 w-full">
                                        <div class="flex flex-wrap justify-between items-center gap-2 border-b border-slate-100 pb-2 mb-2">
                                            <h4 class="text-xs md:text-sm font-semibold text-slate-800 flex items-center gap-1.5">
                                                Transport Dalam Kota (SPJ)
                                            </h4>
                                            <span class="text-base md:text-lg font-bold text-slate-900 font-mono">
                                                {formatRupiah(officer.spjAmount)}
                                            </span>
                                        </div>
                                        <div class="bg-slate-50/70 p-3 rounded-lg border border-slate-100 space-y-3">
                                            {#if officer.spjAmount > 0}
                                                <div class="flex flex-wrap md:flex-nowrap items-center gap-2 md:gap-3 text-xs text-slate-600">
                                                    <div class="flex-1 min-w-0 pr-2 border-r border-slate-200">
                                                        <span class="block text-[9px] text-slate-400 font-semibold mb-0.5">Jenis Pengeluaran</span>
                                                        <span class="font-medium block truncate">Transport Dalam Kota (DPR)</span>
                                                    </div>
                                                    <div class="flex-none">
                                                        <span class="block text-[9px] text-slate-400 font-semibold mb-0.5">Tarif SBM</span>
                                                        <span class="font-medium font-mono whitespace-nowrap">{formatRupiah(officer.spjAmount)}</span>
                                                    </div>
                                                </div>
                                            {:else}
                                                <p class="text-xs text-slate-400 italic">Tidak termasuk komponen Transport pada kategori {detail.category}.</p>
                                            {/if}

                                            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5 pt-2 border-t border-slate-200/70">
                                                <div>
                                                    <span class="block text-[10px] font-semibold text-slate-500 mb-1">Moda Transportasi</span>
                                                    <select
                                                        value={extraState.transportMode || 'Kendaraan Umum / Online'}
                                                        disabled={isOffReadOnly}
                                                        on:change={(e) => setOfficerTransportMode(officerKey, e.currentTarget.value)}
                                                        class="w-full h-8 rounded-md border border-slate-200 bg-white px-2 text-xs text-slate-700 focus:border-blue-400 focus:outline-none disabled:opacity-60"
                                                    >
                                                        <option value="Kendaraan Umum / Online">Kendaraan Umum / Online</option>
                                                        <option value="Kendaraan Dinas">Kendaraan Dinas</option>
                                                        <option value="Kendaraan Pribadi">Kendaraan Pribadi</option>
                                                    </select>
                                                </div>
                                                <div>
                                                    <span class="block text-[10px] font-semibold text-slate-500 mb-1">Bukti Transport (Opsional)</span>
                                                    {#if extraState.transportFile}
                                                        <div class="flex items-center justify-between gap-1.5 h-8 px-2 rounded-md border border-emerald-200 bg-emerald-50/40 text-xs">
                                                            <span class="truncate text-slate-700 font-medium">{extraState.transportFile.name}</span>
                                                            <div class="flex items-center gap-1 shrink-0">
                                                                <button
                                                                    type="button"
                                                                    class="text-blue-600 hover:underline text-[11px] font-semibold"
                                                                    on:click={() => openPreview(extraState.transportFile)}
                                                                >
                                                                    Lihat
                                                                </button>
                                                                {#if !isOffReadOnly}
                                                                    <button
                                                                        type="button"
                                                                        class="text-red-500 hover:text-red-700 p-0.5"
                                                                        on:click={() => removeOfficerTransportFile(officer)}
                                                                        title="Hapus bukti transport"
                                                                    >
                                                                        <X size={12} />
                                                                    </button>
                                                                {/if}
                                                            </div>
                                                        </div>
                                                    {:else if !isOffReadOnly}
                                                        <label class="flex items-center justify-center gap-1.5 h-8 px-2 rounded-md border border-dashed border-slate-300 bg-white cursor-pointer hover:border-blue-400 text-[11px] font-semibold text-slate-600 hover:text-blue-700">
                                                            <Upload size={12} />
                                                            Unggah Bukti
                                                            <input
                                                                type="file"
                                                                accept="image/*,application/pdf"
                                                                class="hidden"
                                                                on:change={(e) => handleOfficerTransportFileSelect(officer, e)}
                                                            />
                                                        </label>
                                                    {:else}
                                                        <div class="flex items-center h-8 px-2 rounded-md border border-slate-200 bg-slate-50 text-[11px] text-slate-400">
                                                            Tidak ada bukti
                                                        </div>
                                                    {/if}
                                                </div>
                                            </div>
                                        </div>
                                    </div>

                                    <!-- Penginapan (Hotel) — format disamakan dengan Rincian Biaya Luar Kota -->
                                    <div class="col-span-1 md:col-span-2 p-3 md:p-4 bg-white rounded-xl border border-slate-200 shadow-sm space-y-3 w-full">
                                        <div class="flex flex-wrap justify-between items-center gap-2 mb-1">
                                            <h4 class="text-xs md:text-sm font-semibold text-slate-700 flex items-center gap-1.5 md:gap-2">
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 md:h-4 md:w-4 text-blue-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
                                                </svg>
                                                Penginapan (Hotel)
                                            </h4>
                                            <div class="flex items-center gap-2">
                                                <span class="font-mono text-xs md:text-sm font-bold text-slate-800">
                                                    {formatRupiah(hotelSum)}
                                                </span>
                                                {#if !isOffReadOnly}
                                                    <button
                                                        type="button"
                                                        class="text-[10px] md:text-xs font-bold text-[#111827] bg-indigo-50 hover:bg-indigo-100 hover:text-[#111827] px-2 py-1 rounded-md border border-indigo-200 transition-colors flex items-center gap-1 cursor-pointer"
                                                        on:click={() => openSplitHotelModal(officerKey)}
                                                    >
                                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
                                                        </svg>
                                                        Bagi Biaya
                                                    </button>
                                                {/if}
                                            </div>
                                        </div>

                                        <div class="grid grid-cols-3 gap-3 md:gap-4 w-full">
                                            <div class="space-y-1.5 col-span-1">
                                                <Label class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider">
                                                    Malam
                                                </Label>
                                                <Input
                                                    type="number"
                                                    disabled={isOffReadOnly}
                                                    value={String(extraState.hotelDays || 0)}
                                                    on:input={(e) => setOfficerHotelDays(officerKey, Object(e.target).value || '')}
                                                    class="h-9 md:h-10 text-sm bg-slate-50 border-slate-200 px-2"
                                                />
                                            </div>
                                            <div class="space-y-1.5 col-span-2">
                                                <Label class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider">
                                                    Rate per Malam
                                                </Label>
                                                <div class="relative">
                                                    <span class="absolute left-2.5 top-2 md:top-2.5 text-slate-400 text-xs md:text-sm">Rp</span>
                                                    <Input
                                                        type="text"
                                                        disabled={isOffReadOnly}
                                                        value={formatInputNumber(extraState.hotelRate)}
                                                        on:input={(e) => setOfficerHotelRate(officerKey, Object(e.target).value || '')}
                                                        class="pl-8 md:pl-9 h-9 md:h-10 text-sm bg-slate-50 border-slate-200"
                                                    />
                                                </div>
                                            </div>
                                        </div>

                                        {#if !extraState.hotelFile && !isOffReadOnly}
                                            <label class="flex flex-col items-center justify-center w-full h-16 border border-dashed border-slate-300 rounded-lg cursor-pointer bg-slate-50 hover:bg-slate-100 hover:border-blue-400 transition-colors group">
                                                <div class="flex flex-col items-center justify-center pt-2 pb-2 pointer-events-none">
                                                    <svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4 mb-1 text-slate-400 group-hover:text-blue-500 transition-colors" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
                                                    </svg>
                                                    <p class="text-[9px] text-slate-500 text-center px-2">
                                                        <span class="font-semibold text-blue-600">Klik untuk unggah kwitansi hotel</span> atau seret file
                                                    </p>
                                                </div>
                                                <input
                                                    type="file"
                                                    accept="image/*,application/pdf"
                                                    class="hidden"
                                                    on:change={(e) => handleOfficerHotelFileSelect(officer, e)}
                                                />
                                            </label>
                                        {/if}

                                        {#if extraState.hotelFile}
                                            <div class="flex items-center justify-between p-2 mt-2 bg-slate-50 border border-slate-200 rounded-md w-full">
                                                <span class="text-[10px] md:text-xs text-slate-700 truncate mr-2 flex-1">
                                                    {extraState.hotelFile.name}
                                                </span>
                                                <div class="flex gap-2 shrink-0 text-[10px]">
                                                    <button
                                                        type="button"
                                                        class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-blue-50 hover:bg-blue-100 text-blue-700 font-medium rounded-md border border-blue-200 transition-colors cursor-pointer"
                                                        on:click={() => openPreview(extraState.hotelFile)}
                                                    >
                                                        Lihat
                                                    </button>
                                                    {#if !isOffReadOnly}
                                                        <button
                                                            type="button"
                                                            class="inline-flex items-center justify-center px-2 py-1 md:px-2.5 md:py-1 bg-red-50 hover:bg-red-100 text-red-600 font-medium rounded-md border border-red-200 transition-colors cursor-pointer"
                                                            on:click={() => removeOfficerHotelFile(officer)}
                                                        >
                                                            Hapus
                                                        </button>
                                                    {/if}
                                                </div>
                                            </div>
                                        {/if}

                                        <!-- Extend Penginapan Items -->
                                        {#if extraState.hotelExtends && extraState.hotelExtends.length > 0}
                                            {#each extraState.hotelExtends as ext, extIdx}
                                                <div class="col-span-1 md:col-span-2 mt-4 relative pt-4 border-t border-slate-200 w-full">
                                                    <div class="flex justify-between items-center mb-3 min-h-[32px] pr-8 relative">
                                                        {#if !isOffReadOnly}
                                                            <button
                                                                type="button"
                                                                class="absolute -top-1 -right-1 bg-red-100 text-red-600 rounded-full p-1 border border-red-200 hover:bg-red-200 transition-colors shadow-sm z-10 cursor-pointer"
                                                                on:click={() => removeOfficerHotelExtend(officerKey, extIdx)}
                                                                title="Hapus extend penginapan"
                                                            >
                                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" viewBox="0 0 20 20" fill="currentColor">
                                                                    <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
                                                                </svg>
                                                            </button>
                                                        {/if}
                                                        <h4 class="text-[10px] md:text-xs font-bold uppercase text-blue-600 tracking-wider flex items-center gap-1.5 md:gap-2">
                                                            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 md:h-4 md:w-4 text-blue-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
                                                            </svg>
                                                            Extend Penginapan
                                                        </h4>
                                                        <div class="flex items-center gap-2">
                                                            {#if !isOffReadOnly}
                                                                <button
                                                                    type="button"
                                                                    class="text-[10px] md:text-xs font-bold text-[#111827] bg-indigo-50 hover:bg-indigo-100 hover:text-[#111827] px-2 py-1 rounded-md border border-indigo-200 transition-colors flex items-center gap-1 cursor-pointer"
                                                                    on:click={() => openSplitHotelModal(officerKey, true, extIdx)}
                                                                >
                                                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
                                                                    </svg>
                                                                    Bagi Biaya
                                                                </button>
                                                            {/if}
                                                            {#if !ext.file && !isOffReadOnly}
                                                                <label class="cursor-pointer inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-blue-50 text-blue-700 border border-blue-200 text-[10px] font-bold hover:bg-blue-100 transition-colors shadow-sm">
                                                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
                                                                    </svg>
                                                                    Kwitansi
                                                                    <input
                                                                        type="file"
                                                                        accept="image/*,application/pdf"
                                                                        class="hidden"
                                                                        on:change={(e) => handleOfficerHotelExtendFileSelect(officer, extIdx, e)}
                                                                    />
                                                                </label>
                                                            {/if}
                                                        </div>
                                                    </div>

                                                    <div class="space-y-2 p-3 border border-slate-100 bg-slate-50 rounded-lg">
                                                        <div class="grid grid-cols-3 gap-3 md:gap-4 w-full">
                                                            <div class="space-y-1.5 col-span-1">
                                                                <Label class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block">
                                                                    Malam
                                                                </Label>
                                                                <Input
                                                                    type="number"
                                                                    disabled={isOffReadOnly}
                                                                    value={String(ext.hotelDays || 0)}
                                                                    on:input={(e) => updateOfficerHotelExtend(officerKey, extIdx, 'hotelDays', Object(e.target).value || '')}
                                                                    class="h-9 md:h-10 text-sm bg-white border-slate-200 px-2"
                                                                />
                                                            </div>
                                                            <div class="space-y-1.5 col-span-2">
                                                                <Label class="text-[10px] md:text-xs font-semibold uppercase text-slate-500 tracking-wider block">
                                                                    Rate per Malam
                                                                </Label>
                                                                <div class="relative">
                                                                    <span class="absolute left-2.5 top-2 md:top-2.5 text-slate-400 text-xs md:text-sm">Rp</span>
                                                                    <Input
                                                                        type="text"
                                                                        disabled={isOffReadOnly}
                                                                        value={formatInputNumber(ext.hotelRate)}
                                                                        on:input={(e) => updateOfficerHotelExtend(officerKey, extIdx, 'hotelRate', Object(e.target).value || '')}
                                                                        class="pl-8 md:pl-9 h-9 md:h-10 text-sm bg-white border-slate-200 focus:bg-white"
                                                                    />
                                                                </div>
                                                            </div>
                                                        </div>

                                                        {#if ext.file}
                                                            <div class="mt-3">
                                                                <div class="flex items-center justify-between p-2 bg-white border border-slate-200 rounded-md shadow-sm">
                                                                    <div class="flex items-center gap-2 min-w-0 flex-1">
                                                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-blue-500 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                                                                        </svg>
                                                                        <span class="text-[10px] md:text-xs text-slate-700 truncate">
                                                                            {ext.file.name}
                                                                        </span>
                                                                    </div>
                                                                    <div class="flex gap-1.5 shrink-0 ml-2">
                                                                        <button
                                                                            type="button"
                                                                            class="inline-flex items-center justify-center px-2 py-1 text-[10px] font-bold bg-blue-50 hover:bg-blue-100 text-blue-700 rounded border border-blue-200 transition-colors cursor-pointer"
                                                                            on:click={() => openPreview(ext.file)}
                                                                        >
                                                                            Lihat
                                                                        </button>
                                                                        {#if !isOffReadOnly}
                                                                            <button
                                                                                type="button"
                                                                                class="inline-flex items-center justify-center px-2 py-1 text-[10px] font-bold bg-red-50 hover:bg-red-100 text-red-600 rounded border border-red-200 transition-colors cursor-pointer"
                                                                                on:click={() => removeOfficerHotelExtendFile(officer, extIdx)}
                                                                            >
                                                                                Hapus
                                                                            </button>
                                                                        {/if}
                                                                    </div>
                                                                </div>
                                                            </div>
                                                        {/if}
                                                    </div>
                                                </div>
                                            {/each}
                                        {/if}

                                        {#if !isOffReadOnly}
                                            <button
                                                type="button"
                                                class="mt-3 w-full flex items-center justify-center gap-1.5 px-3 py-2 rounded-md bg-blue-50 text-blue-700 border border-blue-200 text-xs font-bold hover:bg-blue-100 transition-colors shadow-sm cursor-pointer"
                                                on:click={() => addOfficerHotelExtend(officerKey)}
                                            >
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                                                    <path fill-rule="evenodd" d="M10 3a1 1 0 011 1v5h5a1 1 0 110 2h-5v5a1 1 0 11-2 0v-5H4a1 1 0 110-2h5V4a1 1 0 011-1z" clip-rule="evenodd" />
                                                </svg>
                                                Extend Penginapan
                                            </button>
                                        {/if}
                                    </div>

                                    <!-- Biaya Tambahan / Pengeluaran Riil per Pelaksana -->
                                    <div class="col-span-1 md:col-span-2 p-3 md:p-4 bg-white rounded-xl border border-slate-200 shadow-xs space-y-3">
                                        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-2">
                                            <div>
                                                <h4 class="text-xs md:text-sm font-semibold text-slate-800">
                                                    Biaya Tambahan / Pengeluaran Riil (At Cost)
                                                </h4>
                                                <p class="text-[11px] text-slate-500">
                                                    Tambahkan komponen pengeluaran riil (mis. Tol, Parkir, atau Tiket Kereta/Kapal Kepulauan Seribu) bila ada.
                                                </p>
                                            </div>
                                            <div class="flex items-center gap-2">
                                                <span class="font-mono text-sm font-bold text-slate-800">
                                                    {formatRupiah(additionalSum)}
                                                </span>
                                                {#if !isOffReadOnly}
                                                    <button
                                                        type="button"
                                                        on:click={() => addOfficerAdditionalCost(officerKey)}
                                                        class="inline-flex items-center gap-1 rounded-lg border border-blue-200 bg-blue-50 px-2.5 py-1 text-xs font-semibold text-[#111827] hover:bg-blue-100 cursor-pointer"
                                                    >
                                                        + Tambah Biaya
                                                    </button>
                                                {/if}
                                            </div>
                                        </div>

                                        {#if (extraState.additionalCosts || []).length === 0}
                                            <p class="text-xs text-slate-400 italic">Belum ada biaya tambahan untuk pelaksana ini.</p>
                                        {:else}
                                            <div class="space-y-2.5">
                                                {#each extraState.additionalCosts || [] as item, itemIdx}
                                                    <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-center rounded-lg border border-slate-200 bg-slate-50/50 p-2.5">
                                                        <div class="sm:col-span-5">
                                                            <input
                                                                type="text"
                                                                placeholder="Nama pengeluaran (cth: Tol / Parkir)"
                                                                value={item.name}
                                                                disabled={isOffReadOnly}
                                                                on:input={(e) => updateOfficerAdditionalName(officerKey, itemIdx, e.currentTarget.value)}
                                                                class="w-full h-8 rounded-md border border-slate-200 bg-white px-2.5 text-xs text-slate-800 focus:border-blue-400 focus:outline-none disabled:opacity-60"
                                                            />
                                                        </div>
                                                        <div class="sm:col-span-3">
                                                            <div class="relative">
                                                                <span class="absolute left-2.5 top-1/2 -translate-y-1/2 text-[11px] text-slate-400 font-semibold">Rp</span>
                                                                <input
                                                                    type="text"
                                                                    inputmode="numeric"
                                                                    placeholder="0"
                                                                    value={formatInputNumber(item.amount)}
                                                                    disabled={isOffReadOnly}
                                                                    on:input={(e) => updateOfficerAdditionalAmount(officerKey, itemIdx, e.currentTarget.value)}
                                                                    class="w-full h-8 rounded-md border border-slate-200 bg-white pl-7 pr-2.5 text-xs font-mono text-right text-slate-800 focus:border-blue-400 focus:outline-none disabled:opacity-60"
                                                                />
                                                            </div>
                                                        </div>
                                                        <div class="sm:col-span-3">
                                                            {#if item.file}
                                                                <div class="flex items-center justify-between gap-1 h-8 px-2 rounded-md border border-emerald-200 bg-emerald-50/40 text-xs">
                                                                    <span class="truncate text-slate-700 font-medium">{item.file.name}</span>
                                                                    <div class="flex items-center gap-1 shrink-0">
                                                                        <button
                                                                            type="button"
                                                                            class="text-blue-600 hover:underline text-[11px] font-semibold"
                                                                            on:click={() => openPreview(item.file)}
                                                                        >
                                                                            Lihat
                                                                        </button>
                                                                        {#if !isOffReadOnly}
                                                                            <button
                                                                                type="button"
                                                                                class="text-red-500 hover:text-red-700"
                                                                                on:click={() => removeOfficerAdditionalFile(officer, itemIdx)}
                                                                                title="Hapus bukti"
                                                                            >
                                                                                <X size={12} />
                                                                            </button>
                                                                        {/if}
                                                                    </div>
                                                                </div>
                                                            {:else if !isOffReadOnly}
                                                                <label class="flex items-center justify-center gap-1 h-8 px-2 rounded-md border border-dashed border-slate-300 bg-white cursor-pointer hover:border-blue-400 text-[11px] font-semibold text-slate-600">
                                                                    <Upload size={11} /> Bukti
                                                                    <input
                                                                        type="file"
                                                                        accept="image/*,application/pdf"
                                                                        class="hidden"
                                                                        on:change={(e) => handleAdditionalFileSelect(officer, itemIdx, e)}
                                                                    />
                                                                </label>
                                                            {:else}
                                                                <span class="text-[11px] text-slate-400">-</span>
                                                            {/if}
                                                        </div>
                                                        <div class="sm:col-span-1 flex justify-end">
                                                            {#if !isOffReadOnly}
                                                                <button
                                                                    type="button"
                                                                    on:click={() => removeOfficerAdditionalCost(officerKey, itemIdx)}
                                                                    class="p-1.5 text-red-500 hover:bg-red-50 rounded-md"
                                                                    title="Hapus baris biaya"
                                                                >
                                                                    <X size={14} />
                                                                </button>
                                                            {/if}
                                                        </div>
                                                    </div>
                                                {/each}
                                            </div>
                                        {/if}
                                    </div>

                                    <!-- Uang Representasi Otomatis (Khusus Pimpinan / Eselon I & II — SBM 28.2) -->
                                    {#if officer.repRate > 0}
                                        <div class="col-span-1 md:col-span-2 p-3 md:p-4 bg-blue-50/50 rounded-xl border border-blue-100 space-y-2.5 w-full">
                                            <div class="flex flex-wrap justify-between items-center gap-2 border-b border-blue-200 pb-2">
                                                <h4 class="text-xs md:text-sm font-semibold text-blue-800">
                                                    Uang Representasi Pimpinan (SBM 28.2 — &gt; 8 Jam)
                                                </h4>
                                                <span class="text-base md:text-lg font-bold text-blue-700 font-mono">
                                                    {formatRupiah(officer.repRate)}
                                                </span>
                                            </div>
                                            <div class="bg-white p-3 rounded-lg border border-blue-100 shadow-xs">
                                                <div class="flex flex-wrap sm:flex-nowrap items-center gap-3 text-xs text-slate-600">
                                                    <div class="flex-1 min-w-0 pr-3 sm:border-r border-slate-100">
                                                        <span class="block text-[9px] text-slate-400 font-semibold mb-0.5">Kategori Pejabat (Otomatis)</span>
                                                        <span class="font-semibold text-slate-800 block truncate">{officer.repLabel}</span>
                                                    </div>
                                                    <div class="flex-none pr-3 sm:border-r border-slate-100">
                                                        <span class="block text-[9px] text-slate-400 font-semibold mb-0.5">Durasi</span>
                                                        <span class="font-medium whitespace-nowrap">1 Hari</span>
                                                    </div>
                                                    <div class="flex-none">
                                                        <span class="block text-[9px] text-slate-400 font-semibold mb-0.5">Tarif SBM</span>
                                                        <span class="font-medium font-mono whitespace-nowrap">
                                                            {formatRupiah(officer.repRate)}
                                                            <span class="text-[9px] font-sans text-slate-400 font-normal">/ hari</span>
                                                        </span>
                                                    </div>
                                                </div>
                                            </div>
                                        </div>
                                    {/if}

                                    <!-- Total Biaya Perjalanan Dinas Per Pelaksana -->
                                    <div class="col-span-1 md:col-span-2 pt-2 border-t border-slate-200">
                                        <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-2 bg-blue-50/80 p-4 rounded-xl border border-blue-100 shadow-xs">
                                            <div>
                                                <h4 class="text-sm font-bold text-slate-800">Total Biaya Perjalanan Dinas</h4>
                                                <p class="text-[10px] text-slate-500 font-medium">
                                                    Akumulasi seluruh komponen biaya {officer.name}
                                                </p>
                                            </div>
                                            <div class="mt-2 sm:mt-0 text-left sm:text-right w-full sm:w-auto">
                                                <span class="block text-2xl md:text-3xl font-semibold text-blue-700 tracking-tight font-mono">
                                                    {formatRupiah(officerSubtotal)}
                                                </span>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            {/if}
                        </div>
                    {/each}

                    <div class="rounded-xl bg-[#1F3FBF] p-4 sm:p-5 text-white flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                        <div>
                            <span class="block text-[10px] font-bold text-blue-200 uppercase tracking-wider">
                                Total Keseluruhan Biaya Dalam Kota
                            </span>
                            <span class="text-xs text-blue-100">
                                {formatDalkotParticipantCount(detail.officers, detail.accompaniedOfficial)} • {detail.category}
                                {#if totalPimpinanRep > 0}
                                    • termasuk Representasi {formatRupiah(totalPimpinanRep)}
                                {/if}
                            </span>
                        </div>
                        <div class="flex flex-wrap items-center gap-3">
                            <span class="font-mono text-2xl font-bold tabular-nums">{formatRupiah(grandTotalAll)}</span>
                            <button
                                type="button"
                                on:click={() => {
                                    const live = getLiveDetailForPrint();
                                    if (live) printRincianBiaya(live);
                                }}
                                class="inline-flex items-center gap-1.5 rounded-lg bg-white/15 hover:bg-white/25 px-3 py-1.5 text-xs font-semibold text-white border border-white/20 transition-colors cursor-pointer"
                            >
                                <ReceiptText size={13} />
                                Cetak Semua Rincian
                            </button>
                        </div>
                    </div>

                    {#if orderedOfficers.some((o) => canEditOfficer(o))}
                        <div class="bg-slate-50 border-t border-slate-100 p-4 sm:p-6 -mx-4 sm:-mx-6 md:-mx-8 -mb-4 sm:-mb-6 md:-mb-8 flex flex-col sm:flex-row justify-end gap-3 rounded-b-xl mt-6">
                            <Button
                                variant="outline"
                                size="lg"
                                disabled={saving}
                                class="border-blue-200 text-blue-700 hover:bg-blue-50 px-6 w-full sm:w-auto"
                                on:click={() => saveRincian(true)}
                            >
                                Simpan Draf Rincian
                            </Button>
                            <Button
                                size="lg"
                                disabled={saving}
                                class="bg-[#1F3FBF] hover:bg-[#173199] text-white px-7 w-full sm:w-auto"
                                on:click={() => saveRincian(false)}
                            >
                                {saving ? 'Menyimpan...' : 'Simpan Rincian Biaya'}
                            </Button>
                        </div>
                    {/if}
                </div>
            </div>
        {/if}
    {/if}
</div>

<ConfirmationModal
    bind:open={isDeletePimpinanOpen}
    title="Hapus Biaya & Laporan Pimpinan?"
    description="Data biaya, uang representasi, dan laporan milik {pimpinanOfficers[0]?.name || 'Pimpinan'} pada perjalanan Dalam Kota ini akan dihapus. Data staf/pendamping tetap aman."
    confirmText={modifyingPimpinan ? 'Menghapus...' : 'Ya, Hapus Biaya Pimpinan'}
    cancelText="Batal"
    variant="danger"
    onConfirm={confirmDeletePimpinanDalkot}
/>

<!-- Split Hotel Modal (Bagi Biaya Kamar — disamakan dengan Luar Kota) -->
<Dialog
    open={showSplitHotelModal}
    on:close={() => (showSplitHotelModal = false)}
    class="w-[90vw] max-w-lg p-0 overflow-hidden rounded-2xl shadow-[0_8px_24px_rgba(28,25,23,0.10)] border-0"
>
    <div class="flex flex-col bg-white">
        <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50">
            <h3 class="text-lg font-bold text-slate-800 flex items-center gap-2">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-[#111827]" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
                </svg>
                Bagi Biaya Kamar
            </h3>
            <p class="text-xs text-slate-500 mt-1">
                Kalkulator otomatis untuk membagi biaya penginapan secara merata.
            </p>
        </div>

        <div class="p-6 space-y-6">
            <div class="grid grid-cols-3 gap-4">
                <div class="col-span-1 space-y-1.5">
                    <Label class="text-xs font-semibold uppercase text-slate-500 tracking-wider">
                        Durasi (Malam)
                    </Label>
                    <Input
                        type="number"
                        value={String(splitHotelData.days || 0)}
                        on:input={(e) => {
                            splitHotelData.days = Math.max(0, parseInt(Object(e.target).value || '0', 10) || 0);
                        }}
                        class="bg-slate-50 border-slate-200"
                        min="1"
                    />
                </div>
                <div class="col-span-2 space-y-1.5">
                    <Label class="text-xs font-semibold uppercase text-slate-500 tracking-wider">
                        Total Tagihan (Rp)
                    </Label>
                    <div class="relative">
                        <span class="absolute left-3 top-2.5 text-slate-400 text-sm">Rp</span>
                        <Input
                            type="text"
                            value={formatInputNumber(splitHotelData.totalBill)}
                            on:input={(e) => {
                                const target = Object(e.target);
                                const raw = (target.value || '').replace(/[^0-9]/g, '');
                                splitHotelData.totalBill = parseInt(raw, 10) || 0;
                            }}
                            class="pl-9 bg-white border-slate-200 font-semibold"
                        />
                    </div>
                </div>
            </div>

            <div class="space-y-3">
                <Label class="text-xs font-semibold uppercase text-slate-500 tracking-wider">
                    Bagikan Dengan ({splitHotelData.selectedOfficerKeys.length} orang dipilih)
                </Label>
                <div class="bg-slate-50 border border-slate-200 rounded-xl overflow-hidden max-h-48 overflow-y-auto custom-scrollbar">
                    {#each orderedOfficers as emp (getOfficerKey(emp))}
                        {@const empKey = getOfficerKey(emp)}
                        <label class="flex items-center gap-3 p-3 border-b border-slate-100 last:border-0 hover:bg-slate-100/50 cursor-pointer transition-colors">
                            <div class="relative flex items-start">
                                <div class="flex items-center h-5">
                                    <input
                                        type="checkbox"
                                        class="w-4 h-4 rounded border-slate-300 text-[#111827] focus:ring-indigo-600 cursor-pointer transition-colors"
                                        checked={splitHotelData.selectedOfficerKeys.includes(empKey)}
                                        on:change={() => toggleSplitOfficer(empKey)}
                                    />
                                </div>
                            </div>
                            <div class="flex-1 min-w-0">
                                <div class="text-sm font-semibold text-slate-800 truncate">
                                    {emp.name || 'Petugas'}
                                </div>
                                <div class="text-xs text-slate-500 truncate">{emp.nip || '-'}</div>
                            </div>
                        </label>
                    {/each}
                </div>
            </div>

            <div class="bg-indigo-50 border border-indigo-100 rounded-xl p-4 flex justify-between items-center">
                <div>
                    <div class="text-xs font-bold uppercase text-indigo-500 tracking-wider mb-0.5">
                        Total per Orang
                    </div>
                    <div class="text-sm text-slate-600 font-medium">
                        {splitHotelData.selectedOfficerKeys.length} Orang
                    </div>
                </div>
                <div class="text-right">
                    <div class="text-xl font-bold text-[#111827] font-mono">
                        {formatRupiah(
                            splitHotelData.selectedOfficerKeys.length > 0
                                ? Math.round(splitHotelData.totalBill / splitHotelData.selectedOfficerKeys.length)
                                : 0
                        )}
                    </div>
                </div>
            </div>
        </div>

        <div class="px-6 py-4 bg-slate-50 border-t border-slate-100 flex justify-end gap-3">
            <Button
                variant="outline"
                class="border-slate-200 text-slate-600 hover:bg-slate-100"
                on:click={() => (showSplitHotelModal = false)}
            >
                Batal
            </Button>
            <Button class="bg-[#1F3FBF] hover:bg-[#173199] text-white" on:click={applySplitHotel}>
                Terapkan Pembagian
            </Button>
        </div>
    </div>
</Dialog>

<!-- Document Preview Modal -->
<Dialog
    open={isPreviewOpen}
    hideCloseButton={true}
    on:close={() => (isPreviewOpen = false)}
    class="!w-[95vw] md:!w-[90vw] !max-w-6xl !h-[90vh] md:!h-[85vh] !p-0 overflow-hidden rounded-xl shadow-[0_8px_24px_rgba(28,25,23,0.10)] z-[60]"
>
    <div class="h-full flex flex-col">
        <div class="flex items-center justify-between px-4 md:px-6 py-3 md:py-4 border-b border-slate-100 bg-slate-50/50 flex-none">
            <div class="flex flex-col min-w-0 pr-4">
                <h3 class="text-base md:text-lg font-bold text-slate-800 tracking-tight truncate">
                    Pratinjau Dokumen
                </h3>
                {#if previewFile}
                    <p
                        class="text-[10px] md:text-xs text-slate-500 truncate max-w-[200px] sm:max-w-xs md:max-w-md"
                        title={getDisplayName(previewFile.name)}
                    >
                        {getDisplayName(previewFile.name)}
                    </p>
                {/if}
            </div>
            <button
                type="button"
                class="p-2 -mr-2 text-slate-400 hover:text-red-500 hover:bg-slate-100 rounded-full transition-colors shrink-0"
                on:click={() => (isPreviewOpen = false)}
                title="Tutup pratinjau"
            >
                <X size={20} />
            </button>
        </div>

        <div class="flex-1 overflow-hidden bg-slate-100 relative p-0">
            {#if previewFile}
                <DocumentViewer
                    url={buildFilePreviewUrl(previewFile)}
                    type={String(previewFile.type || '').startsWith('image/')
                        ? 'image'
                        : previewFile.type === 'application/pdf'
                            ? 'pdf'
                            : 'docx'}
                    filename={previewFile.name}
                />
            {/if}
        </div>
    </div>
</Dialog>
