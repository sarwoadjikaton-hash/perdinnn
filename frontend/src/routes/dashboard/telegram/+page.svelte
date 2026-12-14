<script lang="ts">
    import { onMount } from 'svelte';
    import { api } from '$lib/shared/api';
    import SkeletonPage from '$lib/shared/ui/loader/SkeletonPage.svelte';
    import { ConfirmationModal } from '$lib/shared/ui/confirmation-modal';
    import type { User, TelegramAdminAccount, TelegramPendingReport, TelegramActivationResult } from '$lib/shared/api/types';

    let currentUser: User | null = null;
    let loading = true;
    let working = false;
    let error = '';
    let notice = '';
    let users: User[] = [];
    let accounts: TelegramAdminAccount[] = [];
    let pendingReports: TelegramPendingReport[] = [];
    let selectedUserId = '';
    let activation: TelegramActivationResult | null = null;
    let search = '';

    $: isAdmin = currentUser?.role === 'super_admin' || currentUser?.role === 'kasubag' || currentUser?.role === 'admin';
    $: filteredUsers = users.filter((u) => {
        const q = search.trim().toLowerCase();
        if (!q) return true;
        return (u.name || '').toLowerCase().includes(q) || (u.email || '').toLowerCase().includes(q) || (u.nip || '').toLowerCase().includes(q);
    });

    onMount(async () => {
        try {
            currentUser = await api.getCurrentUser();
            if (currentUser && (currentUser.role === 'super_admin' || currentUser.role === 'kasubag' || currentUser.role === 'admin')) {
                await loadAdminData();
            }
        } catch (e) {
            error = e instanceof Error ? e.message : 'Gagal memuat halaman Telegram.';
        } finally {
            loading = false;
        }
    });

    async function loadAdminData() {
        error = '';
        const [accountRows, reportRows, userRows] = await Promise.all([
            api.getTelegramAdminAccounts(),
            api.getTelegramPendingReports(),
            api.getUsers()
        ]);
        accounts = accountRows;
        pendingReports = reportRows;
        users = userRows;
        if (!selectedUserId && users.length) selectedUserId = users[0].id.toString();
    }

    async function refresh() {
        working = true;
        notice = '';
        try { await loadAdminData(); }
        catch (e) { error = e instanceof Error ? e.message : 'Gagal memperbarui data Telegram.'; }
        finally { working = false; }
    }

    async function createActivation() {
        if (!selectedUserId) return;
        working = true; error = ''; notice = ''; activation = null;
        try {
            activation = await api.createTelegramActivationCode(selectedUserId);
            notice = 'ID aktivasi berhasil dibuat. Salin dan kirimkan kepada pegawai yang dipilih.';
            await loadAdminData();
        } catch (e) { error = e instanceof Error ? e.message : 'Gagal membuat ID aktivasi.'; }
        finally { working = false; }
    }

    async function copyActivation() {
        if (!activation) return;
        try { await navigator.clipboard.writeText(activation.code); notice = 'ID aktivasi disalin.'; }
        catch { error = 'Tidak dapat menyalin otomatis. Salin ID yang terlihat secara manual.'; }
    }

    let confirmModalOpen = false;
    let confirmModalTitle = '';
    let confirmModalDescription = '';
    let confirmModalConfirmText = 'Kirim';
    let confirmModalAction: () => void = () => {};

    function sendReminder(row: TelegramPendingReport) {
        confirmModalTitle = 'Kirim pengingat Telegram?';
        confirmModalDescription = `Kirim pengingat ke ${row.employeeName} untuk SPJ ${row.spd || '(tanpa nomor)'}.`;
        confirmModalConfirmText = 'Kirim';
        confirmModalAction = async () => {
            working = true; error = ''; notice = '';
            try {
                const result = await api.sendTelegramReminder(row.recordId);
                notice = result.message;
            } catch (e) { error = e instanceof Error ? e.message : 'Gagal mengirim pengingat Telegram.'; }
            finally { working = false; }
        };
        confirmModalOpen = true;
    }

    function sendWebReminder(row: TelegramPendingReport) {
        confirmModalTitle = 'Kirim peringatan akun?';
        confirmModalDescription = `Kirim peringatan ke akun SIPERDIN milik ${row.employeeName} untuk SPJ ${row.spd || '(tanpa nomor)'}.`;
        confirmModalConfirmText = 'Kirim';
        confirmModalAction = async () => {
            working = true; error = ''; notice = '';
            try {
                const result = await api.sendReportReminder(row.recordId);
                notice = result.message;
            } catch (e) { error = e instanceof Error ? e.message : 'Gagal mengirim peringatan ke akun staff.'; }
            finally { working = false; }
        };
        confirmModalOpen = true;
    }

    function date(value?: string | null) {
        if (!value) return '-';
        const d = new Date(value);
        return Number.isNaN(d.getTime()) ? '-' : d.toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' });
    }
