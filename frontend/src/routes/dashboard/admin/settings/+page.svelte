<script>
    import { onMount } from 'svelte';
    import { toast } from '$lib/shared/stores/toast';
    import { RealApiClient } from '$lib/shared/api/real';
    import { userStore } from '$lib/features/auth/store';
    import { loadingStore, startLoading, stopLoading } from '$lib/shared/stores/loading';
    import Input from '$lib/shared/ui/input/Input.svelte';
    import Label from '$lib/shared/ui/label/Label.svelte';
    import Button from '$lib/shared/ui/button/Button.svelte';

    import { settingsStore } from '$lib/shared/stores/settings';
    import {
        DEFAULT_USD_TO_IDR_RATE,
        fetchLiveUsdToIdrOnly,
        clearLiveKursCache,
        usdExchangeRateStore
    } from '$lib/shared/stores/sbm-luar-negeri';

    const api = new RealApiClient();
    
    let fetchingLiveKurs = false;
    $: canManageSettings = ['super_admin', 'tim_keuangan'].includes(
        ($userStore?.role || '').toLowerCase()
    );

    function formatKursDisplay(raw) {
        const digits = String(raw || '').replace(/[^0-9]/g, '');
        if (!digits) return '';
        return parseInt(digits, 10).toLocaleString('id-ID');
    }

    function parseKursValue(raw) {
        return parseInt(String(raw || '').replace(/[^0-9]/g, ''), 10) || 0;
    }

    // Form state seeded from SWR cache
    let settings = {
        ppk_name: $settingsStore.ppk_name || '',
        ppk_nip: $settingsStore.ppk_nip || '',
        bendahara_name: $settingsStore.bendahara_name || '',
        bendahara_nip: $settingsStore.bendahara_nip || '',
        pembayar_name: $settingsStore.pembayar_name || '',
        pembayar_nip: $settingsStore.pembayar_nip || '',
        dalkot_akun: $settingsStore.dalkot_akun || '',
        usd_to_idr_mode: $settingsStore.usd_to_idr_mode || 'auto',
        usd_to_idr_rate: formatKursDisplay($settingsStore.usd_to_idr_rate || String(DEFAULT_USD_TO_IDR_RATE)),
        usd_to_idr_updated_at: $settingsStore.usd_to_idr_updated_at || '',
        usd_to_idr_updated_by: $settingsStore.usd_to_idr_updated_by || ''
    };
    
    // Subscribe to store updates directly
    $: if ($settingsStore.isLoaded && !settings.ppk_name && !settings.bendahara_name && !settings.pembayar_name) {
        settings = {
            ppk_name: $settingsStore.ppk_name || '',
            ppk_nip: $settingsStore.ppk_nip || '',
            bendahara_name: $settingsStore.bendahara_name || '',
            bendahara_nip: $settingsStore.bendahara_nip || '',
            pembayar_name: $settingsStore.pembayar_name || '',
            pembayar_nip: $settingsStore.pembayar_nip || '',
            dalkot_akun: $settingsStore.dalkot_akun || '',
            usd_to_idr_mode: $settingsStore.usd_to_idr_mode || 'auto',
            usd_to_idr_rate: formatKursDisplay($settingsStore.usd_to_idr_rate || String(DEFAULT_USD_TO_IDR_RATE)),
            usd_to_idr_updated_at: $settingsStore.usd_to_idr_updated_at || '',
            usd_to_idr_updated_by: $settingsStore.usd_to_idr_updated_by || ''
        };
    }

    onMount(async () => {
        // Silently fetch data in the background (SWR pattern)
        try {
            const data = await api.getSettings();
            if (data) {
                const mode = data.usd_to_idr_mode === 'manual' ? 'manual' : 'auto';
                const newSettings = {
                    ppk_name: data.ppk_name || '',
                    ppk_nip: data.ppk_nip || '',
                    bendahara_name: data.bendahara_name || '',
                    bendahara_nip: data.bendahara_nip || '',
                    pembayar_name: data.pembayar_name || '',
                    pembayar_nip: data.pembayar_nip || '',
                    dalkot_akun: data.dalkot_akun || '',
                    usd_to_idr_mode: mode,
                    usd_to_idr_rate: data.usd_to_idr_rate || '',
                    usd_to_idr_updated_at: data.usd_to_idr_updated_at || '',
                    usd_to_idr_updated_by: data.usd_to_idr_updated_by || '',
                    isLoaded: true
                };
                settingsStore.update((prev) => ({ ...prev, ...newSettings }));
                // Also update local state if it hasn't been edited
                settings = {
                    ppk_name: newSettings.ppk_name,
                    ppk_nip: newSettings.ppk_nip,
                    bendahara_name: newSettings.bendahara_name,
                    bendahara_nip: newSettings.bendahara_nip,
                    pembayar_name: newSettings.pembayar_name,
                    pembayar_nip: newSettings.pembayar_nip,
                    dalkot_akun: newSettings.dalkot_akun,
                    usd_to_idr_mode: mode,
                    usd_to_idr_rate: formatKursDisplay(newSettings.usd_to_idr_rate || String(DEFAULT_USD_TO_IDR_RATE)),
                    usd_to_idr_updated_at: newSettings.usd_to_idr_updated_at,
                    usd_to_idr_updated_by: newSettings.usd_to_idr_updated_by
                };
            }
        } catch (error) {
            console.error("Failed to load settings in background:", error);
        }
    });

    async function handlePullLiveKurs() {
        fetchingLiveKurs = true;
        try {
            const res = await fetchLiveUsdToIdrOnly();
            settings.usd_to_idr_rate = Math.round(res.rate).toLocaleString('id-ID');
            toast.success(`Kurs live terbaru: 1 US$ = Rp ${settings.usd_to_idr_rate}`);
        } catch {
            toast.error('Gagal mengambil kurs live.');
        } finally {
            fetchingLiveKurs = false;
        }
    }

    async function handleSave() {
        if (!canManageSettings) {
            toast.error('Hanya Super Admin atau Tim Keuangan yang dapat mengubah pengaturan ini.');
            return;
        }
        const mode = settings.usd_to_idr_mode === 'manual' ? 'manual' : 'auto';
        const parsedRate = parseKursValue(settings.usd_to_idr_rate);
        if (mode === 'manual' && (parsedRate < 5000 || parsedRate > 100000)) {
            toast.error('Kurs manual USD/IDR harus antara Rp 5.000 hingga Rp 100.000.');
            return;
        }
        const nowIso = new Date().toISOString();
        const updatedBy = ($userStore?.name || $userStore?.role || '').trim();

        startLoading();
        try {
            const payload = {
                ppk_name: settings.ppk_name || '',
                ppk_nip: settings.ppk_nip || '',
                bendahara_name: settings.bendahara_name || '',
                bendahara_nip: settings.bendahara_nip || '',
                pembayar_name: settings.pembayar_name || '',
                pembayar_nip: settings.pembayar_nip || '',
                dalkot_akun: settings.dalkot_akun || '',
                usd_to_idr_mode: mode,
                usd_to_idr_rate: mode === 'manual' ? String(parsedRate) : '',
                usd_to_idr_updated_at: nowIso,
                usd_to_idr_updated_by: updatedBy
            };
            await api.updateSettings(payload);
            clearLiveKursCache();
            settings.usd_to_idr_updated_at = nowIso;
            settings.usd_to_idr_updated_by = updatedBy;
            settingsStore.update((prev) => ({ ...prev, ...payload, isLoaded: true }));
            if (mode === 'manual') {
                usdExchangeRateStore.set({
                    rate: parsedRate,
                    source: 'Kurs Manual (Admin / Tim Keuangan)',
                    isLive: false,
                    mode: 'manual',
                    updatedAt: nowIso,
                    updatedBy
                });
            } else {
                fetchLiveUsdToIdrOnly().then((res) => usdExchangeRateStore.set(res));
            }
            toast.success('Pengaturan global berhasil diperbarui.');
        } catch (error) {
            toast.error('Gagal memperbarui pengaturan.');
            console.error(error);
        } finally {
            stopLoading();
        }
    }
