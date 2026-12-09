<script>
    import { onMount, onDestroy } from 'svelte';

    export let side = 'left'; // 'left' or 'right'

    let canvas;
    let ctx;
    let animId;
    let width = 0;
    let height = 0;

    // Mouse tracking with lerp interpolation
    let mouse = {
        x: -1000,
        y: -1000,
        targetX: -1000,
        targetY: -1000,
        active: false,
        parallaxX: 0,
        parallaxY: 0,
        targetParallaxX: 0,
        targetParallaxY: 0
    };

    // Circuit data structures
    let traces = [];
    let nodes = [];
    let pulses = [];
    let chips = [];

    function initCircuit() {
        if (!canvas) return;
        const rect = canvas.getBoundingClientRect();
        const dpr = Math.min(window.devicePixelRatio || 1, 2);
        width = canvas.width = rect.width * dpr;
        height = canvas.height = rect.height * dpr;
        
        const scale = dpr;

        traces = [];
        nodes = [];
        pulses = [];
        chips = [];

        const isLeft = side === 'left';
        const startX = isLeft ? 18 * scale : (width - 18 * scale);
        const direction = isLeft ? 1 : -1;

        // 1. Generate Main Bus Lines (Vertical trunks with 45-degree doglegs)
        const busCount = 5;
        const busSpacing = 16 * scale;

        for (let b = 0; b < busCount; b++) {
            const bx = startX + b * busSpacing * direction;
            const points = [];

            let cy = 0;
            let cx = bx;
            points.push({ x: cx, y: cy });

            // 45-degree zig-zags along the height
            const numSegments = 7 + Math.floor(Math.random() * 3);
            const stepY = height / numSegments;

            for (let s = 1; s <= numSegments; s++) {
                const targetY = s * stepY + (Math.random() * 24 - 12) * scale;
                // Chance to jog 45 degrees
                if (Math.random() > 0.45) {
                    const jogDist = (Math.random() > 0.5 ? 16 : -16) * scale;
                    const midY = cy + (targetY - cy) * 0.45;
                    points.push({ x: cx, y: midY });
                    
                    // 45 degree angle: dx === dy
                    const angleY = midY + Math.abs(jogDist);
                    cx += jogDist * direction;
                    points.push({ x: cx, y: angleY });
                    cy = angleY;
                }
                cy = targetY;
                points.push({ x: cx, y: cy });

                // Add circuit pad / via node
                if (Math.random() > 0.45) {
                    nodes.push({
                        x: cx,
                        y: cy,
                        radius: (2.5 + Math.random() * 1.5) * scale,
                        isVia: Math.random() > 0.3,
                        pulsePhase: Math.random() * Math.PI * 2,
                        activeGlow: 0
                    });
                }
            }

            traces.push({
                points,
                baseColor: '#cbd5e1',
                activeColor: '#0284c7',
                width: (1.2 + (b % 2) * 0.4) * scale,
                busIndex: b
            });
        }

        // 2. Generate Horizontal / 45-degree branching feeder traces
        const branchCount = 8;
        for (let i = 0; i < branchCount; i++) {
            const branchY = (height / (branchCount + 1)) * (i + 1) + (Math.random() * 24 - 12) * scale;
            const origin = { x: startX + Math.random() * 60 * scale * direction, y: branchY };
            const points = [origin];

            let curX = origin.x;
            let curY = origin.y;

            // 45 degree branch out
            const branchLen = (35 + Math.random() * 75) * scale;
            const bend = 18 * scale;

            curX += (bend * direction);
            curY += (Math.random() > 0.5 ? bend : -bend);
            points.push({ x: curX, y: curY });

            curX += (branchLen - bend) * direction;
            points.push({ x: curX, y: curY });

            traces.push({
                points,
                baseColor: '#e2e8f0',
                activeColor: '#2563eb',
                width: 1.0 * scale,
                busIndex: -1
            });

            // Terminal via pad
            nodes.push({
                x: curX,
                y: curY,
                radius: 3.2 * scale,
                isVia: true,
                pulsePhase: Math.random() * Math.PI * 2,
                activeGlow: 0
            });
        }

        // 3. Add Microchip IC Footprints (QFP / SOP components with silkscreen transparency)
        const chipYPositions = [height * 0.22, height * 0.56, height * 0.80];
        const chipLabels = ['KEMNAKER-IC1', 'TATA-NASKAH-V26', 'SECURE-ENCLAVE'];

        chipYPositions.forEach((cy, idx) => {
            const cw = 80 * scale;
            const ch = 48 * scale;
            const cx = startX + (60 + idx * 10) * scale * direction - (isLeft ? 0 : cw);

            chips.push({
                x: cx,
                y: cy - ch / 2,
                w: cw,
                h: ch,
                label: chipLabels[idx] || 'IC-BUS',
                pins: 5
            });
        });

        // 4. Initialize Continuous Pulses
        for (let p = 0; p < 7; p++) {
            spawnPulse();
        }
    }

    function spawnPulse() {
        if (!traces.length) return;
        const trace = traces[Math.floor(Math.random() * traces.length)];
        pulses.push({
            trace,
            segIdx: 0,
            t: 0,
            speed: 0.009 + Math.random() * 0.014,
            size: 2.5 + Math.random() * 1.8,
            color: Math.random() > 0.4 ? '#0284c7' : '#2563eb'
        });
    }

    function onMouseMove(e) {
        if (!canvas) return;
        const rect = canvas.getBoundingClientRect();
        const dpr = Math.min(window.devicePixelRatio || 1, 2);
        mouse.targetX = (e.clientX - rect.left) * dpr;
        mouse.targetY = (e.clientY - rect.top) * dpr;
        
        // Calculate dynamic parallax tilt based on mouse position relative to window
        const winW = window.innerWidth || 1000;
        const winH = window.innerHeight || 800;
        const normX = (e.clientX / winW) - 0.5; // -0.5 to 0.5
        const normY = (e.clientY / winH) - 0.5; // -0.5 to 0.5
        
        // Parallax amplitude (circuit traces physically shift following cursor)
        mouse.targetParallaxX = normX * 28 * dpr;
        mouse.targetParallaxY = normY * 24 * dpr;
        mouse.active = true;
    }

    function onMouseLeave() {
        mouse.active = false;
        mouse.targetParallaxX = 0;
        mouse.targetParallaxY = 0;
    }

    function animate() {
        if (!ctx || !canvas) return;

        ctx.clearRect(0, 0, width, height);

        // Smooth mouse lerp & Parallax follow
        if (mouse.active) {
            mouse.x += (mouse.targetX - mouse.x) * 0.12;
            mouse.y += (mouse.targetY - mouse.y) * 0.12;
            mouse.parallaxX += (mouse.targetParallaxX - mouse.parallaxX) * 0.08;
            mouse.parallaxY += (mouse.targetParallaxY - mouse.parallaxY) * 0.08;
        } else {
            // Smoothly return to center
            mouse.parallaxX += (0 - mouse.parallaxX) * 0.05;
            mouse.parallaxY += (0 - mouse.parallaxY) * 0.05;
            mouse.x += (width * 0.3 - mouse.x) * 0.03;
            mouse.y += (height * 0.5 - mouse.y) * 0.03;
        }

        const dpr = Math.min(window.devicePixelRatio || 1, 2);
        const cursorRadius = 160 * dpr;

        ctx.save();
        // Dynamic cursor-following parallax transformation!
        ctx.translate(mouse.parallaxX, mouse.parallaxY);

        // 1. Draw Chips (Delicate translucent silkscreen)
        chips.forEach(chip => {
            // Chip body (frosted subtle white)
            ctx.fillStyle = 'rgba(255, 255, 255, 0.7)';
            ctx.strokeStyle = '#cbd5e1';
            ctx.lineWidth = 1.2 * dpr;
            
            const r = 6 * dpr;
            ctx.beginPath();
            ctx.roundRect(chip.x, chip.y, chip.w, chip.h, r);
            ctx.fill();
            ctx.stroke();

            // Inner die mark
            ctx.fillStyle = 'rgba(241, 245, 249, 0.6)';
            ctx.fillRect(chip.x + 6 * dpr, chip.y + 6 * dpr, chip.w - 12 * dpr, chip.h - 12 * dpr);
            ctx.strokeStyle = 'rgba(226, 232, 240, 0.8)';
            ctx.strokeRect(chip.x + 6 * dpr, chip.y + 6 * dpr, chip.w - 12 * dpr, chip.h - 12 * dpr);

            // Chip pin index dot
            ctx.fillStyle = '#0284c7';
            ctx.beginPath();
            ctx.arc(chip.x + 12 * dpr, chip.y + 12 * dpr, 2 * dpr, 0, Math.PI * 2);
            ctx.fill();

            // Label
            ctx.fillStyle = '#64748b';
            ctx.font = `600 ${7.5 * dpr}px monospace`;
            ctx.textAlign = 'center';
            ctx.fillText(chip.label, chip.x + chip.w / 2, chip.y + chip.h / 2 + 3 * dpr);

            // Chip pins
            const pinSpacing = chip.h / (chip.pins + 1);
            for (let p = 1; p <= chip.pins; p++) {
                const py = chip.y + p * pinSpacing;
                ctx.fillStyle = '#94a3b8';
                ctx.fillRect(chip.x - 4 * dpr, py - 1 * dpr, 4 * dpr, 2 * dpr);
                ctx.fillRect(chip.x + chip.w, py - 1 * dpr, 4 * dpr, 2 * dpr);
            }
        });

        // 2. Draw Traces
        traces.forEach(trace => {
            const pts = trace.points;
            if (pts.length < 2) return;

            // Check distance of trace to mouse for excitation glow
            let minDist = 9999;
            for (let i = 0; i < pts.length; i++) {
                const dx = (pts[i].x + mouse.parallaxX) - mouse.x;
                const dy = (pts[i].y + mouse.parallaxY) - mouse.y;
                const dist = Math.sqrt(dx * dx + dy * dy);
                if (dist < minDist) minDist = dist;
            }

            const influence = minDist < cursorRadius ? Math.max(0, 1 - minDist / cursorRadius) : 0;

            ctx.beginPath();
            ctx.moveTo(pts[0].x, pts[0].y);
            for (let i = 1; i < pts.length; i++) {
                ctx.lineTo(pts[i].x, pts[i].y);
            }

            // Base trace
            if (influence > 0.05) {
                // Interactive active state: glowing electric blue
                ctx.strokeStyle = '#0284c7';
                ctx.lineWidth = trace.width + influence * 1.5 * dpr;
                ctx.shadowColor = '#38bdf8';
                ctx.shadowBlur = 8 * influence * dpr;
            } else {
                ctx.strokeStyle = trace.baseColor;
                ctx.lineWidth = trace.width;
                ctx.shadowColor = 'transparent';
                ctx.shadowBlur = 0;
            }
            ctx.lineCap = 'round';
            ctx.lineJoin = 'round';
            ctx.stroke();

            ctx.shadowBlur = 0;
        });

        // 3. Draw Nodes / Vias
        nodes.forEach(node => {
            const dx = (node.x + mouse.parallaxX) - mouse.x;
            const dy = (node.y + mouse.parallaxY) - mouse.y;
            const dist = Math.sqrt(dx * dx + dy * dy);
            const isNear = dist < cursorRadius;
            const influence = isNear ? Math.max(0, 1 - dist / cursorRadius) : 0;

            node.pulsePhase += 0.035;
            const naturalPulse = Math.sin(node.pulsePhase) * 0.5 + 0.5;

            // Outer copper ring
            ctx.beginPath();
            ctx.arc(node.x, node.y, node.radius + influence * 2 * dpr, 0, Math.PI * 2);
            ctx.fillStyle = influence > 0.2 ? '#0284c7' : '#94a3b8';
            ctx.fill();

            // Inner via hole
            ctx.beginPath();
            ctx.arc(node.x, node.y, (node.radius * 0.45), 0, Math.PI * 2);
            ctx.fillStyle = '#f8fafc';
            ctx.fill();

            // Reactive halo on cursor proximity
            if (influence > 0.1) {
                ctx.beginPath();
                ctx.arc(node.x, node.y, node.radius + (6 + naturalPulse * 5) * influence * dpr, 0, Math.PI * 2);
                ctx.strokeStyle = `rgba(14, 165, 233, ${0.45 * influence})`;
                ctx.lineWidth = 1.0 * dpr;
                ctx.stroke();
            }
        });

        // 4. Update and Draw Moving Electrical Pulses
        for (let i = pulses.length - 1; i >= 0; i--) {
            const pulse = pulses[i];
            const pts = pulse.trace.points;

            pulse.t += pulse.speed;

            if (pulse.t >= 1) {
                pulse.t = 0;
                pulse.segIdx++;
                if (pulse.segIdx >= pts.length - 1) {
                    pulses.splice(i, 1);
                    spawnPulse();
                    continue;
                }
            }

            const p1 = pts[pulse.segIdx];
            const p2 = pts[pulse.segIdx + 1];
            if (!p1 || !p2) continue;

            const px = p1.x + (p2.x - p1.x) * pulse.t;
            const py = p1.y + (p2.y - p1.y) * pulse.t;

            // Pulse glowing head
            ctx.beginPath();
            ctx.arc(px, py, pulse.size * dpr, 0, Math.PI * 2);
            ctx.fillStyle = pulse.color;
            ctx.shadowColor = '#0ea5e9';
            ctx.shadowBlur = 10 * dpr;
            ctx.fill();

            // Comet tail
            const prevT = Math.max(0, pulse.t - 0.22);
            const tailX = p1.x + (p2.x - p1.x) * prevT;
            const tailY = p1.y + (p2.y - p1.y) * prevT;

            const grad = ctx.createLinearGradient(tailX, tailY, px, py);
            grad.addColorStop(0, 'rgba(14, 165, 233, 0)');
            grad.addColorStop(1, pulse.color);

            ctx.beginPath();
            ctx.moveTo(tailX, tailY);
            ctx.lineTo(px, py);
            ctx.strokeStyle = grad;
            ctx.lineWidth = pulse.size * 1.4 * dpr;
            ctx.stroke();

            ctx.shadowBlur = 0;
        }

        // Keep pulse count steady
        if (pulses.length < 7 && Math.random() < 0.05) {
            spawnPulse();
        }

        ctx.restore();

        animId = requestAnimationFrame(animate);
    }

    function handleResize() {
        initCircuit();
    }

    onMount(() => {
        ctx = canvas.getContext('2d');
        initCircuit();
        animId = requestAnimationFrame(animate);

        window.addEventListener('resize', handleResize);
        window.addEventListener('mousemove', onMouseMove);
        window.addEventListener('mouseleave', onMouseLeave);
    });

    onDestroy(() => {
        if (animId) cancelAnimationFrame(animId);
        if (typeof window !== 'undefined') {
            window.removeEventListener('resize', handleResize);
            window.removeEventListener('mousemove', onMouseMove);
            window.removeEventListener('mouseleave', onMouseLeave);
        }
    });
</script>

<div
    class="pointer-events-none select-none absolute inset-y-0 {side === 'left' ? 'left-0' : 'right-0'} w-[100px] sm:w-[180px] md:w-[260px] lg:w-[340px] z-[2] overflow-hidden opacity-25 sm:opacity-70 lg:opacity-85 transition-opacity"
    style="mask-image: linear-gradient({side === 'left' ? 'to right' : 'to left'}, black 45%, transparent 95%); -webkit-mask-image: linear-gradient({side === 'left' ? 'to right' : 'to left'}, black 45%, transparent 95%);"
>
    <canvas
        bind:this={canvas}
        class="w-full h-full block"
    ></canvas>
</div>
