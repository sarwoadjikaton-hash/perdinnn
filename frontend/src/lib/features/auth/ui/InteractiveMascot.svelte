<script>
    import { onMount, onDestroy } from 'svelte';
    import { browser } from '$app/environment';

    export let isPasswordFocused = false;
    export let showPassword = false;
    export let isUsernameFocused = false;
    export let isHoveringSubmit = false;
    export let isLoading = false;
    export let hasError = false;

    // Movement mode: 'floating' (follows cursor freely around page) or 'docked' (stays above login card)
    let movementMode = 'floating'; // Default to exciting floating companion

    // Mascot DOM element reference & Dock placeholder reference
    let mascotElement;
    let windowWidth = 1200;
    let windowHeight = 800;

    // Mouse coordinates
    let mouseX = 600;
    let mouseY = 400;
    let prevMouseX = 600;

    // Mascot flight position (Screen coordinates for floating mode)
    let posX = 600;
    let posY = 300;
    let targetX = 600;
    let targetY = 300;
    let velocityX = 0;
    let bankAngle = 0; // Flight banking roll angle (-15deg to +15deg)

    // Eye pupil coordinates
    let pupilX = 0;
    let pupilY = 0;
    let targetPupilX = 0;
    let targetPupilY = 0;

    // 3D Head Tilt
    let headTiltX = 0;
    let headTiltY = 0;
    let targetHeadTiltX = 0;
    let targetHeadTiltY = 0;

    // Hands tracking angle (Points towards cursor when floating)
    let handPointAngle = 0;

    // Interactive Click Trick: 360 Spin / Flip
    let isDoingTrick = false;
    let trickRotation = 0;
    let showSparkles = false;

    // Blinking
    let isBlinking = false;
    let blinkTimer;

    // Floating bob counter for hover physics
    let floatCounter = 0;

    // Speech text based on state and mode
    $: speechText = getSpeechText(
        isDoingTrick,
        isPasswordFocused,
        showPassword,
        isUsernameFocused,
        isHoveringSubmit,
        isLoading,
        hasError,
        movementMode
    );

    function getSpeechText(trick, pwFocus, showPw, userFocus, hoverSub, loading, err, mode) {
        if (trick) return 'Wuhuu! Siap mengawal perjalanan dinas! 🎉✨';
        if (loading) return 'Memverifikasi akun... Tunggu sebentar ya! ⏳';
        if (err) return 'Waduh, data belum cocok! Coba cek lagi yuk 🧐';
        if (hoverSub) return 'Siap bertugas? Klik tombol untuk masuk! 🚀';
        if (pwFocus && showPw) return 'Aha! Password-nya lagi diintip nih! 👀';
        if (pwFocus) return 'Tenang, aku tutup mata kok! Passwordmu aman 🙈';
        if (userFocus) return 'Silakan isi username atau akun protokol Anda ✍️';
        if (mode === 'floating') return 'Aku terbang mengikutimu! Gerakkan kursor ke mana saja ✈️';
        return 'Halo Rekan Kemnaker! Aku Si Naker, siap membantu 👋';
    }

    function toggleMovementMode() {
        movementMode = movementMode === 'floating' ? 'docked' : 'floating';
    }

    function triggerTrick() {
        if (isDoingTrick) return;
        isDoingTrick = true;
        showSparkles = true;
        trickRotation += 360;
        setTimeout(() => {
            isDoingTrick = false;
        }, 800);
        setTimeout(() => {
            showSparkles = false;
        }, 1200);
    }

    let animFrameId;

    function handleMouseMove(e) {
        mouseX = e.clientX;
        mouseY = e.clientY;
    }

    function updateAnimation() {
        floatCounter += 0.05;
        const hoverBob = Math.sin(floatCounter) * 6;

        // Calculate horizontal mouse velocity for flight banking
        velocityX = mouseX - prevMouseX;
        prevMouseX = mouseX;

        // Find dock anchor element on page
        const dockAnchor = document.getElementById('mascot-dock-anchor');
        const isInteractingWithForm = isUsernameFocused || isPasswordFocused || isHoveringSubmit || isLoading;

        if (movementMode === 'docked' || (dockAnchor && isInteractingWithForm)) {
            // DOCKED MODE: Mascot positions itself smoothly at the dock anchor above the login card
            if (dockAnchor) {
                const rect = dockAnchor.getBoundingClientRect();
                targetX = rect.left + rect.width / 2;
                targetY = rect.top + rect.height / 2 + hoverBob;
            }
            bankAngle = 0;
        } else {
            // FLOATING MODE: Mascot follows cursor across the screen, hovering to the side
            // Place mascot safely to the side so it doesn't obstruct mouse clicks
            const offsetX = mouseX > windowWidth / 2 ? -130 : 130;
            const offsetY = -60 + hoverBob;

            // Clamp inside screen bounds
            targetX = Math.max(90, Math.min(windowWidth - 90, mouseX + offsetX));
            targetY = Math.max(90, Math.min(windowHeight - 120, mouseY + offsetY));

            // Bank angle based on velocity (banking like an airplane/bird)
            const targetBank = Math.max(-18, Math.min(18, velocityX * 1.2));
            bankAngle += (targetBank - bankAngle) * 0.12;
        }

        // Smooth Lerp for mascot position (fluid spring damping)
        const lerpFactor = movementMode === 'floating' && !isInteractingWithForm ? 0.08 : 0.14;
        posX += (targetX - posX) * lerpFactor;
        posY += (targetY - posY) * lerpFactor;

        // Calculate vector from mascot center to mouse for eye pupil and head angle
        const dx = mouseX - posX;
        const dy = mouseY - posY;
        const dist = Math.hypot(dx, dy);
        const angle = Math.atan2(dy, dx);

        // Hand pointing angle
        handPointAngle = (angle * 180) / Math.PI;

        // Eye tracking
        const maxTravel = 13;
        const travel = Math.min(dist * 0.04, maxTravel);

        if (isUsernameFocused) {
            targetPupilX = 2;
            targetPupilY = 10;
            targetHeadTiltX = 8;
            targetHeadTiltY = 4;
        } else if (isPasswordFocused && !showPassword) {
            targetPupilX = 0;
            targetPupilY = 0;
            targetHeadTiltX = -2;
            targetHeadTiltY = 0;
        } else if (isPasswordFocused && showPassword) {
            targetPupilX = 10;
            targetPupilY = 3;
            targetHeadTiltX = 4;
            targetHeadTiltY = 8;
        } else {
            targetPupilX = Math.cos(angle) * travel;
            targetPupilY = Math.sin(angle) * travel;

            // 3D Perspective Head Tilt
            targetHeadTiltY = Math.max(-18, Math.min(18, (dx / (windowWidth || 1000)) * 28));
            targetHeadTiltX = Math.max(-14, Math.min(14, (-dy / (windowHeight || 800)) * 22));
        }

        pupilX += (targetPupilX - pupilX) * 0.18;
        pupilY += (targetPupilY - pupilY) * 0.18;
        headTiltX += (targetHeadTiltX - headTiltX) * 0.12;
        headTiltY += (targetHeadTiltY - headTiltY) * 0.12;

        animFrameId = requestAnimationFrame(updateAnimation);
    }

    onMount(() => {
        if (browser) {
            windowWidth = window.innerWidth;
            windowHeight = window.innerHeight;

            // Set initial position near center right
            posX = windowWidth * 0.7;
            posY = windowHeight * 0.35;
            targetX = posX;
            targetY = posY;

            window.addEventListener('mousemove', handleMouseMove);

            // Natural blinking cycle
            const scheduleBlink = () => {
                const nextBlink = 3000 + Math.random() * 3500;
                blinkTimer = setTimeout(() => {
                    isBlinking = true;
                    setTimeout(() => {
                        isBlinking = false;
                        scheduleBlink();
                    }, 170);
                }, nextBlink);
            };
            scheduleBlink();

            animFrameId = requestAnimationFrame(updateAnimation);
        }
    });

    onDestroy(() => {
        if (browser) {
            window.removeEventListener('mousemove', handleMouseMove);
            if (animFrameId) cancelAnimationFrame(animFrameId);
            if (blinkTimer) clearTimeout(blinkTimer);
        }
    });
