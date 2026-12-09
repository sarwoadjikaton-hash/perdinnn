<script>
    import PcbCircuitPattern from './PcbCircuitPattern.svelte';
</script>

<div class="fixed inset-0 z-0 bg-[#f8fafc] pointer-events-none select-none overflow-hidden">
    <!-- Clean flat canvas -->
    <div class="absolute inset-0 bg-[#f4f7fb]"></div>
    
    <!-- Ambient luminous light orbs -->
    <div class="absolute -top-[15%] -left-[10%] w-[55vw] h-[55vw] bg-blue-400/10 rounded-full blur-[140px]"></div>
    <div class="absolute top-[25%] -right-[15%] w-[50vw] h-[50vw] bg-sky-300/15 rounded-full blur-[140px]"></div>
    <div class="absolute bottom-[-10%] left-[25%] w-[60vw] h-[60vw] bg-indigo-200/20 rounded-full blur-[160px]"></div>

    <!-- Transparent Gedung Kemnaker RI Layer -->
    <div class="absolute inset-0 flex items-start justify-center pt-10 sm:pt-12 lg:pt-14 overflow-hidden pointer-events-none">
        <picture class="w-full max-w-7xl px-4 sm:px-6 lg:px-8 flex justify-center">
            <source srcset="/gedung-kemnaker.webp" type="image/webp" />
            <img
                src="/gedung-kemnaker.png"
                alt="Gedung Kementerian Ketenagakerjaan RI"
                class="w-full max-w-6xl object-contain opacity-20 sm:opacity-25 filter brightness-95 contrast-110 saturate-110 pointer-events-none"
                style="mask-image: radial-gradient(ellipse 95% 80% at 50% 45%, black 45%, transparent 92%); -webkit-mask-image: radial-gradient(ellipse 95% 80% at 50% 45%, black 45%, transparent 92%);"
            />
        </picture>
    </div>

    <!-- Interactive PCB Circuit Board Pattern (Left Side) -->
    <PcbCircuitPattern side="left" />
    
    <!-- Technical Grid Pattern Overlay -->
    <div class="absolute inset-0 bg-[url('/grid.svg')] bg-center opacity-[0.035] [mask-image:radial-gradient(ellipse_at_center,black_40%,transparent_90%)]"></div>
</div>
