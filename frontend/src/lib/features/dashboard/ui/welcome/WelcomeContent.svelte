<script>
    export let role = '';

    const todayLabel = new Date().toLocaleDateString('id-ID', {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        year: 'numeric'
    });
</script>

<div class="flex flex-col gap-1 max-w-2xl">
    <span class="font-mono text-xs text-[#6E7894]">
        {todayLabel}
    </span>
    <h1 class="text-2xl md:text-[28px] font-medium tracking-[-0.015em] text-[#1B2856] leading-tight">
        Ringkasan perjalanan dinas
    </h1>
    <p class="text-[#4A5575] text-xs sm:text-sm">
        Sekretariat Jenderal Kementerian Ketenagakerjaan RI
    </p>
</div>
