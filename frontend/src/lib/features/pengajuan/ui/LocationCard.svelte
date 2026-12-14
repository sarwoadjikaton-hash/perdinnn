<script>
    import { createEventDispatcher } from 'svelte';
    import Label from '$lib/shared/ui/label/Label.svelte';
    import Input from '$lib/shared/ui/input/Input.svelte';
    import Select from '$lib/shared/ui/select/Select.svelte';
    import Textarea from '$lib/shared/ui/textarea/Textarea.svelte';
    import { toTitleCase } from '$lib/shared/utils/utils';
    import regenciesData from '$lib/shared/assets/regencies.json';

    export let locations = [];
    export let purpose = '';
    export let agenda = '';
    export let provinces = [];
    export let readonly = false;
    export let travelType = 'luar_kota';
    export let hidePurpose = false;

    const COMMON_COUNTRIES = [
        'Singapura', 'Malaysia', 'Thailand', 'Vietnam', 'Filipina', 'Brunei Darussalam',
        'Kamboja', 'Laos', 'Myanmar', 'Timor Leste',
        'Jepang', 'Korea Selatan', 'Tiongkok', 'Hong Kong', 'Taiwan', 'India',
        'Australia', 'Selandia Baru',
        'Swiss', 'Belanda', 'Jerman', 'Inggris', 'Prancis', 'Italia', 'Spanyol',
        'Belgia', 'Austria', 'Swedia', 'Norwegia', 'Denmark', 'Polandia', 'Turki',
        'Arab Saudi', 'Uni Emirat Arab', 'Qatar', 'Kuwait', 'Oman', 'Bahrain', 'Yordania', 'Mesir',
        'Amerika Serikat', 'Kanada', 'Brasil', 'Meksiko', 'Afrika Selatan'
    ];

    $: isLuarNegeri = travelType === 'luar_negeri';

    const dispatch = createEventDispatcher();

    $: uniqueProvinceCount = new Set(
        (locations || []).map((l) => (l?.province || '').trim().toLowerCase()).filter(Boolean)
    ).size;

    function addLocation() {
        dispatch('add');
    }

    /** @param {number} index */
    function removeLocation(index) {
        dispatch('remove', index);
    }

    /** @param {string} provinceName */
    function getRegencies(provinceName) {
        if (!provinceName) return [];
        const found = regenciesData.find(p => p.province === provinceName.toUpperCase());
        return found ? found.regencies : [];
    }
</script>

