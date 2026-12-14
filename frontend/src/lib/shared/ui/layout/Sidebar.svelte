<script>
    import { page } from '$app/stores';
    import { userStore, logout } from '$lib/features/auth/store';
    import { createEventDispatcher } from 'svelte';
    import { getInitials } from '$lib/shared/utils/utils';

    const dispatch = createEventDispatcher();

    export let mobileOpen = false;
    export let isSidebarOpen = false;

    $: activeRoute = $page.url.pathname;
    $: activeSearch = $page.url.search || '';

    let expandedMenus = {
        pengajuanMenu: false,
        perdin: false,
        dalkot: false,
        luarNegeri: false,
        keuangan: false,
        operasional: false
    };
    let lastActiveKey = '';

    const icons = {
        dashboard: 'M4 5a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1V5zM14 5a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1V5zM4 15a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1v-4zM14 15a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1v-4z',
        chartPie: 'M10.5 6a1.5 1.5 0 113 0 1.5 1.5 0 01-3 0zM10.5 6h9.75M10.5 6a1.5 1.5 0 11-3 0m3 0a1.5 1.5 0 10-3 0M3.75 6H7.5m3 12h9.75m-9.75 0a1.5 1.5 0 01-3 0m3 0a1.5 1.5 0 00-3 0m-3.75 0H7.5m9-6h3.75m-3.75 0a1.5 1.5 0 01-3 0m3 0a1.5 1.5 0 00-3 0m-9.75 0h9.75',
        receipt: 'M9 14l6-6m-5.5.5h.01m4.99 5h.01M19 21l-2-2l-2 2l-2-2l-2 2l-2-2l-2 2l-2-2l-2 2l-2-2l-2 2l-2-2l-2 2L3 21V5a2 2 0 012-2h14a2 2 0 012 2v16z',
        map: 'M9 20l-5.447-2.724A1 1 0 013 16.382V5.618a1 1 0 011.447-.894L9 7m0 13l6-3m-6 3V7m6 10l4.553 2.276A1 1 0 0021 18.382V7.618a1 1 0 00-.553-.894L15 4m0 13V4m0 0L9 7',
        cash: 'M12 6v12m-3-2.818l.879.659c1.171.879 3.07.879 4.242 0 1.172-.879 1.172-2.303 0-3.182C13.536 12.219 12.768 12 12 12c-.725 0-1.45-.22-2.003-.659-1.106-.879-1.106-2.303 0-3.182s2.9-.879 4.006 0l.415.33M21 12a9 9 0 11-18 0 9 9 0 0118 0z',
        users: 'M15 19.128a9.38 9.38 0 002.625.372 9.337 9.337 0 004.121-.952 4.125 4.125 0 00-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 018.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0111.964-3.07M12 6.375a3.375 3.375 0 11-6.75 0 3.375 3.375 0 016.75 0zm8.25 2.25a2.625 2.625 0 11-5.25 0 2.625 2.625 0 015.25 0z',
        userCircle: 'M17.982 18.725A7.488 7.488 0 0012 15.75a7.488 7.488 0 00-5.982 2.975m11.963 0a9 9 0 10-11.963 0m11.963 0A8.966 8.966 0 0112 21a8.966 8.966 0 01-5.982-2.275M15 9.75a3 3 0 11-6 0 3 3 0 016 0z',
        plus: 'M12 4.5v15m7.5-7.5h-15',
        penSign: 'M16.862 4.487l1.687-1.688a1.875 1.875 0 112.652 2.652L6.832 19.82a4.5 4.5 0 01-1.897 1.13l-2.685.8.8-2.685a4.5 4.5 0 011.13-1.897L16.863 4.487zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0115.75 21H5.25A2.25 2.25 0 013 18.75V8.25A2.25 2.25 0 015.25 6H10',
        globe: 'M12 21a9.004 9.004 0 008.716-6.747M12 21a9.004 9.004 0 01-8.716-6.747M12 21c2.485 0 4.5-4.03 4.5-9S14.485 3 12 3m0 18c-2.485 0-4.5-4.03-4.5-9S9.515 3 12 3m0 0a8.997 8.997 0 017.843 4.582M12 3a8.997 8.997 0 00-7.843 4.582m15.686 0A11.953 11.953 0 0112 10.5c-2.998 0-5.74-1.1-7.843-2.918m15.686 0A8.959 8.959 0 0121 12c0 .778-.099 1.533-.284 2.253m0 0A17.919 17.919 0 0112 16.5c-3.162 0-6.133-.815-8.716-2.247m0 0A9.015 9.015 0 013 12c0-1.605.42-3.113 1.157-4.418',
        calendar: 'M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z',
        chatbot: 'M8.625 9.75a.375.375 0 11-.75 0 .375.375 0 01.75 0zm3.75 0a.375.375 0 11-.75 0 .375.375 0 01.75 0zm3.75 0a.375.375 0 11-.75 0 .375.375 0 01.75 0zM12 3c-4.97 0-9 3.806-9 8.5 0 2.438 1.087 4.636 2.828 6.187L4.5 21l3.69-1.64A9.42 9.42 0 0012 20c4.97 0 9-3.806 9-8.5S16.97 3 12 3z'
    };

    const allRoles = ['super_admin', 'tim_keuangan', 'kasubag', 'pimpinan', 'staf', 'protokol'];
    const financeRoles = ['super_admin', 'tim_keuangan', 'kasubag'];

    const dashboardItem = {
        label: 'Beranda',
        href: '/dashboard',
        icon: icons.dashboard,
        exact: true,
        role: allRoles
    };

    const agendaPimpinanItem = {
        label: 'Agenda Pimpinan',
        href: '/dashboard/agenda-pimpinan',
        icon: icons.calendar,
        role: allRoles
    };

    const verifikasiBiayaItem = {
        label: 'Verifikasi & Rekap Biaya',
        href: '/dashboard/admin/perdin',
        icon: icons.cash,
        role: financeRoles
    };

    const nestedMenus = [
        {
            id: 'pengajuanMenu',
            label: 'Pengajuan Perjalanan',
            icon: icons.plus,
            items: [
                {
                    label: 'Dalam Kota',
                    href: '/dashboard/dalkot/pengajuan',
                    icon: icons.map,
                    exact: true,
                    role: allRoles
                },
                {
                    label: 'Luar Kota',
                    href: '/dashboard/pengajuan/new?type=luar_kota',
                    icon: icons.map,
                    exact: true,
                    role: allRoles
                },
                {
                    label: 'Luar Negeri',
                    href: '/dashboard/luar-negeri/pengajuan',
                    icon: icons.globe,
                    exact: true,
                    role: allRoles
                }
            ]
        },
        {
            id: 'perdin',
            label: 'Dinas Luar Kota',
            icon: icons.map,
            items: [
                {
                    label: 'Daftar Luar Kota',
                    href: '/dashboard/pengajuan',
                    icon: icons.map,
                    exact: true,
                    role: allRoles
                },
                {
                    label: 'Laporan & Berkas',
                    href: '/dashboard/laporan',
                    icon: icons.receipt,
                    role: allRoles
                }
            ]
        },
        {
            id: 'dalkot',
            label: 'Dinas Dalam Kota',
            icon: icons.map,
            items: [
                {
                    label: 'Daftar Dalkot',
                    href: '/dashboard/dalkot',
                    icon: icons.map,
                    exact: true,
                    role: allRoles
                },
                {
                    label: 'Laporan & Berkas',
                    href: '/dashboard/dalkot/laporan',
                    icon: icons.receipt,
                    role: allRoles
                },
                {
                    label: 'Rekapitulasi Dalkot',
                    href: '/dashboard/dalkot/rekap',
                    icon: icons.chartPie,
                    role: allRoles
                }
            ]
        },
        {
            id: 'luarNegeri',
            label: 'Dinas Luar Negeri',
            icon: icons.globe,
            items: [
                {
                    label: 'Daftar Luar Negeri',
                    href: '/dashboard/luar-negeri',
                    icon: icons.globe,
                    exact: true,
                    role: allRoles
                },
                {
                    label: 'Laporan & Berkas',
                    href: '/dashboard/luar-negeri/laporan',
                    icon: icons.receipt,
                    role: allRoles
                }
            ]
        },
        {
            id: 'keuangan',
            label: 'Keuangan Perjadin',
            icon: icons.cash,
            items: [
                {
                    label: 'Sumber Dana Perjadin',
                    href: '/dashboard/keuangan/sumber-dana',
                    icon: icons.cash,
                    role: financeRoles
                },
                {
                    label: 'Laporan Perjadin (.xlsx)',
                    href: '/dashboard/keuangan/laporan',
                    icon: icons.receipt,
                    role: financeRoles
                }
            ]
        },
        {
            id: 'operasional',
            label: 'Belanja Operasional',
            icon: icons.receipt,
            items: [
                {
                    label: 'Pengajuan GUP',
                    href: '/dashboard/gup',
                    icon: icons.receipt,
                    exact: true,
                    role: financeRoles
                },
                {
                    label: 'LS Bulanan',
                    href: '/dashboard/gup/ls',
                    icon: icons.cash,
                    role: financeRoles
                },
                {
                    label: 'Rekapitulasi GUP',
                    href: '/dashboard/gup/laporan',
                    icon: icons.chartPie,
                    role: financeRoles
                }
            ]
        }
    ];

    const chatbotItem = {
        label: 'Asisten Data',
        href: '/dashboard/chatbot',
        icon: icons.chatbot,
        role: allRoles
    };

    const adminItems = [
        {
            label: 'Pimpinan & Pendamping',
            href: '/dashboard/admin/pimpinan',
            icon: icons.users,
            role: allRoles
        },
        {
            label: 'Pengguna',
            href: '/dashboard/admin/users',
            icon: icons.userCircle,
            role: 'super_admin'
        },
        {
            label: 'Penandatanganan',
            href: '/dashboard/admin/settings',
            icon: icons.penSign,
            role: financeRoles
        },
        {
            label: 'Surat Tugas (Tata Naskah)',
            href: '/dashboard/admin/surat-tugas',
            icon: icons.penSign,
            role: allRoles
        }
    ];

    function handleLinkClick() {
        dispatch('close');
    }

    function hasAccess(itemRole) {
        if (!itemRole) return true;
        if (Array.isArray(itemRole)) return itemRole.includes($userStore.role);
        return $userStore.role === itemRole;
    }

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

    function hasVisibleItems(menu) {
        return menu.items.some((item) => hasAccess(item.role));
    }

    function isMenuActive(menu, currentPath = activeRoute, currentSearch = activeSearch) {
        return menu.items.some((item) => hasAccess(item.role) && isItemActive(item, currentPath, currentSearch));
    }

    function toggleMenu(menuId) {
        const shouldOpen = !expandedMenus[menuId];
        expandedMenus = {
            pengajuanMenu: false,
            perdin: false,
            dalkot: false,
            luarNegeri: false,
            keuangan: false,
            operasional: false,
            [menuId]: shouldOpen
        };
    }

    $: {
        const activeKey = `${activeRoute}${activeSearch}`;
        if (activeKey !== lastActiveKey) {
            lastActiveKey = activeKey;
            const activeMenu = nestedMenus.find((menu) => hasVisibleItems(menu) && isMenuActive(menu));
            const fallbackPengajuan = !activeMenu && activeRoute.startsWith('/dashboard/pengajuan/new');
            expandedMenus = {
                pengajuanMenu: activeMenu?.id === 'pengajuanMenu' || fallbackPengajuan,
                perdin: activeMenu?.id === 'perdin',
                dalkot: activeMenu?.id === 'dalkot',
                luarNegeri: activeMenu?.id === 'luarNegeri',
                keuangan: activeMenu?.id === 'keuangan',
                operasional: activeMenu?.id === 'operasional'
            };
        }
    }
