<script lang="ts">
	import { clsx, type ClassValue } from 'clsx';
	import { twMerge } from 'tailwind-merge';
    import type { ComponentType } from 'svelte';

	function cn(...inputs: ClassValue[]) {
		return twMerge(clsx(inputs));
	}

	interface Props {
		title: string;
		value: string | number;
		icon?: ComponentType;
		trend?: {
			value: number;
			isPositive: boolean;
		};
		class?: string;
	}

	let { title, value, icon: Icon, trend, class: className }: Props = $props();
</script>

<div class={cn('rounded-xl border border-border bg-card p-6 text-card-foreground shadow-sm', className)}>
	<div class="flex flex-row items-center justify-between space-y-0 pb-2">
		<h3 class="text-sm font-medium tracking-tight text-muted-foreground">{title}</h3>
		{#if Icon}
			<Icon class="h-4 w-4 text-muted-foreground" />
		{/if}
	</div>
	<div>
		<div class="text-2xl font-bold">{value}</div>
		{#if trend}
			<p class={cn('text-xs mt-1', trend.isPositive ? 'text-green-600' : 'text-red-600')}>
				{trend.isPositive ? '+' : '-'}{Math.abs(trend.value)}% from last month
			</p>
		{/if}
	</div>
</div>
