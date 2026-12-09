<script lang="ts">
    import { page } from '$app/stores';
    import { recordsStore, loadRecords } from '$lib/features/pengajuan/store';
    import { onMount, onDestroy } from 'svelte';
    import { toast } from '$lib/shared/stores/toast';
    import { api } from '$lib/shared/api';
    import { isPimpinanRecord } from '$lib/shared/stores/master-data';
    import DocumentViewer from '$lib/shared/ui/document-viewer/DocumentViewer.svelte';
    import type { TravelRecord } from '$lib/shared/api/types';
    import LottieLoader from '$lib/shared/ui/loader/LottieLoader.svelte';

    let type: string = '';
    let spd: string = '';
    let recordId: string = '';
    let record: TravelRecord | null = null;
    let laporanFormat: 'pendamping' | 'pimpinan' = 'pendamping';

    let pdfUrl: string = '';
    let viewerType: 'pdf' | 'docx' = 'pdf';
    let isGeneratingPdf: boolean = false;
    let isDataLoaded: boolean = false;
    let pdfError: string = '';
    let currentRecordIdForPdf: string | null = null;

    let unsubPage: () => void;
    let unsubRecords: () => void;

    onMount(async () => {
        unsubPage = page.subscribe(($page) => {
            type = $page.url.searchParams.get('type') || ''; 
            spd = $page.url.searchParams.get('spd') || '';
            recordId = $page.url.searchParams.get('id') || '';
            const fmt = $page.url.searchParams.get('format');
            if (fmt === 'pimpinan' || fmt === 'pendamping') {
                laporanFormat = fmt;
            }
            updateState();
        });

        unsubRecords = recordsStore.subscribe(() => {
            updateState();
        });

        try {
            const initialSpd = $page.url.searchParams.get('spd') || '';
            const initialId = $page.url.searchParams.get('id') || '';

            // Check if we need to load records
            let needsLoad = true;
            const unsubscribeCheck = recordsStore.subscribe(recs => {
                if (recs.length > 0) {
                    if (initialId) {
                        needsLoad = !recs.some(r => r.id === initialId);
                    } else if (initialSpd) {
                        needsLoad = !recs.some(r => r.spd === initialSpd);
                    } else {
                        needsLoad = false;
                    }
                }
            });
            unsubscribeCheck();

            if (needsLoad && (initialSpd || initialId)) {
                await loadRecords(initialSpd || initialId); // loadRecords takes spd, but id is better than nothing although loadRecords uses spd. We just don't want undefined.
            }
            isDataLoaded = true;
            updateState();
        } catch (e) {
            console.error(e);
            toast.error('Gagal memuat data perjalanan.');
        }
    });

    onDestroy(() => {
        if (unsubPage) unsubPage();
        if (unsubRecords) unsubRecords();
        if (pdfUrl && pdfUrl.startsWith('blob:')) window.URL.revokeObjectURL(pdfUrl);
    });

    let allRecordsForSpdCache: TravelRecord[] = [];

    function resolveRecordForFormat(allForSpd: TravelRecord[], fallback: TravelRecord | null): TravelRecord | null {
        if (type !== 'laporan' || allForSpd.length === 0) return fallback;
        if (laporanFormat === 'pimpinan') {
            return allForSpd.find((r) => isPimpinanRecord(r)) || fallback;
        }
        return allForSpd.find((r) => !isPimpinanRecord(r)) || fallback;
    }

    function updateState() {
        if (!isDataLoaded) return;

        let recs: TravelRecord[] = [];
        const unsub = recordsStore.subscribe(val => recs = val);
        unsub();

        const allRecordsForSpd = spd ? recs.filter(r => r.spd === spd) : [];
        allRecordsForSpdCache = allRecordsForSpd;
        const baseRecord = recordId
            ? recs.find(r => r.id === recordId) || (allRecordsForSpd.length > 0 ? allRecordsForSpd[0] : null)
            : (allRecordsForSpd.length > 0 ? allRecordsForSpd[0] : null);
        record = resolveRecordForFormat(allRecordsForSpd, baseRecord);

        const hasStakeholder = Boolean(record?.stakeholder && record.stakeholder.trim() && record.stakeholder.trim().toLowerCase() !== 'tanpa pimpinan');
        if (!hasStakeholder && laporanFormat === 'pimpinan') {
            laporanFormat = 'pendamping';
            record = resolveRecordForFormat(allRecordsForSpd, baseRecord);
        }

        if (record && record.id !== currentRecordIdForPdf) {
            currentRecordIdForPdf = record.id;
            loadPdfPreview();
        }
    }

    async function loadPdfPreview() {
        if (!record) return;

        isGeneratingPdf = true;
        pdfError = '';
        try {
            let pdfBlob: Blob | undefined;
            if (type === 'spd') {
                pdfBlob = await api.exportSpdPdf(record.id);
            } else if (type === 'laporan') {
                pdfBlob = await api.exportLaporanPdf(record.id, laporanFormat);
            } else if (type === 'rincian') {
                pdfBlob = await api.exportRincianPdf(record.id);
            }

            if (pdfBlob) {
                viewerType = 'pdf';
                if (pdfUrl && pdfUrl.startsWith('blob:')) window.URL.revokeObjectURL(pdfUrl);
                pdfUrl = window.URL.createObjectURL(pdfBlob);
            }
            isGeneratingPdf = false;
        } catch (e: any) {
            try {
                let docxBlob: Blob | undefined;
                if (type === 'spd') {
                    docxBlob = await api.exportSpdDocx(record.id);
                } else if (type === 'laporan') {
                    docxBlob = await api.exportLaporanDocx(record.id, laporanFormat);
                } else if (type === 'rincian') {
                    docxBlob = await api.exportRincianDocx(record.id);
                }
                if (docxBlob) {
                    viewerType = 'docx';
                    if (pdfUrl && pdfUrl.startsWith('blob:')) window.URL.revokeObjectURL(pdfUrl);
                    pdfUrl = window.URL.createObjectURL(docxBlob);
                    isGeneratingPdf = false;
                    return;
                }
            } catch (docxErr) {
                console.error('Error loading DOCX fallback preview:', docxErr);
            }
            console.error('Error loading PDF preview:', e);
            pdfError = e.message || 'Terjadi kesalahan saat memuat dokumen.';
            toast.error('Gagal membuat pratinjau PDF.');
            isGeneratingPdf = false;
        }
    }

    async function downloadPdf() {
        if (!pdfUrl || !record || !record.employee) return;

        const filename = type === 'spd' 
            ? `SPD_${record.employee.name}_${spd.replace(/\//g, '_')}` 
            : type === 'laporan' 
                ? `Laporan_${record.employee.name}_${spd.replace(/\//g, '_')}`
                : `Rincian_Biaya_${record.employee.name}_${spd.replace(/\//g, '_')}`;

        const a = document.createElement('a');
        a.href = pdfUrl;
        a.download = `${filename}.pdf`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);

        toast.success('PDF berhasil diunduh!');
    }

    function switchLaporanFormat(format: 'pendamping' | 'pimpinan') {
        if (laporanFormat === format) return;
        laporanFormat = format;
        record = resolveRecordForFormat(allRecordsForSpdCache, record);
        currentRecordIdForPdf = record?.id || null;
        loadPdfPreview();
    }

    async function downloadDocx() {
        if (!record) return;
        try {
            const blob = await api.exportLaporanDocx(record.id, laporanFormat);
            const url = window.URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            const prefix = laporanFormat === 'pimpinan' ? 'Laporan_Pimpinan' : 'Laporan_Pendamping';
            a.download = `${prefix}_${record.employee ? record.employee.name : ''}_${spd.replace(/\//g, '_')}.docx`;
            document.body.appendChild(a);
            a.click();
            document.body.removeChild(a);
            window.URL.revokeObjectURL(url);
            toast.success('Word (.docx) berhasil diunduh!');
        } catch (e: any) {
            console.error('Error downloading docx:', e);
            toast.error('Gagal mengunduh file Word.');
        }
    }
