<script>
    import { userStore, logout } from '$lib/features/auth/store';
    import { goto, afterNavigate } from '$app/navigation';
    import { onMount, onDestroy } from 'svelte';
    import { browser } from '$app/environment';
    import { page, navigating } from '$app/stores';
    import { openMobileStack, activeMobileStackTitle } from '$lib/shared/stores/mobile-nav';
    import ChangePasswordModal from '$lib/features/auth/ui/ChangePasswordModal.svelte';
    import EditProfileModal from '$lib/features/auth/ui/EditProfileModal.svelte';
    import NotificationBell from '$lib/shared/ui/layout/NotificationBell.svelte';
    import ErrorView from '$lib/shared/ui/error/ErrorView.svelte';
    import { getInitials } from '$lib/shared/utils/utils';

    let isProfileMenuOpen = false;
    let isEditProfileVisible = false;
    let pageSlideClass = '';
    let slideParity = false;

    /** @param {string} pathname */
    function getNavTabIndex(pathname) {
        const path = (pathname || '/dashboard').replace(/\/+$/, '') || '/dashboard';
        if (path === '/dashboard') return 0;
        if (path.startsWith('/dashboard/agenda-pimpinan')) return 1;
        if (
            path.startsWith('/dashboard/pengajuan/new') ||
            path.startsWith('/dashboard/dalkot/pengajuan') ||
            path.startsWith('/dashboard/luar-negeri/pengajuan')
        ) {
            return 2;
        }
        if (
            path.startsWith('/dashboard/admin/pimpinan') ||
            path.startsWith('/dashboard/admin/surat-tugas') ||
            path.startsWith('/dashboard/admin/settings') ||
            path.startsWith('/dashboard/admin/users') ||
            path.startsWith('/dashboard/chatbot')
        ) {
            return 4;
        }
        return 3;
    }

    afterNavigate(({ from, to }) => {
        if (!browser || !from?.url || !to?.url) return;
        const fromPath = from.url.pathname.replace(/\/+$/, '') || '/';
        const toPath = to.url.pathname.replace(/\/+$/, '') || '/';
        if (fromPath === toPath) return;

        const fromIdx = getNavTabIndex(fromPath);
        const toIdx = getNavTabIndex(toPath);
        const dir = toIdx < fromIdx ? 'left' : 'right';
        slideParity = !slideParity;
        pageSlideClass = `ios-slide-from-${dir}-${slideParity ? 'a' : 'b'}`;
    });

    function handleProfileOutsideClick(e) {
        if (isProfileMenuOpen && !e.target.closest('.profile-menu-wrapper')) {
            isProfileMenuOpen = false;
        }
    }

    function openEditProfile() {
        isProfileMenuOpen = false;
        isEditProfileVisible = true;
    }

    function openChangePassword() {
        isProfileMenuOpen = false;
        isPasswordModalVisible = true;
    }

    async function handleProfileLogout() {
        isProfileMenuOpen = false;
        await logout();
        goto('/login');
    }

    $: normalizedPath = ($page.url?.pathname || '/dashboard').replace(/\/+$/, '') || '/dashboard';

    /**
     * Resolve exact hierarchical back target for mobile Stack Navigation.
     * Returns null on root bottom-nav tabs (Beranda & Agenda Pimpinan).
     * @param {string} path
     * @returns {null | { label: string; kind: 'stack'; sheet: 'operasional' | 'administrasi'; groupId: string | null } | { label: string; kind: 'route'; href: string }}
     */
    function getMobileBackTarget(path) {
        if (path === '/dashboard' || path.startsWith('/dashboard/agenda-pimpinan')) {
            return null;
        }
        // Deep detail routes -> return to their parent list route
        if (path.startsWith('/dashboard/dalkot/laporan/')) {
            return { label: 'Laporan & Berkas', kind: 'route', href: '/dashboard/dalkot/laporan' };
        }
        if (path.startsWith('/dashboard/dalkot/rekap/')) {
            return { label: 'Rekapitulasi Dalkot', kind: 'route', href: '/dashboard/dalkot/rekap' };
        }
        if (path.startsWith('/dashboard/laporan/')) {
            return { label: 'Laporan & Berkas', kind: 'route', href: '/dashboard/laporan' };
        }
        // Pengajuan forms -> return to their respective list or Beranda
        if (path === '/dashboard/dalkot/pengajuan') {
            return { label: 'Dinas Dalam Kota', kind: 'stack', sheet: 'operasional', groupId: 'dalkot' };
        }
        if (path === '/dashboard/luar-negeri/pengajuan') {
            return { label: 'Dinas Luar Negeri', kind: 'stack', sheet: 'operasional', groupId: 'luar-negeri' };
        }
        if (path.startsWith('/dashboard/pengajuan/new')) {
            return { label: 'Dinas Luar Kota', kind: 'stack', sheet: 'operasional', groupId: 'luar-kota' };
        }
        // Perdin & GUP menu pages -> return directly to their Stack Nav category
        if (path === '/dashboard/dalkot' || path === '/dashboard/dalkot/laporan' || path === '/dashboard/dalkot/rekap') {
            return { label: 'Dinas Dalam Kota', kind: 'stack', sheet: 'operasional', groupId: 'dalkot' };
        }
        if (path === '/dashboard/pengajuan' || path === '/dashboard/laporan' || path.startsWith('/dashboard/pengajuan/')) {
            return { label: 'Dinas Luar Kota', kind: 'stack', sheet: 'operasional', groupId: 'luar-kota' };
        }
        if (path === '/dashboard/luar-negeri' || path === '/dashboard/luar-negeri/laporan' || path.startsWith('/dashboard/luar-negeri/')) {
            return { label: 'Dinas Luar Negeri', kind: 'stack', sheet: 'operasional', groupId: 'luar-negeri' };
        }
        if (
            path.startsWith('/dashboard/admin/perdin') ||
            path.startsWith('/dashboard/keuangan/')
        ) {
            return { label: 'Verifikasi & Keuangan', kind: 'stack', sheet: 'operasional', groupId: 'keuangan' };
        }
        if (path.startsWith('/dashboard/gup')) {
            return { label: 'Belanja Operasional', kind: 'stack', sheet: 'operasional', groupId: 'gup' };
        }
        // Administrasi menu pages -> return to Administrasi stack
        if (
            path.startsWith('/dashboard/admin/pimpinan') ||
            path.startsWith('/dashboard/admin/surat-tugas') ||
            path.startsWith('/dashboard/admin/settings') ||
            path.startsWith('/dashboard/admin/users')
        ) {
            return { label: 'Tata Naskah & Pengaturan', kind: 'stack', sheet: 'administrasi', groupId: 'tata-naskah' };
        }
        if (path.startsWith('/dashboard/chatbot')) {
            return { label: 'Administrasi', kind: 'stack', sheet: 'administrasi', groupId: null };
        }
        return { label: 'Beranda', kind: 'route', href: '/dashboard' };
    }

    $: mobileBackTarget = getMobileBackTarget(normalizedPath);

    function handleBackNavigation() {
        if (!browser || !mobileBackTarget) return;
        if (mobileBackTarget.kind === 'stack') {
            openMobileStack(mobileBackTarget.sheet, mobileBackTarget.groupId);
            return;
        }
        goto(mobileBackTarget.href);
    }

    $: roleLabel =
        $userStore.role === 'super_admin' ? 'Super Admin' :
        $userStore.role === 'tim_keuangan' ? 'Tim Keuangan' :
        $userStore.role === 'kasubag' ? 'Kasubag' :
        $userStore.role === 'pimpinan' ? 'Pimpinan' :
        $userStore.role === 'protokol' ? 'Protokol' : 'Staf';

    $: currentSectionLabel = (() => {
        const path = ($page.url?.pathname || '/dashboard').replace(/\/+$/, '') || '/dashboard';
        if (path === '/dashboard') return 'Beranda';
        if (path.startsWith('/dashboard/agenda-pimpinan')) return 'Agenda Pimpinan';
        if (path.startsWith('/dashboard/dalkot/pengajuan')) return 'Pengajuan Dalam Kota';
        if (path.startsWith('/dashboard/luar-negeri/pengajuan')) return 'Pengajuan Luar Negeri';
        if (path.startsWith('/dashboard/pengajuan/new')) return 'Pengajuan Luar Kota';
        if (path.startsWith('/dashboard/pengajuan/import')) return 'Impor Excel Perjadin';
        if (path.startsWith('/dashboard/pengajuan')) return 'Daftar Luar Kota';
        if (path.startsWith('/dashboard/admin/perdin')) return 'Verifikasi & Rekap Biaya';
        if (path.startsWith('/dashboard/luar-negeri/laporan')) return 'Laporan & Berkas Luar Negeri';
        if (path.startsWith('/dashboard/luar-negeri')) return 'Daftar Luar Negeri';
        if (path.startsWith('/dashboard/laporan')) return 'Laporan & Berkas Luar Kota';
        if (path.startsWith('/dashboard/keuangan/laporan')) return 'Laporan Perjadin (.xlsx)';
        if (path.startsWith('/dashboard/keuangan/sumber-dana')) return 'Sumber Dana Perjadin';
        if (path.startsWith('/dashboard/gup/ls')) return 'LS Bulanan';
        if (path.startsWith('/dashboard/gup/laporan')) return 'Rekapitulasi GUP';
        if (path.startsWith('/dashboard/gup')) return 'Pengajuan GUP';
        if (path.startsWith('/dashboard/dalkot/rekap')) return 'Rekapitulasi Dalkot';
        if (path.startsWith('/dashboard/dalkot/laporan')) return 'Laporan & Berkas Dalam Kota';
        if (path.startsWith('/dashboard/dalkot')) return 'Daftar Dalkot';
        if (path.startsWith('/dashboard/telegram')) return 'Manajemen Telegram';
        if (path.startsWith('/dashboard/chatbot')) return 'Asisten Data';
        if (path.startsWith('/dashboard/admin/pimpinan')) return 'Pimpinan & Pendamping';
        if (path.startsWith('/dashboard/admin/users')) return 'Manajemen Pengguna';
        if (path.startsWith('/dashboard/admin/settings')) return 'Penandatanganan';
        if (path.startsWith('/dashboard/admin/surat-tugas')) return 'Surat Tugas';
        return 'Beranda';
    })();

    $: mobileNavbarTitle = isForbidden
        ? 'Akses Ditolak'
        : ($activeMobileStackTitle || currentSectionLabel);

    let unsubscribeUser;
    let isPasswordModalVisible = false;
    let isPasswordNotifVisible = false;

    // Show non-blocking notification popup (instead of blocking modal) when default password is still used
    $: if ($userStore.loggedIn && $userStore.requirePasswordChange && !$userStore.passwordModalDismissed && !isPasswordModalVisible && browser) {
        isPasswordNotifVisible = true;
    } else if (!$userStore.loggedIn || !$userStore.requirePasswordChange || $userStore.passwordModalDismissed) {
        isPasswordNotifVisible = false;
    }

    function openPasswordModalFromNotif() {
        isPasswordNotifVisible = false;
        isPasswordModalVisible = true;
    }

    function dismissPasswordNotif() {
        isPasswordNotifVisible = false;
        userStore.update(u => ({ ...u, passwordModalDismissed: true }));
    }

    const allRoles = ['super_admin', 'tim_keuangan', 'kasubag', 'pimpinan', 'staf', 'protokol'];
    const financeRoles = ['super_admin', 'tim_keuangan', 'kasubag'];

    const accessRules = [
        { path: '/dashboard/admin/users', roles: ['super_admin'] },
        { path: '/dashboard/admin/perdin', roles: financeRoles },
        { path: '/dashboard/admin/settings', roles: financeRoles },
        { path: '/dashboard/agenda-pimpinan', roles: allRoles },
        { path: '/dashboard/pengajuan', roles: allRoles },
        { path: '/dashboard/pengajuan/new', roles: allRoles },
        { path: '/dashboard/luar-negeri/laporan', roles: allRoles },
        { path: '/dashboard/luar-negeri', roles: allRoles },
        { path: '/dashboard/gup', roles: financeRoles },
        { path: '/dashboard/keuangan/laporan', roles: financeRoles },
        { path: '/dashboard/keuangan/sumber-dana', roles: financeRoles },
        { path: '/dashboard/chatbot', roles: allRoles },
        { path: '/dashboard/dalkot/laporan', roles: allRoles },
        { path: '/dashboard/dalkot/rekap', roles: allRoles },
        { path: '/dashboard/dalkot', roles: allRoles },
        { path: '/dashboard/billing-protokol', roles: allRoles },
        { path: '/dashboard/laporan', roles: allRoles },
        { path: '/dashboard/vip-bandara', roles: financeRoles },
        { path: '/dashboard/total-penarikan', roles: financeRoles },
        { path: '/dashboard/sewa-kendaraan', roles: financeRoles },
        { path: '/dashboard/pemeliharaan', roles: financeRoles }
    ];

    function checkAccess(pathname, role) {
        // Match the most specific rule first
        for (const rule of accessRules) {
            if (pathname.startsWith(rule.path)) {
                return rule.roles.includes(role);
            }
        }
        return true; // No rule restricting this path, or role is allowed
    }

    $: isForbidden = Boolean($userStore?.loggedIn && !checkAccess($page.url.pathname, $userStore.role));

    onMount(() => {
        if (browser && !$userStore.loggedIn) {
            goto('/login');
            return;
        }

        unsubscribeUser = userStore.subscribe(user => {
            if (browser && !user.loggedIn) {
                goto('/login');
            }
        });
    });

    onDestroy(() => {
        if (unsubscribeUser) unsubscribeUser();
    });
