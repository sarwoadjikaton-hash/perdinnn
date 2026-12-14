<script>
    import { page } from '$app/stores';
    import { beforeNavigate } from '$app/navigation';
    import { tick } from 'svelte';
    import { userStore } from '$lib/features/auth/store';
    import { mobileStackCommand } from '$lib/shared/stores/mobile-nav';
    import { fade } from 'svelte/transition';

    /** @type {null | 'pengajuan' | 'operasional' | 'administrasi'} */
    let activeSheet = null;
    /** @type {null | { id: string; title: string; subtitle: string; icon: string; items: Array<{ label: string; href: string; icon: string; exact?: boolean; role: string | string[] }> }} */
    let pushedGroup = null;
    /** Keep last pushed group mounted briefly during pop animation */
    let displayedGroup = null;
    /** @type {ReturnType<typeof setTimeout> | null} */
    let popTimer = null;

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
        plane: 'M17.8 19.2L16 11l3.5-3.5C21 6 21.5 4 21 3c-1-.5-3 0-4.5 1.5L13 8 4.8 6.2c-.5-.1-.9.1-1.1.5l-.3.5c-.2.5-.1 1 .3 1.3L9 12l-2 3H4l-1 1 3 2 2 3 1-1v-3l3-2 3.5 5.3c.3.4.8.5 1.3.3l.5-.2c.4-.3.6-.7.5-1.2z',
        close: 'M6 18L18 6M6 6l12 12',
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
            tx: '-96px',
            ty: '-76px',
            openDelay: '0ms',
            closeDelay: '40ms'
        },
        {
            label: 'Luar Kota',
            href: '/dashboard/pengajuan/new?type=luar_kota',
            icon: icons.map,
            exact: true,
            role: allRoles,
            tx: '0px',
            ty: '-108px',
            openDelay: '40ms',
            closeDelay: '0ms'
        },
        {
            label: 'Luar Negeri',
            href: '/dashboard/luar-negeri/pengajuan',
            icon: icons.globe,
            exact: true,
            role: allRoles,
            tx: '96px',
            ty: '-76px',
            openDelay: '80ms',
            closeDelay: '40ms'
        }
    ];

    const operasionalGroups = [
        {
            id: 'dalkot',
            title: 'Dinas Dalam Kota',
            subtitle: 'Daftar kegiatan, laporan berkas, dan rekap Dalkot',
            icon: icons.mapPin,
            items: [
                { label: 'Daftar Dalkot', href: '/dashboard/dalkot', icon: icons.mapPin, exact: true, role: allRoles },
                { label: 'Laporan & Berkas', href: '/dashboard/dalkot/laporan', icon: icons.receipt, role: allRoles },
                { label: 'Rekapitulasi Dalkot', href: '/dashboard/dalkot/rekap', icon: icons.chartPie, role: allRoles }
            ]
        },
        {
            id: 'luar-kota',
            title: 'Dinas Luar Kota',
            subtitle: 'Daftar pengajuan dan laporan perjalanan luar kota',
            icon: icons.map,
            items: [
                { label: 'Daftar Luar Kota', href: '/dashboard/pengajuan', icon: icons.map, exact: true, role: allRoles },
                { label: 'Laporan & Berkas', href: '/dashboard/laporan', icon: icons.receipt, role: allRoles }
            ]
        },
        {
            id: 'luar-negeri',
            title: 'Dinas Luar Negeri',
            subtitle: 'Daftar perjalanan dan laporan dinas luar negeri',
            icon: icons.globe,
            items: [
                { label: 'Daftar Luar Negeri', href: '/dashboard/luar-negeri', icon: icons.globe, exact: true, role: allRoles },
                { label: 'Laporan & Berkas', href: '/dashboard/luar-negeri/laporan', icon: icons.receipt, role: allRoles }
            ]
        },
        {
            id: 'keuangan',
            title: 'Verifikasi & Keuangan',
            subtitle: 'Verifikasi biaya, sumber dana, dan ekspor Excel',
            icon: icons.cash,
            items: [
                { label: 'Verifikasi & Rekap Biaya', href: '/dashboard/admin/perdin', icon: icons.cash, role: financeRoles },
                { label: 'Sumber Dana Perjadin', href: '/dashboard/keuangan/sumber-dana', icon: icons.cash, role: financeRoles },
                { label: 'Laporan Perjadin (.xlsx)', href: '/dashboard/keuangan/laporan', icon: icons.receipt, role: financeRoles }
            ]
        },
        {
            id: 'gup',
            title: 'Belanja Operasional (GUP & LS)',
            subtitle: 'Pengajuan GUP, LS bulanan, dan rekapitulasi',
            icon: icons.receipt,
            items: [
                { label: 'Pengajuan GUP', href: '/dashboard/gup', icon: icons.receipt, exact: true, role: financeRoles },
                { label: 'LS Bulanan', href: '/dashboard/gup/ls', icon: icons.cash, role: financeRoles },
                { label: 'Rekapitulasi GUP', href: '/dashboard/gup/laporan', icon: icons.chartPie, role: financeRoles }
            ]
        }
    ];

    const adminGroups = [
        {
            id: 'tata-naskah',
            title: 'Tata Naskah & Pengaturan',
            subtitle: 'Pimpinan, surat tugas, penandatanganan, dan akun',
            icon: icons.penSign,
            items: [
                { label: 'Pimpinan & Pendamping', href: '/dashboard/admin/pimpinan', icon: icons.users, role: allRoles },
                { label: 'Surat Tugas (Tata Naskah)', href: '/dashboard/admin/surat-tugas', icon: icons.penSign, role: allRoles },
                { label: 'Penandatanganan', href: '/dashboard/admin/settings', icon: icons.penSign, role: financeRoles },
                { label: 'Pengguna', href: '/dashboard/admin/users', icon: icons.userCircle, role: 'super_admin' }
            ]
        },
        {
            id: 'bantuan',
            title: 'Bantuan',
            subtitle: 'Tanya cepat data perjalanan & anggaran',
            icon: icons.chatbot,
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

    /** @param {{ items: Array<{ href: string; exact?: boolean; role: string | string[] }> }} group */
    function isGroupActive(group, currentPath, currentSearch) {
        return group.items.some((item) => hasAccess(item.role) && isItemActive(item, currentPath, currentSearch));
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
    $: pengajuanActive = pengajuanOpen || (!activeSheet && isPengajuanCreateRoute);
    $: operasionalActive = activeSheet === 'operasional' || (!activeSheet && isOperasionalRoute);
    $: adminActive = activeSheet === 'administrasi' || (!activeSheet && isAdminRoute);

    $: activeTabIndex = pengajuanActive
        ? 2
        : operasionalActive
          ? 3
          : adminActive
            ? 4
            : agendaActive
              ? 1
              : 0;

    $: visibleOperasionalGroups = operasionalGroups
        .map((g) => ({ ...g, visibleItems: g.items.filter((i) => hasAccess(i.role)) }))
        .filter((g) => g.visibleItems.length > 0);

    $: visibleAdminGroups = adminGroups
        .map((g) => ({ ...g, visibleItems: g.items.filter((i) => hasAccess(i.role)) }))
        .filter((g) => g.visibleItems.length > 0);

    $: currentStackGroups =
        activeSheet === 'operasional'
            ? visibleOperasionalGroups
            : activeSheet === 'administrasi'
              ? visibleAdminGroups
              : [];

    $: stackRootTitle =
        activeSheet === 'operasional'
            ? hasFinanceAccess
                ? 'Perdin & GUP'
                : 'Perjalanan'
            : 'Administrasi';

    $: isStackScreenOpen = activeSheet === 'operasional' || activeSheet === 'administrasi';

    let lastHandledCommandNonce = 0;

    $: if ($mobileStackCommand && $mobileStackCommand.nonce !== lastHandledCommandNonce) {
        lastHandledCommandNonce = $mobileStackCommand.nonce;
        openStackFromCommand($mobileStackCommand.sheet, $mobileStackCommand.groupId ?? null);
    }

    /**
     * @param {'operasional' | 'administrasi'} sheet
     * @param {string | null} groupId
     */
    function openStackFromCommand(sheet, groupId) {
        if (popTimer) {
            clearTimeout(popTimer);
            popTimer = null;
        }
        activeSheet = sheet;
        const sourceGroups = sheet === 'operasional' ? visibleOperasionalGroups : visibleAdminGroups;
        const targetGroup = groupId ? sourceGroups.find((g) => g.id === groupId) : null;
        if (targetGroup && targetGroup.visibleItems.length > 1) {
            const hydrated = {
                id: targetGroup.id,
                title: targetGroup.title,
                subtitle: targetGroup.subtitle,
                icon: targetGroup.icon,
                items: targetGroup.visibleItems
            };
            displayedGroup = hydrated;
            pushedGroup = hydrated;
        } else {
            displayedGroup = null;
            pushedGroup = null;
        }
    }

    /** @param {'pengajuan' | 'operasional' | 'administrasi'} sheet */
    function toggleSheet(sheet) {
        if (popTimer) {
            clearTimeout(popTimer);
            popTimer = null;
        }
        if (activeSheet === sheet) {
            closeSheet();
            return;
        }
        pushedGroup = null;
        displayedGroup = null;
        activeSheet = sheet;
    }

    /** @param {typeof operasionalGroups[number] & { visibleItems: typeof operasionalGroups[number]['items'] }} group */
    async function pushGroup(group) {
        if (popTimer) {
            clearTimeout(popTimer);
            popTimer = null;
        }
        const nextGroup = {
            id: group.id,
            title: group.title,
            subtitle: group.subtitle,
            icon: group.icon,
            items: group.visibleItems
        };
        displayedGroup = nextGroup;
        await tick();
        requestAnimationFrame(() => {
            if (displayedGroup === nextGroup) {
                pushedGroup = nextGroup;
            }
        });
    }

    function popGroup() {
        pushedGroup = null;
        if (popTimer) clearTimeout(popTimer);
        popTimer = setTimeout(() => {
            displayedGroup = null;
            popTimer = null;
        }, 300);
    }

    function closeSheet() {
        if (popTimer) {
            clearTimeout(popTimer);
            popTimer = null;
        }
        activeSheet = null;
        pushedGroup = null;
        displayedGroup = null;
    }

    /** @param {KeyboardEvent} e */
    function handleKeydown(e) {
        if (e.key === 'Escape' && activeSheet) {
            if (pushedGroup) {
                popGroup();
            } else {
                closeSheet();
            }
        }
    }

    beforeNavigate(() => {
        closeSheet();
    });
</script>

<svelte:window on:keydown={handleKeydown} />

{#if pengajuanOpen}
    <!-- Backdrop for Center Pengajuan Radial Bloom Menu -->
    <button
        type="button"
        aria-label="Tutup menu pengajuan"
        class="fixed inset-0 z-40 md:hidden print:hidden bg-[#1F3FBF]/25 backdrop-blur-[1.5px]"
        on:click={closeSheet}
        transition:fade={{ duration: 150 }}
    ></button>
{/if}

{#if isStackScreenOpen}
    <!-- Native iOS Settings-Style Stack Navigation sitting cleanly below the persistent Dashboard Top Navbar -->
    <div
        role="dialog"
        aria-modal="true"
        aria-label={stackRootTitle}
        class="fixed inset-x-0 top-[calc(57px+env(safe-area-inset-top))] bottom-0 z-40 md:hidden print:hidden bg-[#F4F5F7] overflow-hidden"
        transition:fade={{ duration: 160 }}
    >
        <!-- LEVEL 1: Root Stack Screen (slides gently left with parallax when Level 2 pushes in) -->
        <div
            class="ios-stack-root absolute inset-0 flex flex-col"
            class:is-pushed={Boolean(pushedGroup)}
        >
            <!-- Scrollable Content -->
            <div class="flex-1 overflow-y-auto px-4 pt-3 pb-[calc(4.5rem+max(0.75rem,env(safe-area-inset-bottom)))]">
                <!-- iOS Back Row right below Navbar -->
                <div class="mb-3">
                    <button
                        type="button"
                        on:click={closeSheet}
                        class="inline-flex items-center gap-1 py-1 pr-2 text-[14px] font-medium text-[#1F3FBF] hover:text-[#111827] active:opacity-70 transition-colors cursor-pointer"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" />
                        </svg>
                        <span>Kembali</span>
                    </button>
                </div>

                <!-- iOS Large Title -->
                <div class="mb-5">
                    <h1 class="text-[26px] font-semibold tracking-tight text-[#111827] leading-tight">
                        {stackRootTitle}
                    </h1>
                    <p class="mt-1 text-[13px] text-[#64748B]">
                        {#if activeSheet === 'operasional'}
                            {hasFinanceAccess
                                ? 'Pilih kategori perjalanan dinas atau belanja operasional'
                                : 'Pilih kategori perjalanan dinas untuk melihat daftar dan laporan'}
                        {:else}
                            Pilih menu pengaturan tata naskah, data pimpinan, dan bantuan
                        {/if}
                    </p>
                </div>

                <!-- iOS Grouped White Card List -->
                <div class="overflow-hidden rounded-2xl border border-[#DDE1EA] bg-white shadow-[0_1px_3px_rgba(15,23,42,0.04)] divide-y divide-[#EAEDF2]">
                    {#each currentStackGroups as group}
                        {@const groupActive = isGroupActive(group, activeRoute, activeSearch)}
                        {@const isSingleDirect = group.visibleItems.length === 1}
                        {#if isSingleDirect}
                            <a
                                href={group.visibleItems[0].href}
                                on:click={closeSheet}
                                class="flex min-h-[56px] w-full items-center justify-between gap-3 px-4 py-3 text-left transition-colors active:bg-[#EAEDF2]/70"
                            >
                                <div class="flex min-w-0 items-center gap-3.5">
                                    <span
                                        class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg {groupActive
                                            ? 'bg-[#FFC83D] text-[#111827]'
                                            : 'bg-[#F4F5F7] text-[#111827] border border-[#DDE1EA]'}"
                                    >
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                            <path stroke-linecap="round" stroke-linejoin="round" d={group.icon} />
                                        </svg>
                                    </span>
                                    <div class="min-w-0">
                                        <p class="truncate text-[15px] font-medium text-[#111827] leading-snug">
                                            {group.visibleItems[0].label}
                                        </p>
                                        <p class="truncate text-[12px] text-[#64748B] leading-snug">
                                            {group.subtitle}
                                        </p>
                                    </div>
                                </div>
                                {#if groupActive}
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 shrink-0 text-[#1F3FBF]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2">
                                        <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                                    </svg>
                                {:else}
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 shrink-0 text-[#64748B]/70" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                                        <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" />
                                    </svg>
                                {/if}
                            </a>
                        {:else}
                            <button
                                type="button"
                                on:click={() => pushGroup(group)}
                                class="flex min-h-[56px] w-full items-center justify-between gap-3 px-4 py-3 text-left transition-colors active:bg-[#EAEDF2]/70 cursor-pointer"
                            >
                                <div class="flex min-w-0 items-center gap-3.5">
                                    <span
                                        class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg {groupActive
                                            ? 'bg-[#FFC83D] text-[#111827]'
                                            : 'bg-[#F4F5F7] text-[#111827] border border-[#DDE1EA]'}"
                                    >
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                            <path stroke-linecap="round" stroke-linejoin="round" d={group.icon} />
                                        </svg>
                                    </span>
                                    <div class="min-w-0">
                                        <div class="flex items-center gap-2">
                                            <p class="truncate text-[15px] font-medium text-[#111827] leading-snug">
                                                {group.title}
                                            </p>
                                            {#if groupActive}
                                                <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-[#FFC83D]"></span>
                                            {/if}
                                        </div>
                                        <p class="truncate text-[12px] text-[#64748B] leading-snug">
                                            {group.subtitle}
                                        </p>
                                    </div>
                                </div>
                                <div class="flex shrink-0 items-center gap-1.5">
                                    <span class="font-mono text-[12px] text-[#64748B] tabular-nums">
                                        {group.visibleItems.length}
                                    </span>
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-[#64748B]/70" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                                        <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" />
                                    </svg>
                                </div>
                            </button>
                        {/if}
                    {/each}
                </div>
            </div>
        </div>

        <!-- LEVEL 2: Pushed Deeper Stack Screen (slides in from 100% right → 0, pops back 0 → 100% right) -->
        {#if displayedGroup}
            <div
                class="ios-stack-pushed absolute inset-0 flex flex-col bg-[#F4F5F7]"
                class:is-open={Boolean(pushedGroup)}
            >
                <!-- Deeper Stack Screen Content -->
                <div class="flex-1 overflow-y-auto px-4 pt-3 pb-[calc(4.5rem+max(0.75rem,env(safe-area-inset-bottom)))]">
                    <!-- iOS Back Row right below Navbar -->
                    <div class="mb-3">
                        <button
                            type="button"
                            on:click={popGroup}
                            class="inline-flex items-center gap-1 py-1 pr-2 text-[14px] font-medium text-[#1F3FBF] hover:text-[#111827] active:opacity-70 transition-colors cursor-pointer"
                        >
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" />
                            </svg>
                            <span>{stackRootTitle}</span>
                        </button>
                    </div>

                    <div class="mb-5">
                        <h2 class="text-[24px] font-semibold tracking-tight text-[#111827] leading-tight">
                            {displayedGroup.title}
                        </h2>
                        <p class="mt-1 text-[13px] text-[#64748B]">
                            {displayedGroup.subtitle}
                        </p>
                    </div>

                    <div class="overflow-hidden rounded-2xl border border-[#DDE1EA] bg-white shadow-[0_1px_3px_rgba(15,23,42,0.04)] divide-y divide-[#EAEDF2]">
                        {#each displayedGroup.items as item}
                            {@const active = isItemActive(item, activeRoute, activeSearch)}
                            <a
                                href={item.href}
                                on:click={closeSheet}
                                class="flex min-h-[54px] w-full items-center justify-between gap-3 px-4 py-3 transition-colors active:bg-[#EAEDF2]/70 {active
                                    ? 'bg-[#FFFFFF]'
                                    : ''}"
                            >
                                <span class="flex min-w-0 items-center gap-3.5">
                                    <span
                                        class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg {active
                                            ? 'bg-[#FFC83D] text-[#111827]'
                                            : 'bg-[#F4F5F7] text-[#111827] border border-[#DDE1EA]'}"
                                    >
                                        <svg
                                            xmlns="http://www.w3.org/2000/svg"
                                            class="h-[18px] w-[18px]"
                                            fill="none"
                                            viewBox="0 0 24 24"
                                            stroke="currentColor"
                                            stroke-width="1.6"
                                        >
                                            <path stroke-linecap="round" stroke-linejoin="round" d={item.icon} />
                                        </svg>
                                    </span>
                                    <span class="truncate text-[15px] {active ? 'font-semibold text-[#111827]' : 'font-medium text-[#111827]'}">
                                        {item.label}
                                    </span>
                                </span>

                                {#if active}
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 shrink-0 text-[#1F3FBF]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2">
                                        <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                                    </svg>
                                {:else}
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 shrink-0 text-[#64748B]/70" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
                                        <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" />
                                    </svg>
                                {/if}
                            </a>
                        {/each}
                    </div>
                </div>
            </div>
        {/if}
    </div>
{/if}

<!-- Transparent Floating Pill Bottom Navigation Bar with iOS Sliding Indicator (Mobile Only) -->
<nav
    aria-label="Navigasi bawah"
    class="pointer-events-none fixed inset-x-0 bottom-0 z-50 md:hidden print:hidden px-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]"
>
    <div
        class="glass-nav-bar pointer-events-auto relative mx-auto grid h-[64px] w-full max-w-[396px] grid-cols-5 items-center rounded-full p-1.5"
        style="--active-idx: {activeTabIndex};"
    >
        <!-- Sliding iOS Active Capsule Indicator -->
        <div aria-hidden="true" class="glass-nav-slider"></div>

        <!-- 1. Beranda -->
        <a
            href="/dashboard"
            on:click={closeSheet}
            aria-current={berandaActive ? 'page' : undefined}
            class="relative z-10 flex h-full flex-col items-center justify-center gap-1 rounded-full px-0.5 transition-[color,transform] duration-200 active:scale-[0.94] {berandaActive
                ? 'text-[#111827]'
                : 'text-[#111827]/75 hover:text-[#111827]'}"
        >
            <svg
                xmlns="http://www.w3.org/2000/svg"
                class="h-[18px] w-[18px] {berandaActive ? 'text-[#1F3FBF]' : ''}"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width={berandaActive ? '1.9' : '1.55'}
            >
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.home} />
            </svg>
            <span class="whitespace-nowrap text-[10px] leading-none {berandaActive ? 'font-semibold text-[#111827]' : 'font-medium text-[#111827]/75'}">
                Beranda
            </span>
        </a>

        <!-- 2. Agenda -->
        <a
            href="/dashboard/agenda-pimpinan"
            on:click={closeSheet}
            aria-current={agendaActive ? 'page' : undefined}
            class="relative z-10 flex h-full flex-col items-center justify-center gap-1 rounded-full px-0.5 transition-[color,transform] duration-200 active:scale-[0.94] {agendaActive
                ? 'text-[#111827]'
                : 'text-[#111827]/75 hover:text-[#111827]'}"
        >
            <svg
                xmlns="http://www.w3.org/2000/svg"
                class="h-[18px] w-[18px] {agendaActive ? 'text-[#1F3FBF]' : ''}"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width={agendaActive ? '1.9' : '1.55'}
            >
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.calendar} />
            </svg>
            <span class="whitespace-nowrap text-[10px] leading-none {agendaActive ? 'font-semibold text-[#111827]' : 'font-medium text-[#111827]/75'}">
                Agenda
            </span>
        </a>

        <!-- 3. Center Pengajuan (Airplane Icon) + Curved Radial Bloom/Fold Options -->
        <div class="relative z-20 flex h-full items-center justify-center">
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
                            class="pengajuan-arc-item group absolute left-0 top-0 flex w-[84px] flex-col items-center {pengajuanOpen ? 'is-open' : ''}"
                            style="--tx: {item.tx}; --ty: {item.ty}; --open-delay: {item.openDelay}; --close-delay: {item.closeDelay};"
                        >
                            <span
                                class="glass-arc-chip flex h-12 w-12 items-center justify-center rounded-full transition-colors {active
                                    ? 'is-active text-[#111827]'
                                    : 'text-[#F4F5F7]'}"
                            >
                                <svg
                                    xmlns="http://www.w3.org/2000/svg"
                                    class="h-[18px] w-[18px]"
                                    fill="none"
                                    viewBox="0 0 24 24"
                                    stroke="currentColor"
                                    stroke-width="1.75"
                                >
                                    <path stroke-linecap="round" stroke-linejoin="round" d={item.icon} />
                                </svg>
                            </span>
                            <span
                                class="glass-arc-label mt-1.5 whitespace-nowrap rounded-full px-2.5 py-0.5 text-[11px] font-semibold text-[#111827]"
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
                class="relative z-20 flex h-full w-full flex-col items-center justify-center gap-1 rounded-full px-0.5 transition-[color,transform] duration-200 active:scale-[0.94] cursor-pointer {pengajuanActive
                    ? 'text-[#111827]'
                    : 'text-[#111827]/80 hover:text-[#111827]'}"
            >
                <span class="relative flex h-[18px] w-[18px] items-center justify-center">
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        class="absolute h-[18px] w-[18px] transition-[opacity,transform] duration-200 {pengajuanActive ? 'text-[#1F3FBF]' : 'text-[#111827]'} {pengajuanOpen ? 'scale-50 opacity-0 -rotate-45' : 'scale-100 opacity-100 rotate-0'}"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                        stroke-width={pengajuanActive ? '1.9' : '1.6'}
                    >
                        <path stroke-linecap="round" stroke-linejoin="round" d={icons.plane} />
                    </svg>
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        class="absolute h-[18px] w-[18px] text-[#1F3FBF] transition-[opacity,transform] duration-200 {pengajuanOpen ? 'scale-100 opacity-100 rotate-0' : 'scale-50 opacity-0 rotate-45'}"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                        stroke-width="1.95"
                    >
                        <path stroke-linecap="round" stroke-linejoin="round" d={icons.close} />
                    </svg>
                </span>
                <span class="whitespace-nowrap text-[10px] leading-none {pengajuanActive ? 'font-semibold text-[#111827]' : 'font-medium text-[#111827]/80'}">
                    Pengajuan
                </span>
            </button>
        </div>

        <!-- 4. Perdin & GUP (or Perjalanan for staff) -->
        <button
            type="button"
            on:click={() => toggleSheet('operasional')}
            aria-expanded={activeSheet === 'operasional'}
            aria-haspopup="dialog"
            class="relative z-10 flex h-full flex-col items-center justify-center gap-1 rounded-full px-0.5 transition-[color,transform] duration-200 active:scale-[0.94] cursor-pointer {operasionalActive
                ? 'text-[#111827]'
                : 'text-[#111827]/75 hover:text-[#111827]'}"
        >
            <svg
                xmlns="http://www.w3.org/2000/svg"
                class="h-[18px] w-[18px] {operasionalActive ? 'text-[#1F3FBF]' : ''}"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width={operasionalActive ? '1.9' : '1.55'}
            >
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.layers} />
            </svg>
            <span class="whitespace-nowrap text-[10px] leading-none {operasionalActive ? 'font-semibold text-[#111827]' : 'font-medium text-[#111827]/75'}">
                {hasFinanceAccess ? 'Perdin & GUP' : 'Perjalanan'}
            </span>
        </button>

        <!-- 5. Administrasi -->
        <button
            type="button"
            on:click={() => toggleSheet('administrasi')}
            aria-expanded={activeSheet === 'administrasi'}
            aria-haspopup="dialog"
            class="relative z-10 flex h-full flex-col items-center justify-center gap-1 rounded-full px-0.5 transition-[color,transform] duration-200 active:scale-[0.94] cursor-pointer {adminActive
                ? 'text-[#111827]'
                : 'text-[#111827]/75 hover:text-[#111827]'}"
        >
            <svg
                xmlns="http://www.w3.org/2000/svg"
                class="h-[18px] w-[18px] {adminActive ? 'text-[#1F3FBF]' : ''}"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width={adminActive ? '1.9' : '1.55'}
            >
                <path stroke-linecap="round" stroke-linejoin="round" d={icons.admin} />
            </svg>
            <span class="whitespace-nowrap text-[10px] leading-none {adminActive ? 'font-semibold text-[#111827]' : 'font-medium text-[#111827]/75'}">
                Administrasi
            </span>
        </button>
    </div>
</nav>

<style>
    /* Transparent Cream Frosted Glass Floating Pill */
    .glass-nav-bar {
        background: rgba(244, 245, 247, 0.34);
        backdrop-filter: blur(20px) saturate(175%);
        -webkit-backdrop-filter: blur(20px) saturate(175%);
        border: 1px solid rgba(255, 255, 255, 0.62);
        box-shadow:
            inset 0 1px 0 rgba(255, 255, 255, 0.80),
            inset 0 -1px 1px rgba(15, 23, 42, 0.06),
            0 10px 26px -6px rgba(15, 23, 42, 0.18),
            0 2px 6px rgba(15, 23, 42, 0.06);
    }

    /* iOS Sliding Active Pill Indicator (GPU transform only) */
    .glass-nav-slider {
        position: absolute;
        top: 6px;
        bottom: 6px;
        left: 6px;
        width: calc((100% - 12px) / 5);
        border-radius: 9999px;
        background: rgba(255, 255, 255, 0.86);
        border: 1px solid rgba(221, 225, 234, 0.85);
        box-shadow:
            inset 0 1px 0 rgba(255, 255, 255, 0.96),
            0 2px 8px rgba(15, 23, 42, 0.10);
        transform: translate3d(calc(var(--active-idx, 0) * 100%), 0, 0);
        transition: transform 300ms cubic-bezier(0.32, 0.72, 0, 1);
        will-change: transform;
        pointer-events: none;
        z-index: 1;
    }

    /* iOS Settings Stack Nav Push / Pop Parallax */
    .ios-stack-root {
        transform: translate3d(0, 0, 0);
        opacity: 1;
        transition:
            transform 300ms cubic-bezier(0.32, 0.72, 0, 1),
            opacity 260ms cubic-bezier(0.32, 0.72, 0, 1);
        will-change: transform, opacity;
    }

    .ios-stack-root.is-pushed {
        transform: translate3d(-26%, 0, 0);
        opacity: 0.45;
        pointer-events: none;
    }

    .ios-stack-pushed {
        transform: translate3d(100%, 0, 0);
        box-shadow: -10px 0 28px rgba(15, 23, 42, 0.12);
        transition: transform 300ms cubic-bezier(0.32, 0.72, 0, 1);
        will-change: transform;
    }

    .ios-stack-pushed.is-open {
        transform: translate3d(0, 0, 0);
    }

    /* Pengajuan Center Radial Bloom / Fold Animation (Navy + Orange + Cream) */
    .glass-arc-chip {
        background: #1F3FBF;
        border: 2px solid #F4F5F7;
        box-shadow:
            0 8px 20px -4px rgba(15, 23, 42, 0.34),
            0 2px 6px rgba(15, 23, 42, 0.14);
    }

    .glass-arc-chip.is-active {
        background: #FFC83D;
        border-color: #F4F5F7;
        box-shadow:
            0 8px 20px -4px rgba(255, 200, 61, 0.38),
            0 2px 6px rgba(15, 23, 42, 0.12);
    }

    .glass-arc-label {
        background: rgba(244, 245, 247, 0.94);
        backdrop-filter: blur(14px);
        -webkit-backdrop-filter: blur(14px);
        border: 1px solid #DDE1EA;
        box-shadow: 0 3px 10px rgba(15, 23, 42, 0.12);
    }

    .pengajuan-arc-item {
        opacity: 0;
        pointer-events: none;
        transform: translate(-50%, -50%) scale(0.32);
        transition:
            transform 220ms cubic-bezier(0.32, 0.72, 0, 1) var(--close-delay, 0ms),
            opacity 170ms cubic-bezier(0.32, 0.72, 0, 1) var(--close-delay, 0ms);
        will-change: transform, opacity;
    }

    .pengajuan-arc-item.is-open {
        opacity: 1;
        pointer-events: auto;
        transform: translate(calc(-50% + var(--tx, 0px)), calc(-50% + var(--ty, 0px))) scale(1);
        transition:
            transform 280ms cubic-bezier(0.32, 0.72, 0, 1) var(--open-delay, 0ms),
            opacity 200ms cubic-bezier(0.32, 0.72, 0, 1) var(--open-delay, 0ms);
    }

    .pengajuan-arc-item.is-open:active {
        transform: translate(calc(-50% + var(--tx, 0px)), calc(-50% + var(--ty, 0px))) scale(0.94);
        transition-duration: 120ms;
        transition-delay: 0ms;
    }

    @media (prefers-reduced-motion: reduce) {
        .glass-nav-slider,
        .ios-stack-root,
        .ios-stack-pushed,
        .pengajuan-arc-item {
            transition-duration: 0ms;
        }
    }
</style>
