<script>
    import { userStore, logout } from '$lib/features/auth/store';
    import { goto } from '$app/navigation';
    import { onMount, onDestroy } from 'svelte';
    import { browser } from '$app/environment';
    import { page, navigating } from '$app/stores';
    import ChangePasswordModal from '$lib/features/auth/ui/ChangePasswordModal.svelte';
    import EditProfileModal from '$lib/features/auth/ui/EditProfileModal.svelte';
    import NotificationBell from '$lib/shared/ui/layout/NotificationBell.svelte';
    import ErrorView from '$lib/shared/ui/error/ErrorView.svelte';
    import { getInitials } from '$lib/shared/utils/utils';

    let isProfileMenuOpen = false;
    let isEditProfileVisible = false;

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

    $: roleLabel =
        $userStore.role === 'super_admin' ? 'Super Admin' :
        $userStore.role === 'tim_keuangan' ? 'Tim Keuangan' :
        $userStore.role === 'kasubag' ? 'Kasubag' :
        $userStore.role === 'pimpinan' ? 'Pimpinan' :
        $userStore.role === 'protokol' ? 'Protokol' : 'Staf';

    $: currentSectionLabel = (() => {
        const path = $page.url?.pathname || '/dashboard';
        if (path === '/dashboard' || path === '/dashboard/') return 'Beranda';
        if (path.startsWith('/dashboard/agenda-pimpinan')) return 'Agenda Pimpinan';
        if (
            path.startsWith('/dashboard/pengajuan/new') ||
            path.startsWith('/dashboard/dalkot/pengajuan') ||
            path.startsWith('/dashboard/luar-negeri/pengajuan')
        ) return 'Pengajuan Perjalanan';
        if (path.startsWith('/dashboard/pengajuan')) return 'Dinas Luar Kota';
        if (path.startsWith('/dashboard/admin/perdin')) return 'Verifikasi & Rekap Biaya';
        if (path.startsWith('/dashboard/luar-negeri/laporan')) return 'Laporan & Berkas Luar Negeri';
        if (path.startsWith('/dashboard/luar-negeri')) return 'Dinas Luar Negeri';
        if (path.startsWith('/dashboard/laporan')) return 'Laporan & Berkas Perjadin';
        if (path.startsWith('/dashboard/keuangan/laporan')) return 'Laporan Keuangan (.xlsx)';
        if (path.startsWith('/dashboard/keuangan/sumber-dana')) return 'Sumber Dana';
        if (path.startsWith('/dashboard/gup')) return 'Keuangan GUP & LS';
        if (path.startsWith('/dashboard/dalkot/laporan')) return 'Laporan & Berkas Dalam Kota';
        if (path.startsWith('/dashboard/dalkot')) return 'Dinas Dalam Kota';
        if (path.startsWith('/dashboard/telegram')) return 'Manajemen Telegram';
        if (path.startsWith('/dashboard/chatbot')) return 'Asisten Data';
        if (path.startsWith('/dashboard/admin/pimpinan')) return 'Pimpinan & Pendamping';
        if (path.startsWith('/dashboard/admin/users')) return 'Manajemen Pengguna';
        if (path.startsWith('/dashboard/admin/settings')) return 'Penandatanganan';
        if (path.startsWith('/dashboard/admin/surat-tugas')) return 'Surat Tugas';
        return 'Beranda';
    })();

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
    <!-- Unified Top Utility Bar (Sticky app bar on mobile, clean strip on desktop) -->
    <div class="sticky top-0 z-30 -mx-4 sm:-mx-6 mb-4 md:mb-6 flex items-center justify-between gap-3 border-b border-[#e6e3dc] bg-[#f8f7f4]/95 backdrop-blur-sm px-4 sm:px-6 py-2.5 md:static md:mx-0 md:bg-transparent md:backdrop-blur-none md:px-0 md:py-0 md:pb-3.5 print:hidden">
        <!-- Mobile Brand & Section Title -->
        <div class="flex md:hidden items-center gap-2.5 min-w-0">
            <a href="/dashboard" class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[#e6e3dc] bg-white p-1">
                <img src="/kemnaker-ri-logo-only.webp" alt="Logo Kemnaker RI" class="h-full w-full object-contain" />
            </a>
            <div class="min-w-0">
                <p class="truncate text-[14px] font-semibold text-[#1c1917] leading-tight">
                    {isForbidden ? 'Akses Ditolak' : currentSectionLabel}
                </p>
                <p class="truncate text-[11px] text-[#78716c] leading-tight mt-0.5">
                    SIPERDIN
                </p>
            </div>
        </div>

        <!-- Desktop Breadcrumb -->
        <div class="hidden md:flex items-center gap-2 text-xs text-[#78716c]">
            <span class="font-medium text-[#1c1917]">SIPERDIN</span>
            <span class="text-[#d6d3cb]">/</span>
            <span class="text-[#57534e]">{isForbidden ? 'Akses Ditolak' : currentSectionLabel}</span>
        </div>

        <div class="ml-auto flex items-center gap-2">
            <!-- Interactive Profile Dropdown -->
            <div class="profile-menu-wrapper relative z-40">
                <button
                    type="button"
                    on:click|stopPropagation={() => (isProfileMenuOpen = !isProfileMenuOpen)}
                    aria-expanded={isProfileMenuOpen}
                    aria-haspopup="menu"
                    class="flex items-center gap-2 rounded-lg border border-[#e6e3dc] bg-white px-2.5 sm:px-3 py-1.5 shadow-[0_1px_2px_rgba(28,25,23,0.04)] hover:bg-[#f2f0eb]/60 hover:border-[#d6d3cb] transition-colors cursor-pointer"
                >
                    <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-[#14378c] text-[11px] font-medium text-white">
                        {getInitials($userStore.name || $userStore.role || 'US')}
                    </span>
                    <div class="hidden sm:flex items-center gap-2 leading-none">
                        <span class="text-xs font-medium text-[#1c1917] max-w-[170px] truncate">
                            {$userStore.name || roleLabel}
                        </span>
                        <span class="rounded bg-[#f2f0eb] px-1.5 py-0.5 text-[11px] text-[#57534e]">
                            {roleLabel}
                        </span>
                    </div>
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        class="h-3.5 w-3.5 text-[#78716c] transition-transform duration-150 {isProfileMenuOpen ? 'rotate-180 text-[#14378c]' : ''}"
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
                                <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[#14378c] text-xs font-semibold text-white">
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
    <slot />
{/if}

{#if isPasswordNotifVisible}
    <div
        class="fixed bottom-[calc(5.75rem+env(safe-area-inset-bottom))] md:bottom-5 right-4 md:right-5 z-50 w-[calc(100vw-2rem)] max-w-sm rounded-xl border border-[#e6e3dc] bg-white p-4 shadow-[0_8px_24px_rgba(28,25,23,0.08)]"
        role="status"
        aria-live="polite"
    >
        <div class="flex items-start gap-3">
            <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-[#f2f0eb] text-[#57534e]">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                </svg>
            </div>
            <div class="min-w-0 flex-1">
                <div class="flex items-start justify-between gap-2">
                    <h4 class="text-sm font-semibold text-[#1c1917]">Ganti kata sandi bawaan</h4>
                    <button
                        type="button"
                        on:click={dismissPasswordNotif}
                        class="rounded-md p-0.5 text-[#78716c] hover:bg-[#f2f0eb] hover:text-[#1c1917] transition-colors"
                        aria-label="Tutup pemberitahuan"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                    </button>
                </div>
                <p class="mt-1 text-xs text-[#57534e] leading-relaxed">
                    Akun ini masih memakai sandi awal. Sebaiknya diganti dulu supaya lebih aman.
                </p>
                <div class="mt-3 flex items-center gap-2">
                    <button
                        type="button"
                        on:click={openPasswordModalFromNotif}
                        class="inline-flex items-center justify-center rounded-lg bg-[#14378c] hover:bg-[#0f2b70] px-3 py-1.5 text-xs font-medium text-white transition-colors"
                    >
                        Ganti sandi
                    </button>
                    <button
                        type="button"
                        on:click={dismissPasswordNotif}
                        class="inline-flex items-center justify-center rounded-lg border border-[#e6e3dc] bg-white hover:bg-[#f2f0eb] px-3 py-1.5 text-xs font-medium text-[#57534e] transition-colors"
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
        background-color: #3b82f6; /* Tailwind blue-500 */
        z-index: 99999;
        animation: loader-progress 1.5s cubic-bezier(0.4, 0, 0.2, 1) infinite;
        transform-origin: left;
    }

    @keyframes loader-progress {
        0% { transform: scaleX(0); opacity: 1; }
        50% { transform: scaleX(0.7); opacity: 1; }
        100% { transform: scaleX(1); opacity: 0; }
    }
</style>
