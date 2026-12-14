<script>
    import Dialog from '$lib/shared/ui/dialog/Dialog.svelte';

    export let open = false;
    export let title = 'Pemberitahuan';
    export let description = '';
    export let buttonText = 'Mengerti';
    export let onClose = () => {};

    function handleClose() {
        if (onClose) onClose();
        open = false;
    }
</script>

<Dialog bind:open hideCloseButton={true} class="max-w-[360px] p-6" on:close={handleClose}>
    <div class="flex flex-col items-center text-center">
        <div class="mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-[#FFF8E1] text-[#1F3FBF]">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                <path stroke-linecap="round" stroke-linejoin="round" d="M11.25 11.25l.041-.02a.75.75 0 011.063.852l-.708 2.836a.75.75 0 001.063.853l.041-.021M21 12a9 9 0 11-18 0 9 9 0 0118 0zm-9-3.75h.008v.008H12V8.25z" />
            </svg>
        </div>

        <h3 class="text-[17px] font-semibold tracking-[-0.01em] text-[#111827] leading-snug">
            {title}
        </h3>
        {#if description}
            <p class="mt-1.5 text-[13px] text-[#64748B] leading-relaxed">
                {description}
            </p>
        {/if}

        <div class="mt-6 w-full">
            <button
                type="button"
                on:click={handleClose}
                class="flex h-11 w-full items-center justify-center rounded-xl bg-[#1F3FBF] px-4 text-[14px] font-semibold text-[#F4F5F7] hover:bg-[#173199] active:scale-[0.98] transition-[background-color,transform] duration-150 cursor-pointer"
            >
                {buttonText}
            </button>
        </div>
    </div>
</Dialog>
