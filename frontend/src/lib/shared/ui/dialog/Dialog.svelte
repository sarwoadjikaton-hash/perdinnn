<script>
  import { createEventDispatcher, onDestroy } from 'svelte';
  import { portal } from '$lib/shared/actions/portal';
  export let open = false;
  export let hideCloseButton = false;
  let className = '';
  export { className as class };

  const dispatch = createEventDispatcher();
  
  function close() {
    dispatch('close');
    open = false;
  }

  $: if (typeof document !== 'undefined') {
    if (open) {
      document.body.style.overflow = 'hidden';
      document.body.style.touchAction = 'none'; // Further prevent scrolling on touch devices
    } else {
      document.body.style.overflow = '';
      document.body.style.touchAction = '';
    }
  }

  onDestroy(() => {
    if (typeof document !== 'undefined') {
      document.body.style.overflow = '';
      document.body.style.touchAction = '';
    }
  });
</script>

{#if open}
  <div use:portal>
    <div class="fixed inset-0 z-[100] bg-[#1F3FBF]/45 backdrop-blur-[2px]" role="button" tabindex="0" on:click={close} on:keydown={(e) => e.key === 'Escape' && close()}></div>
    <div class="fixed left-[50%] top-[50%] z-[100] grid w-[calc(100%-2rem)] sm:w-full max-w-lg translate-x-[-50%] translate-y-[-50%] gap-4 border border-[#DDE1EA] bg-white p-5 md:p-6 shadow-[0_20px_50px_rgba(15,23,42,0.18)] duration-200 rounded-2xl max-h-[calc(100dvh-2rem)] md:max-h-[90dvh] overflow-y-auto overflow-x-hidden {className}">
      <slot />
      {#if !hideCloseButton}
      <button type="button" class="absolute right-4 top-4 flex h-8 w-8 items-center justify-center rounded-lg text-[#64748B] transition-colors hover:bg-[#EAEDF2] hover:text-[#111827] focus:outline-none cursor-pointer" on:click={close}>
        <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><line x1="18" x2="6" y1="6" y2="18"></line><line x1="6" x2="18" y1="6" y2="18"></line></svg>
        <span class="sr-only">Tutup</span>
      </button>
      {/if}
    </div>
  </div>
{/if}