<div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
    <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50 flex flex-wrap items-center justify-between gap-2">
        <h3 class="font-semibold text-slate-800 flex items-center gap-2">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-[#111827]" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
            </svg>
            Lokasi & Tujuan
        </h3>
        <div class="flex items-center gap-2">
            {#if uniqueProvinceCount > 1}
                <span class="text-[11px] font-semibold px-2.5 py-0.5 rounded-full bg-blue-50 text-[#111827] border border-blue-200">
                    {uniqueProvinceCount} {isLuarNegeri ? 'Negara' : 'Provinsi'}
                </span>
            {/if}
            {#if locations.length > 1}
                <span class="text-[11px] font-medium px-2.5 py-0.5 rounded-full bg-slate-100 text-slate-600 border border-slate-200">
                    {locations.length} Tujuan
                </span>
            {/if}
        </div>
    </div>
    
    <div class="p-6 space-y-6">
        <!-- Dynamic Location Rows (Mendukung 2+ Provinsi Berbeda dalam 1 Pengajuan) -->
        <div class="space-y-4">
            {#each locations as loc, i}
                <div class="space-y-4 p-4 rounded-xl border border-slate-200 bg-slate-50/40 relative">
                    <div class="flex items-center justify-between gap-2 pb-2 border-b border-slate-200/70">
                        <span class="text-xs font-semibold text-slate-700">
                            Tujuan {i + 1}
                            {#if loc.province}
                                <span class="text-slate-400 font-normal">·</span>
                                <span class="text-[#111827]">{toTitleCase(loc.province)}</span>
                            {/if}
                        </span>
                        {#if locations.length > 1 && !readonly}
                            <button 
                                type="button"
                                on:click={() => removeLocation(i)}
                                class="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium text-red-600 bg-red-50 hover:bg-red-100 border border-red-200 rounded-md transition-colors cursor-pointer"
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" viewBox="0 0 20 20" fill="currentColor">
                                    <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
                                </svg>
                                Hapus
                            </button>
                        {/if}
                    </div>

                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                        {#if isLuarNegeri}
                            <div class="space-y-2">
                                <Label class="text-slate-600 text-sm">Negara Tujuan *</Label>
                                <input
                                    type="text"
                                    list="country-options-list"
                                    placeholder="Pilih atau ketik nama negara..."
                                    bind:value={loc.province}
                                    disabled={readonly}
                                    class="flex h-10 w-full rounded-md border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#1F3FBF]/20 focus:border-[#1F3FBF] {readonly ? 'opacity-70 cursor-not-allowed' : ''}"
                                />
                            </div>
                            <div class="space-y-2">
                                <Label class="text-slate-600 text-sm">Kota / Lokasi Tujuan</Label>
                                <Input
                                    placeholder="Contoh: Jenewa, Tokyo, Singapura..."
                                    bind:value={loc.location}
                                    class="h-10 text-sm bg-white {readonly ? 'opacity-70 cursor-not-allowed' : ''}"
                                    disabled={readonly}
                                />
                            </div>
                        {:else}
                            <div class="space-y-2">
                                <Label class="text-slate-600 text-sm">Provinsi *</Label>
                                <Select bind:value={loc.province} class="h-10 text-sm bg-white {readonly ? 'opacity-70 cursor-not-allowed' : ''}" disabled={readonly} on:change={() => loc.location = ''}>
                                    <option value="" disabled selected>Pilih Provinsi</option>
                                    {#each provinces as prov}
                                        <option value={toTitleCase(prov.name)}>{toTitleCase(prov.name)}</option>
                                    {/each}
                                </Select>
                            </div>
                            <div class="space-y-2">
                                <Label class="text-slate-600 text-sm">Lokasi Dinas (Kab/Kota)</Label>
                                {#if loc.province && getRegencies(loc.province).length > 0}
                                    <Select bind:value={loc.location} class="h-10 text-sm bg-white {readonly ? 'opacity-70 cursor-not-allowed' : ''}" disabled={readonly}>
                                        <option value="" disabled selected>Pilih Kab/Kota</option>
                                        {#each getRegencies(loc.province) as regency}
                                            <option value={toTitleCase(regency)}>{toTitleCase(regency)}</option>
                                        {/each}
                                    </Select>
                                {:else}
                                    <Input placeholder="Pilih provinsi terlebih dahulu" bind:value={loc.location} class="h-10 text-sm bg-white {readonly ? 'opacity-70 cursor-not-allowed' : ''}" disabled={readonly || !loc.province} />
                                {/if}
                            </div>
                        {/if}
                    </div>

                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                        <div class="space-y-1">
                            <Label class="text-slate-500 text-[10px]  font-bold">Tanggal Mulai *</Label>
                            <Input type="date" bind:value={loc.startDate} class="h-9 text-xs bg-white {readonly ? 'opacity-70' : ''}" disabled={readonly} />
                        </div>
                        <div class="space-y-1">
                            <Label class="text-slate-500 text-[10px]  font-bold">Tanggal Selesai *</Label>
                            <Input type="date" bind:value={loc.endDate} min={loc.startDate || ''} class="h-9 text-xs bg-white {readonly ? 'opacity-70' : ''}" disabled={readonly} />
                        </div>
                    </div>
                </div>
            {/each}
        </div>

        <!-- Tambah Provinsi / Negara Tujuan -->
        {#if !readonly}
            <div class="space-y-1.5">
                <button 
                    type="button" 
                    on:click={addLocation}
                    class="w-full flex items-center justify-center gap-2 px-4 py-2.5 rounded-xl border border-dashed border-[#1F3FBF]/40 bg-blue-50/40 text-[#111827] text-sm font-semibold hover:bg-blue-50 hover:border-[#1F3FBF] transition-colors cursor-pointer"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
                    </svg>
                    {isLuarNegeri ? 'Tambah Negara / Lokasi Tujuan' : 'Tambah Provinsi / Lokasi Tujuan'}
                </button>
                <p class="text-xs text-slate-500">
                    {#if isLuarNegeri}
                        Bisa menambahkan 2 negara atau kota tujuan berbeda dalam satu pengajuan SPJ luar negeri.
                    {:else}
                        Bisa menambahkan 2 provinsi berbeda atau lebih dalam satu pengajuan SPJ. Jika tanggal perpindahan provinsi sama, uang harian tetap dihitung 1× per hari kalender.
                    {/if}
                </p>
            </div>
        {/if}

        {#if isLuarNegeri}
            <datalist id="country-options-list">
                {#each COMMON_COUNTRIES as country}
                    <option value={country}></option>
                {/each}
            </datalist>
        {/if}

        {#if !hidePurpose}
            <hr class="border-slate-100" />

            <!-- Purpose Section -->
            <div class="space-y-2">
                <Label class="text-slate-600 font-medium">Tujuan Perjalanan</Label>
                <Input
                    type="text"
                    placeholder="Tulis tujuan perjalanan dinas..."
                    bind:value={purpose}
                    disabled={readonly}
                    class="text-sm {readonly ? 'opacity-70 cursor-not-allowed' : ''}"
                />
            </div>
        {/if}

        <!-- Agenda Section -->
        <div class="space-y-2">
            <Label class="text-slate-600 font-medium">Detail Agenda</Label>
            <Textarea placeholder="Jelaskan detail agenda kegiatan secara singkat..." bind:value={agenda} class="min-h-[100px] text-sm resize-y {readonly ? 'opacity-70 cursor-not-allowed' : ''}" disabled={readonly} />
        </div>
    </div>
</div>
