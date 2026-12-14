<script>
	import '../app.css';
	import { userStore } from '$lib/features/auth/store';
	import { loadingStore } from '$lib/shared/stores/loading';
	import { page } from '$app/stores';
	import { browser } from '$app/environment';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';

	import GlobalLoader from '$lib/shared/ui/loader/GlobalLoader.svelte';
	import Toaster from '$lib/shared/ui/toast/Toaster.svelte';
	import PwaSplash from '$lib/shared/ui/pwa/PwaSplash.svelte';
	import PullToRefresh from '$lib/shared/ui/pwa/PullToRefresh.svelte';

	// Layout Components
	import Sidebar from '$lib/shared/ui/layout/Sidebar.svelte';
	import MobileBottomNav from '$lib/shared/ui/layout/MobileBottomNav.svelte';
	import SessionExpiredModal from '$lib/features/auth/ui/SessionExpiredModal.svelte';
	import { sessionExpiredReason } from '$lib/features/auth/store';
	import { registerServiceWorker, setupPWAInstallListener } from '$lib/shared/pwa/push';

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
	let desktopSidebarOpen = false;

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

	// Register PWA Service Worker & Android install prompt listener
	onMount(() => {
		registerServiceWorker();
		const cleanupInstall = setupPWAInstallListener();
		return () => cleanupInstall();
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
		$userStore.loggedIn && !isBlankPage
			? 'w-full max-w-[1480px] mx-auto px-4 sm:px-6 lg:px-8 pt-0 md:pt-5 pb-[calc(4.5rem+max(0.75rem,env(safe-area-inset-bottom)))] md:pb-4'
			: '';
</script>

<PwaSplash disabled={activeRoute.startsWith('/print')} />
<PullToRefresh disabled={activeRoute.startsWith('/print')} />

{#if showLoader && !MAINTENANCE_MODE}
	<GlobalLoader />
{/if}

<Toaster />

{#if MAINTENANCE_MODE}
	<div
		class="h-[100dvh] w-screen bg-[#F4F5F7] flex flex-col items-center justify-center p-6 text-[#111827]"
	>
		<div class="text-center space-y-6 max-w-lg mx-auto bg-white border border-[#DDE1EA] rounded-xl p-8">
			<div
				class="inline-flex items-center justify-center w-14 h-14 rounded-lg bg-[#EDF1FF] text-[#111827] border border-[#D6DFFF]"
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
				<h1 class="text-2xl font-semibold tracking-tight text-[#111827]">
					Sistem sedang dalam pemeliharaan
				</h1>
				<p class="text-sm text-[#475569] leading-relaxed">
					Pembaruan layanan sedang berlangsung. Silakan kembali beberapa saat lagi.
				</p>
			</div>

			<div class="pt-1">
				<div
					class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#EAEDF2] border border-[#DDE1EA] text-xs font-medium text-[#475569]"
				>
					<span class="inline-flex rounded-full h-2 w-2 bg-[#1F3FBF]"></span>
					Pemeliharaan terjadwal
				</div>
			</div>
		</div>
	</div>
{:else}
	<div
		class="min-h-[100dvh] w-full max-w-full overflow-x-clip flex font-sans antialiased text-[#111827] bg-[#F4F5F7]"
	>
		{#if $userStore.loggedIn && !isBlankPage}
			<Sidebar bind:isSidebarOpen={desktopSidebarOpen} />
		{/if}

		<div class={layoutShellClass}>
			<!-- Main Content Area (Native Browser Hardware-Accelerated Scroll) -->
			<main class="flex-1 w-full min-w-0 max-w-full relative">
				<div class={contentContainerClass}>
					<div class="min-w-0 max-w-full">
						<slot />
					</div>
				</div>
			</main>
		</div>

		{#if $userStore.loggedIn && !isBlankPage}
			<MobileBottomNav />
		{/if}
	</div>

	<!-- Render the Session Expired Modal if a reason exists -->
	{#if $sessionExpiredReason}
		<SessionExpiredModal reason={$sessionExpiredReason} />
	{/if}
{/if}
