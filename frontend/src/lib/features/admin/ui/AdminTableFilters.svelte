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

<div class="flex flex-wrap items-center gap-3 w-full">
	<!-- Search -->
	<div class="relative w-full sm:w-64">
			<div
				class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-slate-400"
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-4 w-4"
					fill="none"
					viewBox="0 0 24 24"
					stroke="currentColor"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
					/>
				</svg>
			</div>
			<Input
				type="text"
				placeholder="Cari No. SPJ / Kode Dalkot atau Tujuan..."
				bind:value={searchQuery}
				class="pl-9 h-9 text-sm bg-white border-slate-200 w-full"
			/>
		</div>

		<!-- Type, Status & Sort -->
		<div class="flex flex-wrap gap-2 w-full sm:w-auto">
			{#if typeOptions.length > 0}
				<div class="flex-1 sm:flex-none sm:w-44">
					<Select bind:value={typeFilter} class="h-9 text-xs w-full bg-white border-slate-200 rounded-lg">
						{#each typeOptions as option}
							<option value={option.value}>{option.label}</option>
						{/each}
					</Select>
				</div>
			{/if}

			<div class="flex-1 sm:flex-none sm:w-40">
				<Select bind:value={statusFilter} class="h-9 text-xs w-full bg-white border-slate-200 rounded-lg">
					{#each statusOptions as option}
						<option value={option.value}>{option.label}</option>
					{/each}
				</Select>
			</div>

			<div class="flex-1 sm:flex-none sm:w-44">
				<Select bind:value={sortOption} class="h-9 text-xs w-full bg-white border-slate-200 rounded-lg">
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
	<div class="flex items-center gap-2 w-full sm:w-auto overflow-x-auto">
		<div
			class="flex items-center gap-2 h-9 text-xs text-slate-600 whitespace-nowrap bg-white px-3 rounded-lg border border-slate-200"
		>
			<span class="font-semibold text-[11px]  text-slate-500"
				>Tanggal:</span
			>
			<div class="flex items-center gap-1.5">
				<input
					type="date"
					bind:value={startDate}
					class="h-7 text-xs border border-slate-200 rounded-md px-2 focus:ring-2 focus:ring-blue-100 focus:border-blue-500 text-slate-700 outline-none bg-slate-50/50"
					placeholder="Dari"
				/>
				<span class="text-slate-400">–</span>
				<input
					type="date"
					bind:value={endDate}
					class="h-7 text-xs border border-slate-200 rounded-md px-2 focus:ring-2 focus:ring-blue-100 focus:border-blue-500 text-slate-700 outline-none bg-slate-50/50"
					placeholder="Sampai"
				/>
			</div>
			{#if startDate || endDate}
				<button
					type="button"
					class="ml-1 text-xs text-red-500 hover:text-red-700 font-semibold hover:underline transition-colors"
					on:click={() => {
						startDate = '';
						endDate = '';
					}}
				>
					Atur Ulang
				</button>
			{/if}
		</div>
	</div>
</div>
