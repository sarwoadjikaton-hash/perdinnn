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
        }, 1450);

        const hideTimer = setTimeout(() => {
            visible = false;
        }, 1820);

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
        <!-- Perfectly Centered Subtle Meridian & Latitude Backdrop (Pure SVG, zero off-center transform conflict) -->
        <svg
            class="pointer-events-none absolute inset-0 h-full w-full"
            viewBox="0 0 400 800"
            preserveAspectRatio="xMidYMid slice"
            fill="none"
        >
            <g class="splash-meridian" stroke="#F4F5F7" stroke-opacity="0.065" stroke-width="1">
                <circle cx="200" cy="390" r="118" />
                <circle cx="200" cy="390" r="188" stroke-dasharray="3 6" />
                <circle cx="200" cy="390" r="264" />
                <ellipse cx="200" cy="390" rx="108" ry="264" />
                <ellipse cx="200" cy="390" rx="264" ry="86" />
                <line x1="200" y1="90" x2="200" y2="690" stroke-opacity="0.045" />
                <line x1="0" y1="390" x2="400" y2="390" stroke-opacity="0.045" />
            </g>
        </svg>

        <!-- Center Travel Composition: Flight Route Arc + Brand Crest + Wordmark -->
        <div class="relative z-10 flex w-full max-w-[300px] flex-col items-center">
            <!-- Animated Flight Route Arc (Signature Travel Moment) -->
            <div class="mb-3 w-full">
                <svg
                    viewBox="0 0 300 92"
                    class="h-[88px] w-full overflow-visible"
                    fill="none"
                    xmlns="http://www.w3.org/2000/svg"
                >
                    <!-- Subtle Planned Route Guide (Dashed) -->
                    <path
                        d="M 28 72 Q 150 4 272 48"
                        stroke="#F4F5F7"
                        stroke-opacity="0.22"
                        stroke-width="1.5"
                        stroke-dasharray="4 5"
                        stroke-linecap="round"
                    />

                    <!-- Active Golden Flight Trail Drawing Smoothly Behind Plane -->
                    <path
                        class="splash-route-trail"
                        d="M 28 72 Q 150 4 272 48"
                        stroke="#FFC83D"
                        stroke-width="2.25"
                        stroke-linecap="round"
                    />

                    <!-- Departure Waypoint (Origin Pin) -->
                    <g class="splash-origin-pin">
                        <circle cx="28" cy="72" r="8" fill="#FFC83D" fill-opacity="0.18" />
                        <circle cx="28" cy="72" r="3.5" fill="#FFC83D" />
                    </g>

                    <!-- Mid-Route Coordinate Tick -->
                    <circle cx="150" cy="32" r="2" fill="#F4F5F7" fill-opacity="0.35" />

                    <!-- Arrival Waypoint (Destination Pin lights up as plane arrives) -->
                    <g class="splash-dest-pin">
                        <circle cx="272" cy="48" r="9" fill="#FFC83D" fill-opacity="0.22" />
                        <circle cx="272" cy="48" r="4" fill="#FFC83D" stroke="#1F3FBF" stroke-width="1.5" />
                    </g>

                    <!-- Crisp Minimalist Airplane Gliding Smoothly Along the Exact Bezier Arc -->
                    <g class="splash-plane">
                        <g transform="translate(-11, -11)">
                            <path
                                d="M21 11.5L13.5 9.2L10.2 3.2C9.9 2.7 9.3 2.5 8.8 2.8L8.1 3.1C7.7 3.3 7.5 3.8 7.7 4.2L9.4 9.5L4.5 9.5L2.7 7.2L1.5 7.2L2.4 11L1.5 14.8L2.7 14.8L4.5 12.5L9.4 12.5L7.7 17.8C7.5 18.2 7.7 18.7 8.1 18.9L8.8 19.2C9.3 19.5 9.9 19.3 10.2 18.8L13.5 12.8L21 10.5C21.6 10.3 21.6 11.7 21 11.5Z"
                                fill="#F4F5F7"
                                stroke="#1F3FBF"
                                stroke-width="0.6"
                                stroke-linejoin="round"
                            />
                        </g>
                        <animateMotion
                            dur="1.05s"
                            begin="0.12s"
                            fill="freeze"
                            rotate="auto"
                            calcMode="spline"
                            keyTimes="0;1"
                            keySplines="0.22 1 0.36 1"
                            path="M 28 72 Q 150 4 272 48"
                        />
                    </g>
                </svg>
            </div>

            <!-- Brand Crest Tile (Centered, Clean Border, No Blur/Glow Slop) -->
            <div class="splash-crest relative flex h-[84px] w-[84px] items-center justify-center rounded-[22px] border border-[#FFC83D]/70 bg-[#F4F5F7] p-3 shadow-[0_14px_32px_rgba(11,18,44,0.30)]">
                <img
                    src="/kemnaker-ri-logo-only.webp"
                    alt="Kemnaker RI"
                    class="h-full w-full object-contain"
                />
            </div>

            <!-- Wordmark & Route-Dot Divider -->
            <div class="splash-title mt-5 flex flex-col items-center text-center">
                <span class="text-[24px] font-semibold tracking-[0.04em] text-[#F4F5F7] leading-none">
                    SIPERDIN
                </span>

                <div class="splash-route-divider mt-3 flex items-center gap-2">
                    <span class="h-1.5 w-1.5 rounded-full bg-[#FFC83D]"></span>
                    <span class="h-[1.5px] w-12 rounded-full bg-[#FFC83D]/80"></span>
                    <span class="h-1.5 w-1.5 rounded-full bg-[#FFC83D]"></span>
                </div>

                <span class="splash-subtitle mt-3 text-[12px] font-medium text-[#F4F5F7]/80">
                    Sekretariat Jenderal · Kemnaker RI
                </span>
            </div>
        </div>

        <!-- Bottom subtle edition label -->
        <div class="splash-footer absolute bottom-[max(2rem,env(safe-area-inset-bottom))] text-[11px] font-mono text-[#F4F5F7]/50 tracking-wide">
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
        transform: scale(1.025);
        pointer-events: none;
    }

    .splash-meridian {
        opacity: 0;
        animation: splashFade 650ms cubic-bezier(0.22, 1, 0.36, 1) 40ms forwards;
    }

    .splash-route-trail {
        stroke-dasharray: 280;
        stroke-dashoffset: 280;
        animation: splashTrailDraw 1050ms cubic-bezier(0.22, 1, 0.36, 1) 120ms forwards;
    }

    .splash-origin-pin {
        opacity: 0;
        animation: splashFade 260ms ease-out 60ms forwards;
    }

    .splash-dest-pin {
        opacity: 0;
        transform-box: fill-box;
        transform-origin: center;
        animation: splashDestPop 320ms cubic-bezier(0.22, 1, 0.36, 1) 1020ms forwards;
    }

    .splash-plane {
        opacity: 0;
        animation: splashPlaneAppear 1080ms ease-out 100ms forwards;
    }

    .splash-crest {
        animation: splashCrestIn 520ms cubic-bezier(0.22, 1, 0.36, 1) 120ms both;
    }

    .splash-title {
        animation: splashRise 460ms cubic-bezier(0.22, 1, 0.36, 1) 240ms both;
    }

    .splash-route-divider {
        transform-origin: center;
        animation: splashBarGrow 440ms cubic-bezier(0.22, 1, 0.36, 1) 380ms both;
    }

    .splash-subtitle {
        animation: splashRise 420ms cubic-bezier(0.22, 1, 0.36, 1) 420ms both;
    }

    .splash-footer {
        animation: splashFade 420ms ease-out 500ms both;
    }

    @keyframes splashTrailDraw {
        to {
            stroke-dashoffset: 0;
        }
    }

    @keyframes splashPlaneAppear {
        0% {
            opacity: 0;
        }
        12% {
            opacity: 1;
        }
        92% {
            opacity: 1;
        }
        100% {
            opacity: 0.95;
        }
    }

    @keyframes splashDestPop {
        from {
            opacity: 0;
            transform: scale(0.5);
        }
        to {
            opacity: 1;
            transform: scale(1);
        }
    }

    @keyframes splashCrestIn {
        from {
            opacity: 0;
            transform: scale(0.86) translateY(10px);
        }
        to {
            opacity: 1;
            transform: scale(1) translateY(0);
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
