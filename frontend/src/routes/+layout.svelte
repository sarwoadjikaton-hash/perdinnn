<script>
	import '../app.css';
	import { userStore } from '$lib/features/auth/store';
	import { loadingStore } from '$lib/shared/stores/loading';
	import { page } from '$app/stores';
	import { browser } from '$app/environment';
	import { fly, fade } from 'svelte/transition';
	import { onMount } from 'svelte';
	import { goto, beforeNavigate, afterNavigate } from '$app/navigation';

	import GlobalLoader from '$lib/shared/ui/loader/GlobalLoader.svelte';
	import Toaster from '$lib/shared/ui/toast/Toaster.svelte';

	// Layout Components
	import Sidebar from '$lib/shared/ui/layout/Sidebar.svelte';
	import MobileHeader from '$lib/shared/ui/layout/MobileHeader.svelte';
	import SessionExpiredModal from '$lib/features/auth/ui/SessionExpiredModal.svelte';
	import { sessionExpiredReason } from '$lib/features/auth/store';

	$: activeRoute = $page.url?.pathname || '';
	$: isBlankPage = activeRoute.startsWith('/login') || activeRoute.startsWith('/print') || Boolean($page.error);

	// Set ke true untuk mengaktifkan mode maintenance
	export let MAINTENANCE_MODE = false;

	// Auth Redirect
	$: if (!MAINTENANCE_MODE && !$userStore.loggedIn && !isBlankPage) {
		if (browser && !$sessionExpiredReason) {
			goto('/login');
		}
	}

	let navLoading = false;
	let navTimer;
	let storeLoading = false;
	let storeTimer;
	let mobileSidebarOpen = false;
	let desktopSidebarOpen = false;

	function toggleMobileSidebar() {
		mobileSidebarOpen = !mobileSidebarOpen;
	}

	function closeMobileSidebar() {
		mobileSidebarOpen = false;
	}

	// Navigation handling - We removed navLoading completely to prevent phantom loaders.
	// SvelteKit's client-side routing is fast enough that a full-screen blocker is jarring.
	// Instead, we just close the sidebar on navigation.
	beforeNavigate(({ to, from }) => {
		if (to?.url.pathname !== from?.url.pathname) {
			mobileSidebarOpen = false;
		}
	});

	// Handle loadingStore securely without reactivity loops
	function handleStoreLoading(isLoadingState) {
		if (isLoadingState) {
			clearTimeout(storeTimer);
			storeTimer = setTimeout(() => {
				storeLoading = true;
			}, 300);
		} else {
			clearTimeout(storeTimer);
			storeLoading = false;
		}
	}
	$: handleStoreLoading($loadingStore);

	// Handle initial hydration loading
	onMount(() => {
		// Initialization logic if any
	});

	$: showLoader = storeLoading;
	$: layoutShellClass =
		'flex flex-col flex-1 relative min-w-0 w-full transition-[margin,width] duration-200 ease-out ' +
		($userStore.loggedIn && !isBlankPage
			? desktopSidebarOpen
				? 'md:ml-[264px] md:w-[calc(100%-264px)]'
				: 'md:ml-[76px] md:w-[calc(100%-76px)]'
			: '');
	$: contentContainerClass =
		($userStore.loggedIn && !isBlankPage
			? 'w-full max-w-[1480px] mx-auto px-4 sm:px-6 lg:px-8 pt-5 pb-8 '
			: '') + 'min-h-full';
</script>

{#if showLoader && !MAINTENANCE_MODE}
	<GlobalLoader />
{/if}

<Toaster />

{#if MAINTENANCE_MODE}
	<div
		class="h-[100dvh] w-screen bg-[#f8f7f4] flex flex-col items-center justify-center p-6 text-[#1c1917]"
	>
		<div class="text-center space-y-6 max-w-lg mx-auto bg-white border border-[#e6e3dc] rounded-xl p-8">
			<div
				class="inline-flex items-center justify-center w-14 h-14 rounded-lg bg-[#eef2fa] text-[#14378c] border border-[#dce4f5]"
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-7 w-7 animate-[spin_8s_linear_infinite]"
					fill="none"
					viewBox="0 0 24 24"
					stroke="currentColor"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="1.5"
						d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"
					/>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="1.5"
						d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
					/>
				</svg>
			</div>

			<div class="space-y-2">
				<h1 class="text-2xl font-semibold tracking-tight text-[#1c1917]">
					Sistem sedang dalam pemeliharaan
				</h1>
				<p class="text-sm text-[#57534e] leading-relaxed">
					Pembaruan layanan sedang berlangsung. Silakan kembali beberapa saat lagi.
				</p>
			</div>

			<div class="pt-1">
				<div
					class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#f2f0eb] border border-[#e6e3dc] text-xs font-medium text-[#57534e]"
				>
					<span class="inline-flex rounded-full h-2 w-2 bg-[#14378c]"></span>
					Pemeliharaan terjadwal
				</div>
			</div>
		</div>
	</div>
{:else}
	<div
		class="min-h-screen w-full flex font-sans antialiased text-[#1c1917] bg-[#f8f7f4]"
	>
		{#if $userStore.loggedIn && !isBlankPage}
			{#if mobileSidebarOpen}
				<div
					class="fixed inset-0 z-40 bg-slate-900/80 md:hidden"
					on:click={closeMobileSidebar}
					role="button"
					tabindex="0"
					on:keydown={(e) => e.key === 'Escape' && closeMobileSidebar()}
				></div>
			{/if}
			<Sidebar mobileOpen={mobileSidebarOpen} bind:isSidebarOpen={desktopSidebarOpen} on:close={closeMobileSidebar} />
		{/if}

		<div class={layoutShellClass}>
			{#if $userStore.loggedIn && !isBlankPage}
				<MobileHeader on:toggleSidebar={toggleMobileSidebar} />
			{/if}

			<!-- Main Content Area (Native Browser Hardware-Accelerated Scroll) -->
			<main class="flex-1 w-full relative">
				<div class={contentContainerClass}>
					<div class="min-h-full">
						<slot />
					</div>
				</div>
			</main>
		</div>
	</div>

	<!-- Render the Session Expired Modal if a reason exists -->
	{#if $sessionExpiredReason}
		<SessionExpiredModal reason={$sessionExpiredReason} />
	{/if}
{/if}
