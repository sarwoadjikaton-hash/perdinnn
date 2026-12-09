<script>
    import { page } from '$app/stores';
    import ErrorView from '$lib/shared/ui/error/ErrorView.svelte';
    import { userStore } from '$lib/features/auth/store';

    $: status = $page.status || 500;
    $: rawMsg = $page.error?.message || '';
    $: customMessage =
        rawMsg && !rawMsg.toLowerCase().includes('not found') && !rawMsg.toLowerCase().includes('internal error')
            ? rawMsg
            : '';
    $: homeHref = $userStore?.loggedIn ? '/dashboard' : '/login';
    $: homeLabel = $userStore?.loggedIn ? 'Kembali ke Beranda' : 'Ke Halaman Masuk';
</script>

<svelte:head>
    <title>Galat {status} | SIPERDIN</title>
</svelte:head>

<ErrorView
    {status}
    message={customMessage}
    {homeHref}
    {homeLabel}
    showRetry={status >= 500}
    fullPage={true}
/>