</script>

<svelte:window on:click={handleProfileOutsideClick} />

{#if $userStore.loggedIn && !isForbidden}
    <!-- Unified Top Utility Bar (Identical across Dashboard & every sub-menu, persistent above mobile stack nav) -->
    <div class="sticky top-0 z-[45] h-[calc(57px+env(safe-area-inset-top))] pt-[env(safe-area-inset-top)] -mx-4 sm:-mx-6 mb-4 md:mb-6 flex items-center justify-between gap-3 border-b border-[#1F3FBF]/[0.08] bg-[#F4F5F7]/72 backdrop-blur-xl px-4 sm:px-6 md:static md:z-auto md:h-auto md:pt-0 md:mx-0 md:border-[#DDE1EA] md:bg-transparent md:backdrop-blur-none md:px-0 md:py-0 md:pb-3.5 print:hidden">
        <!-- Mobile Brand & Section Title (Identical to Dashboard on every route) -->
        <div class="flex md:hidden items-center gap-2.5 min-w-0">
            <a href="/dashboard" class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[#DDE1EA] bg-white p-1">
                <img src="/kemnaker-ri-logo-only.webp" alt="Logo Kemnaker RI" class="h-full w-full object-contain" />
            </a>
            <div class="min-w-0">
                <p class="truncate text-[14px] font-semibold text-[#111827] leading-tight">
                    {mobileNavbarTitle}
                </p>
                <p class="truncate text-[11px] text-[#64748B] leading-tight mt-0.5">
                    SIPERDIN
                </p>
            </div>
        </div>

        <!-- Desktop Breadcrumb -->
        <div class="hidden md:flex items-center gap-2 text-xs text-[#64748B]">
            <span class="font-medium text-[#111827]">SIPERDIN</span>
            <span class="text-[#CBD2E0]">/</span>
            <span class="text-[#475569]">{isForbidden ? 'Akses Ditolak' : currentSectionLabel}</span>
        </div>

        <div class="ml-auto flex items-center gap-2">
            <!-- Interactive Profile Dropdown -->
            <div class="profile-menu-wrapper relative z-40">
                <button
                    type="button"
                    on:click|stopPropagation={() => (isProfileMenuOpen = !isProfileMenuOpen)}
                    aria-expanded={isProfileMenuOpen}
                    aria-haspopup="menu"
                    class="flex items-center gap-2 rounded-lg border border-[#DDE1EA] bg-white px-2.5 sm:px-3 py-1.5 shadow-[0_1px_2px_rgba(28,25,23,0.04)] hover:bg-[#EAEDF2]/60 hover:border-[#CBD2E0] transition-colors cursor-pointer"
                >
                    <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-[#1F3FBF] text-[11px] font-medium text-white">
                        {getInitials($userStore.name || $userStore.role || 'US')}
                    </span>
                    <div class="hidden sm:flex items-center gap-2 leading-none">
                        <span class="text-xs font-medium text-[#111827] max-w-[170px] truncate">
                            {$userStore.name || roleLabel}
                        </span>
                        <span class="rounded bg-[#EAEDF2] px-1.5 py-0.5 text-[11px] text-[#475569]">
                            {roleLabel}
                        </span>
                    </div>
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        class="h-3.5 w-3.5 text-[#64748B] transition-transform duration-150 {isProfileMenuOpen ? 'rotate-180 text-[#111827]' : ''}"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                        stroke-width="1.5"
                    >
                        <path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7" />
                    </svg>
                </button>

                {#if isProfileMenuOpen}
                    <div
                        class="absolute right-0 top-full mt-2 z-50 w-64 rounded-xl border border-slate-200 bg-white shadow-[0_8px_24px_rgba(0,0,0,0.08)] overflow-hidden"
                        role="menu"
                    >
                        <!-- User Identity Header -->
                        <div class="px-4 py-3 bg-slate-50/80 border-b border-slate-100">
                            <div class="flex items-center gap-3">
                                <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[#1F3FBF] text-xs font-semibold text-white">
                                    {getInitials($userStore.name || $userStore.role || 'US')}
                                </span>
                                <div class="min-w-0 flex-1">
                                    <p class="text-xs font-semibold text-slate-900 truncate">
                                        {$userStore.name || roleLabel}
                                    </p>
                                    <p class="text-[11px] text-slate-500 truncate mt-0.5">
                                        {$userStore.email || '-'}
                                    </p>
                                    <div class="mt-1 flex items-center gap-1.5">
                                        <span class="rounded bg-slate-200/70 px-1.5 py-0.5 text-[11px] font-medium text-slate-700">
                                            {roleLabel}
                                        </span>
                                        {#if $userStore.nip}
                                            <span class="text-[11px] text-slate-400 truncate tabular-nums">NIP {$userStore.nip}</span>
                                        {/if}
                                    </div>
                                </div>
                            </div>
                        </div>

                        <!-- Account Actions -->
                        <div class="p-1.5 space-y-0.5">
                            <button
                                type="button"
                                role="menuitem"
                                on:click={openEditProfile}
                                class="w-full flex items-center gap-2.5 rounded-lg px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-100/80 hover:text-slate-900 transition-colors cursor-pointer"
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-slate-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
                                </svg>
                                <span>Ubah Profil</span>
                            </button>

                            <button
                                type="button"
                                role="menuitem"
                                on:click={openChangePassword}
                                class="w-full flex items-center gap-2.5 rounded-lg px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-100/80 hover:text-slate-900 transition-colors cursor-pointer"
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-slate-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                                </svg>
                                <span>Ubah Kata Sandi</span>
                            </button>
                        </div>

                        <!-- Logout -->
                        <div class="p-1.5 border-t border-slate-100">
                            <button
                                type="button"
                                role="menuitem"
                                on:click={handleProfileLogout}
                                class="w-full flex items-center gap-2.5 rounded-lg px-3 py-2 text-xs font-medium text-red-600 hover:bg-red-50 transition-colors cursor-pointer"
                            >
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6">
                                    <path stroke-linecap="round" stroke-linejoin="round" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
                                </svg>
                                <span>Keluar</span>
                            </button>
                        </div>
                    </div>
                {/if}
            </div>

            <NotificationBell />
        </div>
    </div>
{/if}

{#if isForbidden}
    <ErrorView status={403} fullPage={true} />
{:else}
    {#if $userStore.loggedIn && mobileBackTarget}
        <!-- Hierarchical iOS Back Action right below Navbar (hidden on Beranda & Agenda Pimpinan) -->
        <div class="mb-3 md:hidden print:hidden">
            <button
                type="button"
                on:click={handleBackNavigation}
                class="inline-flex items-center gap-1 py-1 pr-2 text-[14px] font-medium text-[#1F3FBF] hover:text-[#111827] active:opacity-70 transition-colors cursor-pointer"
            >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" />
                </svg>
                <span>{mobileBackTarget.label}</span>
            </button>
        </div>
    {/if}
    <div
        class={pageSlideClass}
        on:animationend={(e) => {
            if (e.target === e.currentTarget) pageSlideClass = '';
        }}
    >
        <slot />
    </div>
{/if}

{#if isPasswordNotifVisible}
    <div
        class="fixed bottom-[calc(5.75rem+env(safe-area-inset-bottom))] md:bottom-5 right-4 md:right-5 z-50 w-[calc(100vw-2rem)] max-w-sm rounded-xl border border-[#DDE1EA] bg-white p-4 shadow-[0_8px_24px_rgba(28,25,23,0.08)]"
        role="status"
        aria-live="polite"
    >
        <div class="flex items-start gap-3">
            <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-[#EAEDF2] text-[#475569]">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                </svg>
            </div>
            <div class="min-w-0 flex-1">
                <div class="flex items-start justify-between gap-2">
                    <h4 class="text-sm font-semibold text-[#111827]">Ganti kata sandi bawaan</h4>
                    <button
                        type="button"
                        on:click={dismissPasswordNotif}
                        class="rounded-md p-0.5 text-[#64748B] hover:bg-[#EAEDF2] hover:text-[#111827] transition-colors"
                        aria-label="Tutup pemberitahuan"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                    </button>
                </div>
                <p class="mt-1 text-xs text-[#475569] leading-relaxed">
                    Akun ini masih memakai sandi awal. Sebaiknya diganti dulu supaya lebih aman.
                </p>
                <div class="mt-3 flex items-center gap-2">
                    <button
                        type="button"
                        on:click={openPasswordModalFromNotif}
                        class="inline-flex items-center justify-center rounded-lg bg-[#1F3FBF] hover:bg-[#173199] px-3 py-1.5 text-xs font-medium text-white transition-colors"
                    >
                        Ganti sandi
                    </button>
                    <button
                        type="button"
                        on:click={dismissPasswordNotif}
                        class="inline-flex items-center justify-center rounded-lg border border-[#DDE1EA] bg-white hover:bg-[#EAEDF2] px-3 py-1.5 text-xs font-medium text-[#475569] transition-colors"
                    >
                        Nanti dulu
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}

<EditProfileModal bind:isOpen={isEditProfileVisible} />

<ChangePasswordModal 
    bind:isOpen={isPasswordModalVisible} 
    on:close={() => {
        userStore.update(u => ({ ...u, passwordModalDismissed: true }));
        isPasswordModalVisible = false;
    }}
    on:success={() => {
        userStore.update(u => ({ ...u, requirePasswordChange: false, passwordModalDismissed: true }));
        isPasswordModalVisible = false;
        isPasswordNotifVisible = false;
    }} 
/>

{#if $navigating}
    <div class="global-progress-bar"></div>
{/if}

<style>
    .global-progress-bar {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        height: 3px;
        background-color: #FFC83D;
        z-index: 99999;
        animation: loader-progress 1.5s cubic-bezier(0.4, 0, 0.2, 1) infinite;
        transform-origin: left;
    }

    @keyframes loader-progress {
        0% { transform: scaleX(0); opacity: 1; }
        50% { transform: scaleX(0.7); opacity: 1; }
        100% { transform: scaleX(1); opacity: 0; }
    }

    .ios-slide-from-right-a {
        animation: iosSlideRightA 240ms cubic-bezier(0.32, 0.72, 0, 1);
    }

    .ios-slide-from-right-b {
        animation: iosSlideRightB 240ms cubic-bezier(0.32, 0.72, 0, 1);
    }

    .ios-slide-from-left-a {
        animation: iosSlideLeftA 240ms cubic-bezier(0.32, 0.72, 0, 1);
    }

    .ios-slide-from-left-b {
        animation: iosSlideLeftB 240ms cubic-bezier(0.32, 0.72, 0, 1);
    }

    @keyframes iosSlideRightA {
        from { opacity: 0.72; transform: translate3d(20px, 0, 0); }
        to { opacity: 1; transform: translate3d(0, 0, 0); }
    }

    @keyframes iosSlideRightB {
        from { opacity: 0.72; transform: translate3d(20px, 0, 0); }
        to { opacity: 1; transform: translate3d(0, 0, 0); }
    }

    @keyframes iosSlideLeftA {
        from { opacity: 0.72; transform: translate3d(-20px, 0, 0); }
        to { opacity: 1; transform: translate3d(0, 0, 0); }
    }

    @keyframes iosSlideLeftB {
        from { opacity: 0.72; transform: translate3d(-20px, 0, 0); }
        to { opacity: 1; transform: translate3d(0, 0, 0); }
    }

    @media (prefers-reduced-motion: reduce) {
        .ios-slide-from-right-a,
        .ios-slide-from-right-b,
        .ios-slide-from-left-a,
        .ios-slide-from-left-b {
            animation: none;
        }
    }
</style>
