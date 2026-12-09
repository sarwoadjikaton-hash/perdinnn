<script>
	import Input from '$lib/shared/ui/input/Input.svelte';
	import Select from '$lib/shared/ui/select/Select.svelte';

	export let searchQuery = '';
	export let typeFilter = 'all';
	export let typeOptions = [];
	export let statusFilter = 'all';
	export let sortOption = 'date-desc';
	export let startDate = '';
	export let endDate = '';
	export let statusOptions = [
		{ value: 'all', label: 'Semua Status' },
		{ value: 'In Progress', label: 'Dalam Proses' },
		{ value: 'Completed', label: 'Selesai' }
	];
</script>

<div class="flex flex-col sm:flex-row sm:flex-wrap items-stretch sm:items-center gap-2.5 w-full">
	<!-- Search -->
	<div class="relative w-full sm:w-64">
			<div
				class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-[#78716c]"
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-4 w-4"
					fill="none"
					viewBox="0 0 24 24"
					stroke="currentColor"
					stroke-width="1.5"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
					/>
				</svg>
			</div>
			<Input
				type="text"
				placeholder="Cari kode atau tujuan"
				bind:value={searchQuery}
				class="pl-9 h-9 text-xs sm:text-sm bg-white border-[#e6e3dc] w-full"
			/>
		</div>

		<!-- Type, Status & Sort -->
		<div class="grid grid-cols-2 sm:flex sm:flex-wrap gap-2 w-full sm:w-auto">
			{#if typeOptions.length > 0}
				<div class="col-span-2 sm:flex-none sm:w-44">
					<Select bind:value={typeFilter} class="h-9 text-xs w-full bg-white border-[#e6e3dc] rounded-lg">
						{#each typeOptions as option}
							<option value={option.value}>{option.label}</option>
						{/each}
					</Select>
				</div>
			{/if}

			<div class="sm:flex-none sm:w-40">
				<Select bind:value={statusFilter} class="h-9 text-xs w-full bg-white border-[#e6e3dc] rounded-lg">
					{#each statusOptions as option}
						<option value={option.value}>{option.label}</option>
					{/each}
				</Select>
			</div>

			<div class="sm:flex-none sm:w-44">
				<Select bind:value={sortOption} class="h-9 text-xs w-full bg-white border-[#e6e3dc] rounded-lg">
					<option value="spj-desc">ID SPJ Terbaru</option>
					<option value="spj-asc">ID SPJ Terlama</option>
					<option value="date-desc">Tanggal Terbaru</option>
					<option value="date-asc">Tanggal Terlama</option>
					<option value="cost-desc">Biaya Tertinggi</option>
					<option value="cost-asc">Biaya Terendah</option>
				</Select>
			</div>
		</div>

	<!-- Date Filters -->
	<div class="w-full sm:w-auto">
		<div
			class="flex flex-col sm:flex-row sm:items-center gap-1.5 sm:gap-2 text-xs text-[#57534e] bg-white px-2.5 py-2 sm:py-1 sm:h-9 rounded-lg border border-[#e6e3dc]"
		>
			<div class="flex items-center justify-between sm:justify-start gap-2">
				<span class="font-medium text-[11px] text-[#78716c]">Tanggal</span>
				{#if startDate || endDate}
					<button
						type="button"
						class="sm:hidden text-[11px] text-red-600 hover:text-red-700 font-medium"
						on:click={() => {
							startDate = '';
							endDate = '';
						}}
					>
						Reset
					</button>
				{/if}
			</div>
			<div class="grid grid-cols-[1fr_auto_1fr] sm:flex items-center gap-1.5">
				<input
					type="date"
					bind:value={startDate}
					aria-label="Tanggal mulai"
					class="h-8 sm:h-7 w-full min-w-0 text-xs border border-[#e6e3dc] rounded-md px-2 focus:ring-2 focus:ring-[#14378c]/10 focus:border-[#14378c] text-[#1c1917] outline-none bg-[#f8f7f4]"
				/>
				<span class="text-[#78716c] text-center">–</span>
				<input
					type="date"
					bind:value={endDate}
					aria-label="Tanggal selesai"
					class="h-8 sm:h-7 w-full min-w-0 text-xs border border-[#e6e3dc] rounded-md px-2 focus:ring-2 focus:ring-[#14378c]/10 focus:border-[#14378c] text-[#1c1917] outline-none bg-[#f8f7f4]"
				/>
			</div>
			{#if startDate || endDate}
				<button
					type="button"
					class="hidden sm:inline-block ml-1 text-xs text-red-600 hover:text-red-700 font-medium hover:underline transition-colors"
					on:click={() => {
						startDate = '';
						endDate = '';
					}}
				>
					Atur ulang
				</button>
			{/if}
		</div>
	</div>
</div>
