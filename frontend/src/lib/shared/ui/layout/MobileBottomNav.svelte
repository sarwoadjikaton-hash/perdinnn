<script>
    import { page } from '$app/stores';
    import { beforeNavigate } from '$app/navigation';
    import { userStore } from '$lib/features/auth/store';
    import { fade, fly } from 'svelte/transition';
    import { cubicOut } from 'svelte/easing';

    /** @type {null | 'operasional' | 'administrasi'} */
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
        plus: 'M12 4.5v15m7.5-7.5h-15',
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

    const quickCreateItems = [
        { label: 'Dalam Kota', href: '/dashboard/dalkot/pengajuan', icon: icons.map, exact: true, role: allRoles },
        { label: 'Luar Kota', href: '/dashboard/pengajuan/new?type=luar_kota', icon: icons.map, exact: true, role: allRoles },
        { label: 'Luar Negeri', href: '/dashboard/luar-negeri/pengajuan', icon: icons.globe, exact: true, role: allRoles }
    ];

    const operasionalGroups = [
        {
            title: 'Dinas Dalam Kota',
            items: [
                { label: 'Daftar Dalkot', href: '/dashboard/dalkot', icon: icons.map, exact: true, role: allRoles },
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
    $: isOperasionalRoute =
        quickCreateItems.some((item) => hasAccess(item.role) && isItemActive(item, activeRoute, activeSearch)) ||
        activeRoute.startsWith('/dashboard/pengajuan/new') ||
        operasionalGroups.some((group) =>
            group.items.some((item) => hasAccess(item.role) && isItemActive(item, activeRoute, activeSearch))
        );
    $: isAdminRoute = adminGroups.some((group) =>
        group.items.some((item) => hasAccess(item.role) && isItemActive(item, activeRoute, activeSearch))
    );

    $: berandaActive = !activeSheet && isBerandaRoute;
    $: agendaActive = !activeSheet && isAgendaRoute;
    $: operasionalActive = activeSheet === 'operasional' || (!activeSheet && isOperasionalRoute);
    $: adminActive = activeSheet === 'administrasi' || (!activeSheet && isAdminRoute);

    /** @param {'operasional' | 'administrasi'} sheet */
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
        class="fixed inset-0 z-40 bg-[#1c1917]/35 md:hidden print:hidden"
        on:click={closeSheet}
        transition:fade={{ duration: 150 }}
    ></button>

    <!-- Floating Bottom Sheet Panel (Docked cleanly above Floating Pill Nav) -->
    <div
        role="dialog"
        aria-modal="true"
        aria-label={activeSheet === 'operasional' ? 'Menu Pengajuan dan Belanja Operasional' : 'Menu Administrasi'}
        class="fixed inset-x-3 bottom-[calc(5.5rem+env(safe-area-inset-bottom))] z-50 md:hidden print:hidden mx-auto w-[calc(100%-1.5rem)] max-w-[420px] rounded-[20px] border border-[#e6e3dc] bg-[#fdfcfa] shadow-[0_12px_32px_rgba(28,25,23,0.14),0_2px_8px_rgba(28,25,23,0.06)] flex flex-col max-h-[72dvh] overflow-hidden"
        in:fly={{ y: 16, duration: 200, easing: cubicOut }}
        out:fade={{ duration: 130 }}
    >
        <!-- Sheet Header -->
        <div class="flex items-start justify-between gap-3 border-b border-[#e6e3dc] px-5 pt-4 pb-3.5 shrink-0">
            <div class="min-w-0">
                <h2 class="text-[15px] font-semibold text-[#1c1917] leading-snug">
                    {#if activeSheet === 'operasional'}
                        {hasFinanceAccess ? 'Pengajuan & Belanja Operasional' : 'Pengajuan & Perjalanan Dinas'}
                    {:else}
                        Administrasi
                    {/if}
                </h2>
                <p class="mt-0.5 text-[12px] text-[#78716c]">
                    {#if activeSheet === 'operasional'}
                        {hasFinanceAccess
                            ? 'Pengajuan, laporan perjadin, verifikasi biaya, dan GUP/LS'
                            : 'Pengajuan baru, daftar perjalanan, serta laporan berkas'}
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
                <!-- Quick Action: Buat Pengajuan Baru -->
                <div>
                    <p class="px-1 mb-2 text-[12px] font-medium text-[#78716c]">
                        Buat pengajuan baru
                    </p>
                    <div class="grid grid-cols-3 gap-2">
                        {#each quickCreateItems as item}
                            {#if hasAccess(item.role)}
                                {@const active = isItemActive(item, activeRoute, activeSearch)}
                                <a
                                    href={item.href}
                                    on:click={closeSheet}
                                    class="flex flex-col items-center justify-center gap-1.5 rounded-[10px] border px-2 py-3 text-center transition-colors {active
                                        ? 'border-[#14378c] bg-[#eef2fa] text-[#14378c]'
                                        : 'border-[#e6e3dc] bg-white text-[#1c1917] hover:bg-[#f2f0eb]/60'}"
                                >
                                    <span class="flex h-8 w-8 items-center justify-center rounded-lg {active ? 'bg-[#14378c] text-white' : 'bg-[#f2f0eb] text-[#57534e]'}">
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                            <path stroke-linecap="round" stroke-linejoin="round" d={icons.plus} />
                                        </svg>
                                    </span>
                                    <span class="text-[12px] font-medium leading-tight">{item.label}</span>
                                </a>
                            {/if}
                        {/each}
                    </div>
                </div>

                <!-- Grouped Lists: Perjadin + Keuangan + Belanja Operasional -->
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

<!-- Floating Pill Bottom Navigation Bar (Mobile Only) -->
<nav
    aria-label="Navigasi bawah"
    class="pointer-events-none fixed inset-x-0 bottom-0 z-50 md:hidden print:hidden px-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]"
>
    <div
        class="pointer-events-auto mx-auto grid max-w-[376px] grid-cols-4 gap-1 rounded-[28px] border border-[#e6e3dc] bg-[#fdfcfa]/95 p-1.5 backdrop-blur-md shadow-[0_10px_28px_rgba(28,25,23,0.12),0_2px_6px_rgba(28,25,23,0.06)]"
    >
        <!-- 1. Beranda -->
        <a
            href="/dashboard"
            on:click={closeSheet}
            aria-current={berandaActive ? 'page' : undefined}
            class="flex h-[52px] flex-col items-center justify-center gap-1 rounded-[22px] px-1 transition-[background-color,color,transform] duration-150 active:scale-[0.97] {berandaActive
                ? 'bg-[#14378c] text-white'
                : 'text-[#78716c] hover:bg-[#f2f0eb] hover:text-[#1c1917]'}"
        >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width={berandaActive ? '1.8' : '1.5'}>
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.home} />
            </svg>
            <span class="whitespace-nowrap text-[11px] leading-none font-medium {berandaActive ? 'text-white' : 'text-[#57534e]'}">
                Beranda
            </span>
        </a>

        <!-- 2. Agenda -->
        <a
            href="/dashboard/agenda-pimpinan"
            on:click={closeSheet}
            aria-current={agendaActive ? 'page' : undefined}
            class="flex h-[52px] flex-col items-center justify-center gap-1 rounded-[22px] px-1 transition-[background-color,color,transform] duration-150 active:scale-[0.97] {agendaActive
                ? 'bg-[#14378c] text-white'
                : 'text-[#78716c] hover:bg-[#f2f0eb] hover:text-[#1c1917]'}"
        >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width={agendaActive ? '1.8' : '1.5'}>
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.calendar} />
            </svg>
            <span class="whitespace-nowrap text-[11px] leading-none font-medium {agendaActive ? 'text-white' : 'text-[#57534e]'}">
                Agenda
            </span>
        </a>

        <!-- 3. Pengajuan - Belanja Operasional (Combined) -->
        <button
            type="button"
            on:click={() => toggleSheet('operasional')}
            aria-expanded={activeSheet === 'operasional'}
            aria-haspopup="dialog"
            class="flex h-[52px] flex-col items-center justify-center gap-1 rounded-[22px] px-1 transition-[background-color,color,transform] duration-150 active:scale-[0.97] {operasionalActive
                ? 'bg-[#14378c] text-white'
                : 'text-[#78716c] hover:bg-[#f2f0eb] hover:text-[#1c1917]'}"
        >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width={operasionalActive ? '1.8' : '1.5'}>
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.layers} />
            </svg>
            <span class="whitespace-nowrap text-[11px] leading-none font-medium {operasionalActive ? 'text-white' : 'text-[#57534e]'}">
                {hasFinanceAccess ? 'Perdin & GUP' : 'Pengajuan'}
            </span>
        </button>

        <!-- 4. Administrasi -->
        <button
            type="button"
            on:click={() => toggleSheet('administrasi')}
            aria-expanded={activeSheet === 'administrasi'}
            aria-haspopup="dialog"
            class="flex h-[52px] flex-col items-center justify-center gap-1 rounded-[22px] px-1 transition-[background-color,color,transform] duration-150 active:scale-[0.97] {adminActive
                ? 'bg-[#14378c] text-white'
                : 'text-[#78716c] hover:bg-[#f2f0eb] hover:text-[#1c1917]'}"
        >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width={adminActive ? '1.8' : '1.5'}>
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.admin} />
            </svg>
            <span class="whitespace-nowrap text-[11px] leading-none font-medium {adminActive ? 'text-white' : 'text-[#57534e]'}">
                Administrasi
            </span>
        </button>
    </div>
</nav>
