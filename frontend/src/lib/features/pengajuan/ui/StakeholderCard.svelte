<script>
    export let stakeholders = [];
    export let selectedStakeholder = '';
    export let readonly = false;
</script>

<div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
    <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50 flex items-center justify-between gap-2">
        <h3 class="font-semibold text-slate-800">Pimpinan / Stakeholder</h3>
        <span class="text-[11px] font-medium px-2 py-0.5 rounded-full bg-slate-100 text-slate-600 border border-slate-200">
            Opsional
        </span>
    </div>
    <div class="p-4 space-y-1.5">
        <label class="flex items-start space-x-3 p-3 rounded-lg border transition-colors {selectedStakeholder === '' ? 'border-[#14378c]/30 bg-blue-50/40' : 'border-transparent'} {readonly ? 'cursor-default opacity-70' : 'hover:bg-slate-50 cursor-pointer'}">
            <input type="radio" name="stakeholder" value="" bind:group={selectedStakeholder} disabled={readonly} class="mt-0.5 accent-[#14378c] h-4 w-4 shrink-0" />
            <div class="space-y-0.5">
                <span class="block text-sm font-semibold text-slate-800 leading-snug">Tanpa Pimpinan</span>
                <span class="block text-xs text-slate-500 leading-snug">Perjalanan dinas mandiri / tanpa pendampingan pimpinan.</span>
            </div>
        </label>

        <div class="border-t border-slate-100 my-2"></div>

        {#each stakeholders as sh}
            <label class="flex items-start space-x-3 p-3 rounded-lg border transition-colors {selectedStakeholder === sh ? 'border-[#14378c]/30 bg-blue-50/40' : 'border-transparent'} {readonly ? 'cursor-default opacity-70' : 'hover:bg-slate-50 cursor-pointer'}">
                <input type="radio" name="stakeholder" value={sh} bind:group={selectedStakeholder} disabled={readonly} class="mt-0.5 accent-[#14378c] h-4 w-4 shrink-0" />
                <span class="text-sm text-slate-700 leading-snug">{sh}</span>
            </label>
        {/each}
    </div>
</div>
