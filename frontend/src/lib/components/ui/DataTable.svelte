<script lang="ts" generics="T extends Record<string, any>">
	import { ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight, ArrowUpDown, Search } from 'lucide-svelte';
	import { clsx, type ClassValue } from 'clsx';
	import { twMerge } from 'tailwind-merge';

	function cn(...inputs: ClassValue[]) {
		return twMerge(clsx(inputs));
	}

	interface Column<T> {
		key: keyof T | string;
		label: string;
		sortable?: boolean;
		render?: (item: T) => any;
	}

	interface Props {
		data: T[];
		columns: Column<T>[];
		pageSize?: number;
		searchPlaceholder?: string;
		searchKey?: keyof T;
	}

	let { data = [], columns, pageSize = 10, searchPlaceholder = 'Search...', searchKey }: Props = $props();

	let searchQuery = $state('');
	let sortKey = $state<keyof T | string | null>(null);
	let sortDirection = $state<'asc' | 'desc'>('asc');
	let currentPage = $state(1);

	let filteredData = $derived(() => {
		let result = [...data];

		if (searchQuery && searchKey) {
			result = result.filter((item) =>
				String(item[searchKey]).toLowerCase().includes(searchQuery.toLowerCase())
			);
		}

		if (sortKey) {
			result.sort((a, b) => {
				const aValue = a[sortKey as keyof T];
				const bValue = b[sortKey as keyof T];

				if (aValue < bValue) return sortDirection === 'asc' ? -1 : 1;
				if (aValue > bValue) return sortDirection === 'asc' ? 1 : -1;
				return 0;
			});
		}

		return result;
	});

	let paginatedData = $derived(() => {
		const start = (currentPage - 1) * pageSize;
		return filteredData().slice(start, start + pageSize);
	});

	let totalPages = $derived(Math.ceil(filteredData().length / pageSize));

	function handleSort(key: keyof T | string) {
		if (sortKey === key) {
			sortDirection = sortDirection === 'asc' ? 'desc' : 'asc';
		} else {
			sortKey = key;
			sortDirection = 'asc';
		}
	}
</script>

<div class="space-y-4">
	{#if searchKey}
		<div class="relative max-w-sm">
			<Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder={searchPlaceholder}
				class="w-full pl-9 pr-4 py-2 text-sm border rounded-md focus:outline-hidden focus:ring-2 focus:ring-ring"
			/>
		</div>
	{/if}

	<div class="rounded-md border border-border overflow-hidden bg-background">
		<table class="w-full text-sm">
			<thead class="bg-muted/50 border-b">
				<tr>
					{#each columns as column}
						<th class="h-12 px-4 text-left align-middle font-medium text-muted-foreground">
							{#if column.sortable}
								<button
									class="flex items-center gap-1 hover:text-foreground transition-colors"
									onclick={() => handleSort(column.key)}
								>
									{column.label}
									<ArrowUpDown class="h-3 w-3" />
								</button>
							{:else}
								{column.label}
							{/if}
						</th>
					{/each}
				</tr>
			</thead>
			<tbody class="divide-y">
				{#each paginatedData() as item}
					<tr class="hover:bg-muted/30 transition-colors">
						{#each columns as column}
							<td class="p-4 align-middle">
								{#if column.render}
									{@render column.render(item)}
								{:else}
									{item[column.key as keyof T] ?? ''}
								{/if}
							</td>
						{/each}
					</tr>
				{:else}
					<tr>
						<td colspan={columns.length} class="h-24 text-center text-muted-foreground">
							No results found.
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>

	{#if totalPages > 1}
		<div class="flex items-center justify-between px-2">
			<div class="text-sm text-muted-foreground">
				Showing {(currentPage - 1) * pageSize + 1} to {Math.min(currentPage * pageSize, filteredData().length)} of{' '}
				{filteredData().length} entries
			</div>
			<div class="flex items-center gap-2">
				<button
					class="p-2 rounded-md border hover:bg-muted disabled:opacity-50 transition-colors"
					disabled={currentPage === 1}
					onclick={() => (currentPage = 1)}
				>
					<ChevronsLeft class="h-4 w-4" />
				</button>
				<button
					class="p-2 rounded-md border hover:bg-muted disabled:opacity-50 transition-colors"
					disabled={currentPage === 1}
					onclick={() => (currentPage -= 1)}
				>
					<ChevronLeft class="h-4 w-4" />
				</button>
				<span class="text-sm font-medium mx-2">
					Page {currentPage} of {totalPages}
				</span>
				<button
					class="p-2 rounded-md border hover:bg-muted disabled:opacity-50 transition-colors"
					disabled={currentPage === totalPages}
					onclick={() => (currentPage += 1)}
				>
					<ChevronRight class="h-4 w-4" />
				</button>
				<button
					class="p-2 rounded-md border hover:bg-muted disabled:opacity-50 transition-colors"
					disabled={currentPage === totalPages}
					onclick={() => (currentPage = totalPages)}
				>
					<ChevronsRight class="h-4 w-4" />
				</button>
			</div>
		</div>
	{/if}
</div>
