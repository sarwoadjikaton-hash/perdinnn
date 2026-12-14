<script lang="ts">
    import { FileText, Layers, Plus, Split, Trash2, Upload, Users, X } from 'lucide-svelte';
    import type { SuratTugasEntry } from '$lib/shared/api/types';
    import { toast } from '$lib/shared/stores/toast';
    import { formatSuratTugasKemnaker } from '$lib/shared/utils/utils';
    import TravelDatePicker from '$lib/shared/ui/date-picker/TravelDatePicker.svelte';

    export let entries: SuratTugasEntry[] = [];
    export let officers: Array<{ id: string; name: string; role?: string; jabatan?: string }> = [];
    export let pimpinanOfficer: { id: string; name: string } | null = null;
    export let mode: 'luar_kota' | 'luar_negeri' | 'dalkot' = 'luar_kota';
    export let readonly = false;
    export let autoSplitPimpinan = true;

    let lastPimpinanId = '';
    let userMergedForPimpinanId = '';
    let seenOfficerIds = new Set<string>();

    function makeId(): string {
        return `st-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
    }

    function sameIds(a: string[], b: string[]): boolean {
        if (a.length !== b.length) return false;
        for (let i = 0; i < a.length; i++) {
            if (String(a[i]) !== String(b[i])) return false;
        }
        return true;
    }

    $: officerIdsSignature = officers.map((o) => String(o.id)).join(',');
    $: pimpinanIdStr = pimpinanOfficer ? String(pimpinanOfficer.id) : '';

    // Auto-split ST menjadi 2 (ST Pimpinan + ST Pendamping) saat Pimpinan dipilih,
    // dan gabung kembali otomatis jika Pimpinan diganti ke "Tanpa Pimpinan".
    $: if (!readonly && autoSplitPimpinan && pimpinanIdStr !== lastPimpinanId) {
        const prevPim = lastPimpinanId;
        lastPimpinanId = pimpinanIdStr;

        if (pimpinanIdStr) {
            userMergedForPimpinanId = '';
            if (entries.length === 1) {
                handleSplitPimpinanPendamping(true);
            } else if (entries.length > 1) {
                // Jika berganti Pimpinan saat sudah multi-ST, pastikan Pimpinan baru masuk ke ST Pimpinan
                const pimIdx = entries.findIndex((e) => e.roleScope === 'pimpinan');
                if (pimIdx !== -1) {
                    entries = entries.map((e, idx) => {
                        const withoutNew = e.employeeIds.filter((id) => String(id) !== pimpinanIdStr);
                        if (idx === pimIdx) {
                            return { ...e, employeeIds: [pimpinanIdStr, ...withoutNew.filter((id) => String(id) !== prevPim)] };
                        }
                        return { ...e, employeeIds: withoutNew };
                    });
                }
            }
        } else {
            userMergedForPimpinanId = '';
            if (
                entries.length === 2 &&
                entries[0]?.roleScope === 'pimpinan' &&
                entries[1]?.roleScope === 'pendamping'
            ) {
                collapseEntriesToSingle('Surat Tugas 1');
            }
        }
    } else if (pimpinanIdStr !== lastPimpinanId) {
        lastPimpinanId = pimpinanIdStr;
    }

    // Sinkronisasi daftar petugas secara non-destruktif:
    // - Mempertahankan pendamping yang secara manual dimasukkan ke ST Pimpinan
    // - Otomatis menempatkan petugas baru ke ST Pimpinan / ST Pendamping yang sesuai
    $: if (entries.length > 0 && officerIdsSignature !== undefined) {
        const allIds = officers.map((o) => String(o.id));
        const validSet = new Set(allIds);

        if (entries.length === 1) {
            const first = entries[0];
            if (first.roleScope !== 'all' || !sameIds(first.employeeIds, allIds)) {
                entries = [{ ...first, roleScope: 'all', employeeIds: allIds }];
            }
            seenOfficerIds = validSet;
        } else {
            let changed = false;
            const next = entries.map((entry) => {
                const pruned = entry.employeeIds.filter((id) => validSet.has(String(id)));
                if (!sameIds(entry.employeeIds, pruned)) {
                    changed = true;
                    return { ...entry, employeeIds: pruned };
                }
                return entry;
            });

            const assignedSet = new Set<string>();
            for (const entry of next) {
                for (const id of entry.employeeIds) {
                    assignedSet.add(String(id));
                }
            }

            const pimEntryIdx = next.findIndex((e) => e.roleScope === 'pimpinan');
            const pendampingEntryIdx = next.findIndex((e) => e.roleScope === 'pendamping');

            for (const oid of allIds) {
                if (assignedSet.has(oid)) continue;
                const isNewlyAdded = !seenOfficerIds.has(oid);
                const isActivePimpinan = Boolean(pimpinanIdStr && oid === pimpinanIdStr);

                if (isActivePimpinan && pimEntryIdx !== -1) {
                    next[pimEntryIdx] = {
                        ...next[pimEntryIdx],
                        employeeIds: [...next[pimEntryIdx].employeeIds, oid]
                    };
                    assignedSet.add(oid);
                    changed = true;
                } else if (isNewlyAdded && pendampingEntryIdx !== -1) {
                    next[pendampingEntryIdx] = {
                        ...next[pendampingEntryIdx],
                        employeeIds: [...next[pendampingEntryIdx].employeeIds, oid]
                    };
                    assignedSet.add(oid);
                    changed = true;
                }
            }

            seenOfficerIds = validSet;
            if (changed) {
                entries = next;
            }
        }
    }

    $: unassignedOfficers =
        entries.length > 1
            ? officers.filter(
                  (o) => !entries.some((e) => e.employeeIds.some((id) => String(id) === String(o.id)))
              )
            : [];

    function collapseEntriesToSingle(defaultLabel: string) {
        const pimEntry = entries.find((e) => e.roleScope === 'pimpinan');
        const pendEntry = entries.find((e) => e.roleScope === 'pendamping');
        const ordered = [pendEntry, pimEntry, ...entries].filter(Boolean) as SuratTugasEntry[];
        const firstWithFile = ordered.find((e) => e.file || e.documentUrl || e.documentOriginalName);
        const firstWithNum = ordered.find((e) => (e.number || '').trim());
        const firstWithDate = ordered.find((e) => (e.date || '').trim());
        const firstWithPurpose = ordered.find((e) => (e.purpose || '').trim());

        entries = [
            {
                id: entries[0]?.id || makeId(),
                label: defaultLabel,
                roleScope: 'all',
                number: firstWithNum?.number || '',
                date: firstWithDate?.date || '',
                purpose: firstWithPurpose?.purpose || '',
                employeeIds: officers.map((o) => String(o.id)),
                file: firstWithFile?.file || null,
                documentFilename: firstWithFile?.documentFilename,
                documentOriginalName: firstWithFile?.documentOriginalName,
                documentUrl: firstWithFile?.documentUrl
            }
        ];
    }

    function handleMergeAllToSingleSt() {
        if (readonly || entries.length <= 1) return;
        userMergedForPimpinanId = pimpinanIdStr;
        const label = pimpinanOfficer
            ? 'Surat Tugas Gabungan (Pimpinan & Pendamping)'
            : 'Surat Tugas 1';
        collapseEntriesToSingle(label);
        toast.info('Semua petugas digabung ke dalam 1 Surat Tugas.');
    }

    function handleSplitPimpinanPendamping(silent = false) {
        if ((readonly && !silent) || !pimpinanOfficer) return;
        userMergedForPimpinanId = '';
        const first = entries[0] || {
            id: makeId(),
            label: 'Surat Tugas 1',
            roleScope: 'all' as const,
            number: '',
            date: '',
            purpose: '',
            employeeIds: [],
            file: null
        };
        const pimId = String(pimpinanOfficer.id);
        const allIds = officers.map((o) => String(o.id));
        const nonPimIds = allIds.filter((id) => id !== pimId);
        const pimAssignedIds = allIds.includes(pimId) ? [pimId] : [pimId];

        const pimPurpose = '';
        const pendampingPurpose = first.purpose?.trim() || '';

        seenOfficerIds = new Set(allIds);
        entries = [
            {
                id: first.id || makeId(),
                label: 'Surat Tugas Pimpinan',
                roleScope: 'pimpinan',
                number: '',
                date: first.date || '',
                purpose: pimPurpose,
                employeeIds: pimAssignedIds,
                file: null
            },
            {
                id: makeId(),
                label: 'Surat Tugas Pendamping',
                roleScope: 'pendamping',
                number: first.number || '',
                date: first.date || '',
                purpose: pendampingPurpose,
                employeeIds: nonPimIds,
                file: first.file || null,
                documentFilename: first.documentFilename,
                documentOriginalName: first.documentOriginalName,
                documentUrl: first.documentUrl
            }
        ];
    }

    function addSuratTugas() {
        if (readonly) return;
        if (entries.length >= 10) {
            toast.warning('Maksimal 10 Surat Tugas dalam satu pengajuan.');
            return;
        }
        const nextNum = entries.length + 1;
        const normalizedExisting = entries.map((e) =>
            e.roleScope === 'all' ? { ...e, roleScope: 'custom' as const } : e
        );
        entries = [
            ...normalizedExisting,
            {
                id: makeId(),
                label: `Surat Tugas ${nextNum}`,
                roleScope: 'custom',
                number: '',
                date: '',
                purpose: '',
                employeeIds: [],
                file: null
            }
        ];
    }

    function removeSuratTugas(index: number) {
        if (readonly || entries.length <= 1) return;
        const next = entries.filter((_, i) => i !== index);
        if (next.length === 1) {
            if (pimpinanIdStr) {
                userMergedForPimpinanId = pimpinanIdStr;
            }
            next[0] = {
                ...next[0],
                roleScope: 'all',
                employeeIds: officers.map((o) => String(o.id))
            };
        }
        entries = next;
    }

    function toggleOfficerForEntry(entryIndex: number, officerId: string) {
        if (readonly) return;
        const oid = String(officerId);
        const currentlyAssignedHere = entries[entryIndex].employeeIds.some((id) => String(id) === oid);

        // Jika mode tepat 2 ST dan user klik untuk melepas non-pimpinan dari ST aktif, pindahkan langsung ke ST pasangannya
        if (currentlyAssignedHere && entries.length === 2) {
            const otherIdx = entryIndex === 0 ? 1 : 0;
            entries = entries.map((entry, idx) => {
                if (idx === entryIndex) {
                    return {
                        ...entry,
                        roleScope: entry.roleScope === 'all' ? 'custom' : entry.roleScope,
                        employeeIds: entry.employeeIds.filter((id) => String(id) !== oid)
                    };
                }
                if (idx === otherIdx) {
                    return {
                        ...entry,
                        roleScope: entry.roleScope === 'all' ? 'custom' : entry.roleScope,
                        employeeIds: [...entry.employeeIds.filter((id) => String(id) !== oid), oid]
                    };
                }
                return entry;
            });
            return;
        }

        entries = entries.map((entry, idx) => {
            if (idx === entryIndex) {
                const updatedIds = currentlyAssignedHere
                    ? entry.employeeIds.filter((id) => String(id) !== oid)
                    : [...entry.employeeIds, oid];
                return {
                    ...entry,
                    roleScope: entry.roleScope === 'all' ? 'custom' : entry.roleScope,
                    employeeIds: updatedIds
                };
            }
            if (!currentlyAssignedHere && entry.employeeIds.some((id) => String(id) === oid)) {
                return {
                    ...entry,
                    roleScope: entry.roleScope === 'all' ? 'custom' : entry.roleScope,
                    employeeIds: entry.employeeIds.filter((id) => String(id) !== oid)
                };
            }
            return entry;
        });
    }

    function handleFileChange(entryIndex: number, event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const file = input.files?.[0] ?? null;
        if (!file) return;

        const allowedTypes = ['application/pdf', 'image/jpeg', 'image/png'];
        const ext = (file.name.split('.').pop() || '').toLowerCase();
        const allowedExt = ['pdf', 'jpg', 'jpeg', 'png'];
        if ((file.type && !allowedTypes.includes(file.type)) || !allowedExt.includes(ext)) {
            toast.error('Berkas Surat Tugas harus PDF, JPG, JPEG, atau PNG.');
            input.value = '';
            return;
        }
        if (file.size > 5 * 1024 * 1024) {
            toast.error('Ukuran berkas Surat Tugas maksimal 5 MB.');
            input.value = '';
            return;
        }

        entries = entries.map((e, i) =>
            i === entryIndex
                ? {
                      ...e,
                      file,
                      documentFilename: undefined,
                      documentOriginalName: undefined,
                      documentUrl: undefined
                  }
                : e
        );
    }

    function clearEntryFile(entryIndex: number) {
        if (readonly) return;
        const inputEl = document.getElementById(`st-file-${entries[entryIndex]?.id}`) as HTMLInputElement | null;
        if (inputEl) inputEl.value = '';
        entries = entries.map((e, i) =>
            i === entryIndex
                ? {
                      ...e,
                      file: null,
                      documentFilename: undefined,
                      documentOriginalName: undefined,
                      documentUrl: undefined
                  }
                : e
        );
    }

    function handleNumberBlur(entryIndex: number) {
        if (readonly) return;
        const cur = (entries[entryIndex]?.number || '').trim();
        if (cur && /^\d+$/.test(cur)) {
            entries = entries.map((e, i) =>
                i === entryIndex ? { ...e, number: formatSuratTugasKemnaker(cur) } : e
            );
        }
    }

    function applyKemnakerFormat(entryIndex: number) {
        if (readonly) return;
        const cur = (entries[entryIndex]?.number || '').trim();
        if (!cur) return;
        entries = entries.map((e, i) =>
            i === entryIndex ? { ...e, number: formatSuratTugasKemnaker(cur) } : e
        );
    }

    $: purposeLabelText =
        mode === 'luar_kota'
            ? 'Tujuan Perjalanan / Kegiatan *'
            : 'Tujuan Perjalanan / Nama Kegiatan *';
    $: purposePlaceholder =
        mode === 'luar_kota'
            ? 'Cth: Persiapan dan Pendampingan Kunjungan Kerja...'
            : mode === 'luar_negeri'
              ? 'Cth: Sidang Konferensi Ketenagakerjaan Internasional (ILC)...'
              : 'Cth: Koordinasi kegiatan pimpinan pada agenda MoU...';
</script>

<div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
    <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50 flex flex-wrap items-center justify-between gap-2">
        <div>
            <h3 class="font-semibold text-slate-800 flex items-center gap-2">
                <FileText size={17} class="text-[#111827]" />
                Daftar Surat Tugas &amp; Tujuan Perjalanan
            </h3>
            <p class="text-xs text-slate-500 mt-0.5">
                Bisa membuat lebih dari 1 Surat Tugas dengan tujuan perjalanan dan pembagian petugas yang berbeda
            </p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
            <span class="text-xs font-semibold px-2.5 py-0.5 rounded-full bg-blue-50 text-[#111827] border border-blue-200">
                {entries.length} Surat Tugas
            </span>
        </div>
    </div>

    <div class="p-6 space-y-5">
        {#if !readonly && pimpinanOfficer && entries.length === 1}
            <div class="rounded-xl border border-blue-200 bg-blue-50/70 px-4 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <div class="text-xs text-slate-700">
                    <p class="font-semibold text-[#111827]">Saat ini menggunakan 1 ST Gabungan</p>
                    <p class="text-[11px] text-slate-600 mt-0.5">
                        Seluruh petugas beserta <strong>{pimpinanOfficer.name}</strong> memakai Surat Tugas yang sama. Klik jika perlu memisahkan ST Pimpinan &amp; ST Pendamping.
                    </p>
                </div>
                <button
                    type="button"
                    on:click={() => handleSplitPimpinanPendamping()}
                    class="inline-flex items-center justify-center gap-1.5 rounded-lg bg-[#1F3FBF] px-3 py-1.5 text-xs font-semibold text-white hover:bg-[#173199] transition-colors shrink-0 cursor-pointer"
                >
                    <Split size={13} />
                    Pisahkan ST Pimpinan &amp; Pendamping
                </button>
            </div>
        {:else if !readonly && pimpinanOfficer && entries.length > 1}
            <div class="rounded-xl border border-indigo-200 bg-indigo-50/60 px-4 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <div class="text-xs text-slate-700">
                    <p class="font-semibold text-[#111827]">ST Pimpinan &amp; Pendamping Dipisah Otomatis</p>
                    <p class="text-[11px] text-slate-600 mt-0.5">
                        Ada pendamping yang satu ST dengan Pimpinan? Klik nama pendamping pada kartu <strong>ST Pimpinan</strong> untuk memindahkannya, atau gabungkan semua menjadi 1 ST.
                    </p>
                </div>
                <button
                    type="button"
                    on:click={handleMergeAllToSingleSt}
                    class="inline-flex items-center justify-center gap-1.5 rounded-lg border border-[#1F3FBF]/30 bg-white px-3 py-1.5 text-xs font-semibold text-[#111827] hover:bg-blue-50 transition-colors shrink-0 cursor-pointer"
                >
                    <Layers size={13} />
                    Gabung Jadi 1 ST
                </button>
            </div>
        {/if}

        <div class="space-y-4">
            {#each entries as entry, idx (entry.id)}
                <div class="rounded-xl border border-slate-200 bg-slate-50/40 p-4 sm:p-5 space-y-4">
                    <div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-slate-200/70">
                        <div class="flex items-center gap-2 flex-1 min-w-0">
                            <span class="inline-flex h-6 w-6 items-center justify-center rounded-md bg-[#1F3FBF] text-[11px] font-bold text-white shrink-0">
                                {idx + 1}
                            </span>
                            <input
                                type="text"
                                bind:value={entry.label}
                                disabled={readonly}
                                placeholder={`Surat Tugas ${idx + 1}`}
                                aria-label={`Label Surat Tugas ${idx + 1}`}
                                class="text-sm font-semibold text-slate-800 bg-transparent border-b border-transparent focus:border-[#1F3FBF] focus:outline-none px-1 py-0.5 min-w-[160px] flex-1"
                            />
                            {#if entry.roleScope === 'pimpinan'}
                                <span class="rounded-full bg-slate-900 px-2 py-0.5 text-[10px] font-semibold text-white shrink-0">Pimpinan</span>
                            {:else if entry.roleScope === 'pendamping'}
                                <span class="rounded-full bg-indigo-100 px-2 py-0.5 text-[10px] font-semibold text-indigo-800 shrink-0">Pendamping</span>
                            {/if}
                        </div>
                        {#if entries.length > 1 && !readonly}
                            <button
                                type="button"
                                on:click={() => removeSuratTugas(idx)}
                                class="inline-flex items-center gap-1 rounded-md border border-red-200 bg-red-50 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-100 transition-colors cursor-pointer"
                            >
                                <Trash2 size={12} />
                                Hapus
                            </button>
                        {/if}
                    </div>

                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                        <div class="space-y-1.5">
                            <div class="flex items-center justify-between gap-2">
                                <label for={`st-num-${entry.id}`} class="block text-xs font-semibold text-slate-600">
                                    Nomor Surat Tugas (Opsional)
                                </label>
                                {#if !readonly && entry.number && !entry.number.includes('/UM.06.02/')}
                                    <button
                                        type="button"
                                        on:click={() => applyKemnakerFormat(idx)}
                                        class="text-[11px] font-medium text-blue-600 hover:underline cursor-pointer"
                                    >
                                        Format Kemnaker
                                    </button>
                                {/if}
                            </div>
                            <input
                                id={`st-num-${entry.id}`}
                                type="text"
                                bind:value={entry.number}
                                on:blur={() => handleNumberBlur(idx)}
                                disabled={readonly}
                                placeholder="Cth: 45 atau 1/ 45 /UM.06.02/XII/2026"
                                class="w-full h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm font-mono text-slate-800 focus:border-[#1F3FBF] focus:outline-none disabled:opacity-60"
                            />
                        </div>

                        <div class="space-y-1.5">
                            <label for={`st-date-${entry.id}`} class="block text-xs font-semibold text-slate-600">
                                Tanggal Surat Tugas (Opsional)
                            </label>
                            <TravelDatePicker
                                id={`st-date-${entry.id}`}
                                mode="single"
                                label="Tanggal Surat Tugas"
                                placeholder="Pilih tanggal surat tugas"
                                bind:value={entry.date}
                                disabled={readonly}
                            />
                        </div>
                    </div>

                    <div class="space-y-2">
                        <label for={`st-purpose-${entry.id}`} class="block text-xs font-semibold text-slate-600">
                            {purposeLabelText}
                        </label>
                        <input
                            id={`st-purpose-${entry.id}`}
                            type="text"
                            bind:value={entry.purpose}
                            disabled={readonly}
                            placeholder={purposePlaceholder}
                            class="w-full h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-800 focus:border-[#1F3FBF] focus:outline-none disabled:opacity-60"
                        />
                    </div>

                    <!-- File ST -->
                    <div class="space-y-1.5">
                        <span class="block text-xs font-semibold text-slate-600">Berkas Surat Tugas (Opsional • PDF/JPG/PNG, maks 5 MB)</span>
                        <div class="flex flex-wrap items-center gap-2">
                            <label
                                for={`st-file-${entry.id}`}
                                class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 transition-colors {readonly ? 'opacity-60 cursor-not-allowed' : 'cursor-pointer'}"
                            >
                                <Upload size={13} class="text-slate-500" />
                                {entry.file || entry.documentOriginalName ? 'Ganti Berkas' : 'Unggah Berkas ST'}
                                <input
                                    id={`st-file-${entry.id}`}
                                    type="file"
                                    accept=".pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png"
                                    class="sr-only"
                                    disabled={readonly}
                                    on:change={(e) => handleFileChange(idx, e)}
                                />
                            </label>
                            {#if entry.file}
                                <span class="inline-flex items-center gap-1.5 rounded-md bg-blue-50 border border-blue-200 px-2.5 py-1 text-xs font-medium text-[#111827] max-w-full">
                                    <span class="truncate max-w-[220px]">{entry.file.name}</span>
                                    {#if !readonly}
                                        <button type="button" on:click={() => clearEntryFile(idx)} class="text-red-500 hover:text-red-700 cursor-pointer" aria-label="Hapus berkas ST">
                                            <X size={13} />
                                        </button>
                                    {/if}
                                </span>
                            {:else if entry.documentOriginalName}
                                <span class="inline-flex items-center gap-1.5 rounded-md bg-slate-100 border border-slate-200 px-2.5 py-1 text-xs text-slate-700">
                                    <span class="truncate max-w-[220px]">Tersimpan: {entry.documentOriginalName}</span>
                                    {#if !readonly}
                                        <button type="button" on:click={() => clearEntryFile(idx)} class="text-red-500 hover:text-red-700 cursor-pointer" aria-label="Hapus berkas ST tersimpan">
                                            <X size={13} />
                                        </button>
                                    {/if}
                                </span>
                            {:else}
                                <span class="text-xs text-slate-400">Belum ada berkas dipilih</span>
                            {/if}
                        </div>
                    </div>

                    {#if entries.length > 1}
                        <div class="pt-2 border-t border-slate-200/70 space-y-2">
                            <div class="flex flex-wrap items-center justify-between gap-2">
                                <span class="text-xs font-semibold text-slate-700 flex items-center gap-1.5">
                                    <Users size={13} class="text-[#111827]" />
                                    Pegawai pada Surat Tugas ini ({entry.employeeIds.length})
                                </span>
                                {#if entry.roleScope === 'pimpinan' && !readonly}
                                    <span class="text-[11px] text-slate-500">
                                        Klik nama pendamping jika ikut satu ST dengan Pimpinan
                                    </span>
                                {/if}
                            </div>
                            {#if officers.length === 0}
                                <p class="text-xs text-slate-400 italic">Pilih petugas terlebih dahulu pada panel kanan.</p>
                            {:else}
                                <div class="flex flex-wrap gap-1.5">
                                    {#each officers as off (off.id)}
                                        {@const oid = String(off.id)}
                                        {@const selected = entry.employeeIds.some((id) => String(id) === oid)}
                                        {@const isPim = pimpinanOfficer && String(pimpinanOfficer.id) === oid}
                                        <button
                                            type="button"
                                            disabled={readonly}
                                            on:click={() => toggleOfficerForEntry(idx, oid)}
                                            class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-medium transition-colors {readonly ? 'cursor-not-allowed opacity-70' : 'cursor-pointer'} {selected
                                                ? isPim
                                                    ? 'bg-[#1F3FBF] text-white border-[#1F3FBF]'
                                                    : 'bg-blue-50 text-[#111827] border-[#1F3FBF]/40'
                                                : 'bg-white text-slate-600 border-slate-200 hover:bg-slate-50'}"
                                        >
                                            <span>{off.name}</span>
                                            {#if isPim}
                                                <span class="rounded px-1 text-[9px] font-bold {selected ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'}">Pimpinan</span>
                                            {/if}
                                        </button>
                                    {/each}
                                </div>
                                {#if entry.employeeIds.length === 0 && !readonly}
                                    <p class="text-[11px] text-amber-700 bg-amber-50 border border-amber-200 rounded-md px-2.5 py-1.5">
                                        Belum ada pegawai pada ST ini. Pilih nama di atas, atau klik <strong>Gabung Jadi 1 ST</strong> / <strong>Hapus</strong> jika hanya memakai 1 Surat Tugas.
                                    </p>
                                {/if}
                            {/if}
                        </div>
                    {/if}
                </div>
            {/each}
        </div>

        {#if unassignedOfficers.length > 0}
            <div class="rounded-lg border border-amber-200 bg-amber-50 px-3.5 py-2.5 text-xs text-amber-800">
                Belum masuk ke Surat Tugas manapun:
                <strong>{unassignedOfficers.map((o) => o.name).join(', ')}</strong>. Klik nama petugas di atas untuk memasukkannya ke salah satu ST.
            </div>
        {/if}

        {#if !readonly}
            <button
                type="button"
                on:click={addSuratTugas}
                class="w-full flex items-center justify-center gap-2 px-4 py-2.5 rounded-xl border border-dashed border-[#1F3FBF]/40 bg-blue-50/40 text-[#111827] text-sm font-semibold hover:bg-blue-50 hover:border-[#1F3FBF] transition-colors cursor-pointer"
            >
                <Plus size={16} />
                Tambah Surat Tugas Lain
            </button>
        {/if}
    </div>
</div>
