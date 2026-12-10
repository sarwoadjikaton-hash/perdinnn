<script>
    import { page } from '$app/stores';
    import { beforeNavigate } from '$app/navigation';
    import { userStore } from '$lib/features/auth/store';
    import { fade, fly } from 'svelte/transition';
    import { cubicOut } from 'svelte/easing';

    /** @type {null | 'pengajuan' | 'operasional' | 'administrasi'} */
    let activeSheet = null;

    $: activeRoute = $page.url?.pathname || '/dashboard';
    $: activeSearch = $page.url?.search || '';
    $: role = $userStore?.role || '';

    const allRoles = ['super_admin', 'tim_keuangan', 'kasubag', 'pimpinan', 'staf', 'protokol'];
    const financeRoles = ['super_admin', 'tim_keuangan', 'kasubag'];

    $: hasFinanceAccess = financeRoles.includes(role);

    const icons = {
        home: 'M4 5a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1V5zM14 5a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1V5zM4 15a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1v-4zM14 15a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1v-4z',
        calendar: 'M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z',
        layers: 'M12 3l8.5 4.5L12 12 3.5 7.5 12 3zm0 9l8.5-4.5M12 12l-8.5-4.5M20.5 12L12 16.5 3.5 12m17 4.5L12 21l-8.5-4.5',
        admin: 'M10.5 6h9.75M10.5 6a1.5 1.5 0 11-3 0m3 0a1.5 1.5 0 10-3 0M3.75 6H7.5m3 12h9.75m-9.75 0a1.5 1.5 0 01-3 0m3 0a1.5 1.5 0 00-3 0m-3.75 0H7.5m9-6h3.75m-3.75 0a1.5 1.5 0 01-3 0m3 0a1.5 1.5 0 00-3 0m-9.75 0h9.75',
        plus: 'M12 5v14m7-7H5',
        mapPin: 'M15 10.5a3 3 0 11-6 0 3 3 0 016 0z M19.5 10.5c0 7.142-7.5 11.25-7.5 11.25S4.5 17.642 4.5 10.5a7.5 7.5 0 1115 0z',
        map: 'M9 20l-5.447-2.724A1 1 0 013 16.382V5.618a1 1 0 011.447-.894L9 7m0 13l6-3m-6 3V7m6 10l4.553 2.276A1 1 0 0021 18.382V7.618a1 1 0 00-.553-.894L15 4m0 13V4m0 0L9 7',
        globe: 'M12 21a9.004 9.004 0 008.716-6.747M12 21a9.004 9.004 0 01-8.716-6.747M12 21c2.485 0 4.5-4.03 4.5-9S14.485 3 12 3m0 18c-2.485 0-4.5-4.03-4.5-9S9.515 3 12 3m0 0a8.997 8.997 0 017.843 4.582M12 3a8.997 8.997 0 00-7.843 4.582m15.686 0A11.953 11.953 0 0112 10.5c-2.998 0-5.74-1.1-7.843-2.918',
        receipt: 'M9 14l6-6m-5.5.5h.01m4.99 5h.01M19 21l-2-2-2 2-2-2-2 2-2-2-2 2-2-2-2 2L3 21V5a2 2 0 012-2h14a2 2 0 012 2v16z',
        cash: 'M12 6v12m-3-2.818l.879.659c1.171.879 3.07.879 4.242 0 1.172-.879 1.172-2.303 0-3.182C13.536 12.219 12.768 12 12 12c-.725 0-1.45-.22-2.003-.659-1.106-.879-1.106-2.303 0-3.182s2.9-.879 4.006 0l.415.33M21 12a9 9 0 11-18 0 9 9 0 0118 0z',
        chartPie: 'M10.5 6a7.5 7.5 0 107.5 7.5h-7.5V6z M13.5 10.5H21A7.5 7.5 0 0013.5 3v7.5z',
        users: 'M15 19.128a9.38 9.38 0 002.625.372 9.337 9.337 0 004.121-.952 4.125 4.125 0 00-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 018.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0111.964-3.07M12 6.375a3.375 3.375 0 11-6.75 0 3.375 3.375 0 016.75 0zm8.25 2.25a2.625 2.625 0 11-5.25 0 2.625 2.625 0 015.25 0z',
        userCircle: 'M17.982 18.725A7.488 7.488 0 0012 15.75a7.488 7.488 0 00-5.982 2.975m11.963 0a9 9 0 10-11.963 0m11.963 0A8.966 8.966 0 0112 21a8.966 8.966 0 01-5.982-2.275M15 9.75a3 3 0 11-6 0 3 3 0 016 0z',
        penSign: 'M16.862 4.487l1.687-1.688a1.875 1.875 0 112.652 2.652L6.832 19.82a4.5 4.5 0 01-1.897 1.13l-2.685.8.8-2.685a4.5 4.5 0 011.13-1.897L16.863 4.487zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0115.75 21H5.25A2.25 2.25 0 013 18.75V8.25A2.25 2.25 0 015.25 6H10',
        chatbot: 'M8.625 9.75a.375.375 0 11-.75 0 .375.375 0 01.75 0zm3.75 0a.375.375 0 11-.75 0 .375.375 0 01.75 0zm3.75 0a.375.375 0 11-.75 0 .375.375 0 01.75 0zM12 3c-4.97 0-9 3.806-9 8.5 0 2.438 1.087 4.636 2.828 6.187L4.5 21l3.69-1.64A9.42 9.42 0 0012 20c4.97 0 9-3.806 9-8.5S16.97 3 12 3z'
    };

    const pengajuanItems = [
        {
            label: 'Dalam Kota',
            href: '/dashboard/dalkot/pengajuan',
            icon: icons.mapPin,
            exact: true,
            role: allRoles,
            tx: '-92px',
            ty: '-70px',
            openDelay: '0ms',
            closeDelay: '45ms'
        },
        {
            label: 'Luar Kota',
            href: '/dashboard/pengajuan/new?type=luar_kota',
            icon: icons.map,
            exact: true,
            role: allRoles,
            tx: '0px',
            ty: '-100px',
            openDelay: '45ms',
            closeDelay: '0ms'
        },
        {
            label: 'Luar Negeri',
            href: '/dashboard/luar-negeri/pengajuan',
            icon: icons.globe,
            exact: true,
            role: allRoles,
            tx: '92px',
            ty: '-70px',
            openDelay: '90ms',
            closeDelay: '45ms'
        }
    ];

    const operasionalGroups = [
        {
            title: 'Dinas Dalam Kota',
            items: [
                { label: 'Daftar Dalkot', href: '/dashboard/dalkot', icon: icons.mapPin, exact: true, role: allRoles },
                { label: 'Laporan & Berkas', href: '/dashboard/dalkot/laporan', icon: icons.receipt, role: allRoles },
                { label: 'Rekapitulasi Dalkot', href: '/dashboard/dalkot/rekap', icon: icons.chartPie, role: allRoles }
            ]
        },
        {
            title: 'Dinas Luar Kota',
            items: [
                { label: 'Daftar Luar Kota', href: '/dashboard/pengajuan', icon: icons.map, exact: true, role: allRoles },
                { label: 'Laporan & Berkas', href: '/dashboard/laporan', icon: icons.receipt, role: allRoles }
            ]
        },
        {
            title: 'Dinas Luar Negeri',
            items: [
                { label: 'Daftar Luar Negeri', href: '/dashboard/luar-negeri', icon: icons.globe, exact: true, role: allRoles },
                { label: 'Laporan & Berkas', href: '/dashboard/luar-negeri/laporan', icon: icons.receipt, role: allRoles }
            ]
        },
        {
            title: 'Verifikasi & Keuangan Perjadin',
            items: [
                { label: 'Verifikasi & Rekap Biaya', href: '/dashboard/admin/perdin', icon: icons.cash, role: financeRoles },
                { label: 'Sumber Dana Perjadin', href: '/dashboard/keuangan/sumber-dana', icon: icons.cash, role: financeRoles },
                { label: 'Laporan Perjadin (.xlsx)', href: '/dashboard/keuangan/laporan', icon: icons.receipt, role: financeRoles }
            ]
        },
        {
            title: 'Belanja Operasional (GUP & LS)',
            items: [
                { label: 'Pengajuan GUP', href: '/dashboard/gup', icon: icons.receipt, exact: true, role: financeRoles },
                { label: 'LS Bulanan', href: '/dashboard/gup/ls', icon: icons.cash, role: financeRoles },
                { label: 'Rekapitulasi GUP', href: '/dashboard/gup/laporan', icon: icons.chartPie, role: financeRoles }
            ]
        }
    ];

    const adminGroups = [
        {
            title: 'Tata Naskah & Pengaturan',
            items: [
                { label: 'Pimpinan & Pendamping', href: '/dashboard/admin/pimpinan', icon: icons.users, role: allRoles },
                { label: 'Surat Tugas (Tata Naskah)', href: '/dashboard/admin/surat-tugas', icon: icons.penSign, role: allRoles },
                { label: 'Penandatanganan', href: '/dashboard/admin/settings', icon: icons.penSign, role: financeRoles },
                { label: 'Pengguna', href: '/dashboard/admin/users', icon: icons.userCircle, role: 'super_admin' }
            ]
        },
        {
            title: 'Bantuan',
            items: [
                { label: 'Asisten Data', href: '/dashboard/chatbot', icon: icons.chatbot, role: allRoles }
            ]
        }
    ];

    /** @param {string | string[] | undefined} itemRole */
    function hasAccess(itemRole) {
        if (!itemRole) return true;
        if (Array.isArray(itemRole)) return itemRole.includes(role);
        return role === itemRole;
    }

    /**
     * @param {{ href: string; exact?: boolean }} item
     * @param {string} currentPath
     * @param {string} currentSearch
     */
    function isItemActive(item, currentPath, currentSearch = '') {
        const normalizedCurrent = (currentPath || '').replace(/\/+$/, '') || '/';
        const [rawTargetPath, rawTargetQuery] = (item.href || '').split('?');
        const targetPath = rawTargetPath.replace(/\/+$/, '') || '/';

        if (rawTargetQuery) {
            if (normalizedCurrent !== targetPath) return false;
            const currentParams = new URLSearchParams(currentSearch || '');
            const targetParams = new URLSearchParams(rawTargetQuery);
            for (const [k, v] of targetParams.entries()) {
                if (currentParams.get(k) !== v) return false;
            }
            return true;
        }

        if (normalizedCurrent === targetPath) return true;
        if (item.exact || targetPath === '/dashboard') return false;
        return normalizedCurrent.startsWith(`${targetPath}/`);
    }

    $: isBerandaRoute = activeRoute === '/dashboard' || activeRoute === '/dashboard/';
    $: isAgendaRoute = activeRoute.startsWith('/dashboard/agenda-pimpinan');
    $: isPengajuanCreateRoute =
        pengajuanItems.some((item) => hasAccess(item.role) && isItemActive(item, activeRoute, activeSearch)) ||
        activeRoute.startsWith('/dashboard/pengajuan/new');
    $: isOperasionalRoute =
        !isPengajuanCreateRoute &&
        operasionalGroups.some((group) =>
            group.items.some((item) => hasAccess(item.role) && isItemActive(item, activeRoute, activeSearch))
        );
    $: isAdminRoute = adminGroups.some((group) =>
        group.items.some((item) => hasAccess(item.role) && isItemActive(item, activeRoute, activeSearch))
    );

    $: berandaActive = !activeSheet && isBerandaRoute;
    $: agendaActive = !activeSheet && isAgendaRoute;
    $: pengajuanOpen = activeSheet === 'pengajuan';
    $: operasionalActive = activeSheet === 'operasional' || (!activeSheet && isOperasionalRoute);
    $: adminActive = activeSheet === 'administrasi' || (!activeSheet && isAdminRoute);

    /** @param {'pengajuan' | 'operasional' | 'administrasi'} sheet */
    function toggleSheet(sheet) {
        activeSheet = activeSheet === sheet ? null : sheet;
    }

    function closeSheet() {
        activeSheet = null;
    }

    /** @param {KeyboardEvent} e */
    function handleKeydown(e) {
        if (e.key === 'Escape' && activeSheet) {
            closeSheet();
        }
    }

    beforeNavigate(() => {
        activeSheet = null;
    });
