<script>
    import { onMount, onDestroy } from 'svelte';
    import { api } from '$lib/shared/api';
    import { userStore } from '$lib/features/auth/store';
    import { toast } from '$lib/shared/stores/toast';
    import { cn, formatSuratTugasKemnaker, parseSuratTugasComponents, ROMAN_MONTHS } from '$lib/shared/utils/utils';
    import { pimpinanStore, loadMasterData } from '$lib/shared/stores/master-data';
    import Button from '$lib/shared/ui/button/Button.svelte';
    import Input from '$lib/shared/ui/input/Input.svelte';
    import Label from '$lib/shared/ui/label/Label.svelte';

    let isLoading = true;
    let isSaving = false;
    let testNoUrut = '45';
    let selectedSamplePimpinan = 'Cris Kuntadi';
    let sampleTujuan = 'Kota Surabaya, Provinsi Jawa Timur';
    let sampleTanggal = '10 s.d 12 November 2026';
    let sampleKeperluan = 'koordinasi dan peninjauan lapangan pelaksanaan program ketenagakerjaan';

    // Preview mode: 'layout' (A4 HTML matching docx) or 'pdf' (Gotenberg engine compiled output)
    let activePreviewMode = 'layout';
    let pdfPreviewUrl = '';
    let isGeneratingPdf = false;
    let pdfGenerationError = '';

    // Settings form
    let form = {
        st_nomor_prefix: '1/',
        st_kode_klasifikasi: 'UM.06.02',
        st_tahun: '2026',
        st_isi_menimbang: 'di bidang keprotokolan dan pendampingan pimpinan',
        st_dasar_4: '',
        st_surat_undangan: '',
        st_dipa_pembebanan: 'Daftar Isian Pelaksanaan Anggaran (DIPA) Sekretariat Jenderal Kementerian Ketenagakerjaan Tahun Anggaran 2025 Nomor DIPA-026.01.1.450938/2026 tanggal 1 Desember 2025. Akun: 026.01.WA.2158.EBA.994.002.A.524111',
        st_penandatangan_atas_nama: 'a.n Menteri Ketenagakerjaan',
        st_penandatangan_jabatan: 'Sekretaris Jenderal',
        st_penandatangan_nama: 'Dr. Cris Kuntadi, S.E., M.M. Ak',
        st_tempat_penetapan: 'Jakarta'
    };

    /** @type {any[]} */
    let recentRecords = [];

    onMount(async () => {
        await Promise.all([loadSettings(), loadPimpinanAndRecords()]);
    });

    onDestroy(() => {
        if (pdfPreviewUrl) {
            URL.revokeObjectURL(pdfPreviewUrl);
        }
    });

    async function loadSettings() {
        isLoading = true;
        try {
            const data = await api.getSettings();
            if (data) {
                form = {
                    st_nomor_prefix: data.st_nomor_prefix || '1/',
                    st_kode_klasifikasi: data.st_kode_klasifikasi || 'UM.06.02',
                    st_tahun: data.st_tahun || '2026',
                    st_isi_menimbang: data.st_isi_menimbang || 'di bidang keprotokolan dan pendampingan pimpinan',
                    st_dasar_4: data.st_dasar_4 || '',
                    st_surat_undangan: data.st_surat_undangan || '',
                    st_dipa_pembebanan: data.st_dipa_pembebanan || 'Daftar Isian Pelaksanaan Anggaran (DIPA) Sekretariat Jenderal Kementerian Ketenagakerjaan Tahun Anggaran 2025 Nomor DIPA-026.01.1.450938/2026 tanggal 1 Desember 2025. Akun: 026.01.WA.2158.EBA.994.002.A.524111',
                    st_penandatangan_atas_nama: data.st_penandatangan_atas_nama || 'a.n Menteri Ketenagakerjaan',
                    st_penandatangan_jabatan: data.st_penandatangan_jabatan || 'Sekretaris Jenderal',
                    st_penandatangan_nama: data.st_penandatangan_nama || 'Dr. Cris Kuntadi, S.E., M.M. Ak',
                    st_tempat_penetapan: data.st_tempat_penetapan || 'Jakarta'
                };
            }
        } catch (err) {
            console.error('Failed to load settings:', err);
        } finally {
            isLoading = false;
        }
    }

    async function loadPimpinanAndRecords() {
        try {
            await loadMasterData();
            const recRes = await api.getRecords({ limit: 10 });
            recentRecords = (recRes?.data || []).slice(0, 10);
        } catch (e) {
            console.error('Failed to load records:', e);
        }
    }

    // Dynamic current roman month
    const currentMonthNum = new Date().getMonth() + 1;
    const currentMonthRoman = ROMAN_MONTHS[currentMonthNum] || 'X';

    $: liveFormattedSTNumber = `${form.st_nomor_prefix} ${testNoUrut.trim() || '...'} /${form.st_kode_klasifikasi}/${currentMonthRoman}/${form.st_tahun}`;

    $: selectedPimpinanObj = ($pimpinanStore || []).find(p => p.nama === selectedSamplePimpinan) || {
        nama: selectedSamplePimpinan,
        jabatan: selectedSamplePimpinan.includes('Cris') ? 'Sekretaris Jenderal' : 'Staf Khusus Menteri'
    };

    async function handleSaveSettings() {
        isSaving = true;
        try {
            await api.updateSettings(form);
            toast.success('Pengaturan Variabel Surat Tugas berhasil disimpan.');
            // If PDF preview is active, refresh it
            if (activePreviewMode === 'pdf') {
                loadPdfPreview();
            }
        } catch (err) {
            console.error(err);
            toast.error('Gagal menyimpan pengaturan Surat Tugas.');
        } finally {
            isSaving = false;
        }
    }

    function handleResetDefault() {
        form = {
            st_nomor_prefix: '1/',
            st_kode_klasifikasi: 'UM.06.02',
            st_tahun: '2026',
            st_isi_menimbang: 'di bidang keprotokolan dan pendampingan pimpinan',
            st_dasar_4: '',
            st_surat_undangan: '',
            st_dipa_pembebanan: 'Daftar Isian Pelaksanaan Anggaran (DIPA) Sekretariat Jenderal Kementerian Ketenagakerjaan Tahun Anggaran 2025 Nomor DIPA-026.01.1.450938/2026 tanggal 1 Desember 2025. Akun: 026.01.WA.2158.EBA.994.002.A.524111',
            st_penandatangan_atas_nama: 'a.n Menteri Ketenagakerjaan',
            st_penandatangan_jabatan: 'Sekretaris Jenderal',
            st_penandatangan_nama: 'Dr. Cris Kuntadi, S.E., M.M. Ak',
            st_tempat_penetapan: 'Jakarta'
        };
        toast.info('Nilai telah direset ke Standar Tata Naskah Kemnaker 2026.');
        if (activePreviewMode === 'pdf') {
            loadPdfPreview();
        }
    }

    function buildPreviewPayload() {
        return {
            no_st: testNoUrut.trim() || '45',
            bulan_st: currentMonthRoman,
            tahun_st: form.st_tahun,
            isi_menimbang: form.st_isi_menimbang,
            dasar_4: form.st_dasar_4,
            surat_undangan: form.st_surat_undangan,
            nama_pimpinan: selectedPimpinanObj.nama,
            jabatan_pimpinan: selectedPimpinanObj.jabatan,
            untuk_1: `melaksanakan pendampingan kunjungan kerja pimpinan dalam rangka ${sampleKeperluan} bertempat di ${sampleTujuan}`,
            untuk_dilaksanakan: `dilaksanakan pada tanggal ${sampleTanggal}`,
            tanggal_st: new Date().toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })
        };
    }

    async function handleDownloadTemplateDocx() {
        try {
            const token = localStorage.getItem('auth_token');
            const res = await fetch('/api/v1/surat-tugas/preview-docx', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${token}`
                },
                body: JSON.stringify(buildPreviewPayload())
            });
            if (!res.ok) throw new Error('Gagal mengunduh dokumen');
            const blob = await res.blob();
            const url = window.URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = `Surat_Tugas_${testNoUrut.trim() || '45'}.docx`;
            document.body.appendChild(a);
            a.click();
            a.remove();
            toast.success('File DOCX Surat Tugas berhasil diunduh.');
        } catch (e) {
            console.error(e);
            toast.error('Gagal mengunduh template DOCX');
        }
    }

    async function handleOpenPDFTab() {
        try {
            const token = localStorage.getItem('auth_token');
            const res = await fetch('/api/v1/surat-tugas/preview-stream', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${token}`
                },
                body: JSON.stringify(buildPreviewPayload())
            });
            if (!res.ok) throw new Error('Gagal memproses pratinjau PDF');
            const blob = await res.blob();
            const url = window.URL.createObjectURL(blob);
            window.open(url, '_blank');
        } catch (e) {
            console.error(e);
            toast.error('Gagal membuka pratinjau PDF');
        }
    }

    async function loadPdfPreview() {
        isGeneratingPdf = true;
        pdfGenerationError = '';
        try {
            const token = localStorage.getItem('auth_token');
            const res = await fetch('/api/v1/surat-tugas/preview-stream', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${token}`
                },
                body: JSON.stringify(buildPreviewPayload())
            });
            if (!res.ok) {
                const text = await res.text();
                throw new Error(text || 'Gagal memproses PDF dari Gotenberg');
            }
            const blob = await res.blob();
            if (pdfPreviewUrl) URL.revokeObjectURL(pdfPreviewUrl);
            pdfPreviewUrl = URL.createObjectURL(blob);
        } catch (e) {
            console.error('PDF preview error:', e);
            pdfGenerationError = e?.message || 'Gagal menghasilkan dokumen PDF';
            toast.error('Gagal memuat pratinjau PDF');
        } finally {
            isGeneratingPdf = false;
        }
    }

    function switchPreviewMode(mode) {
        activePreviewMode = mode;
        if (mode === 'pdf' && !pdfPreviewUrl) {
            loadPdfPreview();
        }
    }
</script>

<svelte:head>
    <title>Tata Naskah Surat Tugas 2026 | SIPERDIN</title>
</svelte:head>

<div class="space-y-6 w-full">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 bg-white p-6 rounded-2xl border border-slate-200 shadow-sm">
        <div class="flex items-center gap-3">
            <div class="p-2.5 bg-blue-50 text-blue-600 rounded-xl">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                </svg>
            </div>
            <div>
                <div class="flex items-center gap-2">
                    <h1 class="text-xl sm:text-2xl font-bold text-slate-900 tracking-tight">
                        Tata Naskah Surat Tugas
                    </h1>
                    <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold bg-blue-100 text-blue-800 ">
                        Kemnaker 2026
                    </span>
                </div>
                <p class="text-xs sm:text-sm text-slate-500 mt-0.5">
                    Atur format penomoran dan dasar hukum Surat Tugas
                </p>
            </div>
        </div>

        <div class="flex items-center gap-2">
            <Button variant="outline" on:click={handleResetDefault} class="text-xs">
                Reset Standar
            </Button>
            <Button on:click={handleSaveSettings} disabled={isSaving} class="bg-blue-600 hover:bg-blue-700 text-white shadow-sm flex items-center gap-2 text-xs">
                {#if isSaving}
                    <span>Menyimpan...</span>
                {:else}
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                    </svg>
                    <span>Simpan Pengaturan</span>
                {/if}
            </Button>
        </div>
    </div>

    <!-- Tata Naskah Format Info Banner (Calm Institutional Light Card) -->
    <div class="rounded-xl border border-[#e6e3dc] bg-white p-5 sm:p-6 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <div class="max-w-3xl">
            <p class="text-xs font-medium text-slate-500">Format penomoran baku</p>
            <h2 class="mt-1 font-mono text-lg sm:text-xl font-semibold text-slate-900">NOMOR 1/ [No. Urut] /UM.06.02/[Bulan Romawi]/2026</h2>
            <p class="text-sm text-slate-500 mt-1.5 leading-relaxed">
                Format nomor Surat Tugas terintegrasi dengan Bot Telegram dan Aplikasi Web. Cukup masukkan nomor urut (misalnya <code class="bg-slate-100 border border-slate-200 px-1.5 py-0.5 rounded text-slate-800 font-mono text-xs">45</code>) agar tersusun otomatis sesuai tata naskah dinas Kemnaker RI 2026.
            </p>
            <div class="mt-3.5 flex flex-wrap gap-x-5 gap-y-2 text-xs text-slate-600">
                <span class="inline-flex items-center gap-1.5">
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-600"></span>
                    Penginputan Telegram otomatis
                </span>
                <span class="inline-flex items-center gap-1.5">
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-600"></span>
                    Formatter otomatis di Form Web
                </span>
                <span class="inline-flex items-center gap-1.5">
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-600"></span>
                    Ekspor otomatis DOCX &amp; PDF
                </span>
            </div>
        </div>
    </div>

    <!-- Main Grid: Configuration Form & Live Document Preview -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        <!-- Left: Configuration Form (7 cols) -->
        <div class="lg:col-span-7 space-y-6">
            <!-- 1. Penomoran Surat Tugas -->
            <div class="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-4">
                <div class="flex items-center justify-between pb-3 border-b border-slate-100">
                    <div class="flex items-center gap-2">
                        <span class="flex h-6 w-6 items-center justify-center rounded-full bg-blue-100 text-blue-700 font-bold text-xs">1</span>
                        <h3 class="font-bold text-slate-800 text-sm sm:text-base">Format Penomoran Surat Tugas</h3>
                    </div>
                    <span class="text-[11px] font-mono text-slate-400">Tata Naskah 2026</span>
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                    <div>
                        <Label for="st_nomor_prefix" class="text-xs font-semibold text-slate-700">Kode Unit / Prefix</Label>
                        <Input id="st_nomor_prefix" bind:value={form.st_nomor_prefix} class="mt-1 font-mono text-sm" placeholder="1/" />
                    </div>
                    <div>
                        <Label for="st_kode_klasifikasi" class="text-xs font-semibold text-slate-700">Kode Klasifikasi Arsip</Label>
                        <Input id="st_kode_klasifikasi" bind:value={form.st_kode_klasifikasi} class="mt-1 font-mono text-sm" placeholder="UM.06.02" />
                    </div>
                    <div>
                        <Label for="st_tahun" class="text-xs font-semibold text-slate-700">Tahun Anggaran</Label>
                        <Input id="st_tahun" bind:value={form.st_tahun} class="mt-1 font-mono text-sm" placeholder="2026" />
                    </div>
                </div>

                <!-- Simulation input -->
                <div class="p-3 bg-slate-50 rounded-xl border border-slate-200/80">
                    <Label class="text-xs font-semibold text-slate-700 flex items-center justify-between">
                        <span>Simulasi Input Nomor Urut (Web & Telegram):</span>
                        <span class="text-[10px] text-blue-600 font-mono font-normal">Cukup ketik angka</span>
                    </Label>
                    <div class="flex items-center gap-2 mt-1.5">
                        <Input
                            type="text"
                            bind:value={testNoUrut}
                            placeholder="Contoh: 45"
                            class="w-32 bg-white text-center font-bold text-blue-700 text-sm font-mono"
                        />
                        <div class="flex-1 bg-white px-3 py-2 rounded-xl border border-slate-200 text-xs font-mono text-slate-700 truncate">
                            Hasil Baku: <strong class="text-blue-700 font-bold">{liveFormattedSTNumber}</strong>
                        </div>
                    </div>
                </div>
            </div>

            <!-- 2. Menimbang -->
            <div class="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-4">
                <div class="flex items-center gap-2 pb-3 border-b border-slate-100">
                    <span class="flex h-6 w-6 items-center justify-center rounded-full bg-blue-100 text-blue-700 font-bold text-xs">2</span>
                    <div>
                        <h3 class="font-bold text-slate-800 text-sm sm:text-base">Konsiderans Menimbang (Huruf a)</h3>
                        <p class="text-[11px] text-slate-400">Variabel: <code class="font-mono text-blue-600">&#123;&#123;isi_menimbang&#125;&#125;</code></p>
                    </div>
                </div>

                <div>
                    <Label for="st_isi_menimbang" class="text-xs font-semibold text-slate-700">Teks Pelaksanaan Tugas dan Fungsi</Label>
                    <textarea
                        id="st_isi_menimbang"
                        bind:value={form.st_isi_menimbang}
                        rows="3"
                        class="mt-1 block w-full rounded-xl border border-slate-200 bg-white p-3 text-sm text-slate-800 focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
                        placeholder="Contoh: di bidang keprotokolan dan pendampingan pimpinan"
                    ></textarea>
                    <p class="text-[11px] text-slate-500 mt-1">
                        Ditempatkan pada: <em>"bahwa dalam rangka melaksanakan tugas dan fungsi Kementerian Ketenagakerjaan <strong>[isi menimbang]</strong>, maka perlu dilaksanakan kunjungan kerja..."</em>
                    </p>
                </div>
            </div>

            <!-- 3. Dasar Hukum Tambahan -->
            <div class="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-4">
                <div class="flex items-center gap-2 pb-3 border-b border-slate-100">
                    <span class="flex h-6 w-6 items-center justify-center rounded-full bg-blue-100 text-blue-700 font-bold text-xs">3</span>
                    <div>
                        <h3 class="font-bold text-slate-800 text-sm sm:text-base">Konsiderans Dasar Hukum Tambahan</h3>
                        <p class="text-[11px] text-slate-400">Variabel: <code class="font-mono text-blue-600">&#123;&#123;dasar_4&#125;&#125;</code> & <code class="font-mono text-blue-600">&#123;&#123;surat_undangan&#125;&#125;</code></p>
                    </div>
                </div>

                <div class="space-y-3 text-xs text-slate-600 bg-slate-50 p-3 rounded-xl border border-slate-200">
                    <p class="font-semibold text-slate-700">Dasar Baku (Otomatis Sesuai Tata Naskah 2026):</p>
                    <p>1. Peraturan Menteri Keuangan No. 119 Tahun 2023</p>
                    <p>2. Peraturan Menteri Ketenagakerjaan RI Nomor 20 Tahun 2024</p>
                    <p>3. Keputusan Kuasa Pengguna Anggaran/Barang Sekretariat Jenderal Nomor 1/02/KU.04/I/2026</p>
                </div>

                <div>
                    <Label for="st_dasar_4" class="text-xs font-semibold text-slate-700">Dasar Hukum 4 (Opsional)</Label>
                    <Input
                        id="st_dasar_4"
                        bind:value={form.st_dasar_4}
                        placeholder="Contoh: DIPA Satuan Kerja Sekretariat Jenderal Tahun Anggaran 2026..."
                        class="mt-1 text-xs"
                    />
                    <p class="text-[10px] text-slate-400 mt-1">Kosongkan jika tidak ada dasar hukum tambahan (baris akan dihapus otomatis dari dokumen).</p>
                </div>

                <div>
                    <Label for="st_surat_undangan" class="text-xs font-semibold text-slate-700">Dasar Tambahan: Rujukan Surat Undangan (Opsional)</Label>
                    <Input
                        id="st_surat_undangan"
                        bind:value={form.st_surat_undangan}
                        placeholder="Contoh: Surat Undangan Gubernur/Bupati Nomor... tanggal..."
                        class="mt-1 text-xs"
                    />
                    <p class="text-[10px] text-slate-400 mt-1">Kosongkan jika surat tugas tidak berdasarkan undangan khusus.</p>
                </div>
            </div>

            <!-- 4. Pembebanan Anggaran & Penandatanganan -->
            <div class="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-4">
                <div class="flex items-center gap-2 pb-3 border-b border-slate-100">
                    <span class="flex h-6 w-6 items-center justify-center rounded-full bg-blue-100 text-blue-700 font-bold text-xs">4</span>
                    <div>
                        <h3 class="font-bold text-slate-800 text-sm sm:text-base">Pembebanan Anggaran & Pejabat Penandatangan</h3>
                    </div>
                </div>

                <div>
                    <Label for="st_dipa" class="text-xs font-semibold text-slate-700">Diktum Untuk Nomor 3 (Pembebanan Anggaran DIPA)</Label>
                    <textarea
                        id="st_dipa"
                        bind:value={form.st_dipa_pembebanan}
                        rows="2"
                        class="mt-1 block w-full rounded-xl border border-slate-200 bg-white p-3 text-xs text-slate-800 font-mono focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
                    ></textarea>
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div>
                        <Label for="st_ttd_an" class="text-xs font-semibold text-slate-700">Atas Nama Penandatangan</Label>
                        <Input id="st_ttd_an" bind:value={form.st_penandatangan_atas_nama} class="mt-1 text-xs" />
                    </div>
                    <div>
                        <Label for="st_ttd_jabatan" class="text-xs font-semibold text-slate-700">Jabatan Penandatangan</Label>
                        <Input id="st_ttd_jabatan" bind:value={form.st_penandatangan_jabatan} class="mt-1 text-xs" />
                    </div>
                    <div>
                        <Label for="st_ttd_nama" class="text-xs font-semibold text-slate-700">Nama Pejabat Penandatangan</Label>
                        <Input id="st_ttd_nama" bind:value={form.st_penandatangan_nama} class="mt-1 text-xs" />
                    </div>
                    <div>
                        <Label for="st_tempat" class="text-xs font-semibold text-slate-700">Kota Ditetapkan</Label>
                        <Input id="st_tempat" bind:value={form.st_tempat_penetapan} class="mt-1 text-xs" />
                    </div>
                </div>
            </div>
        </div>

        <!-- Right: Live Official Document Preview (5 cols) -->
        <div class="lg:col-span-5 space-y-4 sticky top-6">
            <div class="bg-white rounded-2xl border border-slate-200 shadow-md overflow-hidden">
                <!-- Header with View Switcher -->
                <div class="px-5 py-3.5 bg-slate-50 border-b border-slate-200 flex flex-wrap items-center justify-between gap-3">
                    <div class="flex items-center gap-1.5 bg-slate-200/70 p-1 rounded-xl">
                        <button
                            type="button"
                            class={cn(
                                "px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors flex items-center gap-1.5",
                                activePreviewMode === 'layout'
                                    ? "bg-white text-blue-700 shadow-sm"
                                    : "text-slate-600 hover:text-slate-900"
                            )}
                            on:click={() => switchPreviewMode('layout')}
                        >
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                            </svg>
                            Format Naskah (A4)
                        </button>
                        <button
                            type="button"
                            class={cn(
                                "px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors flex items-center gap-1.5",
                                activePreviewMode === 'pdf'
                                    ? "bg-white text-blue-700 shadow-sm"
                                    : "text-slate-600 hover:text-slate-900"
                            )}
                            on:click={() => switchPreviewMode('pdf')}
                        >
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
                            </svg>
                            Hasil Cetak (PDF Asli)
                        </button>
                    </div>

                    <div class="flex items-center gap-1.5">
                        {#if activePreviewMode === 'pdf'}
                            <button
                                type="button"
                                class="px-2.5 py-1.5 bg-white border border-slate-200 text-slate-700 hover:text-blue-600 rounded-lg text-xs font-medium shadow-sm transition-colors flex items-center gap-1"
                                on:click={loadPdfPreview}
                                disabled={isGeneratingPdf}
                                title="Segarkan Dokumen PDF"
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 {isGeneratingPdf ? 'animate-spin' : ''}" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                                </svg>
                                Segarkan
                            </button>
                        {/if}
                        <button
                            type="button"
                            class="px-2.5 py-1.5 bg-white border border-slate-200 text-slate-700 hover:text-indigo-600 rounded-lg text-xs font-medium shadow-sm transition-colors"
                            on:click={handleDownloadTemplateDocx}
                            title="Unduh File DOCX Asli"
                        >
                            DOCX
                        </button>
                        <button
                            type="button"
                            class="px-2.5 py-1.5 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-xs font-medium shadow-sm transition-colors"
                            on:click={handleOpenPDFTab}
                            title="Buka Dokumen PDF di Tab Baru"
                        >
                            PDF
                        </button>
                    </div>
                </div>

                <!-- Simulation parameters toolbar -->
                <div class="p-3 bg-slate-100/60 border-b border-slate-200/80 space-y-2 text-xs">
                    <div class="flex items-center gap-2">
                        <span class="text-slate-500 font-medium w-16 flex-shrink-0">Pimpinan:</span>
                        <select
                            bind:value={selectedSamplePimpinan}
                            class="flex-1 rounded-lg border-slate-200 bg-white py-1 px-2.5 text-xs font-semibold text-slate-800 focus:ring-1 focus:ring-blue-500"
                        >
                            {#each ($pimpinanStore || []) as p}
                                <option value={p.nama}>{p.nama} ({p.jabatan})</option>
                            {/each}
                        </select>
                    </div>
                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                        <div class="flex items-center gap-1.5">
                            <span class="text-slate-500 font-medium text-[11px] w-12 flex-shrink-0">Tujuan:</span>
                            <Input
                                bind:value={sampleTujuan}
                                class="h-7 text-xs bg-white"
                                placeholder="Kota, Provinsi"
                            />
                        </div>
                        <div class="flex items-center gap-1.5">
                            <span class="text-slate-500 font-medium text-[11px] w-14 flex-shrink-0">Tanggal:</span>
                            <Input
                                bind:value={sampleTanggal}
                                class="h-7 text-xs bg-white"
                                placeholder="Waktu pelaksanaan"
                            />
                        </div>
                    </div>
                </div>

                <!-- Mode 1: Authentic A4 Layout Mirroring Surat Tugas.docx -->
                {#if activePreviewMode === 'layout'}
                    <div class="p-4 sm:p-5 bg-slate-200/60 overflow-y-auto max-h-[750px] select-text">
                        <!-- A4 Document Canvas -->
                        <div class="bg-white shadow-xl mx-auto rounded-none border border-slate-300 p-8 sm:p-10 font-['Arial',sans-serif] text-slate-900 leading-normal space-y-3.5 transition-colors max-w-[760px]">
                            <!-- Official Kop Surat (Header Kemnaker 2026) -->
                            <div class="text-center space-y-0.5 border-b-[3px] border-double border-black pb-2.5 mb-4">
                                <img
                                    src="/garuda.png"
                                    alt="Lambang Garuda Pancasila"
                                    class="h-12 w-auto mx-auto mb-1.5 object-contain"
                                    loading="eager"
                                />
                                <h2 class="font-bold text-[13px] tracking-wide uppercase text-black font-['Arial',sans-serif] leading-tight">
                                    KEMENTERIAN KETENAGAKERJAAN REPUBLIK INDONESIA
                                </h2>
                                <p class="text-[9.5px] text-black font-['Arial',sans-serif] leading-snug">
                                    Jalan Jenderal Gatot Subroto Kaveling 51, Kelurahan Kuningan Timur, Kecamatan Setiabudi, Kota Jakarta Selatan, Provinsi DKI Jakarta 12950
                                </p>
                                <p class="text-[9.5px] text-black font-['Arial',sans-serif] leading-snug tracking-wider">
                                    www.kemnaker.go.id &nbsp;&nbsp;&nbsp;&nbsp; persuratan@kemnaker.go.id &nbsp;&nbsp;&nbsp;&nbsp; 1500630
                                </p>
                            </div>

                            <!-- Document Title & Standardized Number -->
                            <div class="text-center my-3.5 space-y-1">
                                <h3 class="font-bold text-[13px] tracking-widest uppercase text-black font-['Arial',sans-serif]">
                                    SURAT TUGAS
                                </h3>
                                <p class="text-[12px] font-['Arial',sans-serif] text-black tracking-normal">
                                    NOMOR &nbsp; {form.st_nomor_prefix} &nbsp;&nbsp; <span class="bg-amber-100 text-amber-900 font-bold px-1.5 py-0.5 rounded border border-amber-300 font-mono text-[11px]">{testNoUrut.trim() || '45'}</span> &nbsp;&nbsp; /{form.st_kode_klasifikasi}/<span class="bg-blue-100 text-blue-900 font-bold px-1 rounded font-mono text-[11px]">{currentMonthRoman}</span>/{form.st_tahun}
                                </p>
                            </div>

                            <!-- Menimbang Table (Border-free exact alignment) -->
                            <table class="w-full text-[11.5px] leading-[1.4] text-black border-collapse font-['Arial',sans-serif]">
                                <tbody>
                                    <tr class="align-top">
                                        <td class="w-[18%] font-normal">Menimbang</td>
                                        <td class="w-[3%] text-center">:</td>
                                        <td class="w-[4%] text-left">a.</td>
                                        <td class="text-justify">
                                            bahwa dalam rangka melaksanakan tugas dan fungsi Kementerian Ketenagakerjaan
                                            <span class="bg-blue-100 text-blue-900 px-1 py-0.5 rounded font-medium">{form.st_isi_menimbang}</span>,
                                            maka perlu dilaksanakan kunjungan kerja dari kegiatan tersebut;
                                        </td>
                                    </tr>
                                    <tr class="align-top">
                                        <td></td>
                                        <td></td>
                                        <td class="text-left">b.</td>
                                        <td class="text-justify">
                                            bahwa untuk itu perlu diterbitkan Surat Tugas Menteri Kementerian Ketenagakerjaan RI;
                                        </td>
                                    </tr>
                                </tbody>
                            </table>

                            <!-- Dasar Table -->
                            <table class="w-full text-[11.5px] leading-[1.4] text-black border-collapse font-['Arial',sans-serif]">
                                <tbody>
                                    <tr class="align-top">
                                        <td class="w-[18%] font-normal">Dasar</td>
                                        <td class="w-[3%] text-center">:</td>
                                        <td class="w-[4%] text-left">1.</td>
                                        <td class="text-justify">
                                            Peraturan Menteri Keuangan No. 119 Tahun 2023 tentang Perubahan PMK No. 113/PMK.05/2012 tentang Perjalanan Dinas dalam negeri bagi Pejabat Negara, Pegawai Negeri dan Pegawai Tidak Tetap;
                                        </td>
                                    </tr>
                                    <tr class="align-top">
                                        <td></td>
                                        <td></td>
                                        <td class="text-left">2.</td>
                                        <td class="text-justify">
                                            Peraturan Menteri Ketenagakerjaan RI Nomor 20 Tahun 2024 tentang Organisasi dan Tata Kerja Kementerian Ketenagakerjaan;
                                        </td>
                                    </tr>
                                    <tr class="align-top">
                                        <td></td>
                                        <td></td>
                                        <td class="text-left">3.</td>
                                        <td class="text-justify">
                                            Keputusan Kuasa Pengguna Anggaran/Barang Sekretariat Jenderal Nomor 1/02/KU.04/I/2026 tanggal 2 Januari 2026 tentang Pejabat Pembuat Komitmen DIPA Unit Sekretariat Jenderal Kementerian Ketenagakerjaan Tahun 2026;
                                        </td>
                                    </tr>
                                    {#if form.st_dasar_4}
                                        <tr class="align-top">
                                            <td></td>
                                            <td></td>
                                            <td class="text-left">4.</td>
                                            <td class="text-justify bg-emerald-50 text-emerald-950 p-1 rounded border border-emerald-200">
                                                {form.st_dasar_4}
                                            </td>
                                        </tr>
                                    {/if}
                                    {#if form.st_surat_undangan}
                                        <tr class="align-top">
                                            <td></td>
                                            <td></td>
                                            <td class="text-left">{form.st_dasar_4 ? '5.' : '4.'}</td>
                                            <td class="text-justify bg-purple-50 text-purple-950 p-1 rounded border border-purple-200">
                                                {form.st_surat_undangan}
                                            </td>
                                        </tr>
                                    {/if}
                                </tbody>
                            </table>

                            <!-- Menugaskan Header -->
                            <div class="text-center my-3">
                                <span class="font-bold text-[12px] text-black font-['Arial',sans-serif]">Menugaskan:</span>
                            </div>

                            <!-- Kepada & Untuk Table -->
                            <table class="w-full text-[11.5px] leading-[1.4] text-black border-collapse font-['Arial',sans-serif]">
                                <tbody>
                                    <!-- Kepada Row -->
                                    <tr class="align-top">
                                        <td class="w-[18%] font-normal">Kepada</td>
                                        <td class="w-[3%] text-center">:</td>
                                        <td colspan="2">
                                            <div class="grid grid-cols-[60px_15px_1fr] items-baseline text-[11.5px] leading-relaxed">
                                                <span>nama</span>
                                                <span class="text-center">:</span>
                                                <span class="font-bold text-black">{selectedPimpinanObj.nama}</span>
                                                <span>jabatan</span>
                                                <span class="text-center">:</span>
                                                <span>{selectedPimpinanObj.jabatan}</span>
                                            </div>
                                        </td>
                                    </tr>
                                    <!-- Spacer -->
                                    <tr>
                                        <td colspan="4" class="h-2"></td>
                                    </tr>
                                    <!-- Untuk Rows -->
                                    <tr class="align-top">
                                        <td class="w-[18%] font-normal">Untuk</td>
                                        <td class="w-[3%] text-center">:</td>
                                        <td class="w-[4%] text-left">1.</td>
                                        <td class="text-justify">
                                            melaksanakan pendampingan kunjungan kerja pimpinan dalam rangka {sampleKeperluan} bertempat di <span class="font-semibold">{sampleTujuan}</span>;
                                        </td>
                                    </tr>
                                    <tr class="align-top">
                                        <td></td>
                                        <td></td>
                                        <td class="text-left">2.</td>
                                        <td class="text-justify">
                                            dilaksanakan pada tanggal <span class="font-semibold">{sampleTanggal}</span>;
                                        </td>
                                    </tr>
                                    <tr class="align-top">
                                        <td></td>
                                        <td></td>
                                        <td class="text-left">3.</td>
                                        <td class="text-justify">
                                            biaya yang timbul sebagai akibat ditetapkan Surat Tugas ini dibebankan pada
                                            <span class="bg-amber-100 text-amber-900 px-1 py-0.5 rounded font-medium">{form.st_dipa_pembebanan}</span>;
                                        </td>
                                    </tr>
                                    <tr class="align-top">
                                        <td></td>
                                        <td></td>
                                        <td class="text-left">4.</td>
                                        <td class="text-justify">
                                            surat tugas ini berlaku sejak tanggal ditetapkan dengan ketentuan apabila dikemudian hari terdapat kekeliruan, akan diperbaiki sebagaimana mestinya.
                                        </td>
                                    </tr>
                                </tbody>
                            </table>

                            <!-- Penutup -->
                            <p class="text-[11.5px] leading-[1.4] text-black font-['Arial',sans-serif] text-justify my-3.5">
                                Demikian Surat Tugas ini dibuat untuk dilaksanakan dengan penuh tanggung jawab.
                            </p>

                            <!-- Official Signatory Block (Right Aligned Column) -->
                            <div class="mt-6 flex justify-end font-['Arial',sans-serif] text-[11.5px] leading-[1.35] text-black">
                                <div class="w-[50%] sm:w-[46%] text-left space-y-0.5 pl-4">
                                    <p>Ditetapkan di {form.st_tempat_penetapan}</p>
                                    <p>Pada tanggal {new Date().toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })}</p>
                                    <p class="font-normal">{form.st_penandatangan_atas_nama}</p>
                                    <p class="font-normal">{form.st_penandatangan_jabatan}</p>
                                    <!-- Signature Space -->
                                    <div class="h-16"></div>
                                    <p class="font-bold">{form.st_penandatangan_nama}</p>
                                </div>
                            </div>
                        </div>
                    </div>
                {:else}
                    <!-- Mode 2: Real PDF Output from Gotenberg -->
                    <div class="p-4 bg-slate-100 flex flex-col items-center justify-center min-h-[500px]">
                        {#if isGeneratingPdf}
                            <div class="flex flex-col items-center justify-center py-20 text-center space-y-3">
                                <div class="w-10 h-10 border-4 border-blue-600 border-t-transparent rounded-full animate-spin"></div>
                                <p class="text-sm font-semibold text-slate-800">Menyusun Dokumen Surat Tugas...</p>
                                <p class="text-xs text-slate-500 max-w-xs">Mengonversi template Surat Tugas.docx menjadi PDF resmi via Gotenberg Engine.</p>
                            </div>
                        {:else if pdfGenerationError}
                            <div class="flex flex-col items-center justify-center py-16 text-center space-y-3 max-w-sm">
                                <div class="p-3 bg-red-100 text-red-600 rounded-full">
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                                    </svg>
                                </div>
                                <p class="text-sm font-semibold text-slate-800">Gagal Memuat Pratinjau PDF</p>
                                <p class="text-xs text-slate-500">{pdfGenerationError}</p>
                                <button
                                    type="button"
                                    class="px-4 py-2 bg-blue-600 text-white text-xs font-semibold rounded-lg hover:bg-blue-700 transition-colors shadow-sm"
                                    on:click={loadPdfPreview}
                                >
                                    Coba Lagi
                                </button>
                            </div>
                        {:else if pdfPreviewUrl}
                            <div class="w-full h-[760px] rounded-xl overflow-hidden border border-slate-300 shadow-md bg-white">
                                <iframe
                                    src={pdfPreviewUrl}
                                    title="Pratinjau PDF Surat Tugas Kemnaker 2026"
                                    class="w-full h-full border-0"
                                ></iframe>
                            </div>
                        {/if}
                    </div>
                {/if}
            </div>
        </div>
    </div>

    <!-- Recent Surat Tugas Perjalanan Dinas -->
    <div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden mt-8">
        <div class="p-6 border-b border-slate-100 flex items-center justify-between">
            <div>
                <h3 class="font-bold text-slate-800 text-base">Dokumen Surat Tugas Perjalanan Dinas</h3>
                <p class="text-xs text-slate-500 mt-0.5">Daftar perjalanan dinas terbaru yang menggunakan format Surat Tugas Tata Naskah 2026</p>
            </div>
        </div>

        <div class="overflow-x-auto">
            <table class="w-full min-w-[760px] text-left text-xs text-slate-700">
                <thead class="bg-slate-50 text-[11px] font-bold text-slate-500  border-b border-slate-100">
                    <tr>
                        <th class="py-3 px-4">No. SPD</th>
                        <th class="py-3 px-4">Nomor Surat Tugas (Tata Naskah 2026)</th>
                        <th class="py-3 px-4">Pimpinan / Petugas</th>
                        <th class="py-3 px-4">Tujuan</th>
                        <th class="py-3 px-4 text-center">Aksi Dokumen</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                    {#if recentRecords.length === 0}
                        <tr>
                            <td colspan="5" class="py-8 text-center text-slate-400 italic">Belum ada data perjalanan dinas yang tercatat.</td>
                        </tr>
                    {:else}
                        {#each recentRecords as r (r.id)}
                            {@const parsedST = parseSuratTugasComponents(r.suratTugasNumber, r.startDate)}
                            <tr class="hover:bg-slate-50/70 transition-colors">
                                <td class="py-3 px-4 font-mono font-bold text-blue-700">{r.spd}</td>
                                <td class="py-3 px-4">
                                    {#if r.suratTugasNumber}
                                        <span class="font-mono font-semibold text-slate-900 bg-slate-100 px-2 py-1 rounded border border-slate-200">
                                            {formatSuratTugasKemnaker(r.suratTugasNumber, r.startDate)}
                                        </span>
                                    {:else}
                                        <span class="text-slate-400 italic">(Belum diinput)</span>
                                    {/if}
                                </td>
                                <td class="py-3 px-4">
                                    <p class="font-bold text-slate-900">{r.stakeholder || '-'}</p>
                                    <p class="text-[11px] text-slate-500">{r.employee?.name || '-'}</p>
                                </td>
                                <td class="py-3 px-4">
                                    <p class="font-medium text-slate-800">{r.location}</p>
                                    <p class="text-[10px] text-slate-400">{r.province}</p>
                                </td>
                                <td class="py-3 px-4 text-center">
                                    <div class="flex items-center justify-center gap-1.5">
                                        <a
                                            href={`/api/v1/records/${r.id}/surat-tugas-docx`}
                                            target="_blank"
                                            class="px-2 py-1 bg-white border border-slate-200 text-slate-700 hover:text-blue-600 rounded text-[11px] font-medium shadow-sm transition-colors"
                                            title="Unduh Surat Tugas DOCX"
                                        >
                                            DOCX
                                        </a>
                                        <a
                                            href={`/api/v1/records/${r.id}/surat-tugas-stream`}
                                            target="_blank"
                                            class="px-2 py-1 bg-blue-600 hover:bg-blue-700 text-white rounded text-[11px] font-medium shadow-sm transition-colors"
                                            title="Unduh / Cetak Surat Tugas PDF"
                                        >
                                            PDF
                                        </a>
                                    </div>
                                </td>
                            </tr>
                        {/each}
                    {/if}
                </tbody>
            </table>
        </div>
    </div>
</div>
