<script>
    import { cn } from '$lib/shared/utils/utils';
    
    let className = undefined;
    export { className as class };
    export let variant = 'default';
    export let size = 'default';
    
    /** @type {Record<string, string>} */
    const variants = {
        default: 'bg-[#1B2856] text-[#F7F3EB] hover:bg-[#131D42]',
        accent: 'bg-[#FF7A1A] text-[#1B2856] font-semibold hover:bg-[#F06A0A]',
        destructive: 'bg-destructive text-destructive-foreground hover:bg-destructive/90',
        outline: 'border border-[#E4DCCE] bg-white text-[#1B2856] hover:bg-[#EFE9DE]',
        secondary: 'bg-[#EFE9DE] text-[#1B2856] hover:bg-[#E4DCCE]',
        ghost: 'text-[#1B2856] hover:bg-[#EFE9DE]',
        link: 'text-[#1B2856] underline-offset-4 hover:underline'
    };
    
    /** @type {Record<string, string>} */
    const sizes = {
        default: 'h-10 px-4 py-2',
        sm: 'h-9 rounded-md px-3',
        lg: 'h-11 rounded-md px-8',
        icon: 'h-10 w-10'
    };
    
    $: classes = cn(
        'inline-flex items-center justify-center whitespace-nowrap rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50',
        variants[variant],
        sizes[size],
        className
    );
</script>

<button class={classes} {...$$restProps} on:click>
    <slot />
</button>
