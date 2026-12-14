<script>
    import { cn } from '$lib/shared/utils/utils';
    
    let className = undefined;
    export { className as class };
    export let value = '';
    
    $: classes = cn(
        'flex h-10 w-full items-center justify-between rounded-lg border border-slate-200 bg-white pl-3 pr-9 py-2 text-sm text-slate-700 ring-offset-background placeholder:text-muted-foreground focus:outline-none focus:border-[#1F3FBF] focus:ring-2 focus:ring-blue-100 disabled:cursor-not-allowed disabled:opacity-50 appearance-none cursor-pointer transition-colors',
        className
    );
</script>

<div class="relative w-full">
    <select data-custom-select="true" bind:value class={classes} {...$$restProps} on:change>
        <slot />
    </select>
    <div class="pointer-events-none absolute inset-y-0 right-2.5 flex items-center text-slate-500">
        <svg class="h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7" />
        </svg>
    </div>
</div>