</script>

<svelte:window bind:innerWidth={windowWidth} bind:innerHeight={windowHeight} />

<!-- FLOATING COMPANION WRAPPER (Fixed on screen or anchored) -->
<div
    class="fixed z-40 pointer-events-none select-none transition-opacity duration-300"
    style="left: {posX}px; top: {posY}px; transform: translate(-50%, -50%);"
    bind:this={mascotElement}
>
    <div class="relative flex flex-col items-center pointer-events-auto">
        <!-- Interactive Speech Bubble -->
        <div
            class="relative mb-2.5 px-3.5 py-1.5 bg-white/95 backdrop-blur-md rounded-2xl shadow-xl border border-blue-200/80 text-[11px] font-bold text-slate-800 transition-all duration-300 max-w-[240px] text-center"
            style="box-shadow: 0 10px 25px -5px rgba(30, 58, 138, 0.25);"
        >
            <span>{speechText}</span>
            <!-- Speech Arrow -->
            <div class="absolute -bottom-1.5 left-1/2 transform -translate-x-1/2 w-3 h-3 bg-white/95 border-b border-r border-blue-200 rotate-45"></div>
        </div>

        <!-- Mode Toggle Chip & Trick Button -->
        <div class="mb-2 flex items-center gap-1.5">
            <button
                type="button"
                class="px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-slate-900/80 hover:bg-[#1B2856] text-white border border-white/20 backdrop-blur-md shadow-md transition-all transform hover:scale-105 active:scale-95 cursor-pointer flex items-center gap-1"
                on:click={toggleMovementMode}
                title="Ganti Mode Pergerakan Maskot"
            >
                {#if movementMode === 'floating'}
                    <span>✈️ Mode Terbang</span>
                    <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
                {:else}
                    <span>📌 Mode Menjaga Form</span>
                {/if}
            </button>

            <button
                type="button"
                class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-amber-500/80 hover:bg-amber-600 text-slate-950 border border-amber-300/40 backdrop-blur-md shadow-md transition-all transform hover:scale-105 active:scale-95 cursor-pointer"
                on:click={triggerTrick}
                title="Klik untuk aksi salto 360!"
            >
                ✨ Salto!
            </button>
        </div>

        <!-- Star Sparkles Burst (When clicked or trick triggered) -->
        {#if showSparkles}
            <div class="absolute inset-0 pointer-events-none z-50 flex items-center justify-center">
                <span class="sparkle s1">⭐</span>
                <span class="sparkle s2">✨</span>
                <span class="sparkle s3">🌟</span>
                <span class="sparkle s4">✨</span>
            </div>
        {/if}

        <!-- Mascot SVG Stage with 3D Tilt, Bank, and Trick Rotation -->
        <div
            class="w-44 h-48 sm:w-52 sm:h-56 relative flex items-center justify-center cursor-pointer transition-transform duration-75 ease-out"
            style="perspective: 800px;"
            on:click={triggerTrick}
            role="button"
            tabindex="0"
            on:keydown={(e) => e.key === 'Enter' && triggerTrick()}
            title="Klik Si Naker untuk salto!"
        >
            <svg
                viewBox="0 0 240 260"
                class="w-full h-full drop-shadow-2xl overflow-visible"
                style="transform: rotateZ({bankAngle}deg) rotateX({headTiltX}deg) rotateY({headTiltY + trickRotation}deg); transform-style: preserve-3d; transition: transform {isDoingTrick ? '0.75s cubic-bezier(0.34, 1.56, 0.64, 1)' : '0.06s linear'};"
                xmlns="http://www.w3.org/2000/svg"
            >
                <defs>
                    <!-- Body Gradients -->
                    <linearGradient id="suitGrad" x1="0%" y1="0%" x2="100%" y2="100%">
                        <stop offset="0%" stop-color="#1e3a8a" />
                        <stop offset="50%" stop-color="#172554" />
                        <stop offset="100%" stop-color="#0f172a" />
                    </linearGradient>

                    <linearGradient id="headGrad" x1="0%" y1="0%" x2="0%" y2="100%">
                        <stop offset="0%" stop-color="#ffffff" />
                        <stop offset="70%" stop-color="#f1f5f9" />
                        <stop offset="100%" stop-color="#e2e8f0" />
                    </linearGradient>

                    <linearGradient id="capGrad" x1="0%" y1="0%" x2="100%" y2="100%">
                        <stop offset="0%" stop-color="#1e40af" />
                        <stop offset="100%" stop-color="#0f172a" />
                    </linearGradient>

                    <linearGradient id="goldGrad" x1="0%" y1="0%" x2="100%" y2="100%">
                        <stop offset="0%" stop-color="#fef08a" />
                        <stop offset="50%" stop-color="#eab308" />
                        <stop offset="100%" stop-color="#ca8a04" />
                    </linearGradient>

                    <linearGradient id="eyeGrad" x1="0%" y1="0%" x2="0%" y2="100%">
                        <stop offset="0%" stop-color="#0284c7" />
                        <stop offset="60%" stop-color="#0369a1" />
                        <stop offset="100%" stop-color="#0c4a6e" />
                    </linearGradient>

                    <radialGradient id="jetAura" cx="50%" cy="50%" r="50%">
                        <stop offset="0%" stop-color="#38bdf8" stop-opacity="0.9" />
                        <stop offset="60%" stop-color="#0284c7" stop-opacity="0.4" />
                        <stop offset="100%" stop-color="#0284c7" stop-opacity="0" />
                    </radialGradient>

                    <radialGradient id="cheekGlow" cx="50%" cy="50%" r="50%">
                        <stop offset="0%" stop-color="#fda4af" stop-opacity="0.8" />
                        <stop offset="100%" stop-color="#fda4af" stop-opacity="0" />
                    </radialGradient>

                    <filter id="softShadow" x="-10%" y="-10%" width="120%" height="120%">
                        <feDropShadow dx="0" dy="4" stdDeviation="5" flood-color="#0f172a" flood-opacity="0.25" />
                    </filter>
                </defs>

                <!-- FLIGHT GLOW / THRUSTER AURA (Visible in Floating Mode) -->
                {#if movementMode === 'floating'}
                    <g transform="translate(120, 250)">
                        <ellipse cx="0" cy="5" rx="35" ry="12" fill="url(#jetAura)" class="animate-pulse" />
                        <ellipse cx="0" cy="8" rx="18" ry="6" fill="#e0f2fe" opacity="0.9" />
                    </g>
                {/if}

                <!-- 1. BODY & UNIFORM (Birokrat Protokol Kemnaker RI) -->
                <g id="body-group">
                    <!-- Torso Suit -->
                    <path
                        d="M 50 195 Q 120 180 190 195 L 205 255 Q 120 265 35 255 Z"
                        fill="url(#suitGrad)"
                        stroke="#1e3a8a"
                        stroke-width="2"
                        filter="url(#softShadow)"
                    />

                    <!-- White Shirt Collar -->
                    <polygon points="120,185 92,215 148,215" fill="#ffffff" />
                    <polygon points="92,215 120,240 148,215 120,225" fill="#f8fafc" />

                    <!-- Official Gold Tie -->
                    <polygon points="115,215 125,215 128,245 120,252 112,245" fill="url(#goldGrad)" stroke="#b45309" stroke-width="0.8" />

                    <!-- Suit Lapels -->
                    <polygon points="65,190 98,225 90,250 55,205" fill="#1e293b" />
                    <polygon points="175,190 142,225 150,250 185,205" fill="#1e293b" />

                    <!-- ID Card Lanyard (Protokol Badge) -->
                    <path d="M 85 190 Q 120 230 155 190" fill="none" stroke="#eab308" stroke-width="2" stroke-dasharray="4,2" />
                    <g transform="translate(108, 222)">
                        <rect x="0" y="0" width="24" height="28" rx="3" fill="#ffffff" stroke="#94a3b8" stroke-width="0.8" />
                        <rect x="3" y="3" width="18" height="6" rx="1.5" fill="#1e3a8a" />
                        <circle cx="12" cy="15" r="3.5" fill="url(#goldGrad)" />
                        <rect x="5" y="21" width="14" height="2" rx="0.5" fill="#cbd5e1" />
                        <rect x="7" y="24" width="10" height="1.5" rx="0.5" fill="#cbd5e1" />
                    </g>
                </g>

                <!-- 2. HEAD & FACE GROUP -->
                <g id="head-group" transform="translate(120, 115)">
                    <!-- Digital Protocol Wings / Ears (Flutter dynamically with movement) -->
                    <g transform="rotate({Math.sin(floatCounter * 2) * 5} -72 -10)">
                        <ellipse cx="-72" cy="-10" rx="12" ry="24" fill="#1e3a8a" transform="rotate(-20 -72 -10)" />
                        <ellipse cx="-72" cy="-10" rx="6" ry="16" fill="url(#goldGrad)" transform="rotate(-20 -72 -10)" />
                    </g>
                    <g transform="rotate({-Math.sin(floatCounter * 2) * 5} 72 -10)">
                        <ellipse cx="72" cy="-10" rx="12" ry="24" fill="#1e3a8a" transform="rotate(20 72 -10)" />
                        <ellipse cx="72" cy="-10" rx="6" ry="16" fill="url(#goldGrad)" transform="rotate(20 72 -10)" />
                    </g>

                    <!-- Main Head Capsule -->
                    <rect
                        x="-68"
                        y="-70"
                        width="136"
                        height="132"
                        rx="58"
                        fill="url(#headGrad)"
                        stroke="#cbd5e1"
                        stroke-width="2"
                        filter="url(#softShadow)"
                    />

                    <!-- Official Kemnaker Peaked Cap -->
                    <g id="officer-cap">
                        <path
                            d="M -70 -48 Q 0 -95 70 -48 Q 72 -28 62 -22 Q 0 -38 -62 -22 Q -72 -28 -70 -48 Z"
                            fill="url(#capGrad)"
                            stroke="#0f172a"
                            stroke-width="1.5"
                        />
                        <path d="M -60 -24 Q 0 -38 60 -24" fill="none" stroke="url(#goldGrad)" stroke-width="3" />
                        <!-- Garuda Emblem -->
                        <g transform="translate(0, -50)">
                            <circle cx="0" cy="0" r="10" fill="url(#goldGrad)" stroke="#a16207" stroke-width="1" />
                            <path d="M -7 2 Q -4 -5 0 -2 Q 4 -5 7 2 Q 0 5 -7 2 Z" fill="#78350f" />
                            <polygon points="0,-6 -2,-1 2,-1" fill="#78350f" />
                        </g>
                        <!-- Cap Visor -->
                        <path
                            d="M -56 -20 Q 0 -32 56 -20 Q 45 -2 0 4 Q -45 -2 -56 -20 Z"
                            fill="#020617"
                            opacity="0.9"
                        />
                        <path d="M -40 -16 Q 0 -24 40 -16" fill="none" stroke="#60a5fa" stroke-width="1.5" opacity="0.6" />
                    </g>

                    <!-- Cheeks (Blushing) -->
                    <circle cx="-42" cy="22" r="11" fill="url(#cheekGlow)" />
                    <circle cx="42" cy="22" r="11" fill="url(#cheekGlow)" />

                    <!-- Left Eye -->
                    <g id="left-eye-socket" transform="translate(-32, 0)">
                        <rect x="-18" y="-22" width="36" height="42" rx="18" fill="#ffffff" stroke="#94a3b8" stroke-width="1.5" />
                        {#if !isBlinking}
                            <g transform="translate({pupilX}, {pupilY})">
                                <circle cx="0" cy="0" r="13" fill="url(#eyeGrad)" />
                                <circle cx="0" cy="0" r="7" fill="#0f172a" />
                                <circle cx="-3.5" cy="-4" r="3.5" fill="#ffffff" />
                                <circle cx="3" cy="3" r="1.8" fill="#ffffff" opacity="0.85" />
                            </g>
                        {:else}
                            <path d="M -14 0 Q 0 4 14 0" fill="none" stroke="#1e293b" stroke-width="3" stroke-linecap="round" />
                        {/if}
                    </g>

                    <!-- Right Eye -->
                    <g id="right-eye-socket" transform="translate(32, 0)">
                        <rect x="-18" y="-22" width="36" height="42" rx="18" fill="#ffffff" stroke="#94a3b8" stroke-width="1.5" />
                        {#if !isBlinking}
                            <g transform="translate({pupilX}, {pupilY})">
                                <circle cx="0" cy="0" r="13" fill="url(#eyeGrad)" />
                                <circle cx="0" cy="0" r="7" fill="#0f172a" />
                                <circle cx="-3.5" cy="-4" r="3.5" fill="#ffffff" />
                                <circle cx="3" cy="3" r="1.8" fill="#ffffff" opacity="0.85" />
                            </g>
                        {:else}
                            <path d="M -14 0 Q 0 4 14 0" fill="none" stroke="#1e293b" stroke-width="3" stroke-linecap="round" />
                        {/if}
                    </g>

                    <!-- Eyebrows -->
                    {#if hasError}
                        <path d="M -46 -26 Q -30 -22 -18 -30" fill="none" stroke="#1e293b" stroke-width="2.5" stroke-linecap="round" />
                        <path d="M 18 -30 Q 30 -22 46 -26" fill="none" stroke="#1e293b" stroke-width="2.5" stroke-linecap="round" />
                    {:else if isHoveringSubmit || (isPasswordFocused && showPassword) || isDoingTrick}
                        <path d="M -46 -30 Q -32 -38 -18 -30" fill="none" stroke="#1e293b" stroke-width="2.5" stroke-linecap="round" />
                        <path d="M 18 -30 Q 32 -38 46 -30" fill="none" stroke="#1e293b" stroke-width="2.5" stroke-linecap="round" />
                    {:else}
                        <path d="M -44 -26 Q -32 -32 -20 -27" fill="none" stroke="#1e293b" stroke-width="2" stroke-linecap="round" />
                        <path d="M 20 -27 Q 32 -32 44 -26" fill="none" stroke="#1e293b" stroke-width="2" stroke-linecap="round" />
                    {/if}

                    <circle cx="0" cy="14" r="2.5" fill="#0284c7" />

                    <!-- Mouth -->
                    {#if hasError}
                        <ellipse cx="0" cy="32" rx="6" ry="7" fill="#1e293b" />
                        <ellipse cx="0" cy="34" rx="3" ry="2" fill="#fda4af" />
                    {:else if isHoveringSubmit || (isPasswordFocused && showPassword) || isDoingTrick}
                        <path d="M -15 26 Q 0 44 15 26 Z" fill="#b91c1c" />
                        <path d="M -11 27 Q 0 33 11 27" fill="#ffffff" stroke="#ffffff" stroke-width="2" />
                    {:else}
                        <path d="M -12 28 Q 0 38 12 28" fill="none" stroke="#1e293b" stroke-width="2.5" stroke-linecap="round" />
                    {/if}
                </g>

                <!-- 3. REACTIVE HANDS -->
                <!-- Left Hand -->
                <g
                    id="left-hand"
                    style="transition: transform 0.45s cubic-bezier(0.34, 1.56, 0.64, 1);"
                    transform={
                        isPasswordFocused
                            ? (showPassword ? 'translate(68, 108)' : 'translate(86, 110)')
                            : isHoveringSubmit || isDoingTrick
                                ? 'translate(45, 145) rotate(-30)'
                                : movementMode === 'floating'
                                    ? `translate(46, 185) rotate(${Math.max(-30, Math.min(30, handPointAngle * 0.2))})`
                                    : 'translate(48, 195)'
                    }
                >
                    <circle cx="0" cy="0" r="17" fill="#ffffff" stroke="#cbd5e1" stroke-width="1.8" filter="url(#softShadow)" />
                    <line x1="-5" y1="-8" x2="-5" y2="4" stroke="#94a3b8" stroke-width="1.2" stroke-linecap="round" />
                    <line x1="0" y1="-9" x2="0" y2="5" stroke="#94a3b8" stroke-width="1.2" stroke-linecap="round" />
                    <line x1="5" y1="-8" x2="5" y2="4" stroke="#94a3b8" stroke-width="1.2" stroke-linecap="round" />
                </g>

                <!-- Right Hand (Waving or Pointing) -->
                <g
                    id="right-hand"
                    style="transition: transform 0.45s cubic-bezier(0.34, 1.56, 0.64, 1);"
                    transform={
                        isPasswordFocused
                            ? (showPassword ? 'translate(172, 145) rotate(25)' : 'translate(154, 110)')
                            : isHoveringSubmit || isDoingTrick
                                ? 'translate(195, 145) rotate(30)'
                                : movementMode === 'floating'
                                    ? `translate(194, 185) rotate(${Math.max(-30, Math.min(30, handPointAngle * 0.2))})`
                                    : 'translate(192, 195)'
                    }
                >
                    <circle cx="0" cy="0" r="17" fill="#ffffff" stroke="#cbd5e1" stroke-width="1.8" filter="url(#softShadow)" />
                    <line x1="-5" y1="-8" x2="-5" y2="4" stroke="#94a3b8" stroke-width="1.2" stroke-linecap="round" />
                    <line x1="0" y1="-9" x2="0" y2="5" stroke="#94a3b8" stroke-width="1.2" stroke-linecap="round" />
                    <line x1="5" y1="-8" x2="5" y2="4" stroke="#94a3b8" stroke-width="1.2" stroke-linecap="round" />
                </g>
            </svg>
        </div>
    </div>
</div>

<style>
    /* Sparkle Burst Keyframes */
    .sparkle {
        position: absolute;
        font-size: 1.5rem;
        animation: burst 0.8s ease-out forwards;
    }
    .s1 { transform: translate(-35px, -35px); }
    .s2 { transform: translate(35px, -35px); animation-delay: 0.1s; }
    .s3 { transform: translate(-35px, 35px); animation-delay: 0.15s; }
    .s4 { transform: translate(35px, 35px); animation-delay: 0.05s; }

    @keyframes burst {
        0% {
            opacity: 0;
            transform: scale(0.2) translate(0, 0);
        }
        50% {
            opacity: 1;
            transform: scale(1.3);
        }
        100% {
            opacity: 0;
            transform: scale(0.8) translate(var(--tx, 0), var(--ty, 0));
        }
    }
</style>
