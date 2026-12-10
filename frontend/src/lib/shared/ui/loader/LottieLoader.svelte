<script>
    /** @type {string} */
    export let size = '64px';
    /** @type {string} */
    export let className = '';
    /** @type {boolean | null} */
    export let showLogo = null;

    $: numericSize = Number.parseFloat(size) || 64;
    $: isInverted = className.includes('invert');
    $: displayLogo = showLogo !== null ? showLogo : numericSize >= 52 && !isInverted;
</script>

<div
    class="relative inline-grid shrink-0 place-items-center {className}"
    style="width: {size}; height: {size};"
    role="status"
    aria-label="Memuat"
>
    {#if displayLogo}
        <!-- Precision Dual-Orbit Kemnaker Emblem Loader -->
        <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 100 100"
            class="col-start-1 row-start-1 h-full w-full"
            aria-hidden="true"
        >
            <!-- Quiet hairline outer track -->
            <circle
                cx="50"
                cy="50"
                r="45"
                fill="none"
                stroke="#e6e3dc"
                stroke-width="2.2"
            />
            <!-- Primary precision sweeping arc -->
            <circle
                cx="50"
                cy="50"
                r="45"
                fill="none"
                stroke="#14378c"
                stroke-width="2.8"
                stroke-linecap="round"
                class="kemnaker-arc-outer"
            />
            <!-- Subtle counter-rotating inner orbital arc -->
            <circle
                cx="50"
                cy="50"
                r="37"
                fill="none"
                stroke="#14378c"
                stroke-opacity="0.22"
                stroke-width="1.6"
                stroke-linecap="round"
                stroke-dasharray="58 175"
                class="kemnaker-arc-inner"
            />
        </svg>

        <!-- Centered Kemnaker Emblem -->
        <div
            class="col-start-1 row-start-1 flex items-center justify-center rounded-full bg-white shadow-[0_1px_3px_rgba(28,25,23,0.06)]"
            style="width: 60%; height: 60%; padding: 14%;"
        >
            <img
                src="/kemnaker-ri-logo-only.webp"
                alt="Logo Kemnaker RI"
                class="h-full w-full object-contain select-none pointer-events-none"
            />
        </div>
    {:else}
        <!-- Compact Precision Ring Spinner (Buttons & Inline Controls) -->
        <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 48 48"
            class="h-full w-full kemnaker-spin"
            aria-hidden="true"
        >
            <circle
                cx="24"
                cy="24"
                r="18"
                fill="none"
                stroke="currentColor"
                stroke-opacity="0.2"
                stroke-width="3.5"
                class="text-[#14378c]"
            />
            <circle
                cx="24"
                cy="24"
                r="18"
                fill="none"
                stroke="currentColor"
                stroke-width="3.5"
                stroke-linecap="round"
                stroke-dasharray="42 72"
                class="text-[#14378c]"
            />
        </svg>
    {/if}
</div>

<style>
    .kemnaker-arc-outer {
        transform-origin: 50px 50px;
        stroke-dasharray: 76 210;
        animation: kemnaker-orbit 1.15s cubic-bezier(0.45, 0.05, 0.55, 0.95) infinite;
    }

    .kemnaker-arc-inner {
        transform-origin: 50px 50px;
        animation: kemnaker-orbit-reverse 2.1s linear infinite;
    }

    .kemnaker-spin {
        animation: kemnaker-orbit 0.85s linear infinite;
    }

    @keyframes kemnaker-orbit {
        from {
            transform: rotate(0deg);
        }
        to {
            transform: rotate(360deg);
        }
    }

    @keyframes kemnaker-orbit-reverse {
        from {
            transform: rotate(360deg);
        }
        to {
            transform: rotate(0deg);
        }
    }
</style>
