<script>
    export let password = '';

    $: hasMinLength = password.length >= 8;
    $: hasNumber = /[0-9]/.test(password);
    $: hasSpecial = /[^A-Za-z0-9]/.test(password);
    $: hasUppercase = /[A-Z]/.test(password);

    $: rules = [
        { label: 'Minimal 8 karakter', met: hasMinLength },
        { label: 'Mengandung angka', met: hasNumber },
        { label: 'Mengandung karakter khusus', met: hasSpecial },
        { label: 'Mengandung huruf besar', met: hasUppercase }
    ];

    $: score = rules.filter((r) => r.met).length;

    $: strength = !password
        ? { level: 0, label: '', barClass: 'bg-[#E4DCCE]', textClass: 'text-[#6E7894]' }
        : score <= 1
          ? { level: 1, label: 'Lemah', barClass: 'bg-red-500', textClass: 'text-red-600' }
          : score === 2
            ? { level: 2, label: 'Cukup', barClass: 'bg-[#FF7A1A]', textClass: 'text-[#C85300]' }
            : score === 3
              ? { level: 3, label: 'Baik', barClass: 'bg-emerald-500', textClass: 'text-emerald-700' }
              : { level: 4, label: 'Kuat', barClass: 'bg-emerald-600', textClass: 'text-emerald-700' };
</script>

<div class="space-y-3 pt-1">
    <!-- 4-Segment Strength Bar + Label -->
    <div class="flex items-center gap-2.5">
        <div class="grid flex-1 grid-cols-4 gap-1.5">
            {#each [1, 2, 3, 4] as segment}
                <div
                    class="h-1.5 rounded-full transition-colors duration-200 {strength.level >= segment
                        ? strength.barClass
                        : 'bg-[#E4DCCE]'}"
                ></div>
            {/each}
        </div>
        {#if strength.label}
            <span class="min-w-[3.25rem] text-right text-[12px] font-semibold {strength.textClass}">
                {strength.label}
            </span>
        {/if}
    </div>

    <!-- Real-Time 4-Rule Checklist -->
    <ul class="space-y-2">
        {#each rules as rule}
            <li class="flex items-center gap-2.5 text-[12.5px] leading-snug transition-colors duration-150 {rule.met ? 'text-[#1B2856]' : 'text-[#6E7894]'}">
                {#if rule.met}
                    <span class="flex h-[18px] w-[18px] shrink-0 items-center justify-center rounded-full bg-emerald-600 text-white">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" viewBox="0 0 20 20" fill="currentColor">
                            <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                        </svg>
                    </span>
                {:else}
                    <span class="flex h-[18px] w-[18px] shrink-0 items-center justify-center rounded-full border-[1.5px] border-[#D5CBB8] bg-white"></span>
                {/if}
                <span class={rule.met ? 'font-medium' : 'font-normal'}>{rule.label}</span>
            </li>
        {/each}
    </ul>
</div>
