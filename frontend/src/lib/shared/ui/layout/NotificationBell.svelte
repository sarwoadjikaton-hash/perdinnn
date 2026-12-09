<script>
    import { onMount, onDestroy } from 'svelte';
    import { goto } from '$app/navigation';
    import { api } from '$lib/shared/api';
    import { userStore } from '$lib/features/auth/store';

    let open = false;
    let notifications = [];
    let unreadCount = 0;
    let loading = false;
    let pollTimer;
    let dismissedPopupIds = new Set();

    $: activeReminderPopup = notifications.find(
        (n) => !n.isRead && n.type === 'report_reminder' && !dismissedPopupIds.has(n.id)
    ) || null;

    async function fetchNotifications() {
        if (!$userStore?.loggedIn) return;
        try {
            const res = await api.getNotifications();
            notifications = res?.notifications || [];
            unreadCount = res?.unreadCount || 0;
        } catch {
            // Ignore transient polling errors
        }
    }

    async function handleNotificationClick(notif) {
        if (!notif.isRead) {
            try {
                await api.markNotificationRead(notif.id);
                notif.isRead = true;
                notifications = notifications;
                unreadCount = Math.max(0, unreadCount - 1);
            } catch {
                // Ignore
            }
        }
        open = false;
        if (notif.link) {
            goto(notif.link);
        }
    }

    function dismissPopup(notif) {
        if (!notif) return;
        dismissedPopupIds.add(notif.id);
        dismissedPopupIds = dismissedPopupIds;
    }

    async function handleMarkAllRead() {
        loading = true;
        try {
            await api.markAllNotificationsRead();
            notifications = notifications.map(n => ({ ...n, isRead: true }));
            unreadCount = 0;
        } finally {
            loading = false;
        }
    }

    function handleOutsideClick(e) {
        if (open && !e.target.closest('.notification-bell-wrapper')) {
            open = false;
        }
    }

    function formatTime(iso) {
        if (!iso) return '';
        const d = new Date(iso);
        return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
    }

    onMount(() => {
        fetchNotifications();
        pollTimer = setInterval(fetchNotifications, 30000);
    });

    onDestroy(() => {
        if (pollTimer) clearInterval(pollTimer);
    });
</script>

<svelte:window on:click={handleOutsideClick} />

