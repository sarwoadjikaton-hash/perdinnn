<script>
    import { userStore } from '$lib/features/auth/store';
    import { toTitleCase, getTripChecklist } from '$lib/shared/utils/utils';
    export let records = [];

    $: activeRecords = [...records].sort((a, b) => new Date(b.startDate) - new Date(a.startDate));

    let expandedCards = {};

    $: if (activeRecords.length > 0 && Object.keys(expandedCards).length === 0) {
        expandedCards[activeRecords[0].id] = true;
    }

    function toggleCard(id) {
        expandedCards[id] = !expandedCards[id];
        expandedCards = expandedCards;
    }

    function getSteps(record) {
        const step1Done = true;
        const step2Done = record.status === 'Approved' || record.paymentStatus === 'Paid';
        const step3Done = record.reportStatus === 'Completed' || record.paymentStatus === 'Paid';
        const step4Done = record.paymentStatus === 'Paid';

        return [
            {
                id: 1,
                title: 'Pengajuan',
                description: 'Data perjalanan diajukan',
                isCompleted: step1Done,
                isCurrent: !step2Done
            },
            {
                id: 2,
                title: 'Verifikasi biaya',
                description: step2Done ? 'Disetujui tim keuangan' : 'Menunggu pemeriksaan keuangan',
                isCompleted: step2Done,
                isCurrent: step1Done && !step2Done
            },
            {
                id: 3,
                title: 'Laporan & berkas',
                description: 'Isi laporan dan unggah bukti',
                isCompleted: step3Done,
                isCurrent: step2Done && !step3Done,
                actionLabel: (!step3Done && $userStore.role !== 'kasubag') ? 'Lengkapi laporan' : null,
                actionLink: `/dashboard/laporan/${encodeURIComponent(record.spd || '')}`
            },
            {
                id: 4,
                title: 'Pencairan',
                description: 'Dana cair dan kuitansi siap cetak',
                isCompleted: step4Done,
                isCurrent: step3Done && !step4Done
            }
        ];
    }
</script>

