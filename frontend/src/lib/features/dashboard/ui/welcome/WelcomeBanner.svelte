<script>
    export let role = '';
</script>

<div class="w-full rounded-xl border border-[#E4DCCE] border-l-[3px] border-l-[#FF7A1A] bg-white px-6 py-5 shadow-[0_1px_2px_rgba(27,40,86,0.04)]">
    <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
        <slot />
    </div>
</div>
