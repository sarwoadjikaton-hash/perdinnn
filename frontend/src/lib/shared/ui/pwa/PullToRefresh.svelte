<script>
    import { onMount } from 'svelte';
    import { browser } from '$app/environment';

    export let disabled = false;

    const THRESHOLD = 62;
    const MAX_PULL = 94;

    let pulling = false;
    let refreshing = false;
    let pullDistance = 0;
    let startY = 0;
    let startX = 0;
    let armed = false;
    let thresholdVibrated = false;

    $: progress = Math.min(1, pullDistance / THRESHOLD);
    $: ready = pullDistance >= THRESHOLD;
    $: showIndicator = pullDistance > 4 || refreshing;

    /** @param {EventTarget | null} target */
    function isInsideBlockingElement(target) {
        if (!(target instanceof Element)) return false;
        if (target.closest('[role="dialog"], [aria-modal="true"], input, textarea, select, [contenteditable="true"]')) {
            return true;
        }
        // Check if any ancestor scroll container is scrolled down
        let el = target;
        while (el && el !== document.body && el !== document.documentElement) {
            const style = window.getComputedStyle(el);
            const overflowY = style.overflowY;
            if ((overflowY === 'auto' || overflowY === 'scroll') && el.scrollTop > 1) {
                return true;
            }
            el = el.parentElement;
        }
        return false;
    }

    onMount(() => {
        if (!browser) return;

        /** @param {TouchEvent} e */
        function onTouchStart(e) {
            if (disabled || refreshing) return;
            if (e.touches.length !== 1) return;
            if (window.scrollY > 2) return;
            if (isInsideBlockingElement(e.target)) return;

            armed = true;
            pulling = false;
            thresholdVibrated = false;
            startY = e.touches[0].clientY;
            startX = e.touches[0].clientX;
        }

        /** @param {TouchEvent} e */
        function onTouchMove(e) {
            if (!armed || disabled || refreshing) return;
            if (e.touches.length !== 1) {
                armed = false;
                return;
            }

            const dy = e.touches[0].clientY - startY;
            const dx = Math.abs(e.touches[0].clientX - startX);

            // Cancel if scrolling up or swiping horizontally (e.g. table scroll)
            if (!pulling && (dy <= 6 || dx > dy * 1.15)) {
                if (dy < -4 || dx > 14) {
                    armed = false;
                }
                return;
            }

            if (window.scrollY > 2) {
                armed = false;
                pulling = false;
                pullDistance = 0;
                return;
            }

            if (dy > 6) {
                pulling = true;
                // Rubber-band curve for native iOS feel
                const damped = Math.min(MAX_PULL, (dy - 6) * 0.46);
                pullDistance = damped;

                if (damped >= THRESHOLD && !thresholdVibrated) {
                    thresholdVibrated = true;
                    try {
                        navigator.vibrate?.(12);
                    } catch {
                        // Ignore unsupported vibrate
                    }
                } else if (damped < THRESHOLD) {
                    thresholdVibrated = false;
                }

                if (e.cancelable) {
                    e.preventDefault();
                }
            }
        }

        function onTouchEnd() {
            if (!armed && !pulling) return;
            armed = false;

            if (pulling && pullDistance >= THRESHOLD && !refreshing) {
                refreshing = true;
                pulling = false;
                pullDistance = 54;
                try {
                    sessionStorage.setItem('siperdin_pwa_splash_v1', '1');
                } catch {
                    // Ignore
                }
                setTimeout(() => {
                    window.location.reload();
                }, 260);
            } else {
                pulling = false;
                pullDistance = 0;
            }
        }

        window.addEventListener('touchstart', onTouchStart, { passive: true });
        window.addEventListener('touchmove', onTouchMove, { passive: false });
        window.addEventListener('touchend', onTouchEnd, { passive: true });
        window.addEventListener('touchcancel', onTouchEnd, { passive: true });

        return () => {
            window.removeEventListener('touchstart', onTouchStart);
            window.removeEventListener('touchmove', onTouchMove);
            window.removeEventListener('touchend', onTouchEnd);
            window.removeEventListener('touchcancel', onTouchEnd);
        };
    });
</script>

{#if showIndicator}
    <div
        class="pointer-events-none fixed left-1/2 top-[calc(14px+env(safe-area-inset-top))] z-[90] md:hidden print:hidden"
        style="transform: translate3d(-50%, {Math.round(pullDistance)}px, 0); transition: {pulling ? 'none' : 'transform 240ms cubic-bezier(0.32, 0.72, 0, 1), opacity 200ms ease'}; opacity: {Math.min(1, progress * 1.35)};"
        role="status"
        aria-live="polite"
    >
        <div
            class="flex items-center gap-2 rounded-full border px-3.5 py-2 shadow-[0_8px_24px_rgba(27,40,86,0.16)] backdrop-blur-xl transition-colors duration-150 {ready || refreshing
                ? 'border-[#FF7A1A]/50 bg-[#1B2856] text-[#F7F3EB]'
                : 'border-[#E4DCCE] bg-[#FCF9F4]/95 text-[#1B2856]'}"
        >
            {#if refreshing}
                <svg
                    class="h-4 w-4 animate-spin text-[#FF7A1A]"
                    xmlns="http://www.w3.org/2000/svg"
                    fill="none"
                    viewBox="0 0 24 24"
                >
                    <circle class="opacity-25" cx="12" cy="12" r="9" stroke="currentColor" stroke-width="2.5"></circle>
                    <path class="opacity-95" fill="currentColor" d="M4 12a8 8 0 018-8V1.5C6.2 1.5 1.5 6.2 1.5 12H4z"></path>
                </svg>
                <span class="text-[12px] font-medium whitespace-nowrap">Memuat ulang...</span>
            {:else}
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    class="h-4 w-4 transition-transform duration-150 {ready ? 'text-[#FF7A1A]' : 'text-[#1B2856]'}"
                    style="transform: rotate({Math.round(progress * 180)}deg);"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                >
                    <path stroke-linecap="round" stroke-linejoin="round" d="M19 14l-7 7m0 0l-7-7m7 7V3" />
                </svg>
                <span class="text-[12px] font-medium whitespace-nowrap">
                    {ready ? 'Lepas untuk memuat ulang' : 'Tarik untuk memuat ulang'}
                </span>
            {/if}
        </div>
    </div>
{/if}
