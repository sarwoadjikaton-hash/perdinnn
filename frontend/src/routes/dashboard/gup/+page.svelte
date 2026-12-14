<script lang="ts">
    import { onMount } from 'svelte';
    import {
        Info,
        Eye,
        FileDown,
        FileText,
        Pencil,
        Plus,
        Printer,
        ReceiptText,
        RefreshCcw,
        Search,
        Settings2,
        Trash2,
        Upload,
        X
    } from 'lucide-svelte';
    import { api } from '$lib/shared/api';
    import { userStore } from '$lib/features/auth/store';
    import SkeletonTable from '$lib/shared/ui/loader/SkeletonTable.svelte';
    import { toast } from '$lib/shared/stores/toast';
    import TravelDatePicker from '$lib/shared/ui/date-picker/TravelDatePicker.svelte';

    type AccountCodeOption = {
        id: string;
        code: string;
        mak: string;
        description?: string;
    };

    type ProcurementType = {
        id: string;
        name: string;
        accountCodeId?: string;
        accountCode: string;
        mak: string;
    };

    type FundingSource = {
        id: string;
        year: number;
        monthNumber: number;
        monthName: string;
        gupLabel: string;
    };

    type GupRow = {
        id: string;
        businessId: string;
        paymentDescription: string;
        procurementTypeId: string;
        procurementTypeName: string;
        accountCode: string;
        mak: string;
        fundingSourceId?: string | null;
        fundingSourceLabel: string;
        valueAmount: number;
        paidAmount: number;
        taxAmount: number;
        differenceAmount: number;
        receiptDate: string;
        recipient: string;
        pum: string;
        documentOriginalName?: string;
        documentMime?: string;
        documentSize?: number;
        documentUrl?: string;
        createdAt?: string;
        updatedAt?: string;
    };

    type GupForm = {
        paymentDescription: string;
        procurementTypeId: string;
        fundingSourceId: string;
        valueAmount: number;
        paidAmount: number;
        taxAmount: number;
        receiptDate: string;
        recipient: string;
        pum: string;
        document: File | null;
    };

    const months = [
        ['01', 'Januari'],
        ['02', 'Februari'],
        ['03', 'Maret'],
        ['04', 'April'],
        ['05', 'Mei'],
        ['06', 'Juni'],
        ['07', 'Juli'],
        ['08', 'Agustus'],
        ['09', 'September'],
        ['10', 'Oktober'],
        ['11', 'November'],
        ['12', 'Desember']
    ];

    const emptyForm = (): GupForm => ({
        paymentDescription: '',
        procurementTypeId: '',
        fundingSourceId: '',
        valueAmount: 0,
        paidAmount: 0,
        taxAmount: 0,
        receiptDate: new Date().toISOString().slice(0, 10),
        recipient: '',
        pum: '',
        document: null
    });

    let rows: GupRow[] = [];
    let procurementTypes: ProcurementType[] = [];
    let accountCodes: AccountCodeOption[] = [];
    let fundingSources: FundingSource[] = [];
    let loading = true;
    let saving = false;
    let loadError = '';

    $: canManageProcurement = ['super_admin', 'tim_keuangan'].includes(
        ($userStore?.role || '').toLowerCase()
    );

    // Modal Kelola Jenis Pengadaan (khusus Super Admin & Tim Keuangan)
    let procurementModalOpen = false;
    let savingProcurement = false;
    let editingProcurementId: string | null = null;
    let selectAfterProcurementCreate = false;
    let ptForm = {
        name: '',
        accountCode: '',
        mak: ''
    };


    let searchQuery = '';
    let procurementFilter = '';
    let monthFilter = '';

    let formOpen = false;
    let detailOpen = false;
    let deleteOpen = false;
    let editingId: string | null = null;
    let selectedRow: GupRow | null = null;
    let form: GupForm = emptyForm();
    let fileInput: HTMLInputElement;

    $: selectedProcurement = procurementTypes.find(
        (item) => item.id === form.procurementTypeId
    );

    $: formDifference = form.valueAmount - form.paidAmount - form.taxAmount;

    function getRowTimestamp(row: GupRow): number {
        const value = row.createdAt || row.receiptDate || '';
        const timestamp = new Date(value).getTime();
        return Number.isNaN(timestamp) ? 0 : timestamp;
    }

    $: sortedRows = [...rows].sort((firstRow, secondRow) => {
        const timeDifference =
            getRowTimestamp(secondRow) - getRowTimestamp(firstRow);

        if (timeDifference !== 0) {
            return timeDifference;
        }

        return (firstRow.businessId || '').localeCompare(
            secondRow.businessId || ''
        );
    });

    $: filteredRows = sortedRows.filter((row) => {
        const normalizedSearch = searchQuery.trim().toLowerCase();
        const matchSearch =
            normalizedSearch === '' ||
            row.businessId?.toLowerCase().includes(normalizedSearch) ||
            row.paymentDescription?.toLowerCase().includes(normalizedSearch) ||
            row.procurementTypeName?.toLowerCase().includes(normalizedSearch) ||
            row.fundingSourceLabel?.toLowerCase().includes(normalizedSearch) ||
            row.recipient?.toLowerCase().includes(normalizedSearch) ||
            row.pum?.toLowerCase().includes(normalizedSearch) ||
            row.accountCode?.toLowerCase().includes(normalizedSearch) ||
            row.mak?.toLowerCase().includes(normalizedSearch);

        const matchProcurement =
            procurementFilter === '' || row.procurementTypeId === procurementFilter;

        const matchMonth =
            monthFilter === '' || row.receiptDate?.slice(5, 7) === monthFilter;

        return matchSearch && matchProcurement && matchMonth;
    });

    onMount(() => {
        loadPage();
    });

    async function loadPage() {
        loading = true;
        loadError = '';

        try {
            const client = api as any;
            const [transactionResult, masterResult] = await Promise.all([
                client.getGupTransactions(),
                client.getGupMaster(new Date().getFullYear())
            ]);

            rows = Array.isArray(transactionResult)
                ? transactionResult
                : transactionResult?.data ?? [];

            procurementTypes = masterResult?.procurementTypes ?? [];
            accountCodes = masterResult?.accountCodes ?? [];
            fundingSources = masterResult?.fundingSources ?? [];
        } catch (error) {
            loadError = error instanceof Error ? error.message : 'Data GUP gagal dimuat.';
            toast.error(loadError);
        } finally {
            loading = false;
        }
    }

    function resetFilters() {
        searchQuery = '';
        procurementFilter = '';
        monthFilter = '';
    }

    function resetProcurementForm() {
        editingProcurementId = null;
        ptForm = {
            name: '',
            accountCode: '',
            mak: ''
        };
    }

    function openProcurementManager(autoSelectInGupForm = false) {
        if (!canManageProcurement) return;
        selectAfterProcurementCreate = autoSelectInGupForm;
        resetProcurementForm();
        procurementModalOpen = true;
    }

    function startEditProcurementType(item: ProcurementType) {
        editingProcurementId = item.id;
        ptForm = {
            name: item.name,
            accountCode: item.accountCode,
            mak: item.mak
        };
    }

    function prefillAccountCode(ac: AccountCodeOption) {
        ptForm = {
            ...ptForm,
            accountCode: ac.code,
            mak: ac.mak
        };
    }

    async function refreshMasterOnly() {
        const masterResult = await api.getGupMaster(new Date().getFullYear());
        procurementTypes = masterResult?.procurementTypes ?? [];
        accountCodes = masterResult?.accountCodes ?? [];
        fundingSources = masterResult?.fundingSources ?? [];
    }

    async function saveProcurementType() {
        if (savingProcurement || !canManageProcurement) return;
        const cleanName = ptForm.name.trim();
        const cleanCode = ptForm.accountCode.trim();
        const cleanMak = ptForm.mak.trim();
        if (!cleanName) {
            toast.error('Nama jenis pengadaan wajib diisi.');
            return;
        }
        if (!cleanCode) {
            toast.error('Kode akun wajib diisi.');
            return;
        }
        if (!cleanMak) {
            toast.error('Nomor MAK wajib diisi.');
            return;
        }

        const payload = {
            name: cleanName,
            accountCode: cleanCode,
            mak: cleanMak
        };

        savingProcurement = true;
        try {
            let saved: ProcurementType;
            if (editingProcurementId) {
                saved = await api.updateGupProcurementType(editingProcurementId, payload);
                toast.success(`Jenis pengadaan "${saved.name}" berhasil diperbarui.`);
            } else {
                saved = await api.createGupProcurementType(payload);
                toast.success(`Jenis pengadaan "${saved.name}" berhasil ditambahkan.`);
                if (selectAfterProcurementCreate && formOpen) {
                    form.procurementTypeId = saved.id;
                    procurementModalOpen = false;
                }
            }
            await refreshMasterOnly();
            resetProcurementForm();
        } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menyimpan jenis pengadaan.');
        } finally {
            savingProcurement = false;
        }
    }

    async function removeProcurementType(item: ProcurementType) {
        if (savingProcurement || !canManageProcurement) return;
        savingProcurement = true;
        try {
            await api.deleteGupProcurementType(item.id);
            await refreshMasterOnly();
            if (form.procurementTypeId === item.id) {
                form.procurementTypeId = '';
            }
            toast.success(`Jenis pengadaan "${item.name}" berhasil dihapus.`);
        } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menghapus jenis pengadaan.');
        } finally {
            savingProcurement = false;
        }
    }



    function openAddForm() {
        editingId = null;
        selectedRow = null;
        form = emptyForm();

        if (fileInput) {
            fileInput.value = '';
        }

        formOpen = true;
    }

    function openEditForm(row: GupRow) {
        editingId = row.id;
        selectedRow = row;

        form = {
            paymentDescription: row.paymentDescription ?? '',
            procurementTypeId: row.procurementTypeId ?? '',
            fundingSourceId: row.fundingSourceId ?? '',
            valueAmount: Number(row.valueAmount ?? 0),
            paidAmount: Number(row.paidAmount ?? 0),
            taxAmount: Number(row.taxAmount ?? 0),
            receiptDate: row.receiptDate?.slice(0, 10) ?? '',
            recipient: row.recipient ?? '',
            pum: row.pum ?? '',
            document: null
        };

        if (fileInput) {
            fileInput.value = '';
        }

        detailOpen = false;
        formOpen = true;
    }

    function closeForm(force = false) {
        if (saving && !force) {
            return;
        }

        formOpen = false;
        editingId = null;
        selectedRow = null;
        form = emptyForm();

        if (fileInput) {
            fileInput.value = '';
        }
    }

    function openDetail(row: GupRow) {
        selectedRow = row;
        detailOpen = true;
    }

    function confirmDelete(row: GupRow) {
        selectedRow = row;
        deleteOpen = true;
    }

    function parseCurrency(value: string): number {
        return Number(value.replace(/\D/g, '')) || 0;
    }

    function formatNumber(value: number): string {
        return new Intl.NumberFormat('id-ID').format(Number(value || 0));
    }

    function formatRupiah(value: number): string {
        return new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            maximumFractionDigits: 0
        }).format(Number(value || 0));
    }

    function formatDate(value: string): string {
        if (!value) return '-';
        const date = new Date(`${value.slice(0, 10)}T00:00:00`);
        if (Number.isNaN(date.getTime())) return value;
        return new Intl.DateTimeFormat('id-ID', {
            day: '2-digit',
            month: 'long',
            year: 'numeric'
        }).format(date);
    }

    function formatFileSize(size = 0): string {
        if (!size) return '';
        if (size < 1024) return `${size} B`;
        if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
        return `${(size / (1024 * 1024)).toFixed(2)} MB`;
    }

    function handleFileChange(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const file = input.files?.[0] ?? null;

        if (!file) {
            form.document = null;
            return;
        }

        const validMime = !file.type || ['application/pdf', 'image/jpeg', 'image/pjpeg'].includes(file.type);
        const validExtension = /\.(pdf|jpe?g)$/i.test(file.name);

        if (!validMime || !validExtension) {
            toast.error('Dokumen hanya boleh berupa PDF, JPG, atau JPEG.');
            input.value = '';
            form.document = null;
            return;
        }

        if (file.size > 5 * 1024 * 1024) {
            toast.error('Ukuran dokumen maksimal 5 MB.');
            input.value = '';
            form.document = null;
            return;
        }

        form.document = file;
    }

    function validateForm(): boolean {
        if (!form.paymentDescription.trim()) {
            toast.error('Pembayaran wajib diisi.');
            return false;
        }

        if (!form.procurementTypeId) {
            toast.error('Jenis pengadaan wajib dipilih.');
            return false;
        }

        if (!form.fundingSourceId) {
            toast.error('Sumber dana wajib dipilih.');
            return false;
        }

        if (!form.receiptDate) {
            toast.error('Tanggal kwitansi wajib diisi.');
            return false;
        }

        if (!form.recipient.trim()) {
            toast.error('Penerima wajib diisi.');
            return false;
        }

        if (!form.pum.trim()) {
            toast.error('PUM wajib diisi.');
            return false;
        }

        return true;
    }

    function buildFormData(): FormData {
        const data = new FormData();
        data.append('paymentDescription', form.paymentDescription.trim());
        data.append('procurementTypeId', form.procurementTypeId);
        data.append('fundingSourceId', form.fundingSourceId);
        data.append('valueAmount', String(form.valueAmount));
        data.append('paidAmount', String(form.paidAmount));
        data.append('taxAmount', String(form.taxAmount));
        data.append('receiptDate', form.receiptDate);
        data.append('recipient', form.recipient.trim());
        data.append('pum', form.pum.trim());

        if (form.document) {
            data.append('document', form.document, form.document.name);
        }

        return data;
    }

    async function saveGup() {
        if (!validateForm()) {
            return;
        }

        const currentEditingId = editingId;
        const isEditing = Boolean(currentEditingId);

        saving = true;

        try {
            const client = api as any;

            if (isEditing && currentEditingId) {
                await client.updateGup(
                    currentEditingId,
                    buildFormData()
                );
            } else {
                await client.createGup(
                    buildFormData()
                );
            }

            const successMessage = isEditing
                ? 'Data GUP berhasil diperbarui.'
                : 'Data GUP berhasil ditambahkan.';

            await loadPage();

            saving = false;
            closeForm(true);
            toast.success(successMessage);
        } catch (error) {
            saving = false;

            const message =
                error instanceof Error
                    ? error.message
                    : 'Data GUP gagal disimpan.';

            toast.error(message);
        }
    }

    async function deleteGup() {
        if (!selectedRow) return;
        saving = true;

        try {
            await (api as any).deleteGup(selectedRow.id);
            toast.success('Data GUP berhasil dihapus.');
            deleteOpen = false;
            selectedRow = null;
            await loadPage();
        } catch (error) {
            toast.error(error instanceof Error ? error.message : 'Data GUP gagal dihapus.');
        } finally {
            saving = false;
        }
    }

    function printPage() {
        window.print();
    }

    function escapeHtml(value: unknown): string {
        return String(value ?? '')
            .replaceAll('&', '&amp;')
            .replaceAll('<', '&lt;')
            .replaceAll('>', '&gt;')
            .replaceAll('"', '&quot;')
            .replaceAll("'", '&#039;');
    }

    function openGupPrintWindow(title: string, body: string) {
        const printWindow = window.open('', '_blank', 'width=900,height=720');
        if (!printWindow) {
            toast.error('Pop-up cetak diblokir oleh browser.');
            return;
        }
        printWindow.document.open();
        printWindow.document.write(`<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<title>${escapeHtml(title)}</title>
{#if procurementModalOpen && canManageProcurement}
    <div
        class="fixed inset-0 z-[110] flex items-center justify-center bg-slate-950/60 p-4"
        role="presentation"
        on:click={(event) => {
            if (event.currentTarget === event.target && !savingProcurement) {
                procurementModalOpen = false;
            }
        }}
    >
        <div
            class="max-h-[90vh] w-full max-w-3xl overflow-y-auto rounded-2xl bg-white shadow-[0_8px_24px_rgba(28,25,23,0.14)]"
            role="dialog"
            aria-modal="true"
            aria-labelledby="procurementModalTitle"
        >
            <div class="sticky top-0 z-10 flex items-center justify-between border-b border-slate-200 bg-white px-6 py-4">
                <div>
                    <p class="text-xs font-semibold text-[#111827]">Master Pengadaan GUP</p>
                    <h2 id="procurementModalTitle" class="text-lg font-bold text-slate-900">
                        Kelola Jenis Pengadaan &amp; Kode Akun
                    </h2>
                </div>
                <button
                    type="button"
                    disabled={savingProcurement}
                    on:click={() => (procurementModalOpen = false)}
                    class="rounded-lg p-2 text-slate-500 hover:bg-slate-100 cursor-pointer"
                    aria-label="Tutup modal jenis pengadaan"
                >
                    <X size={18} />
                </button>
            </div>

            <div class="p-6 space-y-6">
                <form class="rounded-xl border border-slate-200 bg-slate-50/70 p-4 space-y-4" on:submit|preventDefault={saveProcurementType}>
                    <div class="flex items-center justify-between gap-2">
                        <h3 class="text-sm font-bold text-slate-800">
                            {editingProcurementId ? 'Ubah Jenis Pengadaan' : 'Tambah Jenis Pengadaan Baru'}
                        </h3>
                        {#if editingProcurementId}
                            <button
                                type="button"
                                on:click={resetProcurementForm}
                                class="text-xs font-semibold text-slate-500 hover:text-slate-800 cursor-pointer"
                            >
                                Batal Ubah
                            </button>
                        {/if}
                    </div>

                    <div>
                        <label for="ptNameInput" class="mb-1.5 block text-xs font-semibold text-slate-600">
                            Nama Jenis Pengadaan *
                        </label>
                        <input
                            id="ptNameInput"
                            type="text"
                            bind:value={ptForm.name}
                            maxlength={150}
                            disabled={savingProcurement}
                            placeholder="Contoh: Belanja ATK Protokol / Sewa Zoom / Pemeliharaan AC"
                            class="w-full h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-800 focus:border-[#1F3FBF] focus:outline-none"
                        />
                    </div>

                    <div class="space-y-3">
                        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                            <div>
                                <label for="ptNewCode" class="mb-1.5 block text-xs font-semibold text-slate-600">Kode Akun *</label>
                                <input
                                    id="ptNewCode"
                                    type="text"
                                    bind:value={ptForm.accountCode}
                                    disabled={savingProcurement}
                                    placeholder="Contoh: S.521119"
                                    class="w-full h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm font-mono text-slate-800 focus:border-[#1F3FBF] focus:outline-none"
                                />
                            </div>
                            <div>
                                <label for="ptNewMak" class="mb-1.5 block text-xs font-semibold text-slate-600">Nomor MAK *</label>
                                <input
                                    id="ptNewMak"
                                    type="text"
                                    bind:value={ptForm.mak}
                                    disabled={savingProcurement}
                                    placeholder="Contoh: 2158.01.WA.2158.EBA.994.002.S.521119"
                                    class="w-full h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm font-mono text-slate-800 focus:border-[#1F3FBF] focus:outline-none"
                                />
                            </div>
                        </div>

                        {#if accountCodes.length > 0}
                            <div class="space-y-1.5">
                                <span class="block text-[11px] text-slate-500">Isi cepat dari kode akun yang sudah tersimpan (opsional):</span>
                                <div class="flex flex-wrap gap-1.5">
                                    {#each accountCodes as ac (ac.id)}
                                        <button
                                            type="button"
                                            disabled={savingProcurement}
                                            on:click={() => prefillAccountCode(ac)}
                                            class="rounded-md border px-2 py-1 text-[11px] font-mono transition-colors cursor-pointer {ptForm.accountCode === ac.code
                                                ? 'border-[#1F3FBF] bg-blue-50 text-[#111827] font-semibold'
                                                : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'}"
                                            title={ac.mak}
                                        >
                                            {ac.code}
                                        </button>
                                    {/each}
                                </div>
                            </div>
                        {/if}
                    </div>

                    <div class="flex justify-end">
                        <button
                            type="submit"
                            disabled={savingProcurement}
                            class="inline-flex h-9 items-center gap-1.5 rounded-lg bg-[#1F3FBF] px-4 text-xs font-semibold text-white hover:bg-[#173199] disabled:opacity-50 cursor-pointer"
                        >
                            <Plus size={14} />
                            {savingProcurement ? 'Menyimpan...' : editingProcurementId ? 'Simpan Perubahan' : 'Simpan Jenis Pengadaan'}
                        </button>
                    </div>
                </form>

                <div class="space-y-2">
                    <h3 class="text-xs font-bold uppercase tracking-wider text-slate-500">
                        Daftar Jenis Pengadaan Aktif ({procurementTypes.length})
                    </h3>
                    <div class="divide-y divide-slate-100 rounded-xl border border-slate-200 bg-white max-h-[300px] overflow-y-auto">
                        {#each procurementTypes as item (item.id)}
                            <div class="flex items-center justify-between gap-3 px-4 py-2.5 text-sm">
                                <div class="min-w-0">
                                    <p class="font-semibold text-slate-800 truncate">{item.name}</p>
                                    <p class="text-xs font-mono text-slate-500 truncate">{item.accountCode} • {item.mak}</p>
                                </div>
                                <div class="flex items-center gap-1.5 shrink-0">
                                    <button
                                        type="button"
                                        disabled={savingProcurement}
                                        on:click={() => startEditProcurementType(item)}
                                        class="rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-50 cursor-pointer"
                                    >
                                        Ubah
                                    </button>
                                    <button
                                        type="button"
                                        disabled={savingProcurement}
                                        on:click={() => removeProcurementType(item)}
                                        class="rounded-md border border-red-200 bg-red-50 px-2.5 py-1 text-xs font-semibold text-red-600 hover:bg-red-100 cursor-pointer"
                                    >
                                        Hapus
                                    </button>
                                </div>
                            </div>
                        {/each}
                    </div>
                </div>
            </div>
        </div>
    </div>
{/if}

<style>
  body { font-family: Arial, sans-serif; color: #0f172a; margin: 32px; font-size: 13px; }
  .header { text-align: center; border-bottom: 2px solid #0f172a; padding-bottom: 12px; margin-bottom: 20px; }
  .header h1 { margin: 0; font-size: 16px; text-transform: uppercase; letter-spacing: 0.5px; }
  .header p { margin: 4px 0 0; font-size: 12px; color: #475569; }
  table { width: 100%; border-collapse: collapse; margin: 14px 0; }
  th, td { border: 1px solid #cbd5e1; padding: 8px 10px; text-align: left; }
  th { background: #f8fafc; width: 220px; font-weight: 600; }
  .num { text-align: right; font-variant-numeric: tabular-nums; }
  .signs { display: grid; grid-template-columns: 1fr 1fr; gap: 36px; margin-top: 40px; text-align: center; }
  .sign-space { height: 68px; }
  .actions { margin-bottom: 18px; }
  @media print { .actions { display: none; } body { margin: 14mm; } }
</style>
</head>
<body>
  <div class="actions"><button onclick="window.print()">Cetak</button></div>
  ${body}
</body>
</html>`);
        printWindow.document.close();
        printWindow.focus();
    }

    function printKwitansi(row: GupRow) {
        openGupPrintWindow(
            `Kwitansi ${row.businessId}`,
            `<div class="header">
                <h1>Kuitansi / Bukti Pembayaran GUP</h1>
                <p>Nomor: ${escapeHtml(row.businessId)} &bull; Tahun Anggaran ${escapeHtml(row.receiptDate?.slice(0, 4) || new Date().getFullYear())}</p>
            </div>
            <table>
                <tr><th>Telah Diterima Dari</th><td>Kuasa Pengguna Anggaran / Bendahara Pengeluaran</td></tr>
                <tr><th>Uang Sejumlah (Nilai)</th><td class="num"><strong>${escapeHtml(formatRupiah(row.valueAmount))}</strong></td></tr>
                <tr><th>Jumlah Dibayarkan</th><td class="num">${escapeHtml(formatRupiah(row.paidAmount))}</td></tr>
                <tr><th>Pajak</th><td class="num">${escapeHtml(formatRupiah(row.taxAmount))}</td></tr>
                <tr><th>Selisih</th><td class="num">${escapeHtml(formatRupiah(row.differenceAmount))}</td></tr>
                <tr><th>Untuk Pembayaran</th><td>${escapeHtml(row.paymentDescription)}</td></tr>
                <tr><th>Jenis Pengadaan / Akun</th><td>${escapeHtml(row.procurementTypeName || '-')} (${escapeHtml(row.accountCode || '-')} / MAK ${escapeHtml(row.mak || '-')})</td></tr>
                <tr><th>Sumber Dana</th><td>${escapeHtml(row.fundingSourceLabel || '-')}</td></tr>
                <tr><th>Tanggal Kwitansi</th><td>${escapeHtml(formatDate(row.receiptDate))}</td></tr>
            </table>
            <div class="signs">
                <div>
                    <div>Pemegang Uang Muka (PUM)</div>
                    <div class="sign-space"></div>
                    <div><strong>${escapeHtml(row.pum || '-')}</strong></div>
                </div>
                <div>
                    <div>Jakarta, ${escapeHtml(formatDate(row.receiptDate))}<br>Yang Menerima</div>
                    <div class="sign-space"></div>
                    <div><strong>${escapeHtml(row.recipient || '-')}</strong></div>
                </div>
            </div>`
        );
    }

    function printSpby(row: GupRow) {
        openGupPrintWindow(
            `SPBY ${row.businessId}`,
            `<div class="header">
                <h1>Surat Perintah Bayar (SPBY)</h1>
                <p>Nomor Referensi: ${escapeHtml(row.businessId)} &bull; ${escapeHtml(row.fundingSourceLabel || '-')}</p>
            </div>
            <p>Saya yang bertanda tangan di bawah ini selaku Pejabat Pembuat Komitmen memerintahkan kepada Bendahara Pengeluaran untuk melakukan pembayaran sejumlah tersebut di bawah ini:</p>
            <table>
                <tr><th>Kepada (Penerima)</th><td><strong>${escapeHtml(row.recipient || '-')}</strong></td></tr>
                <tr><th>Pemegang Uang Muka (PUM)</th><td>${escapeHtml(row.pum || '-')}</td></tr>
                <tr><th>Uraian Pembayaran</th><td>${escapeHtml(row.paymentDescription)}</td></tr>
                <tr><th>Kode Akun / MAK</th><td>${escapeHtml(row.accountCode || '-')} / ${escapeHtml(row.mak || '-')} (${escapeHtml(row.procurementTypeName || '-')})</td></tr>
                <tr><th>Sumber Dana</th><td>${escapeHtml(row.fundingSourceLabel || '-')}</td></tr>
                <tr><th>Tanggal Pembayaran</th><td>${escapeHtml(formatDate(row.receiptDate))}</td></tr>
                <tr><th>Nilai Tagihan</th><td class="num">${escapeHtml(formatRupiah(row.valueAmount))}</td></tr>
                <tr><th>Potongan Pajak</th><td class="num">${escapeHtml(formatRupiah(row.taxAmount))}</td></tr>
                <tr><th>Jumlah Dibayarkan</th><td class="num"><strong>${escapeHtml(formatRupiah(row.paidAmount))}</strong></td></tr>
            </table>
            <div class="signs">
                <div>
                    <div>Setuju Dibayar,<br>Pejabat Pembuat Komitmen</div>
                    <div class="sign-space"></div>
                    <div>________________________</div>
                </div>
                <div>
                    <div>Lunas Dibayar,<br>Bendahara Pengeluaran</div>
                    <div class="sign-space"></div>
                    <div>________________________</div>
                </div>
            </div>`
        );
    }
