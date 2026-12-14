<script>
    import { onMount } from 'svelte';
    import { browser } from '$app/environment';

    export let disabled = false;

    let visible = false;
    let exiting = false;

    const SPLASH_KEY = 'siperdin_pwa_splash_v1';

    onMount(() => {
        if (!browser || disabled) return;

        // Respect reduced motion preference
        if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
            return;
        }

        // Show once per cold app open / session (skip on pull-to-refresh reloads)
        try {
            if (sessionStorage.getItem(SPLASH_KEY) === '1') {
                return;
            }
            sessionStorage.setItem(SPLASH_KEY, '1');
        } catch {
            // Continue if sessionStorage is unavailable
        }

        visible = true;

        const exitTimer = setTimeout(() => {
            exiting = true;
        }, 1150);

        const hideTimer = setTimeout(() => {
            visible = false;
        }, 1520);

        return () => {
            clearTimeout(exitTimer);
            clearTimeout(hideTimer);
        };
    });
</script>

{#if visible}
    <div
        class="pwa-splash fixed inset-0 z-[10000] flex flex-col items-center justify-center bg-[#1F3FBF] px-6 text-[#F4F5F7] select-none print:hidden"
        class:is-exiting={exiting}
        aria-hidden="true"
    >
        <!-- Subtle architectural backdrop circles (editorial, no neon glow) -->
        <div class="pointer-events-none absolute inset-0 overflow-hidden">
            <div class="splash-ring-outer absolute left-1/2 top-1/2 h-[320px] w-[320px] -translate-x-1/2 -translate-y-1/2 rounded-full border border-[#F4F5F7]/[0.06]"></div>
            <div class="splash-ring-inner absolute left-1/2 top-1/2 h-[220px] w-[220px] -translate-x-1/2 -translate-y-1/2 rounded-full border border-[#F4F5F7]/[0.08]"></div>
        </div>

        <!-- Center Brand Crest + Animated Orange Progress Ring -->
        <div class="relative z-10 flex flex-col items-center">
            <div class="splash-crest relative flex h-[96px] w-[96px] items-center justify-center">
                <!-- Animated Orange Ring Stroke -->
                <svg class="absolute inset-0 h-full w-full -rotate-90" viewBox="0 0 96 96" fill="none">
                    <rect
                        x="3"
                        y="3"
                        width="90"
                        height="90"
                        rx="26"
                        stroke="rgba(244, 245, 247, 0.14)"
                        stroke-width="2"
                    />
                    <rect
                        class="splash-stroke"
                        x="3"
                        y="3"
                        width="90"
                        height="90"
                        rx="26"
                        stroke="#FFC83D"
                        stroke-width="2.5"
                        stroke-linecap="round"
                    />
                </svg>

                <!-- Cream Emblem Tile -->
                <div class="flex h-[78px] w-[78px] items-center justify-center rounded-[21px] bg-[#F4F5F7] p-3 shadow-[0_14px_34px_rgba(11,18,44,0.38)]">
                    <img
                        src="/kemnaker-ri-logo-only.webp"
                        alt="Kemnaker RI"
                        class="h-full w-full object-contain"
                    />
                </div>
            </div>

            <!-- Wordmark & Accent Bar -->
            <div class="splash-title mt-6 flex flex-col items-center text-center">
                <span class="text-[24px] font-semibold tracking-[0.04em] text-[#F4F5F7] leading-none">
                    SIPERDIN
                </span>
                <div class="splash-accent-bar mt-3 h-[2.5px] w-10 rounded-full bg-[#FFC83D]"></div>
                <span class="splash-subtitle mt-3 text-[12px] font-medium text-[#F4F5F7]/75 tracking-[0.01em]">
                    Sekretariat Jenderal · Kemnaker RI
                </span>
            </div>
        </div>

        <!-- Bottom subtle edition label -->
        <div class="splash-footer absolute bottom-[max(2rem,env(safe-area-inset-bottom))] text-[11px] font-mono text-[#F4F5F7]/45 tracking-wide">
            SISTEM PERJALANAN DINAS 2026
        </div>
    </div>
{/if}

<style>
    .pwa-splash {
        opacity: 1;
        transform: scale(1);
        transition:
            opacity 360ms cubic-bezier(0.32, 0.72, 0, 1),
            transform 360ms cubic-bezier(0.32, 0.72, 0, 1);
        will-change: opacity, transform;
    }

    .pwa-splash.is-exiting {
        opacity: 0;
        transform: scale(1.035);
        pointer-events: none;
    }

    .splash-crest {
        animation: splashCrestIn 540ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }

    .splash-stroke {
        stroke-dasharray: 340;
        stroke-dashoffset: 340;
        animation: splashStrokeDraw 900ms cubic-bezier(0.32, 0.72, 0, 1) 120ms forwards;
    }

    .splash-ring-inner {
        animation: splashRingGrow 760ms cubic-bezier(0.22, 1, 0.36, 1) 80ms both;
    }

    .splash-ring-outer {
        animation: splashRingGrow 920ms cubic-bezier(0.22, 1, 0.36, 1) 140ms both;
    }

    .splash-title {
        animation: splashRise 460ms cubic-bezier(0.22, 1, 0.36, 1) 180ms both;
    }

    .splash-accent-bar {
        transform-origin: center;
        animation: splashBarGrow 420ms cubic-bezier(0.22, 1, 0.36, 1) 340ms both;
    }

    .splash-subtitle {
        animation: splashRise 420ms cubic-bezier(0.22, 1, 0.36, 1) 380ms both;
    }

    .splash-footer {
        animation: splashFade 420ms ease-out 460ms both;
    }

    @keyframes splashCrestIn {
        from {
            opacity: 0;
            transform: scale(0.8) translateY(10px);
        }
        to {
            opacity: 1;
            transform: scale(1) translateY(0);
        }
    }

    @keyframes splashStrokeDraw {
        to {
            stroke-dashoffset: 0;
        }
    }

    @keyframes splashRingGrow {
        from {
            opacity: 0;
            transform: translate(-50%, -50%) scale(0.75);
        }
        to {
            opacity: 1;
            transform: translate(-50%, -50%) scale(1);
        }
    }

    @keyframes splashRise {
        from {
            opacity: 0;
            transform: translateY(10px);
        }
        to {
            opacity: 1;
            transform: translateY(0);
        }
    }

    @keyframes splashBarGrow {
        from {
            opacity: 0;
            transform: scaleX(0);
        }
        to {
            opacity: 1;
            transform: scaleX(1);
        }
    }

    @keyframes splashFade {
        from {
            opacity: 0;
        }
        to {
            opacity: 1;
        }
    }
</style>