<div class="space-y-4">
    <div>
        <h2 class="text-base font-medium text-[#1c1917]">Perjalanan yang sedang berjalan</h2>
        <p class="text-xs text-[#78716c] mt-0.5">Lihat tahapan pengajuan, laporan, sampai pencairan biaya</p>
    </div>

    {#if activeRecords.length === 0}
        <div class="bg-white rounded-xl border border-[#e6e3dc] border-dashed p-10 text-center">
            <h3 class="text-sm font-medium text-[#1c1917]">Belum ada perjalanan aktif</h3>
            <p class="text-xs text-[#78716c] mt-1">Tahapan perjalanan yang Anda ikuti akan muncul di sini</p>
        </div>
    {:else}
        <div class="grid gap-3">
            {#each activeRecords as record (record.id)}
                {@const steps = getSteps(record)}
                {@const isFullyDone = record.paymentStatus === 'Paid'}
                {@const isExpanded = expandedCards[record.id]}
                <div class="bg-white rounded-xl border border-[#e6e3dc] shadow-[0_1px_2px_rgba(28,25,23,0.04)] overflow-hidden">
                    <!-- svelte-ignore a11y-click-events-have-key-events -->
                    <!-- svelte-ignore a11y-no-static-element-interactions -->
                    <div class="p-5 cursor-pointer select-none hover:bg-[#f8f7f4]/60 transition-colors" on:click={() => toggleCard(record.id)}>
                        <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
                            <div class="flex-1 min-w-0">
                                <div class="flex flex-wrap items-center gap-2 mb-1.5">
                                    <span class="font-mono text-xs font-medium text-[#14378c] bg-[#eef2fa] px-2 py-0.5 rounded border border-[#d6e0f5]">{record.nomorSpdPetugas || record.spd}</span>
                                    <span class="font-mono text-xs text-[#78716c]">
                                        {new Date(record.startDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short'})} – {new Date(record.endDate).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric'})}
                                    </span>
                                    {#if isFullyDone}
                                        <span class="inline-flex items-center gap-1.5 text-xs font-medium text-emerald-700">
                                            <span class="h-1.5 w-1.5 rounded-full bg-emerald-600"></span>
                                            Selesai
                                        </span>
                                    {/if}
                                </div>
                                <h3 class="font-medium text-base text-[#1c1917] leading-snug">{record.purpose}</h3>
                                <p class="text-xs text-[#57534e] mt-1">
                                    {toTitleCase(record.location)}, {toTitleCase(record.province)}
                                </p>
                            </div>

                            <div class="flex items-center gap-3 shrink-0">
                                {#if !isFullyDone}
                                    <div class="inline-flex items-center gap-2 rounded-lg border border-[#e6e3dc] bg-[#f8f7f4] px-3 py-1.5 text-xs font-medium text-[#1c1917]">
                                        <span class="h-2 w-2 rounded-full bg-[#14378c]"></span>
                                        {steps.find(s => s.isCurrent)?.title || 'Menunggu'}
                                    </div>
                                {/if}
                                <span class="p-1 text-[#78716c]">
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 transition-transform duration-150 {isExpanded ? 'rotate-180' : ''}" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                        <path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7" />
                                    </svg>
                                </span>
                            </div>
                        </div>
                    </div>

                    {#if isExpanded}
                        <div class="px-5 pb-5 pt-4 border-t border-[#f2f0eb] bg-[#fdfcfa]">
                            <div class="hidden md:block relative mt-2">
                                <div class="absolute left-6 top-4 w-[calc(100%-3rem)] h-0.5 bg-[#e6e3dc]"></div>
                                <div class="absolute left-6 top-4 h-0.5 bg-[#14378c] transition-[width] duration-300" style="width: {(steps.filter(s => s.isCompleted).length - 1) / (steps.length - 1) * 100}%"></div>

                                <div class="flex justify-between relative z-10">
                                    {#each steps as step, i}
                                        <div class="flex flex-col items-center w-1/4">
                                            <div class="h-8 w-8 rounded-full flex items-center justify-center transition-colors {step.isCompleted ? 'bg-[#14378c] text-white' : (step.isCurrent ? 'bg-white border-2 border-[#14378c] text-[#14378c]' : 'bg-white border border-[#d6d3cb] text-[#78716c]')}">
                                                {#if step.isCompleted}
                                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                                                        <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                                                    </svg>
                                                {:else}
                                                    <span class="font-mono text-xs font-medium">{i + 1}</span>
                                                {/if}
                                            </div>
                                            <div class="text-center mt-2.5">
                                                <div class="text-xs font-medium {step.isCompleted || step.isCurrent ? 'text-[#1c1917]' : 'text-[#78716c]'}">{step.title}</div>
                                                <div class="text-[11px] text-[#78716c] mt-0.5">{step.description}</div>

                                                {#if step.actionLabel}
                                                    <a href={step.actionLink} class="mt-2 inline-block px-3 py-1 text-xs font-medium text-white bg-[#14378c] hover:bg-[#0f2b70] rounded-md transition-colors">
                                                        {step.actionLabel}
                                                    </a>
                                                {/if}
                                            </div>
                                        </div>
                                    {/each}
                                </div>
                            </div>

                            <div class="md:hidden flex flex-col space-y-5 relative pl-4 mt-2">
                                <div class="absolute left-6 top-2 bottom-2 w-0.5 bg-[#e6e3dc]"></div>
                                <div class="absolute left-6 top-2 w-0.5 bg-[#14378c]" style="height: {(steps.filter(s => s.isCompleted).length - 1) / (steps.length - 1) * 100}%"></div>

                                {#each steps as step}
                                    <div class="flex items-start gap-4 relative z-10">
                                        <div class="h-5 w-5 mt-0.5 rounded-full flex shrink-0 items-center justify-center {step.isCompleted ? 'bg-[#14378c] text-white' : (step.isCurrent ? 'bg-white border-2 border-[#14378c]' : 'bg-white border border-[#d6d3cb]')}">
                                            {#if step.isCompleted}
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" viewBox="0 0 20 20" fill="currentColor">
                                                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                                                </svg>
                                            {:else if step.isCurrent}
                                                <div class="h-1.5 w-1.5 rounded-full bg-[#14378c]"></div>
                                            {/if}
                                        </div>
                                        <div class="flex-1 pb-1">
                                            <div class="text-xs font-medium {step.isCompleted || step.isCurrent ? 'text-[#1c1917]' : 'text-[#78716c]'}">{step.title}</div>
                                            <div class="text-[11px] text-[#78716c] mt-0.5">{step.description}</div>

                                            {#if step.actionLabel}
                                                <a href={step.actionLink} class="mt-2 inline-block px-3 py-1 text-xs font-medium text-white bg-[#14378c] hover:bg-[#0f2b70] rounded-md transition-colors">
                                                    {step.actionLabel}
                                                </a>
                                            {/if}
                                        </div>
                                    </div>
                                {/each}
                            </div>

                            {#if getTripChecklist(record).isTripEnded && (getTripChecklist(record).missingSteps.length > 0 || getTripChecklist(record).missingFiles.length > 0)}
                                {@const cl = getTripChecklist(record)}
                                <div class="mt-4 rounded-lg border border-amber-200 bg-amber-50/70 p-4">
                                    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 mb-2">
                                        <span class="text-xs font-medium text-amber-950">Perjalanan sudah selesai, ada berkas yang belum lengkap</span>
                                        <a href="/dashboard/laporan/{encodeURIComponent(record.spd || '')}" class="inline-flex items-center px-3 py-1.5 rounded-lg bg-[#14378c] hover:bg-[#0f2b70] text-white text-xs font-medium transition-colors">
                                            Lengkapi berkas
                                        </a>
                                    </div>
                                    <ul class="list-disc pl-5 space-y-1 text-xs text-amber-900">
                                        {#each [...cl.missingSteps, ...cl.missingFiles] as missing}
                                            <li>{missing}</li>
                                        {/each}
                                    </ul>
                                </div>
                            {/if}
                        </div>
                    {/if}
                </div>
            {/each}
        </div>
    {/if}
</div>
