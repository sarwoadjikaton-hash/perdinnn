<script>
    import Dialog from '$lib/shared/ui/dialog/Dialog.svelte';

    export let open = false;
    export let title = 'Konfirmasi';
    export let description = 'Apakah Anda yakin ingin melanjutkan?';
    export let confirmText = 'Lanjutkan';
    export let cancelText = 'Batal';
    export let onConfirm = () => {};
    export let onCancel = () => {};
    export let variant = 'default'; // 'default' | 'destructive' | 'danger' | 'warning'
    export let confirmButtonClass = '';

    $: isDestructive =
        variant === 'destructive' ||
        variant === 'danger' ||
        /hapus|delete/i.test(`${title} ${confirmText}`);
    $: isWarning = !isDestructive && variant === 'warning';

    function handleConfirm() {
        onConfirm();
        open = false;
    }

    function handleCancel() {
        onCancel();
        open = false;
    }
</script>

<Dialog bind:open hideCloseButton={true} class="max-w-[360px] p-6" on:close={handleCancel}>
    <div class="flex flex-col items-center text-center">
        <!-- Centered Icon Badge -->
        <div
            class="mb-4 flex h-12 w-12 items-center justify-center rounded-full {isDestructive
                ? 'bg-red-50 text-red-600'
                : isWarning
                  ? 'bg-[#FFF8E1] text-[#1F3FBF]'
                  : 'bg-[#EDF1FF] text-[#111827]'}"
        >
            {#if isDestructive}
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                </svg>
            {:else if isWarning}
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z" />
                </svg>
            {:else}
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
            {/if}
        </div>

        <h3 class="text-[17px] font-semibold tracking-[-0.01em] text-[#111827] leading-snug">
            {title}
        </h3>
        {#if description}
            <p class="mt-1.5 text-[13px] text-[#64748B] leading-relaxed">
                {description}
            </p>
        {/if}

        <!-- Equal 50/50 Action Buttons -->
        <div class="mt-6 grid w-full grid-cols-2 gap-3">
            <button
                type="button"
                on:click={handleCancel}
                class="flex h-11 items-center justify-center rounded-xl border border-[#DDE1EA] bg-white px-4 text-[14px] font-medium text-[#111827] hover:bg-[#EAEDF2] active:scale-[0.98] transition-[background-color,transform] duration-150 cursor-pointer"
            >
                {cancelText}
            </button>
            <button
                type="button"
                on:click={handleConfirm}
                class="flex h-11 items-center justify-center rounded-xl px-4 text-[14px] font-semibold active:scale-[0.98] transition-[background-color,transform] duration-150 cursor-pointer {confirmButtonClass ||
                    (isDestructive
                        ? 'bg-red-600 text-white hover:bg-red-700'
                        : 'bg-[#FFC83D] text-[#111827] hover:bg-[#EAB308]')}"
            >
                {confirmText}
            </button>
        </div>
    </div>
</Dialog>
