<script lang="ts">
	import { clsx, type ClassValue } from 'clsx';
	import { twMerge } from 'tailwind-merge';

	function cn(...inputs: ClassValue[]) {
		return twMerge(clsx(inputs));
	}

	interface Props {
		variant?: 'default' | 'secondary' | 'outline' | 'destructive' | 'success' | 'warning' | 'info';
		class?: string;
		children?: import('svelte').Snippet;
	}

	let { variant = 'default', class: className, children }: Props = $props();

	const variants = {
		default: 'bg-primary text-primary-foreground',
		secondary: 'bg-secondary text-secondary-foreground',
		outline: 'text-foreground border border-input bg-background',
		destructive: 'bg-destructive text-destructive-foreground',
		success: 'bg-green-500 text-white',
		warning: 'bg-yellow-500 text-white',
		info: 'bg-blue-500 text-white'
	};
</script>

<div
	class={cn(
		'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold transition-colors focus:outline-hidden focus:ring-2 focus:ring-ring focus:ring-offset-2',
		variants[variant],
		className
	)}
>
	{@render children?.()}
</div>