</script>

<svelte:head>
    <title>Pratinjau {type === 'laporan' ? (laporanFormat === 'pimpinan' ? 'Laporan Pimpinan' : 'Laporan Pendamping') : (type ? type.toUpperCase() : 'Dokumen')} - {spd || ''}</title>
</svelte:head>

<div class="min-h-screen bg-slate-100 flex flex-col">
    <!-- Toolbar -->
    <div class="h-16 bg-white border-b border-slate-200 flex items-center justify-between px-6 shadow-sm z-10">
        <div class="flex items-center gap-4">
            <div>
                <h2 class="text-sm font-bold text-slate-800">
                    {type === 'laporan' ? (laporanFormat === 'pimpinan' ? 'Laporan Dinas Pimpinan' : 'Laporan Dinas Pendamping') : 'Pratinjau Dokumen Resmi'}
                </h2>
                <p class="text-xs text-slate-500">{spd || 'Memuat...'}</p>
            </div>
        </div>
        
        <div class="flex items-center gap-3">
            {#if type === 'laporan'}
                {#if record?.stakeholder && record.stakeholder.trim() && record.stakeholder.trim().toLowerCase() !== 'tanpa pimpinan'}
                    <div class="flex items-center bg-slate-100 p-1 rounded-xl border border-slate-200">
                        <button
                            type="button"
                            class="px-3 py-1.5 text-xs font-semibold rounded-lg transition-all {laporanFormat === 'pendamping' ? 'bg-white text-blue-600 shadow-sm' : 'text-slate-600 hover:text-slate-900'}"
                            onclick={() => switchLaporanFormat('pendamping')}>
                            Laporan Pendamping
                        </button>
                        <button
                            type="button"
                            class="px-3 py-1.5 text-xs font-semibold rounded-lg transition-all {laporanFormat === 'pimpinan' ? 'bg-white text-blue-600 shadow-sm' : 'text-slate-600 hover:text-slate-900'}"
                            onclick={() => switchLaporanFormat('pimpinan')}>
                            Laporan Pimpinan
                        </button>
                    </div>
                {/if}

                <button
                    type="button"
                    onclick={downloadDocx}
                    disabled={isGeneratingPdf || !record}
                    class="px-3 py-1.5 bg-blue-50 border border-blue-200 text-blue-700 hover:bg-blue-100 disabled:opacity-50 font-semibold rounded-xl text-xs flex items-center gap-1.5 transition-colors shadow-sm"
                    title="Unduh dalam format Word (.docx)">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                    </svg>
                    Word (.docx)
                </button>
            {/if}
        </div>
    </div>

    <!-- Document Viewer Area -->
    <div class="flex-1 overflow-hidden relative">
        {#if isGeneratingPdf && !pdfUrl}
            <div class="absolute inset-0 flex flex-col items-center justify-center bg-slate-50 z-20">
                <LottieLoader size="64px" />
                <p class="text-slate-600 font-medium mt-6">Sedang menyiapkan pratinjau PDF...</p>
                <p class="text-slate-400 text-sm mt-2">Ini mungkin memakan waktu beberapa detik karena merender via LibreOffice.</p>
            </div>
        {/if}

        {#if pdfUrl}
            <DocumentViewer url={pdfUrl} type={viewerType} filename={`${type || 'Dokumen'}_${spd ? spd.replace(/\//g, '_') : ''}.${viewerType}`} title="Pratinjau {type.toUpperCase()}" />
        {:else if !isGeneratingPdf && isDataLoaded}
            <div class="flex flex-col items-center justify-center h-full text-slate-400 bg-white">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-16 w-16 mb-4 opacity-20" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                </svg>
                <p class="text-lg font-medium">Pratinjau tidak tersedia.</p>
                {#if pdfError}
                    <p class="text-sm text-red-500 mt-2 max-w-md text-center">{pdfError}</p>
                {/if}
            </div>
        {/if}
    </div>
</div>

<style>
    /* Remove Paged.js global styles that might interfere */
    :global(.pagedjs_pages) {
        display: none !important;
    }
</style>