</script>

<svelte:window on:keydown={handleKeydown} />

{#if activeSheet}
    <!-- Backdrop -->
    <button
        type="button"
        aria-label="Tutup menu"
        class="fixed inset-0 z-40 md:hidden print:hidden {activeSheet === 'pengajuan' ? 'bg-[#1c1917]/20' : 'bg-[#1c1917]/35'}"
        on:click={closeSheet}
        transition:fade={{ duration: 150 }}
    ></button>

    {#if activeSheet !== 'pengajuan'}
        <!-- Floating Sheet Panel for Perdin & GUP / Administrasi -->
        <div
            role="dialog"
            aria-modal="true"
            aria-label={activeSheet === 'operasional' ? 'Menu Perjalanan Dinas dan Belanja Operasional' : 'Menu Administrasi'}
            class="fixed inset-x-3 bottom-[calc(6rem+env(safe-area-inset-bottom))] z-50 md:hidden print:hidden mx-auto w-[calc(100%-1.5rem)] max-w-[420px] rounded-[20px] border border-[#e6e3dc] bg-[#fdfcfa] shadow-[0_12px_32px_rgba(28,25,23,0.14),0_2px_8px_rgba(28,25,23,0.06)] flex flex-col max-h-[70dvh] overflow-hidden"
            in:fly={{ y: 16, duration: 200, easing: cubicOut }}
            out:fade={{ duration: 130 }}
        >
            <!-- Sheet Header -->
            <div class="flex items-start justify-between gap-3 border-b border-[#e6e3dc] px-5 pt-4 pb-3.5 shrink-0">
                <div class="min-w-0">
                    <h2 class="text-[15px] font-semibold text-[#1c1917] leading-snug">
                        {#if activeSheet === 'operasional'}
                            {hasFinanceAccess ? 'Perjadin & Belanja Operasional' : 'Daftar & Laporan Perjalanan'}
                        {:else}
                            Administrasi
                        {/if}
                    </h2>
                    <p class="mt-0.5 text-[12px] text-[#78716c]">
                        {#if activeSheet === 'operasional'}
                            {hasFinanceAccess
                                ? 'Daftar perjalanan, laporan berkas, verifikasi biaya, dan GUP/LS'
                                : 'Daftar perjalanan dinas serta laporan berkas'}
                        {:else}
                            Pengaturan tata naskah, data pimpinan, dan bantuan
                        {/if}
                    </p>
                </div>
                <button
                    type="button"
                    on:click={closeSheet}
                    aria-label="Tutup panel menu"
                    class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-[#78716c] hover:bg-[#f2f0eb] hover:text-[#1c1917] transition-colors"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                    </svg>
                </button>
            </div>

            <!-- Sheet Scrollable Content -->
            <div class="overflow-y-auto px-4 pt-4 pb-5 space-y-5">
                {#if activeSheet === 'operasional'}
                    {#each operasionalGroups as group}
                        {@const visibleItems = group.items.filter((item) => hasAccess(item.role))}
                        {#if visibleItems.length > 0}
                            <div>
                                <p class="px-1 mb-2 text-[12px] font-medium text-[#78716c]">
                                    {group.title}
                                </p>
                                <div class="rounded-[12px] border border-[#e6e3dc] bg-white p-1 space-y-0.5">
                                    {#each visibleItems as item}
                                        {@const active = isItemActive(item, activeRoute, activeSearch)}
                                        <a
                                            href={item.href}
                                            on:click={closeSheet}
                                            class="flex h-11 items-center justify-between gap-3 rounded-[8px] px-3 transition-colors {active
                                                ? 'bg-[#eef2fa] text-[#14378c] font-medium'
                                                : 'text-[#1c1917] hover:bg-[#f2f0eb]/70'}"
                                        >
                                            <span class="flex min-w-0 items-center gap-3">
                                                <svg
                                                    xmlns="http://www.w3.org/2000/svg"
                                                    class="h-[18px] w-[18px] shrink-0 {active ? 'text-[#14378c]' : 'text-[#78716c]'}"
                                                    fill="none"
                                                    viewBox="0 0 24 24"
                                                    stroke="currentColor"
                                                    stroke-width="1.5"
                                                >
                                                    <path stroke-linecap="round" stroke-linejoin="round" d={item.icon} />
                                                </svg>
                                                <span class="truncate text-[14px]">{item.label}</span>
                                            </span>
                                            {#if active}
                                                <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-[#14378c]"></span>
                                            {:else}
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 shrink-0 text-[#78716c]/60" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                                    <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" />
                                                </svg>
                                            {/if}
                                        </a>
                                    {/each}
                                </div>
                            </div>
                        {/if}
                    {/each}
                {:else if activeSheet === 'administrasi'}
                    {#each adminGroups as group}
                        {@const visibleItems = group.items.filter((item) => hasAccess(item.role))}
                        {#if visibleItems.length > 0}
                            <div>
                                <p class="px-1 mb-2 text-[12px] font-medium text-[#78716c]">
                                    {group.title}
                                </p>
                                <div class="rounded-[12px] border border-[#e6e3dc] bg-white p-1 space-y-0.5">
                                    {#each visibleItems as item}
                                        {@const active = isItemActive(item, activeRoute, activeSearch)}
                                        <a
                                            href={item.href}
                                            on:click={closeSheet}
                                            class="flex h-11 items-center justify-between gap-3 rounded-[8px] px-3 transition-colors {active
                                                ? 'bg-[#eef2fa] text-[#14378c] font-medium'
                                                : 'text-[#1c1917] hover:bg-[#f2f0eb]/70'}"
                                        >
                                            <span class="flex min-w-0 items-center gap-3">
                                                <svg
                                                    xmlns="http://www.w3.org/2000/svg"
                                                    class="h-[18px] w-[18px] shrink-0 {active ? 'text-[#14378c]' : 'text-[#78716c]'}"
                                                    fill="none"
                                                    viewBox="0 0 24 24"
                                                    stroke="currentColor"
                                                    stroke-width="1.5"
                                                >
                                                    <path stroke-linecap="round" stroke-linejoin="round" d={item.icon} />
                                                </svg>
                                                <span class="truncate text-[14px]">{item.label}</span>
                                            </span>
                                            {#if active}
                                                <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-[#14378c]"></span>
                                            {:else}
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 shrink-0 text-[#78716c]/60" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                                    <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" />
                                                </svg>
                                            {/if}
                                        </a>
                                    {/each}
                                </div>
                            </div>
                        {/if}
                    {/each}
                {/if}
            </div>
        </div>
    {/if}
{/if}

<!-- iPhone-Style Floating Pill Bottom Navigation Bar (Mobile Only) -->
<nav
    aria-label="Navigasi bawah"
    class="pointer-events-none fixed inset-x-0 bottom-0 z-50 md:hidden print:hidden px-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]"
>
    <div
        class="pointer-events-auto mx-auto grid h-[62px] w-full max-w-[388px] grid-cols-[1fr_1fr_56px_1fr_1fr] items-center rounded-full border border-[#e6e3dc] bg-[#fdfcfa]/92 px-2 backdrop-blur-xl shadow-[0_10px_28px_rgba(28,25,23,0.12),0_2px_6px_rgba(28,25,23,0.05)]"
    >
        <!-- 1. Beranda -->
        <a
            href="/dashboard"
            on:click={closeSheet}
            aria-current={berandaActive ? 'page' : undefined}
            class="flex h-12 flex-col items-center justify-center gap-1 rounded-full transition-[color,background-color,transform] duration-150 active:scale-[0.95] {berandaActive
                ? 'bg-[#eef2fa] text-[#14378c]'
                : 'text-[#78716c] hover:text-[#1c1917]'}"
        >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-[19px] w-[19px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width={berandaActive ? '1.85' : '1.5'}>
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.home} />
            </svg>
            <span class="whitespace-nowrap text-[10px] leading-none {berandaActive ? 'font-semibold text-[#14378c]' : 'font-medium text-[#57534e]'}">
                Beranda
            </span>
        </a>

        <!-- 2. Agenda -->
        <a
            href="/dashboard/agenda-pimpinan"
            on:click={closeSheet}
            aria-current={agendaActive ? 'page' : undefined}
            class="flex h-12 flex-col items-center justify-center gap-1 rounded-full transition-[color,background-color,transform] duration-150 active:scale-[0.95] {agendaActive
                ? 'bg-[#eef2fa] text-[#14378c]'
                : 'text-[#78716c] hover:text-[#1c1917]'}"
        >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-[19px] w-[19px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width={agendaActive ? '1.85' : '1.5'}>
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.calendar} />
            </svg>
            <span class="whitespace-nowrap text-[10px] leading-none {agendaActive ? 'font-semibold text-[#14378c]' : 'font-medium text-[#57534e]'}">
                Agenda
            </span>
        </a>

        <!-- 3. Center Circular Pengajuan Button (+ rotates to ×) + Radial Arc Bloom/Fold Items -->
        <div class="relative flex items-center justify-center">
            <!-- Radial Arc Options (always mounted so they bloom out FROM button & fold back INTO button) -->
            <div
                aria-hidden={!pengajuanOpen}
                class="pointer-events-none absolute left-1/2 top-1/2 z-10"
            >
                {#each pengajuanItems as item}
                    {#if hasAccess(item.role)}
                        {@const active = isItemActive(item, activeRoute, activeSearch)}
                        <a
                            href={item.href}
                            tabindex={pengajuanOpen ? 0 : -1}
                            on:click={closeSheet}
                            class="pengajuan-arc-item group absolute left-0 top-0 flex w-[82px] flex-col items-center {pengajuanOpen ? 'is-open' : ''}"
                            style="--tx: {item.tx}; --ty: {item.ty}; --open-delay: {item.openDelay}; --close-delay: {item.closeDelay};"
                        >
                            <span
                                class="flex h-12 w-12 items-center justify-center rounded-full shadow-[0_8px_20px_rgba(20,55,140,0.26),0_2px_6px_rgba(28,25,23,0.10)] ring-2 ring-[#fdfcfa] transition-colors {active
                                    ? 'bg-white text-[#14378c]'
                                    : 'bg-[#14378c] text-white group-hover:bg-[#0f2b70]'}"
                            >
                                <svg
                                    xmlns="http://www.w3.org/2000/svg"
                                    class="h-5 w-5"
                                    fill="none"
                                    viewBox="0 0 24 24"
                                    stroke="currentColor"
                                    stroke-width="1.6"
                                >
                                    <path stroke-linecap="round" stroke-linejoin="round" d={item.icon} />
                                </svg>
                            </span>
                            <span
                                class="mt-1.5 whitespace-nowrap rounded-full border border-[#e6e3dc] bg-[#fdfcfa] px-2.5 py-0.5 text-[11px] font-medium text-[#1c1917] shadow-[0_2px_8px_rgba(28,25,23,0.08)]"
                            >
                                {item.label}
                            </span>
                        </a>
                    {/if}
                {/each}
            </div>

            <button
                type="button"
                on:click={() => toggleSheet('pengajuan')}
                aria-expanded={pengajuanOpen}
                aria-haspopup="menu"
                aria-label={pengajuanOpen ? 'Tutup menu pengajuan' : 'Buat pengajuan perjalanan dinas'}
                class="relative z-20 flex h-11 w-11 items-center justify-center rounded-full text-white transition-[background-color,transform] duration-200 active:scale-[0.93] cursor-pointer shadow-[0_4px_12px_rgba(20,55,140,0.28)] {pengajuanOpen || isPengajuanCreateRoute
                    ? 'bg-[#0f2b70]'
                    : 'bg-[#14378c] hover:bg-[#0f2b70]'}"
            >
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    class="h-5 w-5 transition-transform duration-200 {pengajuanOpen ? 'rotate-45' : 'rotate-0'}"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                >
                    <path stroke-linecap="round" stroke-linejoin="round" d={icons.plus} />
                </svg>
            </button>
        </div>

        <!-- 4. Perdin & GUP (or Perjalanan for staff) -->
        <button
            type="button"
            on:click={() => toggleSheet('operasional')}
            aria-expanded={activeSheet === 'operasional'}
            aria-haspopup="dialog"
            class="flex h-12 flex-col items-center justify-center gap-1 rounded-full transition-[color,background-color,transform] duration-150 active:scale-[0.95] cursor-pointer {operasionalActive
                ? 'bg-[#eef2fa] text-[#14378c]'
                : 'text-[#78716c] hover:text-[#1c1917]'}"
        >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-[19px] w-[19px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width={operasionalActive ? '1.85' : '1.5'}>
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.layers} />
            </svg>
            <span class="whitespace-nowrap text-[10px] leading-none {operasionalActive ? 'font-semibold text-[#14378c]' : 'font-medium text-[#57534e]'}">
                {hasFinanceAccess ? 'Perdin & GUP' : 'Perjalanan'}
            </span>
        </button>

        <!-- 5. Administrasi -->
        <button
            type="button"
            on:click={() => toggleSheet('administrasi')}
            aria-expanded={activeSheet === 'administrasi'}
            aria-haspopup="dialog"
            class="flex h-12 flex-col items-center justify-center gap-1 rounded-full transition-[color,background-color,transform] duration-150 active:scale-[0.95] cursor-pointer {adminActive
                ? 'bg-[#eef2fa] text-[#14378c]'
                : 'text-[#78716c] hover:text-[#1c1917]'}"
        >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-[19px] w-[19px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width={adminActive ? '1.85' : '1.5'}>
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.admin} />
            </svg>
            <span class="whitespace-nowrap text-[10px] leading-none {adminActive ? 'font-semibold text-[#14378c]' : 'font-medium text-[#57534e]'}">
                Administrasi
            </span>
        </button>
    </div>
</nav>

<style>
    .pengajuan-arc-item {
        opacity: 0;
        pointer-events: none;
        transform: translate(-50%, -50%) scale(0.32);
        transition:
            transform 230ms cubic-bezier(0.4, 0, 0.2, 1) var(--close-delay, 0ms),
            opacity 180ms cubic-bezier(0.4, 0, 0.2, 1) var(--close-delay, 0ms);
        will-change: transform, opacity;
    }

    .pengajuan-arc-item.is-open {
        opacity: 1;
        pointer-events: auto;
        transform: translate(calc(-50% + var(--tx, 0px)), calc(-50% + var(--ty, 0px))) scale(1);
        transition:
            transform 280ms cubic-bezier(0.22, 1, 0.36, 1) var(--open-delay, 0ms),
            opacity 200ms cubic-bezier(0.22, 1, 0.36, 1) var(--open-delay, 0ms);
    }

    .pengajuan-arc-item.is-open:active {
        transform: translate(calc(-50% + var(--tx, 0px)), calc(-50% + var(--ty, 0px))) scale(0.94);
        transition-duration: 120ms;
        transition-delay: 0ms;
    }
</style>