</script>

<svelte:head><title>Manajemen Telegram | SIPERDIN</title></svelte:head>

<div class="w-full space-y-6">
    <div>
        <p class="text-sm font-semibold  text-blue-700">SIPERDIN</p>
        <h1 class="mt-1 text-2xl font-bold text-slate-900">Manajemen Telegram</h1>
        <p class="mt-2 text-slate-600">Hubungkan akun pegawai dan kirim pengingat laporan perjalanan dinas melalui chatbot Telegram.</p>
    </div>

    {#if error}
        <div role="alert" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-800">{error}</div>
    {/if}
    {#if notice}
        <div role="status" class="rounded-lg border border-green-200 bg-green-50 p-3 text-sm text-green-800">{notice}</div>
    {/if}

    {#if loading}
        <SkeletonPage variant="cards" count={3} />
    {:else if !currentUser}
        <div class="rounded-xl border bg-white p-6 text-slate-700">Sesi login tidak ditemukan. Silakan login ke Perjadin terlebih dahulu.</div>
    {:else if isAdmin}
        <section class="space-y-4 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h2 class="text-lg font-semibold text-slate-900">Buat ID aktivasi pegawai</h2>
                    <p class="mt-1 text-sm text-slate-600">Pilih pegawai. ID hanya dapat digunakan sekali dan berlaku selama 24 jam.</p>
                </div>
                <button type="button" on:click={refresh} disabled={working} class="rounded-lg border px-3 py-2 text-sm font-semibold disabled:opacity-50">Muat ulang</button>
            </div>
            <input bind:value={search} placeholder="Cari nama, email, atau NIP..." class="w-full rounded-lg border border-slate-300 px-3 py-2" />
            <div class="flex flex-col gap-3 sm:flex-row">
                <select bind:value={selectedUserId} class="min-w-0 flex-1 rounded-lg border border-slate-300 px-3 py-2">
                    {#each filteredUsers as user (user.id)}
                        <option value={String(user.id)}>{user.name} · {user.nip || user.email}</option>
                    {/each}
                </select>
                <button type="button" on:click={createActivation} disabled={working || !selectedUserId} class="rounded-lg bg-[#173199] px-4 py-2.5 font-semibold text-white disabled:opacity-50">{working ? 'Memproses...' : 'Buat ID Aktivasi'}</button>
            </div>
            {#if activation}
                <div class="rounded-lg border border-blue-200 bg-blue-50 p-4">
                    <p class="text-sm font-semibold text-blue-900">ID aktivasi untuk pegawai</p>
                    <p class="my-2 break-all font-mono text-2xl font-bold tracking-wider text-slate-900">{activation.code}</p>
                    <p class="text-sm text-slate-700">{activation.instruction}</p>
                    <p class="mt-1 text-xs text-slate-600">Berlaku {Math.floor(activation.expiresInSeconds / 3600)} jam. Tampilkan kode ini hanya kepada pegawai yang dituju.</p>
                    <button type="button" on:click={copyActivation} class="mt-3 rounded-lg border border-blue-300 bg-white px-3 py-2 text-sm font-semibold text-blue-800">Salin ID Aktivasi</button>
                </div>
            {/if}
        </section>

        <section class="space-y-3 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
            <h2 class="text-lg font-semibold text-slate-900">Status pendaftaran Telegram</h2>
            <div class="overflow-x-auto">
                <table class="w-full min-w-[620px] text-left text-sm">
                    <thead class="border-b bg-slate-50 text-slate-600"><tr><th class="p-3">Pegawai</th><th class="p-3">Peran</th><th class="p-3">Telegram</th><th class="p-3">Terhubung sejak</th></tr></thead>
                    <tbody>
                        {#each accounts as account (account.userId)}
                            <tr class="border-b last:border-0"><td class="p-3"><div class="font-medium text-slate-900">{account.name}</div><div class="text-xs text-slate-500">{account.email}</div></td><td class="p-3">{account.role}</td><td class="p-3">{#if account.linked}<span class="rounded-full bg-green-100 px-2 py-1 text-xs font-semibold text-green-800">Terhubung</span>{:else}<span class="rounded-full bg-amber-100 px-2 py-1 text-xs font-semibold text-amber-800">Belum terhubung</span>{/if}{#if account.telegramUsername}<div class="mt-1 text-xs text-slate-500">@{account.telegramUsername}</div>{/if}</td><td class="p-3">{date(account.linkedAt)}</td></tr>
                        {/each}
                    </tbody>
                </table>
            </div>
        </section>

        <section class="space-y-3 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
            <div><h2 class="text-lg font-semibold text-slate-900">Laporan perjalanan dinas yang belum selesai</h2><p class="mt-1 text-sm text-slate-600">Daftar perjalanan yang tanggal akhirnya sudah lewat dan status laporannya belum Completed.</p></div>
            {#if pendingReports.length === 0}
                <p class="rounded-lg bg-slate-50 p-4 text-sm text-slate-600">Tidak ada laporan terlambat yang ditemukan.</p>
            {:else}
                <div class="overflow-x-auto">
                    <table class="w-full min-w-[850px] text-left text-sm">
                        <thead class="border-b bg-slate-50 text-slate-600"><tr><th class="p-3">SPJ / Pegawai</th><th class="p-3">Tujuan</th><th class="p-3">Tanggal</th><th class="p-3">Status</th><th class="p-3">Tindakan</th></tr></thead>
                        <tbody>
                            {#each pendingReports as row (row.recordId)}
                                <tr class="border-b last:border-0"><td class="p-3"><div class="font-semibold text-slate-900">{row.spd || '(tanpa nomor SPJ)'}</div><div class="text-xs text-slate-500">{row.employeeName}</div></td><td class="p-3">{row.location || '-'}</td><td class="p-3">{date(row.startDate)} s/d {date(row.endDate)}</td><td class="p-3">{row.reportStatus}</td><td class="p-3"><div class="flex flex-wrap items-center gap-2"><button type="button" on:click={() => sendWebReminder(row)} disabled={working} class="rounded-lg bg-amber-600 hover:bg-amber-700 px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-50 cursor-pointer">Ingatkan di Akun</button>{#if row.telegramLinked}<button type="button" on:click={() => sendReminder(row)} disabled={working} class="rounded-lg bg-[#173199] hover:bg-blue-800 px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-50 cursor-pointer">Kirim Telegram</button>{/if}</div></td></tr>
                            {/each}
                        </tbody>
                    </table>
                </div>
            {/if}
        </section>
    {:else}
        <section class="space-y-4 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
            <h2 class="text-lg font-semibold text-slate-900">Daftarkan Telegram Anda</h2>
            <ol class="list-decimal space-y-2 pl-5 text-sm text-slate-700">
                <li>Minta ID aktivasi kepada Admin/Superadmin Perjadin.</li>
                <li>Buka bot Telegram SIPERDIN, lalu kirim <code class="rounded bg-slate-100 px-1.5 py-1">/start</code>.</li>
                <li>Kirim ID aktivasi yang diberikan Admin.</li>
                <li>Setelah berhasil terhubung, Anda akan menerima pengingat laporan perjalanan dinas. Tekan <strong>Buat Laporan</strong> pada pesan bot untuk mengisi uraian dan mengunggah foto dokumentasi.</li>
            </ol>
            <p class="rounded-lg bg-blue-50 p-3 text-sm text-blue-900">Jangan bagikan ID aktivasi kepada orang lain. ID berlaku satu kali dan kedaluwarsa setelah 24 jam.</p>
        </section>
    {/if}
</div>

<ConfirmationModal
    bind:open={confirmModalOpen}
    title={confirmModalTitle}
    description={confirmModalDescription}
    confirmText={confirmModalConfirmText}
    variant="warning"
    onConfirm={confirmModalAction}
/>
