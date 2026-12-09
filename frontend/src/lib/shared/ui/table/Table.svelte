<script>
    import { cn } from '$lib/shared/utils/utils';
    export let className = '';
</script>

<div class="relative w-full max-w-full overflow-x-auto overscroll-x-contain table-scrollbar table-scroll-shadows">
    <table class={cn('w-full caption-bottom text-sm', className)} {...$$restProps}>
        <slot />
    </table>
</div>