</script>

<div class="p-8 max-w-4xl mx-auto">
    <div class="mb-8">
        <h1 class="text-2xl font-bold text-slate-900">Pengaturan</h1>
        <p class="text-slate-500 mt-1">Kelola data pejabat penandatangan default (PPK & Bendahara) untuk seluruh sistem.</p>
    </div>

    <div class="space-y-6">
        <!-- Signatories Section -->
        <div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
            <div class="p-6 border-b border-slate-100 bg-slate-50/50">
                <h3 class="font-bold text-slate-800 flex items-center gap-2">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-indigo-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                    </svg>
                    Pejabat Penandatangan Default
                </h3>
            </div>
            
            <div class="p-6">
                <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
                    <!-- PPK -->
                    <div class="space-y-4">
                        <div class="pb-2 border-b border-slate-100">
                            <span class="text-xs font-bold text-[#1B2856] ">Pejabat Pembuat Komitmen (PPK)</span>
                        </div>
                        {#if !$settingsStore.isLoaded && !settings.ppk_name}
                            <!-- Skeleton loader for PPK -->
                            <div class="space-y-4" role="status" aria-label="Memuat data PPK">
                                <div class="space-y-1.5"><div class="h-3.5 skeleton-shimmer rounded w-24"></div><div class="h-10 skeleton-shimmer rounded-lg"></div></div>
                                <div class="space-y-1.5"><div class="h-3.5 skeleton-shimmer rounded w-16"></div><div class="h-10 skeleton-shimmer rounded-lg"></div></div>
                            </div>
                        {:else}
                            <div class="space-y-4">
                                <div class="space-y-1.5">
                                    <Label for="ppk_name" class="text-xs font-semibold text-slate-600">Nama Lengkap</Label>
                                    <Input 
                                        id="ppk_name"
                                        bind:value={settings.ppk_name}
                                        placeholder="Contoh: Arief Hafidiyanto"
                                        class="focus:ring-[#FF7A1A]"
                                    />
                                </div>
                                <div class="space-y-1.5">
                                    <Label for="ppk_nip" class="text-xs font-semibold text-slate-600">NIP</Label>
                                    <Input 
                                        id="ppk_nip"
                                        bind:value={settings.ppk_nip}
                                        placeholder="Contoh: 19720827 200312 1 002"
                                        class="font-mono"
                                    />
                                </div>
                            </div>
                        {/if}
                    </div>

                    <!-- Bendahara -->
                    <div class="space-y-4">
                        <div class="pb-2 border-b border-slate-100">
                            <span class="text-xs font-bold text-[#1B2856] ">Bendahara Pengeluaran Pembantu</span>
                        </div>
                        {#if !$settingsStore.isLoaded && !settings.bendahara_name}
                            <!-- Skeleton loader for Bendahara -->
                            <div class="space-y-4" role="status" aria-label="Memuat data Bendahara">
                                <div class="space-y-1.5"><div class="h-3.5 skeleton-shimmer rounded w-24"></div><div class="h-10 skeleton-shimmer rounded-lg"></div></div>
                                <div class="space-y-1.5"><div class="h-3.5 skeleton-shimmer rounded w-16"></div><div class="h-10 skeleton-shimmer rounded-lg"></div></div>
                            </div>
                        {:else}
                            <div class="space-y-4">
                                <div class="space-y-1.5">
                                    <Label for="bendahara_name" class="text-xs font-semibold text-slate-600">Nama Lengkap</Label>
                                    <Input 
                                        id="bendahara_name"
                                        bind:value={settings.bendahara_name}
                                        placeholder="Contoh: Ardimas Perdana Putra"
                                        class="focus:ring-[#FF7A1A]"
                                    />
                                </div>
                                <div class="space-y-1.5">
                                    <Label for="bendahara_nip" class="text-xs font-semibold text-slate-600">NIP</Label>
                                    <Input 
                                        id="bendahara_nip"
                                        bind:value={settings.bendahara_nip}
                                        placeholder="Contoh: 19970722 201812 1 002"
                                        class="font-mono"
                                    />
                                </div>
                            </div>
                        {/if}
                    </div>
                </div>

                <!-- Yang Membayarkan & Akun Dalkot -->
                <div class="grid grid-cols-1 md:grid-cols-2 gap-8 mt-8 pt-6 border-t border-slate-100">
                    <div class="space-y-4">
                        <div class="pb-2 border-b border-slate-100">
                            <span class="text-xs font-bold text-[#1B2856]">Yang Membayarkan (Biro Umum)</span>
                        </div>
                        <div class="space-y-4">
                            <div class="space-y-1.5">
                                <Label for="pembayar_name" class="text-xs font-semibold text-slate-600">Nama Lengkap</Label>
                                <Input
                                    id="pembayar_name"
                                    bind:value={settings.pembayar_name}
                                    placeholder="Contoh: Dhiky Pudya Gilangjati"
                                    class="focus:ring-[#FF7A1A]"
                                />
                            </div>
                            <div class="space-y-1.5">
                                <Label for="pembayar_nip" class="text-xs font-semibold text-slate-600">NIP</Label>
                                <Input
                                    id="pembayar_nip"
                                    bind:value={settings.pembayar_nip}
                                    placeholder="Contoh: 19940411 201902 1 005"
                                    class="font-mono"
                                />
                            </div>
                        </div>
                    </div>

                    <div class="space-y-4">
                        <div class="pb-2 border-b border-slate-100">
                            <span class="text-xs font-bold text-[#1B2856]">Nama / Kode Akun Daftar Penerimaan Dalkot</span>
                        </div>
                        <div class="space-y-1.5">
                            <Label for="dalkot_akun" class="text-xs font-semibold text-slate-600">Nama / Kode Akun Daftar Penerimaan Dalam Kota</Label>
                            <Input
                                id="dalkot_akun"
                                bind:value={settings.dalkot_akun}
                                disabled={!canManageSettings}
                                placeholder="Contoh: 026.2158.EBA.994.002.I.524113"
                                class="font-mono"
                            />
                            <p class="text-[11px] text-slate-400">Hanya dapat diatur oleh Super Admin atau Tim Keuangan. Ditampilkan pada baris <strong>AKUN : ...</strong> di cetak Daftar Penerimaan Dalam Kota.</p>
                        </div>
                    </div>
                </div>
            </div>

            {#if canManageSettings}
                <div class="p-6 bg-slate-50 border-t border-slate-100 flex justify-end">
                    <Button 
                        on:click={handleSave} 
                        class="bg-[#1B2856] hover:bg-[#131D42] text-white px-8"
                    >
                        Simpan Perubahan
                    </Button>
                </div>
            {:else}
                <div class="p-4 bg-amber-50 border-t border-amber-100 text-xs text-amber-800">
                    Mode lihat saja — pengaturan pejabat penandatangan, akun Daftar Penerimaan Dalam Kota, dan kurs hanya dapat diubah oleh <strong>Super Admin</strong> atau <strong>Tim Keuangan</strong>.
                </div>
            {/if}
        </div>

        <!-- Kurs USD ke IDR Section (Dinas Luar Negeri) -->
        <div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
            <div class="p-6 border-b border-slate-100 bg-slate-50/50 flex flex-wrap items-center justify-between gap-2">
                <div>
                    <h3 class="font-bold text-slate-800">Kurs Konversi USD ke Rupiah (Dinas Luar Negeri)</h3>
                    <p class="text-xs text-slate-500 mt-0.5">Atur apakah kurs diambil otomatis dari layanan nilai tukar live atau ditetapkan manual oleh Admin / Tim Keuangan.</p>
                </div>
                <span class="text-xs font-semibold px-2.5 py-1 rounded-full border {settings.usd_to_idr_mode === 'manual' ? 'bg-amber-50 text-amber-800 border-amber-200' : 'bg-emerald-50 text-emerald-700 border-emerald-200'}">
                    {settings.usd_to_idr_mode === 'manual' ? 'Mode Manual' : 'Mode Otomatis (Live)'}
                </span>
            </div>

            <div class="p-6 space-y-5">
                <div class="flex flex-wrap gap-3">
                    <button
                        type="button"
                        on:click={() => (settings.usd_to_idr_mode = 'auto')}
                        class="px-4 py-2.5 rounded-xl border text-xs font-semibold transition-colors cursor-pointer {settings.usd_to_idr_mode === 'auto'
                            ? 'border-emerald-500 bg-emerald-50 text-emerald-800'
                            : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'}"
                    >
                        Otomatis (Live API)
                    </button>
                    <button
                        type="button"
                        on:click={() => (settings.usd_to_idr_mode = 'manual')}
                        class="px-4 py-2.5 rounded-xl border text-xs font-semibold transition-colors cursor-pointer {settings.usd_to_idr_mode === 'manual'
                            ? 'border-amber-500 bg-amber-50 text-amber-800'
                            : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'}"
                    >
                        Manual (Ditetapkan Admin / Tim Keuangan)
                    </button>
                </div>

                {#if settings.usd_to_idr_mode === 'manual'}
                    <div class="grid grid-cols-1 sm:grid-cols-12 gap-3 items-end">
                        <div class="sm:col-span-6 space-y-1.5">
                            <Label for="usd_to_idr_rate" class="text-xs font-semibold text-slate-600">Nominal Kurs (1 US$ dalam Rupiah)</Label>
                            <div class="relative">
                                <span class="absolute left-3 top-1/2 -translate-y-1/2 text-xs font-semibold text-slate-400">Rp</span>
                                <input
                                    id="usd_to_idr_rate"
                                    type="text"
                                    inputmode="numeric"
                                    value={settings.usd_to_idr_rate}
                                    on:input={(e) => (settings.usd_to_idr_rate = formatKursDisplay(e.currentTarget.value))}
                                    placeholder="Contoh: 18.390"
                                    class="w-full h-10 rounded-md border border-slate-200 bg-white pl-9 pr-3 text-sm font-mono font-semibold text-slate-800 focus:border-[#FF7A1A] focus:outline-none"
                                />
                            </div>
                        </div>
                        <div class="sm:col-span-6 flex items-center gap-2">
                            <Button
                                type="button"
                                variant="outline"
                                disabled={fetchingLiveKurs}
                                on:click={handlePullLiveKurs}
                            >
                                {fetchingLiveKurs ? 'Mengambil kurs...' : 'Ambil Kurs Live Saat Ini'}
                            </Button>
                        </div>
                    </div>
                {:else}
                    <div class="p-3.5 rounded-xl bg-slate-50 border border-slate-200 text-xs text-slate-600">
                        Sistem mengambil nilai tukar USD ke IDR secara otomatis pada halaman pengajuan &amp; rincian biaya Dinas Luar Negeri (saat ini: <strong class="font-mono text-slate-800">1 US$ = Rp {($usdExchangeRateStore.rate || DEFAULT_USD_TO_IDR_RATE).toLocaleString('id-ID')}</strong>).
                    </div>
                {/if}
            </div>

            {#if canManageSettings}
                <div class="p-6 bg-slate-50 border-t border-slate-100 flex justify-end">
                    <Button
                        on:click={handleSave}
                        class="bg-[#1B2856] hover:bg-[#131D42] text-white px-8"
                    >
                        Simpan Pengaturan Kurs
                    </Button>
                </div>
            {/if}
        </div>

        <!-- Info Box -->
        <div class="p-4 bg-blue-50 border border-blue-100 rounded-xl flex gap-3 text-blue-800">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <div class="text-sm">
                <p class="font-bold">Informasi</p>
                <p class="mt-1 opacity-90">Data pejabat di atas akan digunakan sebagai default pada setiap dokumen (SPD, Rincian, Laporan). Pengguna masih dapat mengubah data pejabat secara manual pada form laporan jika diperlukan.</p>
            </div>
        </div>
    </div>
</div>