</script>

<aside
    class="sidebar-root fixed inset-y-0 left-0 z-[60] hidden md:flex h-[100dvh] max-w-[85vw] transform flex-col border-r border-[#131D42] bg-[#1B2856] text-[#F7F3EB] transition-[width,transform] duration-200 ease-out print:hidden {isSidebarOpen ? 'w-[264px]' : 'w-[76px]'}"
    style="will-change: width, transform;"
    on:mouseenter={() => {
        if (!mobileOpen) isSidebarOpen = true;
    }}
    on:mouseleave={() => {
        if (!mobileOpen) isSidebarOpen = false;
    }}
>
    <div class="sidebar-header-wrapper relative z-50 w-full flex-none">
        <div
            class="sidebar-header-container flex h-16 items-center border-b border-white/10 {isSidebarOpen || mobileOpen
                ? 'justify-between pl-4 pr-4'
                : 'justify-center px-0'}"
        >
            <div
                class="logo-group flex items-center overflow-hidden {isSidebarOpen || mobileOpen ? 'gap-3' : 'gap-0'}"
            >
                <div class="logo-image-wrapper flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg bg-[#F7F3EB] p-1">
                    <img src="/kemnaker-ri-logo-only.webp" alt="Logo Kemnaker RI" class="h-full w-full object-contain" />
                </div>
                <div
                    class="logo-text-wrapper flex flex-col leading-none {isSidebarOpen || mobileOpen
                        ? 'opacity-100'
                        : 'hidden opacity-0'}"
                >
                    <span class="logo-title whitespace-nowrap font-sans text-[15px] font-semibold text-[#F7F3EB]"
                        >SIPERDIN</span
                    >
                    <span
                        class="logo-subtitle mt-1 whitespace-nowrap font-sans text-[11px] font-normal text-[#F7F3EB]/65"
                        >Setjen Kemnaker RI</span
                    >
                </div>
            </div>
        </div>

        <button
            class="absolute right-4 top-4 flex h-8 w-8 items-center justify-center text-[#F7F3EB]/70 hover:text-[#F7F3EB] focus:outline-none md:hidden"
            on:click={() => dispatch('close')}
            title="Tutup sidebar"
            aria-label="Tutup sidebar"
        >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.6" d="M6 18L18 6M6 6l12 12" />
            </svg>
        </button>
    </div>

    <div class="custom-scrollbar flex flex-1 flex-col overflow-y-auto overflow-x-hidden">
        <nav class="sidebar-nav-root flex flex-1 flex-col space-y-1 px-3 py-4" aria-label="Navigasi utama">
            {#if hasAccess(dashboardItem.role)}
                <div class="nav-item-wrapper w-full">
                    <div class="nav-item-container" title={!isSidebarOpen && !mobileOpen ? dashboardItem.label : ''}>
                        <a
                            class="nav-link group flex h-9 items-center whitespace-nowrap rounded-lg px-3 transition-colors {isSidebarOpen || mobileOpen
                                ? ''
                                : 'justify-center'} {isItemActive(dashboardItem, activeRoute)
                                ? 'bg-[#FF7A1A] text-[#1B2856] font-semibold'
                                : 'text-[#F7F3EB]/80 hover:bg-white/10 hover:text-[#F7F3EB]'}"
                            href={dashboardItem.href}
                            on:click={handleLinkClick}
                        >
                            <span
                                class="icon-wrapper flex-shrink-0 {isItemActive(dashboardItem, activeRoute)
                                    ? 'text-[#1B2856]'
                                    : 'text-[#F7F3EB]/60 group-hover:text-[#F7F3EB]'}"
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                    <path stroke-linecap="round" stroke-linejoin="round" d={dashboardItem.icon} />
                                </svg>
                            </span>
                            <span class="text-wrapper {isSidebarOpen || mobileOpen ? 'ml-3 opacity-100' : 'hidden opacity-0'}">
                                <span class="text-inner text-sm font-medium">{dashboardItem.label}</span>
                            </span>
                        </a>
                    </div>
                </div>
            {/if}

            {#if hasAccess(agendaPimpinanItem.role)}
                <div class="nav-item-wrapper w-full">
                    <div class="nav-item-container" title={!isSidebarOpen && !mobileOpen ? agendaPimpinanItem.label : ''}>
                        <a
                            class="nav-link group flex h-9 items-center whitespace-nowrap rounded-lg px-3 transition-colors {isSidebarOpen || mobileOpen
                                ? ''
                                : 'justify-center'} {isItemActive(agendaPimpinanItem, activeRoute)
                                ? 'bg-[#FF7A1A] text-[#1B2856] font-semibold'
                                : 'text-[#F7F3EB]/80 hover:bg-white/10 hover:text-[#F7F3EB]'}"
                            href={agendaPimpinanItem.href}
                            on:click={handleLinkClick}
                        >
                            <span
                                class="icon-wrapper flex-shrink-0 {isItemActive(agendaPimpinanItem, activeRoute)
                                    ? 'text-[#1B2856]'
                                    : 'text-[#F7F3EB]/60 group-hover:text-[#F7F3EB]'}"
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                    <path stroke-linecap="round" stroke-linejoin="round" d={agendaPimpinanItem.icon} />
                                </svg>
                            </span>
                            <span class="text-wrapper {isSidebarOpen || mobileOpen ? 'ml-3 opacity-100' : 'hidden opacity-0'}">
                                <span class="text-inner text-sm font-medium">{agendaPimpinanItem.label}</span>
                            </span>
                        </a>
                    </div>
                </div>
            {/if}

            <div class="my-2 h-px bg-white/10"></div>

            {#each nestedMenus as menu}
                {#if menu.id === 'keuangan' && hasAccess(verifikasiBiayaItem.role)}
                    <div class="nav-item-wrapper w-full">
                        <div class="nav-item-container" title={!isSidebarOpen && !mobileOpen ? verifikasiBiayaItem.label : ''}>
                            <a
                                class="nav-link group flex h-9 items-center whitespace-nowrap rounded-lg px-3 transition-colors {isSidebarOpen || mobileOpen
                                    ? ''
                                    : 'justify-center'} {isItemActive(verifikasiBiayaItem, activeRoute)
                                    ? 'bg-[#FF7A1A] text-[#1B2856] font-semibold'
                                    : 'text-[#F7F3EB]/80 hover:bg-white/10 hover:text-[#F7F3EB]'}"
                                href={verifikasiBiayaItem.href}
                                on:click={handleLinkClick}
                            >
                                <span
                                    class="icon-wrapper flex-shrink-0 {isItemActive(verifikasiBiayaItem, activeRoute)
                                        ? 'text-[#1B2856]'
                                        : 'text-[#F7F3EB]/60 group-hover:text-[#F7F3EB]'}"
                                >
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                        <path stroke-linecap="round" stroke-linejoin="round" d={verifikasiBiayaItem.icon} />
                                    </svg>
                                </span>
                                <span class="text-wrapper min-w-0 truncate {isSidebarOpen || mobileOpen ? 'ml-3 opacity-100' : 'hidden opacity-0'}">
                                    <span class="text-inner text-sm font-medium">{verifikasiBiayaItem.label}</span>
                                </span>
                            </a>
                        </div>
                    </div>
                {/if}
                {#if hasVisibleItems(menu)}
                    <div class="nav-group w-full">
                        <button
                            type="button"
                            class="group flex h-9 w-full items-center rounded-lg px-3 text-left transition-colors {isSidebarOpen || mobileOpen
                                ? ''
                                : 'justify-center'} {isMenuActive(menu, activeRoute, activeSearch)
                                ? 'bg-white/14 text-[#F7F3EB]'
                                : 'text-[#F7F3EB]/80 hover:bg-white/10 hover:text-[#F7F3EB]'}"
                            title={!isSidebarOpen && !mobileOpen ? menu.label : ''}
                            aria-expanded={expandedMenus[menu.id]}
                            aria-controls={`sidebar-submenu-${menu.id}`}
                            on:click={() => toggleMenu(menu.id)}
                        >
                            <span
                                class="flex-shrink-0 {isMenuActive(menu, activeRoute, activeSearch)
                                    ? 'text-[#FF7A1A]'
                                    : 'text-[#F7F3EB]/60 group-hover:text-[#F7F3EB]'}"
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                    <path stroke-linecap="round" stroke-linejoin="round" d={menu.icon} />
                                </svg>
                            </span>

                            {#if isSidebarOpen || mobileOpen}
                                <span class="ml-3 min-w-0 flex-1 truncate text-sm font-medium">{menu.label}</span>
                                <svg
                                    xmlns="http://www.w3.org/2000/svg"
                                    class="h-4 w-4 flex-shrink-0 text-[#F7F3EB]/55 transition-transform duration-150 {expandedMenus[menu.id]
                                        ? 'rotate-180'
                                        : ''}"
                                    fill="none"
                                    viewBox="0 0 24 24"
                                    stroke="currentColor"
                                    stroke-width="1.6"
                                >
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7" />
                                </svg>
                            {/if}
                        </button>

                        {#if expandedMenus[menu.id] && (isSidebarOpen || mobileOpen)}
                            <div
                                id={`sidebar-submenu-${menu.id}`}
                                class="relative ml-5 mt-1 space-y-0.5 border-l border-white/15 pl-3"
                            >
                                {#each menu.items as item}
                                    {#if hasAccess(item.role)}
                                        <a
                                            class="group flex h-8 items-center rounded-lg px-2.5 text-[13px] transition-colors {isItemActive(item, activeRoute, activeSearch)
                                                ? 'bg-[#FF7A1A] font-semibold text-[#1B2856]'
                                                : 'text-[#F7F3EB]/75 hover:bg-white/10 hover:text-[#F7F3EB]'}"
                                            href={item.href}
                                            on:click={handleLinkClick}
                                        >
                                            <span
                                                class="mr-2.5 flex-shrink-0 {isItemActive(item, activeRoute, activeSearch)
                                                    ? 'text-[#1B2856]'
                                                    : 'text-[#F7F3EB]/50 group-hover:text-[#F7F3EB]'}"
                                            >
                                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                                                    <path stroke-linecap="round" stroke-linejoin="round" d={item.icon} />
                                                </svg>
                                            </span>
                                            <span class="min-w-0 truncate">{item.label}</span>
                                        </a>
                                    {/if}
                                {/each}
                            </div>
                        {/if}
                    </div>
                {/if}
            {/each}

            <div class="my-2 h-px bg-white/10"></div>

            {#if hasAccess(chatbotItem.role)}
                <div class="nav-item-wrapper w-full">
                    <div class="nav-item-container" title={!isSidebarOpen && !mobileOpen ? chatbotItem.label : ''}>
                        <a
                            class="nav-link group flex h-9 items-center whitespace-nowrap rounded-lg px-3 transition-colors {isSidebarOpen || mobileOpen
                                ? ''
                                : 'justify-center'} {isItemActive(chatbotItem, activeRoute)
                                ? 'bg-[#FF7A1A] text-[#1B2856] font-semibold'
                                : 'text-[#F7F3EB]/80 hover:bg-white/10 hover:text-[#F7F3EB]'}"
                            href={chatbotItem.href}
                            on:click={handleLinkClick}
                        >
                            <span
                                class="icon-wrapper flex-shrink-0 {isItemActive(chatbotItem, activeRoute)
                                    ? 'text-[#1B2856]'
                                    : 'text-[#F7F3EB]/60 group-hover:text-[#F7F3EB]'}"
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                    <path stroke-linecap="round" stroke-linejoin="round" d={chatbotItem.icon} />
                                </svg>
                            </span>
                            <span class="text-wrapper {isSidebarOpen || mobileOpen ? 'ml-3 opacity-100' : 'hidden opacity-0'}">
                                <span class="text-inner text-sm font-medium">{chatbotItem.label}</span>
                            </span>
                        </a>
                    </div>
                </div>
            {/if}

            {#if adminItems.some((item) => hasAccess(item.role))}
                <div class="nav-item-wrapper relative flex w-full items-center justify-center pb-1.5 pt-5 {isSidebarOpen || mobileOpen ? 'px-3 justify-start' : 'px-0'}">
                    <span
                        class="whitespace-nowrap text-xs font-medium text-[#F7F3EB]/50 {isSidebarOpen || mobileOpen
                            ? 'opacity-100'
                            : 'hidden opacity-0'}"
                    >
                        Administrasi
                    </span>
                    <div class="h-px bg-white/15 {isSidebarOpen || mobileOpen ? 'hidden' : 'w-8 opacity-100'}"></div>
                </div>

                {#each adminItems as item}
                    {#if hasAccess(item.role)}
                        <div class="nav-item-wrapper w-full">
                            <div class="nav-item-container" title={!isSidebarOpen && !mobileOpen ? item.label : ''}>
                                <a
                                    class="nav-link group flex h-9 items-center whitespace-nowrap rounded-lg px-3 transition-colors {isSidebarOpen || mobileOpen
                                        ? ''
                                        : 'justify-center'} {isItemActive(item, activeRoute)
                                        ? 'bg-[#FF7A1A] text-[#1B2856] font-semibold'
                                        : 'text-[#F7F3EB]/80 hover:bg-white/10 hover:text-[#F7F3EB]'}"
                                    href={item.href}
                                    on:click={handleLinkClick}
                                >
                                    <span
                                        class="icon-wrapper flex-shrink-0 {isItemActive(item, activeRoute)
                                            ? 'text-[#1B2856]'
                                            : 'text-[#F7F3EB]/60 group-hover:text-[#F7F3EB]'}"
                                    >
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                            <path stroke-linecap="round" stroke-linejoin="round" d={item.icon} />
                                        </svg>
                                    </span>
                                    <span class="text-wrapper {isSidebarOpen || mobileOpen ? 'ml-3 opacity-100' : 'hidden opacity-0'}">
                                        <span class="text-inner text-sm font-medium">{item.label}</span>
                                    </span>
                                </a>
                            </div>
                        </div>
                    {/if}
                {/each}
            {/if}
        </nav>
    </div>

    <div class="sidebar-footer-wrapper z-50 flex-none border-t border-white/10 bg-[#131D42]/60">
        <div class="sidebar-footer-content p-3.5">
            <div class="user-session-card flex items-center px-1 py-0.5 {isSidebarOpen || mobileOpen ? 'justify-between' : 'justify-center'}">
                <div
                    class="user-identity-section flex items-center overflow-hidden {isSidebarOpen || mobileOpen
                        ? 'gap-2.5 opacity-100'
                        : 'hidden opacity-0'}"
                >
                    <div class="avatar-wrapper flex-shrink-0">
                        <div
                            class="avatar-circle flex h-8 w-8 items-center justify-center rounded-full bg-[#FF7A1A] text-[#1B2856]"
                        >
                            <span class="avatar-text select-none text-xs font-semibold uppercase">
                                {getInitials($userStore.name || $userStore.role || 'US')}
                            </span>
                        </div>
                    </div>

                    <div class="user-details-wrapper flex min-w-0 flex-col justify-center">
                        <span class="whitespace-nowrap text-[11px] font-normal leading-tight text-[#F7F3EB]/60">
                            Masuk sebagai
                        </span>
                        <span
                            class="mt-0.5 max-w-[132px] truncate text-xs font-semibold capitalize leading-tight text-[#F7F3EB]"
                            title={$userStore.email}
                        >
                            {$userStore.name || $userStore.role?.replace('_', ' ') || 'Pengguna'}
                        </span>
                    </div>
                </div>

                <div class="session-actions-section flex items-center {isSidebarOpen || mobileOpen ? 'ml-0' : 'mx-auto w-full justify-center'}">
                    <button
                        class="logout-btn group relative flex items-center justify-center rounded-lg p-2 text-[#F7F3EB]/65 transition-colors hover:bg-white/10 hover:text-[#FF7A1A] focus:outline-none focus:ring-2 focus:ring-[#FF7A1A]/40"
                        title="Keluar"
                        aria-label="Keluar"
                        on:click={logout}
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
                        </svg>
                    </button>
                </div>
            </div>
        </div>
    </div>
</aside>
