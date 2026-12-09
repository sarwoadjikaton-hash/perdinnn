<script>
    import { onMount } from 'svelte';

    let container;
    let isHovered = false;
    let mouseY = 240;
    let mouseX = 60;
    let targetMouseY = 240;
    let animId;

    function handleMouseMove(e) {
        if (!container) return;
        const rect = container.getBoundingClientRect();
        mouseX = e.clientX - rect.left;
        targetMouseY = Math.max(20, Math.min(rect.height - 20, e.clientY - rect.top));
        isHovered = true;
    }

    function handleMouseEnter(e) {
        handleMouseMove(e);
        isHovered = true;
    }

    function handleMouseLeave() {
        isHovered = false;
    }

    // Smooth lerp for traveling light beam at 60 FPS
    function loop() {
        if (isHovered) {
            mouseY += (targetMouseY - mouseY) * 0.18;
        } else {
            // Idle gentle breathe when not hovered
            mouseY += (240 - mouseY) * 0.05;
        }
        animId = requestAnimationFrame(loop);
    }

    onMount(() => {
        animId = requestAnimationFrame(loop);
        return () => {
            if (animId) cancelAnimationFrame(animId);
        };
    });
</script>

<!-- Vertical Typography Design: "Sekretariat Jenderal" with Traveling Light Interaction -->
<div
    bind:this={container}
    on:mousemove={handleMouseMove}
    on:mouseenter={handleMouseEnter}
    on:mouseleave={handleMouseLeave}
    role="region"
    aria-label="Typography Design Sekretariat Jenderal"
    class="relative select-none flex items-center gap-3 sm:gap-4 py-2 px-1 cursor-crosshair group transition-all duration-300"
    style="
        --mouse-y: {mouseY}px;
        --mouse-x: {mouseX}px;
        --is-hovered: {isHovered ? 1 : 0};
    "
>
    <!-- 1. Left Track: Decorative GovTech Architectural Spine -->
    <div class="flex flex-col items-center justify-between h-[480px] py-1 text-slate-400/80 pointer-events-none">
        <!-- Top: Star Icon & RI -->
        <div class="flex flex-col items-center gap-1 transition-all duration-300 {isHovered ? 'text-blue-600 scale-110' : ''}">
            <div class="w-5 h-5 rounded-md bg-white shadow-xs border border-slate-200/90 flex items-center justify-center text-blue-600 transition-colors">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3 fill-current" viewBox="0 0 24 24">
                    <path d="M12 2L15.09 8.26L22 9.27L17 14.14L18.18 21.02L12 17.77L5.82 21.02L7 14.14L2 9.27L8.91 8.26L12 2Z" />
                </svg>
            </div>
            <span class="text-[8px] font-mono font-bold tracking-widest uppercase">
                RI
            </span>
        </div>

        <!-- Center Guide Wire with traveling light indicator node -->
        <div class="relative w-[1.5px] h-[340px] bg-slate-200/90 rounded-full my-auto overflow-visible">
            <!-- Node that tracks cursor position vertically -->
            <div
                class="absolute -left-[3.5px] w-2.5 h-2.5 rounded-full bg-blue-500 shadow-sm transition-opacity duration-300 pointer-events-none"
                style="
                    top: calc(var(--mouse-y) - 70px);
                    opacity: {isHovered ? 1 : 0.35};
                    box-shadow: 0 0 {isHovered ? '10px #0284c7' : '0px transparent'};
                "
            ></div>
        </div>

        <!-- Bottom: Year & Status Dot -->
        <div class="flex flex-col items-center gap-1 transition-all duration-300 {isHovered ? 'text-blue-600 scale-110' : ''}">
            <span class="text-[9px] font-mono font-bold tracking-widest text-slate-400 uppercase">
                2026
            </span>
            <div class="w-1.5 h-1.5 rounded-full bg-blue-500 {isHovered ? 'animate-ping' : ''}"></div>
        </div>
    </div>

    <!-- 2. Traveling Light Spotlight / Beam Background Effect -->
    {#if isHovered}
        <div
            class="absolute pointer-events-none -translate-x-1/2 -translate-y-1/2 rounded-full blur-2xl transition-opacity duration-200"
            style="
                left: var(--mouse-x);
                top: var(--mouse-y);
                width: 140px;
                height: 140px;
                background: radial-gradient(circle, rgba(14,165,233,0.3) 0%, rgba(37,99,235,0.18) 45%, transparent 75%);
            "
        ></div>

        <!-- Vertical Traveling Light Blade -->
        <div
            class="absolute pointer-events-none w-14 h-24 -translate-y-1/2 rounded-full blur-md opacity-40 transition-opacity"
            style="
                left: 32px;
                top: var(--mouse-y);
                background: linear-gradient(to bottom, transparent, #38bdf8, transparent);
            "
        ></div>
    {/if}

    <!-- 3. Column: JENDERAL (Inner Column) -->
    <div class="relative flex items-center justify-center h-[480px]">
        <h2
            class="vertical-typography text-3xl sm:text-4xl lg:text-[42px] font-black tracking-[0.24em] uppercase transition-all duration-200 select-none leading-none"
            class:is-active={isHovered}
        >
            JENDERAL
        </h2>
    </div>

    <!-- 4. Column: SEKRETARIAT (Outer Column) -->
    <div class="relative flex items-center justify-center h-[480px]">
        <h2
            class="vertical-typography text-3xl sm:text-4xl lg:text-[42px] font-black tracking-[0.18em] uppercase transition-all duration-200 select-none leading-none"
            class:is-active={isHovered}
        >
            SEKRETARIAT
        </h2>
    </div>
</div>

<style>
    .vertical-typography {
        writing-mode: vertical-rl;
        text-orientation: mixed;
        /* Base color: blends harmoniously with background */
        color: rgba(148, 163, 184, 0.45);
        filter: drop-shadow(0 1px 1px rgba(255, 255, 255, 0.8));
        transition: filter 0.25s ease, transform 0.25s ease;
    }

    /* Traveling light gradient effect across the letters */
    .vertical-typography.is-active {
        background: linear-gradient(
            to bottom,
            rgba(148, 163, 184, 0.45) 0%,
            rgba(148, 163, 184, 0.45) calc(var(--mouse-y) - 100px),
            #0284c7 calc(var(--mouse-y) - 50px),
            #38bdf8 calc(var(--mouse-y) - 18px),
            #ffffff var(--mouse-y),
            #38bdf8 calc(var(--mouse-y) + 18px),
            #0284c7 calc(var(--mouse-y) + 50px),
            rgba(148, 163, 184, 0.45) calc(var(--mouse-y) + 100px),
            rgba(148, 163, 184, 0.45) 100%
        );
        -webkit-background-clip: text;
        -webkit-text-fill-color: transparent;
        filter: drop-shadow(0 0 16px rgba(14, 165, 233, 0.55)) drop-shadow(0 0 4px rgba(255, 255, 255, 0.8));
    }
</style>
