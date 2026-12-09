<script>
    import { cn } from '$lib/shared/utils/utils';
    export let title = '';
    export let value = '';
    export let description = '';
    export let iconColor = 'blue';
    export let bgClass = '';
    export let textColorClass = 'text-[#1c1917]';
    export let titleColorClass = 'text-[#57534e]';
    export let descColorClass = 'text-[#78716c]';
    export let blobClass = '';
    export let iconContainerClass = '';
    export let isSecret = false;
    export let autoShrink = false;
    export let revealed = null;

    let localRevealed = false;
    $: effectiveRevealed = revealed !== null ? Boolean(revealed) : localRevealed;
</script>

<div class={cn("rounded-xl p-5 min-h-[132px] bg-white border border-[#e6e3dc] shadow-[0_1px_2px_rgba(28,25,23,0.04)] hover:border-[#d6d3cb] transition-colors duration-150", bgClass)}>
    <div class="flex flex-col h-full justify-between gap-3">
        <!-- Top Row: Title + Quiet Icon / Eye toggle -->
        <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
                <span class={cn("block text-[13px] font-medium truncate", titleColorClass)}>{title}</span>
                <span class={cn("block text-xs font-normal mt-0.5 truncate", descColorClass)}>{description}</span>
            </div>

            <div class="flex items-center gap-1.5 shrink-0">
                {#if isSecret && revealed === null}
                    <button
                        type="button"
                        class="flex h-7 w-7 items-center justify-center rounded-md text-[#78716c] hover:text-[#1c1917] hover:bg-[#f2f0eb] transition-colors cursor-pointer"
                        on:click={() => localRevealed = !localRevealed}
                        title={effectiveRevealed ? "Sembunyikan nominal" : "Tampilkan nominal"}
                        aria-label={effectiveRevealed ? "Sembunyikan nominal" : "Tampilkan nominal"}
                    >
                        {#if effectiveRevealed}
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
                            </svg>
                        {:else}
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                                <path stroke-linecap="round" stroke-linejoin="round" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                            </svg>
                        {/if}
                    </button>
                {:else if $$slots.icon}
                    <div class={cn("text-[#78716c] [&_svg]:h-4 [&_svg]:w-4 [&_svg]:stroke-[1.5]", iconContainerClass)}>
                        <slot name="icon" />
                    </div>
                {/if}
                <slot name="action" />
            </div>
        </div>

        <!-- KPI Value -->
        <div class="min-w-0">
            <div
                class={cn(
                    "font-mono font-medium font-feature-settings-tnum leading-tight min-w-0",
                    autoShrink ? "text-xl sm:text-[22px]" : "text-2xl lg:text-[28px]",
                    textColorClass
                )}
                title={isSecret && !effectiveRevealed ? "Tersembunyi" : value}
            >
                {#if isSecret && !effectiveRevealed}
                    <span class="tracking-widest text-[#78716c]">••••••••</span>
                {:else}
                    <span class="stat-value-text">{value}</span>
                {/if}
            </div>
            {#if $$slots.meta}
                <div class="mt-2.5">
                    <slot name="meta" isRevealed={effectiveRevealed} />
                </div>
            {/if}
        </div>

        <!-- Optional Filter Footer -->
        {#if $$slots.filter}
            <div class="flex items-center justify-between gap-2 pt-2.5 border-t border-[#f2f0eb]">
                <slot name="filter" />
            </div>
        {/if}
    </div>
</div>

<style>
    .font-feature-settings-tnum {
        font-feature-settings: "tnum";
        font-variant-numeric: tabular-nums;
    }
    .stat-value-text {
        display: block;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }
    @container (max-width: 220px) {
        .stat-value-text {
            font-size: 1.1rem;
        }
    }
</style>
