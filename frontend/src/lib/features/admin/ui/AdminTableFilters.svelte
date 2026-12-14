<script>
	import Input from '$lib/shared/ui/input/Input.svelte';
	import Select from '$lib/shared/ui/select/Select.svelte';
	import TravelDatePicker from '$lib/shared/ui/date-picker/TravelDatePicker.svelte';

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
				class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-[#64748B]"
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
				class="pl-9 h-9 text-xs sm:text-sm bg-white border-[#DDE1EA] w-full"
			/>
		</div>

		<!-- Type, Status & Sort -->
		<div class="grid grid-cols-2 sm:flex sm:flex-wrap gap-2 w-full sm:w-auto">
			{#if typeOptions.length > 0}
				<div class="col-span-2 sm:flex-none sm:w-44">
					<Select bind:value={typeFilter} class="h-9 text-xs w-full bg-white border-[#DDE1EA] rounded-lg">
						{#each typeOptions as option}
							<option value={option.value}>{option.label}</option>
						{/each}
					</Select>
				</div>
			{/if}

			<div class="sm:flex-none sm:w-40">
				<Select bind:value={statusFilter} class="h-9 text-xs w-full bg-white border-[#DDE1EA] rounded-lg">
					{#each statusOptions as option}
						<option value={option.value}>{option.label}</option>
					{/each}
				</Select>
			</div>

			<div class="sm:flex-none sm:w-44">
				<Select bind:value={sortOption} class="h-9 text-xs w-full bg-white border-[#DDE1EA] rounded-lg">
					<option value="spj-desc">ID SPJ Terbaru</option>
					<option value="spj-asc">ID SPJ Terlama</option>
					<option value="date-desc">Tanggal Terbaru</option>
					<option value="date-asc">Tanggal Terlama</option>
					<option value="cost-desc">Biaya Tertinggi</option>
					<option value="cost-asc">Biaya Terendah</option>
				</Select>
			</div>
		</div>

	<!-- Date Range Filter (Traveloka-Style) -->
	<div class="w-full sm:w-auto">
		<TravelDatePicker
			mode="range"
			variant="filter"
			compact={true}
			showPresets={true}
			startLabel="Dari"
			endLabel="Sampai"
			placeholder="Rentang tanggal"
			bind:startDate
			bind:endDate
		/>
	</div>
</div>
