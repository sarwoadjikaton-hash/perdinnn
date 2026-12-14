<script>
    export let role = '';
</script>

<div class="w-full rounded-xl border border-[#DDE1EA] border-l-[3px] border-l-[#FFC83D] bg-white px-6 py-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
    <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
        <slot />
    </div>
</div>
