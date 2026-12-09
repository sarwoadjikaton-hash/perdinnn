<script>
    import { formatCurrency, toTitleCase } from '$lib/shared/utils/utils';

    export let breakdown = [];
    export let employeeCount = 0;
    export let totalCost = 0;
    export let readonly = false;
    export let hasTransitionOverlap = false;
    /** @type {Array<{ name: string, label: string, rate: number, days: number, total: number }>} */
    export let representationBreakdown = [];

    function formatToElegantStyle(amount) {
        return formatCurrency(amount);
    }

    function formatRawNumber(amount) {
        return formatCurrency(amount).replace('Rp', '').trim();
    }
</script>

<div class="bg-white rounded-xl border border-[#e6e3dc] overflow-hidden mt-6">
    <div class="px-5 py-3.5 bg-[#f8f7f4] border-b border-[#e6e3dc] flex items-center justify-between">
        <div class="flex items-center gap-2.5">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-[#14378c]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 7h6m0 10v-3m-3 3h.01M9 17h.01M9 14h.01M12 14h.01M15 11h.01M12 11h.01M9 11h.01M7 21h10a2 2 0 002-2V5a2 2 0 00-2-2H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
            </svg>
            <h3 class="text-sm font-semibold text-[#1c1917]">Estimasi Biaya</h3>
        </div>
        <span class="text-xs font-medium text-[#57534e] bg-white border border-[#e6e3dc] px-2.5 py-0.5 rounded-md">Luar Kota</span>
    </div>

    <div class="p-5 space-y-4 bg-white">
        <div class="space-y-2">
            {#each breakdown as item (item.id)}
                <div class="flex justify-between items-center p-3 rounded-lg border border-[#e6e3dc] bg-[#fdfcfa]">
                    <div class="min-w-0 pr-3">
                        <div class="text-sm font-semibold text-[#1c1917] truncate">{toTitleCase(item.province)}</div>
                        <div class="text-xs text-[#57534e] font-mono tabular-nums mt-0.5">{item.days} hari × {formatRawNumber(item.rate)}</div>
                    </div>
                    <div class="text-sm font-mono font-semibold tabular-nums text-[#1c1917] shrink-0">
                        {formatToElegantStyle(item.rate * item.days)}
                    </div>
                </div>
            {/each}

            <div class="flex justify-between items-center p-3 rounded-lg bg-[#f8f7f4] border border-[#e6e3dc]">
                <div class="text-sm font-medium text-[#57534e]">Jumlah petugas</div>
                <div class="text-sm font-mono font-semibold tabular-nums text-[#1c1917]">{employeeCount} orang</div>
            </div>

            {#if representationBreakdown.length > 0}
                <div class="rounded-lg bg-[#eef2fa] border border-[#dce4f5] p-3 space-y-1.5">
                    <div class="text-xs font-semibold text-[#14378c]">
                        Uang Representasi (SBM 28.2)
                    </div>
                    {#each representationBreakdown as rep}
                        <div class="flex items-center justify-between gap-2 text-xs">
                            <div class="min-w-0">
                                <div class="font-medium text-[#1c1917] truncate">{rep.name}</div>
                                <div class="text-[11px] text-[#57534e] font-mono tabular-nums">{rep.label} · {rep.days} hari × {formatRawNumber(rep.rate)}</div>
                            </div>
                            <span class="font-mono font-semibold tabular-nums text-[#14378c] shrink-0">{formatToElegantStyle(rep.total)}</span>
                        </div>
                    {/each}
                </div>
            {/if}
        </div>

        <div class="pt-4 border-t border-[#e6e3dc]">
            <div class="bg-[#14378c] p-4 rounded-lg flex items-center justify-between text-white">
                <div class="flex flex-col">
                    <span class="text-xs font-medium text-white/80">Total estimasi</span>
                    <span class="text-xl font-mono font-semibold tabular-nums tracking-tight mt-0.5">{formatToElegantStyle(totalCost)}</span>
                </div>
            </div>

            <div class="mt-3 flex gap-2 p-3 bg-[#fdf8ed] rounded-lg border border-[#edd9b3]">
                <p class="text-xs text-[#57534e] leading-relaxed">
                    Estimasi ini baru menghitung <span class="font-semibold text-[#1c1917]">Uang Harian (SBM)</span>. Biaya tiket dan penginapan dimasukkan saat pengisian laporan.
                    {#if hasTransitionOverlap}
                        <span class="block mt-1 text-[#92400e] font-medium">Hari perpindahan antarprovinsi dihitung satu kali sesuai tarif provinsi tujuan.</span>
                    {/if}
                </p>
            </div>
        </div>
    </div>
</div>