</script>

<svelte:head>
    <title>Pengajuan GUP | SIPERDIN</title>
</svelte:head>

<main class="space-y-6">
    <section class="rounded-xl border border-[#DDE1EA] bg-white p-6 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
        <div class="flex flex-col gap-4 xl:flex-row xl:items-center xl:justify-between">
            <div>
                <p class="text-xs font-medium text-slate-500">Belanja Operasional • Ganti Uang Persediaan</p>
                <h1 class="mt-1 text-2xl font-semibold text-slate-900 tracking-tight">Pengajuan GUP</h1>
                <p class="mt-1.5 max-w-2xl text-sm text-slate-500">
                    Catat pengajuan GUP, periksa rincian, lalu cetak kuitansi dan SPBY
                </p>
            </div>

            <div class="flex flex-col gap-2.5 sm:flex-row print:hidden">
                {#if canManageProcurement}
                    <button
                        type="button"
                        class="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-blue-200 bg-blue-50 px-4 text-sm font-medium text-[#111827] hover:bg-blue-100 transition-colors cursor-pointer"
                        on:click={() => openProcurementManager(false)}
                    >
                        <Settings2 size={16} />
                        Kelola Jenis Pengadaan
                    </button>
                {/if}

                <button
                    type="button"
                    class="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-slate-200 bg-white px-4 text-sm font-medium text-slate-700 hover:bg-slate-50 transition-colors cursor-pointer"
                    on:click={printPage}
                >
                    <Printer size={16} />
                    Cetak Rekapitulasi
                </button>

                <button
                    type="button"
                    class="inline-flex h-10 items-center justify-center gap-2 rounded-lg bg-[#1F3FBF] px-4 text-sm font-medium text-white hover:bg-[#173199] transition-colors cursor-pointer"
                    on:click={openAddForm}
                >
                    <Plus size={16} />
                    Tambah GUP
                </button>
            </div>
        </div>
    </section>

    <section class="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <div class="flex flex-col gap-3 border-b border-slate-200 px-6 py-5 sm:flex-row sm:items-center sm:justify-between">
            <div>
                <h2 class="text-lg font-bold text-slate-900">Tabel Pengajuan GUP</h2>
                <p class="text-sm text-slate-500">Kode akun dan MAK terisi mengikuti jenis pengadaan yang dipilih</p>
            </div>
            <div class="flex items-center gap-2 text-sm text-slate-500 print:hidden">
                <Info size={17} class="text-blue-500" />
                <span>Klik Lihat untuk melihat rincian dan mengubah data.</span>
            </div>
        </div>

        <div class="grid grid-cols-1 gap-3 border-b border-slate-200 bg-slate-50/70 px-6 py-4 md:grid-cols-2 xl:grid-cols-4 print:hidden">
            <div>
                <label for="filterJenis" class="mb-1.5 block text-[11px] font-semibold  text-slate-500">Jenis Pengadaan</label>
                <select id="filterJenis" bind:value={procurementFilter} class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none transition focus:border-[#1F3FBF] focus:ring-2 focus:ring-blue-100">
                    <option value="">Semua Jenis Pengadaan</option>
                    {#each procurementTypes as item}
                        <option value={item.id}>{item.name}</option>
                    {/each}
                </select>
            </div>

            <div>
                <label for="filterBulan" class="mb-1.5 block text-[11px] font-semibold  text-slate-500">Bulan Transaksi</label>
                <select id="filterBulan" bind:value={monthFilter} class="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none transition focus:border-[#1F3FBF] focus:ring-2 focus:ring-blue-100">
                    <option value="">Semua Bulan</option>
                    {#each months as month}
                        <option value={month[0]}>{month[1]}</option>
                    {/each}
                </select>
            </div>

            <div>
                <label for="searchGup" class="mb-1.5 block text-[11px] font-semibold  text-slate-500">Pencarian</label>
                <div class="relative">
                    <Search size={16} class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
                    <input id="searchGup" bind:value={searchQuery} type="search" placeholder="Cari pembayaran, penerima, PUM, akun..." class="h-10 w-full rounded-lg border border-slate-200 bg-white pl-9 pr-3 text-sm text-slate-700 outline-none transition focus:border-[#1F3FBF] focus:ring-2 focus:ring-blue-100" />
                </div>
            </div>

            <div class="flex items-end gap-2.5">
                <button type="button" on:click={resetFilters} class="inline-flex h-10 flex-1 items-center justify-center gap-2 rounded-lg border border-slate-200 bg-white px-4 text-sm font-semibold text-slate-700 transition hover:bg-slate-50">
                    <RefreshCcw size={15} />
                    Atur Ulang Filter
                </button>
                <div class="inline-flex h-10 min-w-24 items-center justify-center rounded-lg bg-slate-900 px-3 font-mono text-xs font-semibold text-white tabular-nums">
                    {filteredRows.length} data
                </div>
            </div>
        </div>

        {#if loadError}
            <div class="m-6 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">
                {loadError}
                <button type="button" class="ml-2 font-bold underline" on:click={loadPage}>Muat ulang</button>
            </div>
        {/if}

        <div class="bg-white overflow-hidden relative flex flex-col">
    <div class="overflow-x-auto w-full relative">
        <table class="w-full min-w-[980px] text-sm text-left relative border-collapse">
            <thead
                class="bg-[#F4F5F7] sticky top-0 z-20 border-b border-[#DDE1EA] text-xs font-medium text-[#475569]"
            >
                <tr>
                    <th
                        class="w-[60px] min-w-[60px] bg-[#F4F5F7] py-3 px-4 font-medium"
                    >
                        No
                    </th>

                    <th
                        class="min-w-[230px] bg-[#F4F5F7] py-3 px-4 font-medium"
                    >
                        Pembayaran
                    </th>

                    <th
                        class="min-w-[130px] bg-[#F4F5F7] py-3 px-4 text-right font-medium"
                    >
                        Nilai
                    </th>

                    <th
                        class="min-w-[135px] bg-[#F4F5F7] py-3 px-4 text-right font-medium"
                    >
                        Dibayarkan
                    </th>

                    <th
                        class="min-w-[110px] bg-[#F4F5F7] py-3 px-4 text-right font-medium"
                    >
                        Pajak
                    </th>

                    <th
                        class="min-w-[110px] bg-[#F4F5F7] py-3 px-4 text-right font-medium"
                    >
                        Selisih
                    </th>

                    <th
                        class="min-w-[130px] bg-[#F4F5F7] py-3 px-4 font-medium"
                    >
                        Tanggal
                    </th>

                    <th
                        class="w-[170px] min-w-[170px] bg-[#F4F5F7] py-3 px-4 text-center font-medium print:hidden"
                    >
                        Aksi
                    </th>
                </tr>
            </thead>

            <tbody class="divide-y divide-[#EAEDF2]">
                {#if loading}
                    <tr>
                        <td colspan="8" class="p-0">
                            <SkeletonTable rows={6} />
                        </td>
                    </tr>
                {:else if filteredRows.length === 0}
                    <tr>
                        <td colspan="8" class="p-0">
                            <div
                                class="flex min-h-[320px] flex-col items-center justify-center px-6 text-center text-[#64748B]"
                            >
                                <FileText
                                    size={40}
                                    strokeWidth={1.5}
                                    class="mb-3 text-[#CBD2E0]"
                                />

                                <p class="text-sm font-medium text-[#111827]">
                                    Belum ada pengajuan GUP
                                </p>

                                <p class="mt-1 text-xs text-[#64748B]">
                                    Tambahkan data baru atau ubah filter pencarian
                                </p>
                            </div>
                        </td>
                    </tr>
                {:else}
                    {#each filteredRows as row, index (row.id)}
                        <tr
                            class="bg-white transition-colors hover:bg-[#F4F5F7]/70"
                        >
                            <td
                                class="py-3.5 px-4 align-top font-mono text-xs font-medium text-[#475569] tabular-nums"
                            >
                                {filteredRows.length - index}
                            </td>

                            <td class="py-3.5 px-4 align-top max-w-[280px]">
                                <div
                                    class="text-[13px] font-medium text-[#111827] leading-snug line-clamp-2"
                                >
                                    {row.paymentDescription}
                                </div>

                                <div
                                    class="mt-1 text-[11px] font-medium text-[#111827]"
                                >
                                    {row.procurementTypeName || 'Tanpa jenis'}
                                </div>

                                <div
                                    class="mt-0.5 font-mono text-[11px] text-[#64748B] tabular-nums"
                                >
                                    {row.accountCode || '-'}
                                </div>
                            </td>

                            <td
                                class="whitespace-nowrap py-3.5 px-4 text-right align-top font-mono text-xs font-medium text-[#111827] tabular-nums"
                            >
                                {formatRupiah(row.valueAmount)}
                            </td>

                            <td
                                class="whitespace-nowrap py-3.5 px-4 text-right align-top font-mono text-xs font-medium text-[#111827] tabular-nums"
                            >
                                {formatRupiah(row.paidAmount)}
                            </td>

                            <td
                                class="whitespace-nowrap py-3.5 px-4 text-right align-top font-mono text-xs text-[#475569] tabular-nums"
                            >
                                {formatRupiah(row.taxAmount)}
                            </td>

                            <td
                                class="whitespace-nowrap py-3.5 px-4 text-right align-top"
                            >
                                <span
                                    class:bg-emerald-50={Number(row.differenceAmount) === 0}
                                    class:text-emerald-700={Number(row.differenceAmount) === 0}
                                    class:border-emerald-200={Number(row.differenceAmount) === 0}
                                    class:bg-amber-50={Number(row.differenceAmount) !== 0}
                                    class:text-amber-700={Number(row.differenceAmount) !== 0}
                                    class:border-amber-200={Number(row.differenceAmount) !== 0}
                                    class="inline-flex rounded-md border px-2 py-0.5 font-mono text-[11px] font-medium tabular-nums"
                                >
                                    {formatRupiah(row.differenceAmount)}
                                </span>
                            </td>

                            <td
                                class="py-3.5 px-4 align-top text-xs text-[#475569] font-mono tabular-nums"
                            >
                                <div class="whitespace-nowrap">
                                    {formatDate(row.receiptDate)}
                                </div>

                                <div class="mt-1 font-sans text-[11px] text-[#64748B]">
                                    {row.fundingSourceLabel || '-'}
                                </div>
                            </td>

                            <td
                                class="py-3.5 px-4 text-center align-top print:hidden"
                            >
                                <div
                                    class="flex items-center justify-center gap-2"
                                >
                                    <button
                                        type="button"
                                        class="rounded bg-blue-50 p-1.5 text-blue-600 transition-colors hover:bg-blue-100 hover:text-blue-800"
                                        title="Lihat detail"
                                        aria-label="Lihat detail GUP"
                                        on:click={() => openDetail(row)}
                                    >
                                        <Eye size={16} />
                                    </button>

                                    <button
                                        type="button"
                                        class="rounded bg-amber-50 p-1.5 text-amber-600 transition-colors hover:bg-amber-100 hover:text-amber-800"
                                        title="Cetak Kwitansi"
                                        aria-label="Cetak Kwitansi"
                                        on:click={() => printKwitansi(row)}
                                    >
                                        <ReceiptText size={16} />
                                    </button>

                                    <button
                                        type="button"
                                        class="rounded bg-sky-50 p-1.5 text-sky-600 transition-colors hover:bg-sky-100 hover:text-sky-800"
                                        title="Cetak SPBY"
                                        aria-label="Cetak SPBY"
                                        on:click={() => printSpby(row)}
                                    >
                                        <FileDown size={16} />
                                    </button>

                                    <button
                                        type="button"
                                        class="rounded bg-red-50 p-1.5 text-red-600 transition-colors hover:bg-red-100 hover:text-red-800"
                                        title="Hapus"
                                        aria-label="Hapus data GUP"
                                        on:click={() => confirmDelete(row)}
                                    >
                                        <Trash2 size={16} />
                                    </button>
                                </div>
                            </td>
                        </tr>
                    {/each}
                {/if}
            </tbody>
        </table>
    </div>
</div>
    </section>

    <section class="grid grid-cols-1 gap-6 xl:grid-cols-3 print:hidden">
        <article class="rounded-2xl border border-blue-100 bg-blue-50 p-5">
            <h3 class="font-bold text-blue-900">Kode Akun Otomatis</h3>
            <p class="mt-2 text-sm leading-6 text-blue-800">Kode akun dan MAK mengikuti jenis pengadaan yang dipilih pada formulir.</p>
        </article>
        <article class="rounded-2xl border border-amber-100 bg-amber-50 p-5">
            <h3 class="font-bold text-amber-900">Perhitungan Otomatis</h3>
            <p class="mt-2 text-sm leading-6 text-amber-800">Selisih dihitung dari Nilai dikurangi Jumlah Dibayarkan dan Pajak.</p>
        </article>
        <article class="rounded-2xl border border-emerald-100 bg-emerald-50 p-5">
            <h3 class="font-bold text-emerald-900">Dokumen Pendukung</h3>
            <p class="mt-2 text-sm leading-6 text-emerald-800">PDF atau JPEG maksimal 5 MB hanya ditampilkan melalui menu Lihat.</p>
        </article>
    </section>
</main>

{#if formOpen}
    <div
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
        role="presentation"
        on:click={(event) => {
            if (event.currentTarget === event.target) {
                closeForm();
            }
        }}
    >
        <div
            class="max-h-[92vh] w-full max-w-5xl overflow-y-auto rounded-2xl bg-white shadow-[0_8px_24px_rgba(28,25,23,0.10)]"
            role="dialog"
            aria-modal="true"
            aria-labelledby="gupFormTitle"
        >
            <div
                class="sticky top-0 z-10 flex items-center justify-between border-b border-slate-200 bg-white px-6 py-5"
            >
                <div>
                    <p class="text-sm font-semibold text-blue-600">
                        Form Pengajuan GUP
                    </p>
                    <h2
                        id="gupFormTitle"
                        class="text-xl font-bold text-slate-900"
                    >
                        {editingId ? 'Ubah GUP' : 'Tambah GUP'}
                    </h2>
                </div>

                <button
                    type="button"
                    on:click={() => closeForm()}
                    disabled={saving}
                    class="rounded-lg p-2 text-slate-500 hover:bg-slate-100 disabled:cursor-not-allowed disabled:opacity-50"
                    aria-label="Tutup form pengajuan GUP"
                    title="Tutup"
                >
                    <X size={21} />
                </button>
            </div>

            <form
                class="space-y-6 p-6"
                on:submit|preventDefault={saveGup}
            >
                <div class="grid grid-cols-1 gap-5 md:grid-cols-2">
                    <div class="md:col-span-2">
                        <label
                            for="paymentDescription"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Pembayaran
                        </label>
                        <textarea
                            id="paymentDescription"
                            bind:value={form.paymentDescription}
                            maxlength={255}
                            rows="3"
                            class="w-full rounded-xl border border-slate-300 px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-slate-800"
                            placeholder="Masukkan uraian pembayaran"
                            disabled={saving}
                        ></textarea>
                    </div>

                    <div>
                        <div class="mb-2 flex items-center justify-between gap-2">
                            <label
                                for="procurementType"
                                class="block text-sm font-semibold text-slate-700"
                            >
                                Jenis Pengadaan
                            </label>
                            {#if canManageProcurement}
                                <button
                                    type="button"
                                    on:click={() => openProcurementManager(true)}
                                    class="text-xs font-semibold text-[#111827] hover:underline cursor-pointer"
                                >
                                    + Tambah Jenis Baru
                                </button>
                            {/if}
                        </div>
                        <select
                            id="procurementType"
                            bind:value={form.procurementTypeId}
                            class="w-full rounded-xl border border-slate-300 bg-white px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-slate-800"
                            disabled={saving}
                        >
                            <option value="">Pilih Jenis Pengadaan</option>
                            {#each procurementTypes as item}
                                <option value={item.id}>{item.name}</option>
                            {/each}
                        </select>
                    </div>

                    <div>
                        <label
                            for="fundingSource"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Sumber Dana
                        </label>
                        <select
                            id="fundingSource"
                            bind:value={form.fundingSourceId}
                            class="w-full rounded-xl border border-slate-300 bg-white px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-slate-800"
                            disabled={saving}
                        >
                            <option value="">Pilih Sumber Dana</option>
                            {#each fundingSources as item}
                                <option value={item.id}>
                                    {item.monthName} · {item.gupLabel}
                                </option>
                            {/each}
                        </select>
                    </div>

                    <div>
                        <label
                            for="accountCode"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Kode Akun
                        </label>
                        <input
                            id="accountCode"
                            value={selectedProcurement?.accountCode ?? ''}
                            readonly
                            class="w-full rounded-xl border border-slate-200 bg-slate-100 px-4 py-3 text-sm text-slate-600"
                        />
                    </div>

                    <div>
                        <label
                            for="mak"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            MAK
                        </label>
                        <input
                            id="mak"
                            value={selectedProcurement?.mak ?? ''}
                            readonly
                            class="w-full rounded-xl border border-slate-200 bg-slate-100 px-4 py-3 text-sm text-slate-600"
                        />
                    </div>

                    <div>
                        <label
                            for="valueAmount"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Nilai
                        </label>
                        <div class="relative">
                            <span
                                class="absolute left-4 top-1/2 -translate-y-1/2 text-sm font-semibold text-slate-500"
                            >
                                Rp
                            </span>
                            <input
                                id="valueAmount"
                                value={formatNumber(form.valueAmount)}
                                on:input={(event) => {
                                    form.valueAmount = parseCurrency(
                                        event.currentTarget.value
                                    );
                                    event.currentTarget.value = formatNumber(form.valueAmount);
                                }}
                                inputmode="numeric"
                                class="w-full rounded-xl border border-slate-300 py-3 pl-11 pr-4 text-right text-sm focus:outline-none focus:ring-2 focus:ring-slate-800"
                                disabled={saving}
                            />
                        </div>
                    </div>

                    <div>
                        <label
                            for="paidAmount"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Jumlah Dibayarkan
                        </label>
                        <div class="relative">
                            <span
                                class="absolute left-4 top-1/2 -translate-y-1/2 text-sm font-semibold text-slate-500"
                            >
                                Rp
                            </span>
                            <input
                                id="paidAmount"
                                value={formatNumber(form.paidAmount)}
                                on:input={(event) => {
                                    form.paidAmount = parseCurrency(
                                        event.currentTarget.value
                                    );
                                    event.currentTarget.value = formatNumber(form.paidAmount);
                                }}
                                inputmode="numeric"
                                class="w-full rounded-xl border border-slate-300 py-3 pl-11 pr-4 text-right text-sm focus:outline-none focus:ring-2 focus:ring-slate-800"
                                disabled={saving}
                            />
                        </div>
                    </div>

                    <div>
                        <label
                            for="taxAmount"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Pajak
                        </label>
                        <div class="relative">
                            <span
                                class="absolute left-4 top-1/2 -translate-y-1/2 text-sm font-semibold text-slate-500"
                            >
                                Rp
                            </span>
                            <input
                                id="taxAmount"
                                value={formatNumber(form.taxAmount)}
                                on:input={(event) => {
                                    form.taxAmount = parseCurrency(
                                        event.currentTarget.value
                                    );
                                    event.currentTarget.value = formatNumber(form.taxAmount);
                                }}
                                inputmode="numeric"
                                class="w-full rounded-xl border border-slate-300 py-3 pl-11 pr-4 text-right text-sm focus:outline-none focus:ring-2 focus:ring-slate-800"
                                disabled={saving}
                            />
                        </div>
                    </div>

                    <div>
                        <label
                            for="differenceAmount"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Selisih
                        </label>
                        <input
                            id="differenceAmount"
                            value={formatRupiah(formDifference)}
                            readonly
                            class="w-full rounded-xl border border-slate-200 bg-slate-100 px-4 py-3 text-right text-sm font-bold text-slate-700"
                        />
                    </div>

                    <div>
                        <label
                            for="receiptDate"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Tanggal Kwitansi
                        </label>
                        <TravelDatePicker
                            id="receiptDate"
                            mode="single"
                            label="Tanggal Kwitansi"
                            placeholder="Pilih tanggal kwitansi"
                            bind:value={form.receiptDate}
                            disabled={saving}
                            class="h-[46px] rounded-xl"
                        />
                    </div>

                    <div>
                        <label
                            for="recipient"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Penerima
                        </label>
                        <input
                            id="recipient"
                            bind:value={form.recipient}
                            maxlength={200}
                            class="w-full rounded-xl border border-slate-300 px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-slate-800"
                            placeholder="Nama penerima"
                            disabled={saving}
                        />
                    </div>

                    <div>
                        <label
                            for="pum"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            PUM
                        </label>
                        <input
                            id="pum"
                            bind:value={form.pum}
                            maxlength={150}
                            class="w-full rounded-xl border border-slate-300 px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-slate-800"
                            placeholder="Nama PUM"
                            disabled={saving}
                        />
                    </div>

                    <div class="md:col-span-2">
                        <label
                            for="document"
                            class="mb-2 block text-sm font-semibold text-slate-700"
                        >
                            Dokumen Pendukung
                        </label>
                        <label
                            class="flex cursor-pointer items-center justify-center gap-3 rounded-xl border-2 border-dashed border-slate-300 bg-slate-50 px-5 py-6 text-sm text-slate-600 transition hover:border-blue-400 hover:bg-blue-50"
                        >
                            <Upload size={20} />
                            <span>
                                {#if form.document}
                                    {form.document.name}
                                {:else if editingId &&
                                selectedRow?.documentOriginalName}
                                    Dokumen lama:
                                    {selectedRow.documentOriginalName}
                                {:else}
                                    Pilih PDF, JPG, atau JPEG maksimal 5 MB
                                {/if}
                            </span>
                            <input
                                bind:this={fileInput}
                                id="document"
                                type="file"
                                accept=".pdf,.jpg,.jpeg,application/pdf,image/jpeg"
                                class="hidden"
                                on:change={handleFileChange}
                                disabled={saving}
                            />
                        </label>
                    </div>
                </div>

                <div
                    class="flex flex-col-reverse gap-3 border-t border-slate-200 pt-5 sm:flex-row sm:justify-end"
                >
                    <button
                        type="button"
                        on:click={() => closeForm()}
                        disabled={saving}
                        class="rounded-xl border border-slate-300 bg-white px-5 py-3 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                    >
                        Batal
                    </button>
                    <button
                        type="submit"
                        disabled={saving}
                        class="rounded-xl bg-slate-900 px-5 py-3 text-sm font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                    >
                        {saving
                            ? 'Menyimpan...'
                            : editingId
                              ? 'Simpan Perubahan'
                              : 'Simpan GUP'}
                    </button>
                </div>
            </form>
        </div>
    </div>
{/if}

{#if detailOpen && selectedRow}
    <div class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4" role="presentation" on:click={(event) => event.currentTarget === event.target && (detailOpen = false)}>
        <div class="max-h-[92vh] w-full max-w-4xl overflow-y-auto rounded-2xl bg-white shadow-[0_8px_24px_rgba(28,25,23,0.10)]" role="dialog" aria-modal="true">
            <div class="sticky top-0 z-10 flex items-center justify-between border-b border-slate-200 bg-white px-6 py-5">
                <div>
                    <p class="text-sm font-semibold text-blue-600">Detail Pengajuan</p>
                    <h2 class="text-xl font-bold text-slate-900">{selectedRow.businessId || 'Data GUP'}</h2>
                </div>
                <button type="button" on:click={() => (detailOpen = false)} class="rounded-lg p-2 text-slate-500 hover:bg-slate-100"><X size={21} /></button>
            </div>

            <div class="space-y-6 p-6">
                <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
                    {#each [
                        ['Pembayaran', selectedRow.paymentDescription],
                        ['Jenis Pengadaan', selectedRow.procurementTypeName],
                        ['Kode Akun', selectedRow.accountCode],
                        ['MAK', selectedRow.mak],
                        ['Sumber Dana', selectedRow.fundingSourceLabel],
                        ['Tanggal Kwitansi', formatDate(selectedRow.receiptDate)],
                        ['Penerima', selectedRow.recipient],
                        ['PUM', selectedRow.pum]
                    ] as item}
                        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4">
                            <p class="text-xs font-bold  text-slate-500">{item[0]}</p>
                            <p class="mt-2 text-sm font-semibold text-slate-900">{item[1] || '-'}</p>
                        </div>
                    {/each}
                </div>

                <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
                    <div class="rounded-xl bg-slate-900 p-4 text-white"><p class="text-xs text-slate-300">Nilai</p><p class="mt-2 font-bold">{formatRupiah(selectedRow.valueAmount)}</p></div>
                    <div class="rounded-xl bg-[#1F3FBF] p-4 text-white"><p class="text-xs text-blue-100">Dibayarkan</p><p class="mt-2 font-bold">{formatRupiah(selectedRow.paidAmount)}</p></div>
                    <div class="rounded-xl bg-amber-500 p-4 text-slate-950"><p class="text-xs text-amber-900">Pajak</p><p class="mt-2 font-bold">{formatRupiah(selectedRow.taxAmount)}</p></div>
                    <div class="rounded-xl bg-emerald-600 p-4 text-white"><p class="text-xs text-emerald-100">Selisih</p><p class="mt-2 font-bold">{formatRupiah(selectedRow.differenceAmount)}</p></div>
                </div>

                <div>
                    <h3 class="mb-3 flex items-center gap-2 font-bold text-slate-900"><FileText size={18} /> Dokumen Pendukung</h3>
                    {#if selectedRow.documentUrl}
                        <div class="overflow-hidden rounded-xl border border-slate-200 bg-slate-50">
                            <div class="flex items-center justify-between border-b border-slate-200 px-4 py-3 text-sm">
                                <span class="font-semibold text-slate-700">{selectedRow.documentOriginalName || 'Dokumen GUP'}</span>
                                <span class="text-xs text-slate-500">{formatFileSize(selectedRow.documentSize)}</span>
                            </div>
                            {#if selectedRow.documentMime === 'application/pdf'}
                                <iframe title="Dokumen GUP" src={selectedRow.documentUrl} class="h-[520px] w-full"></iframe>
                            {:else}
                                <img src={selectedRow.documentUrl} alt="Dokumen GUP" class="mx-auto max-h-[520px] object-contain p-4" />
                            {/if}
                        </div>
                    {:else}
                        <div class="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-8 text-center text-sm text-slate-500">Tidak ada dokumen pendukung.</div>
                    {/if}
                </div>

                <div class="flex flex-col-reverse gap-3 border-t border-slate-200 pt-5 sm:flex-row sm:justify-end">
                    <button type="button" on:click={() => (detailOpen = false)} class="rounded-xl border border-slate-300 bg-white px-5 py-3 text-sm font-semibold text-slate-700 hover:bg-slate-50">Tutup</button>
                    <button type="button" on:click={() => openEditForm(selectedRow)} class="inline-flex items-center justify-center gap-2 rounded-xl bg-[#1F3FBF] px-5 py-3 text-sm font-semibold text-white hover:bg-[#173199]"><Pencil size={16} /> Ubah Data</button>
                </div>
            </div>
        </div>
    </div>
{/if}

{#if deleteOpen && selectedRow}
    <div class="fixed inset-0 z-[110] flex items-center justify-center bg-[#1F3FBF]/45 backdrop-blur-[2px] p-4">
        <div class="w-full max-w-[360px] rounded-2xl border border-[#DDE1EA] bg-white p-6 text-center shadow-[0_20px_50px_rgba(15,23,42,0.18)]">
            <div class="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-red-50 text-red-600">
                <Trash2 size={20} />
            </div>
            <h2 class="text-[17px] font-semibold tracking-[-0.01em] text-[#111827] leading-snug">Hapus data GUP?</h2>
            <p class="mt-1.5 text-[13px] leading-relaxed text-[#64748B]">
                Data “{selectedRow.paymentDescription}” dan dokumen pendukungnya tidak dapat dikembalikan.
            </p>
            <div class="mt-6 grid grid-cols-2 gap-3">
                <button
                    type="button"
                    on:click={() => (deleteOpen = false)}
                    disabled={saving}
                    class="flex h-11 items-center justify-center rounded-xl border border-[#DDE1EA] bg-white px-4 text-[14px] font-medium text-[#111827] hover:bg-[#EAEDF2] transition-colors cursor-pointer"
                >
                    Batal
                </button>
                <button
                    type="button"
                    on:click={deleteGup}
                    disabled={saving}
                    class="flex h-11 items-center justify-center rounded-xl bg-red-600 px-4 text-[14px] font-semibold text-white hover:bg-red-700 disabled:opacity-50 transition-colors cursor-pointer"
                >
                    {saving ? 'Menghapus...' : 'Hapus'}
                </button>
            </div>
        </div>
    </div>
{/if}

{#if procurementModalOpen && canManageProcurement}
    <div
        class="fixed inset-0 z-[110] flex items-center justify-center bg-slate-950/60 p-4"
        role="presentation"
        on:click={(event) => {
            if (event.currentTarget === event.target && !savingProcurement) {
                procurementModalOpen = false;
            }
        }}
    >
        <div
            class="max-h-[90vh] w-full max-w-3xl overflow-y-auto rounded-2xl bg-white shadow-[0_8px_24px_rgba(28,25,23,0.14)]"
            role="dialog"
            aria-modal="true"
            aria-labelledby="procurementModalTitle"
        >
            <div class="sticky top-0 z-10 flex items-center justify-between border-b border-slate-200 bg-white px-6 py-4">
                <div>
                    <p class="text-xs font-semibold text-[#111827]">Master Pengadaan GUP</p>
                    <h2 id="procurementModalTitle" class="text-lg font-bold text-slate-900">
                        Kelola Jenis Pengadaan &amp; Kode Akun
                    </h2>
                </div>
                <button
                    type="button"
                    disabled={savingProcurement}
                    on:click={() => (procurementModalOpen = false)}
                    class="rounded-lg p-2 text-slate-500 hover:bg-slate-100 cursor-pointer"
                    aria-label="Tutup modal jenis pengadaan"
                >
                    <X size={18} />
                </button>
            </div>

            <div class="p-6 space-y-6">
                <form class="rounded-xl border border-slate-200 bg-slate-50/70 p-4 space-y-4" on:submit|preventDefault={saveProcurementType}>
                    <div class="flex items-center justify-between gap-2">
                        <h3 class="text-sm font-bold text-slate-800">
                            {editingProcurementId ? 'Ubah Jenis Pengadaan' : 'Tambah Jenis Pengadaan Baru'}
                        </h3>
                        {#if editingProcurementId}
                            <button
                                type="button"
                                on:click={resetProcurementForm}
                                class="text-xs font-semibold text-slate-500 hover:text-slate-800 cursor-pointer"
                            >
                                Batal Ubah
                            </button>
                        {/if}
                    </div>

                    <div>
                        <label for="ptNameInput" class="mb-1.5 block text-xs font-semibold text-slate-600">
                            Nama Jenis Pengadaan *
                        </label>
                        <input
                            id="ptNameInput"
                            type="text"
                            bind:value={ptForm.name}
                            maxlength={150}
                            disabled={savingProcurement}
                            placeholder="Contoh: Belanja ATK Protokol / Sewa Zoom / Pemeliharaan AC"
                            class="w-full h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-800 focus:border-[#1F3FBF] focus:outline-none"
                        />
                    </div>

                    <div class="space-y-3">
                        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                            <div>
                                <label for="ptNewCode" class="mb-1.5 block text-xs font-semibold text-slate-600">Kode Akun *</label>
                                <input
                                    id="ptNewCode"
                                    type="text"
                                    bind:value={ptForm.accountCode}
                                    disabled={savingProcurement}
                                    placeholder="Contoh: S.521119"
                                    class="w-full h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm font-mono text-slate-800 focus:border-[#1F3FBF] focus:outline-none"
                                />
                            </div>
                            <div>
                                <label for="ptNewMak" class="mb-1.5 block text-xs font-semibold text-slate-600">Nomor MAK *</label>
                                <input
                                    id="ptNewMak"
                                    type="text"
                                    bind:value={ptForm.mak}
                                    disabled={savingProcurement}
                                    placeholder="Contoh: 2158.01.WA.2158.EBA.994.002.S.521119"
                                    class="w-full h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm font-mono text-slate-800 focus:border-[#1F3FBF] focus:outline-none"
                                />
                            </div>
                        </div>

                        {#if accountCodes.length > 0}
                            <div class="space-y-1.5">
                                <span class="block text-[11px] text-slate-500">Isi cepat dari kode akun yang sudah tersimpan (opsional):</span>
                                <div class="flex flex-wrap gap-1.5">
                                    {#each accountCodes as ac (ac.id)}
                                        <button
                                            type="button"
                                            disabled={savingProcurement}
                                            on:click={() => prefillAccountCode(ac)}
                                            class="rounded-md border px-2 py-1 text-[11px] font-mono transition-colors cursor-pointer {ptForm.accountCode === ac.code
                                                ? 'border-[#1F3FBF] bg-blue-50 text-[#111827] font-semibold'
                                                : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'}"
                                            title={ac.mak}
                                        >
                                            {ac.code}
                                        </button>
                                    {/each}
                                </div>
                            </div>
                        {/if}
                    </div>

                    <div class="flex justify-end">
                        <button
                            type="submit"
                            disabled={savingProcurement}
                            class="inline-flex h-9 items-center gap-1.5 rounded-lg bg-[#1F3FBF] px-4 text-xs font-semibold text-white hover:bg-[#173199] disabled:opacity-50 cursor-pointer"
                        >
                            <Plus size={14} />
                            {savingProcurement ? 'Menyimpan...' : editingProcurementId ? 'Simpan Perubahan' : 'Simpan Jenis Pengadaan'}
                        </button>
                    </div>
                </form>

                <div class="space-y-2">
                    <h3 class="text-xs font-bold uppercase tracking-wider text-slate-500">
                        Daftar Jenis Pengadaan Aktif ({procurementTypes.length})
                    </h3>
                    <div class="divide-y divide-slate-100 rounded-xl border border-slate-200 bg-white max-h-[300px] overflow-y-auto">
                        {#each procurementTypes as item (item.id)}
                            <div class="flex items-center justify-between gap-3 px-4 py-2.5 text-sm">
                                <div class="min-w-0">
                                    <p class="font-semibold text-slate-800 truncate">{item.name}</p>
                                    <p class="text-xs font-mono text-slate-500 truncate">{item.accountCode} • {item.mak}</p>
                                </div>
                                <div class="flex items-center gap-1.5 shrink-0">
                                    <button
                                        type="button"
                                        disabled={savingProcurement}
                                        on:click={() => startEditProcurementType(item)}
                                        class="rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-50 cursor-pointer"
                                    >
                                        Ubah
                                    </button>
                                    <button
                                        type="button"
                                        disabled={savingProcurement}
                                        on:click={() => removeProcurementType(item)}
                                        class="rounded-md border border-red-200 bg-red-50 px-2.5 py-1 text-xs font-semibold text-red-600 hover:bg-red-100 cursor-pointer"
                                    >
                                        Hapus
                                    </button>
                                </div>
                            </div>
                        {/each}
                    </div>
                </div>
            </div>
        </div>
    </div>
{/if}

<style>
    @media print {
        @page {
            size: A4 landscape;
            margin: 10mm;
        }

        :global(body) {
            background: white !important;
        }

        :global(aside),
        :global(header) {
            display: none !important;
        }

        main {
            padding: 0;
        }

        /* Tabel dicetak penuh: tanpa scroll horizontal, tanpa lebar minimum */
        .overflow-x-auto {
            overflow: visible !important;
            min-height: 0 !important;
        }

        table {
            width: 100% !important;
            table-layout: auto;
            font-size: 11px !important;
        }

        th,
        td {
            min-width: 0 !important;
            width: auto !important;
            padding-top: 6px !important;
            padding-bottom: 6px !important;
        }

        thead {
            position: static !important;
            box-shadow: none !important;
            display: table-header-group;
        }

        tr {
            break-inside: avoid;
        }
    }
</style>
