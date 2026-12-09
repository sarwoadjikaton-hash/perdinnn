<script>
    import { getInitials, getStatusBadge, formatLocations } from '$lib/shared/utils/utils';
    import { userStore } from '$lib/features/auth/store';

    export let record;
    export let formatIDR;

    $: badge = getStatusBadge(record);
    $: isProtokol = $userStore.role !== 'super_admin' && $userStore.role !== 'kasubag';
</script>

<tr class="group hover:bg-blue-50/35 transition-colors duration-150 cursor-default">
    {#if isProtokol}
        <!-- Nomor SPJ Column -->
        <td class="px-6 py-4 align-middle">
            <span class="font-mono text-xs font-bold text-slate-700 bg-slate-100/90 px-2.5 py-1 rounded-lg border border-slate-200/70">
                {record.nomorSpdPetugas || '001'}
            </span>
        </td>

        <!-- Destination Column -->
        <td class="px-6 py-4 align-middle">
            <div class="flex items-start gap-2 font-medium text-slate-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-blue-500/75 mt-0.5 shrink-0" viewBox="0 0 20 20" fill="currentColor">
                    <path fill-rule="evenodd" d="M5.05 4.05a7 7 0 119.9 9.9L10 18.9l-4.95-4.95a7 7 0 010-9.9zM10 11a2 2 0 100-4 2 2 0 000 4z" clip-rule="evenodd" />
                </svg>
                <span class="leading-snug text-[13px]">{formatLocations(record)}</span>
            </div>
        </td>

        <!-- Date Column -->
        <td class="px-6 py-4 align-middle">
            <div class="inline-flex items-center gap-1.5 text-xs text-slate-600 font-medium bg-slate-50 px-2.5 py-1 rounded-lg border border-slate-200/60">
                <span>{new Date(record.startDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short' })}</span>
                <span class="text-slate-400">&rarr;</span>
                <span>{new Date(record.endDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })}</span>
            </div>
        </td>

        <!-- Status Column -->
        <td class="px-6 py-4 align-middle text-center">
            <span class="inline-flex items-center px-2.5 py-1 rounded-full text-[10px] font-bold  border ring-1 ring-inset {badge.class}">
                {badge.label}
            </span>
        </td>
    {:else}
        <!-- Employee Column -->
        <td class="px-6 py-4 align-middle">
            <div class="flex items-center gap-3">
                <div class="flex-none">
                    <div class="h-9 w-9 rounded-full bg-blue-50 text-blue-700 ring-1 ring-blue-200/80 flex items-center justify-center text-xs font-bold">
                        {getInitials(record.employee?.name || '-')}
                    </div>
                </div>
                <div class="flex flex-col min-w-0">
                    <span class="font-semibold text-[13.5px] text-slate-900 truncate group-hover:text-blue-700 transition-colors">
                        {record.employee?.name || '-'}
                    </span>
                    <span class="text-[11px] text-slate-500 font-mono tracking-tight mt-0.5">
                        {record.nomorSpdPetugas || record.spd}
                    </span>
                </div>
            </div>
        </td>

        <!-- Destination Column -->
        <td class="px-6 py-4 align-middle">
            <div class="flex items-start gap-2 font-medium text-slate-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-blue-500/75 mt-0.5 shrink-0" viewBox="0 0 20 20" fill="currentColor">
                    <path fill-rule="evenodd" d="M5.05 4.05a7 7 0 119.9 9.9L10 18.9l-4.95-4.95a7 7 0 010-9.9zM10 11a2 2 0 100-4 2 2 0 000 4z" clip-rule="evenodd" />
                </svg>
                <span class="leading-snug text-[13px]">{formatLocations(record)}</span>
            </div>
        </td>

        <!-- Date Column -->
        <td class="px-6 py-4 align-middle">
            <div class="flex flex-col">
                <span class="text-[13px] text-slate-700 font-semibold">
                    {new Date(record.startDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short' })}
                </span>
                <span class="text-[11px] text-slate-400">
                    {new Date(record.startDate).getFullYear()}
                </span>
            </div>
        </td>

        <!-- Status Column -->
        <td class="px-6 py-4 align-middle text-center">
            <span class="inline-flex items-center px-2.5 py-1 rounded-full text-[10px] font-bold  border ring-1 ring-inset {badge.class}">
                {badge.label}
            </span>
        </td>

        <!-- Cost Column -->
        <td class="px-6 py-4 align-middle text-right">
            <div class="flex flex-col items-end gap-0.5">
                <span class="font-mono text-[13px] font-bold text-slate-900 font-feature-settings-tnum">
                    {formatIDR(record.totalCost)}
                </span>
                {#if record.status === 'Approved' || record.paymentStatus === 'Paid'}
                     <span class="text-[10px] text-emerald-700 font-semibold bg-emerald-50 border border-emerald-100 px-1.5 py-0.2 rounded-full">Realisasi</span>
                {:else}
                     <span class="text-[10px] text-slate-400 font-medium">Estimasi</span>
                {/if}
            </div>
        </td>
    {/if}
</tr>

<style>
    .font-feature-settings-tnum {
        font-feature-settings: "tnum";
        font-variant-numeric: tabular-nums;
    }
</style>
