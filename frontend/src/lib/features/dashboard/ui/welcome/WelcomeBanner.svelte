<script>
    export let role = '';
</script>

<div class="w-full rounded-xl border border-[#e6e3dc] border-l-[3px] border-l-[#14378c] bg-white px-6 py-5 shadow-[0_1px_2px_rgba(28,25,23,0.04)]">
    <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
        <slot />
    </div>
</div>