<div class="notification-bell-wrapper relative z-40 inline-flex items-center print:hidden">
    <button
        type="button"
        on:click|stopPropagation={() => {
            open = !open;
            if (open) fetchNotifications();
        }}
        class="relative flex h-9 w-9 items-center justify-center rounded-lg border border-[#e6e3dc] bg-white text-[#57534e] shadow-[0_1px_2px_rgba(28,25,23,0.04)] hover:bg-[#f2f0eb]/60 hover:text-[#14378c] hover:border-[#d6d3cb] transition-colors cursor-pointer"
        title="Notifikasi & Peringatan"
        aria-label="Notifikasi"
    >
        <svg xmlns="http://www.w3.org/2000/svg" class="h-[18px] w-[18px]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
            <path stroke-linecap="round" stroke-linejoin="round" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
        </svg>
        {#if unreadCount > 0}
            <span class="absolute -top-1 -right-1 flex h-[18px] min-w-[18px] items-center justify-center rounded-full bg-red-600 px-1 text-[10px] font-bold text-white shadow">
                {unreadCount > 99 ? '99+' : unreadCount}
            </span>
        {/if}
    </button>

    {#if open}
        <div class="absolute right-0 top-full mt-2 z-50 w-[min(22rem,calc(100vw-2rem))] sm:w-96 rounded-xl border border-[#e6e3dc] bg-white shadow-[0_8px_24px_rgba(28,25,23,0.08)] overflow-hidden">
            <div class="flex items-center justify-between border-b border-slate-100 px-4 py-3 bg-slate-50">
                <div class="text-xs font-bold  text-slate-700">
                    Notifikasi ({unreadCount} baru)
                </div>
                {#if unreadCount > 0}
                    <button
                        type="button"
                        disabled={loading}
                        on:click={handleMarkAllRead}
                        class="text-xs font-semibold text-blue-600 hover:text-blue-800 disabled:opacity-50 cursor-pointer"
                    >
                        Tandai semua dibaca
                    </button>
                {/if}
            </div>

            <div class="max-h-96 overflow-y-auto divide-y divide-slate-100">
                {#if notifications.length === 0}
                    <div class="p-6 text-center text-xs text-slate-400">
                        Belum ada notifikasi penugasan atau peringatan.
                    </div>
                {:else}
                    {#each notifications as notif (notif.id)}
                        {@const isReminder = notif.type === 'report_reminder'}
                        <button
                            type="button"
                            on:click={() => handleNotificationClick(notif)}
                            class="w-full text-left px-4 py-3.5 hover:bg-slate-50 transition-colors flex items-start gap-3 cursor-pointer {notif.isRead
                                ? 'bg-white'
                                : isReminder
                                ? 'bg-amber-50/70'
                                : 'bg-blue-50/40'}"
                        >
                            {#if isReminder}
                                <span class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg {notif.isRead ? 'bg-slate-100 text-slate-400' : 'bg-amber-100 text-amber-700'}">
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                                    </svg>
                                </span>
                            {:else}
                                <span class="mt-1.5 h-2 w-2 shrink-0 rounded-full {notif.isRead ? 'bg-slate-200' : 'bg-blue-600'}"></span>
                            {/if}
                            <div class="min-w-0 flex-1">
                                <div class="flex items-center justify-between gap-2">
                                    <div class="flex items-center gap-1.5 min-w-0">
                                        {#if isReminder && !notif.isRead}
                                            <span class="shrink-0 rounded bg-red-600 px-1.5 py-0.5 text-[9px] font-bold  text-white">Peringatan</span>
                                        {/if}
                                        <span class="text-xs font-bold text-slate-900 truncate">{notif.title}</span>
                                    </div>
                                    <span class="text-[10px] text-slate-400 shrink-0">{formatTime(notif.createdAt)}</span>
                                </div>
                                <p class="mt-1 text-xs text-slate-600 leading-relaxed">{notif.message}</p>
                                {#if notif.actorName}
                                    <p class="mt-1 text-[10px] font-semibold text-slate-400">Diingatkan oleh: {notif.actorName}</p>
                                {/if}
                            </div>
                        </button>
                    {/each}
                {/if}
            </div>
        </div>
    {/if}
</div>

<!-- Floating Non-Blocking Alert Popup for Unread Admin Report Reminders -->
{#if activeReminderPopup}
    <div
        class="fixed top-16 right-4 z-50 w-[calc(100vw-2rem)] max-w-sm rounded-2xl border border-amber-300 bg-white p-4 shadow-xl shadow-slate-900/10 print:hidden"
        role="alert"
        aria-live="assertive"
    >
        <div class="flex items-start gap-3">
            <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-amber-100 text-amber-700 border border-amber-200">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                </svg>
            </div>
            <div class="min-w-0 flex-1">
                <div class="flex items-start justify-between gap-2">
                    <div>
                        <span class="inline-block rounded bg-red-600 px-1.5 py-0.5 text-[9px] font-bold  text-white mb-1">
                            Peringatan Admin
                        </span>
                        <h4 class="text-xs font-bold text-slate-900 leading-snug">{activeReminderPopup.title}</h4>
                    </div>
                    <button
                        type="button"
                        on:click={() => dismissPopup(activeReminderPopup)}
                        class="rounded-md p-0.5 text-slate-400 hover:bg-slate-100 hover:text-slate-600 transition-colors cursor-pointer"
                        aria-label="Tutup peringatan"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                    </button>
                </div>
                <p class="mt-1 text-xs text-slate-600 leading-relaxed">
                    {activeReminderPopup.message}
                </p>
                {#if activeReminderPopup.actorName}
                    <p class="mt-1 text-[10px] font-semibold text-slate-400">
                        Oleh: {activeReminderPopup.actorName} • {formatTime(activeReminderPopup.createdAt)}
                    </p>
                {/if}
                <div class="mt-3 flex items-center gap-2">
                    <button
                        type="button"
                        on:click={() => handleNotificationClick(activeReminderPopup)}
                        class="inline-flex items-center justify-center rounded-xl bg-amber-600 hover:bg-amber-700 px-3 py-1.5 text-xs font-semibold text-white transition-colors cursor-pointer"
                    >
                        Selesaikan Laporan
                    </button>
                    <button
                        type="button"
                        on:click={() => dismissPopup(activeReminderPopup)}
                        class="inline-flex items-center justify-center rounded-xl border border-slate-200 bg-white hover:bg-slate-50 px-3 py-1.5 text-xs font-semibold text-slate-600 transition-colors cursor-pointer"
                    >
                        Nanti
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}
