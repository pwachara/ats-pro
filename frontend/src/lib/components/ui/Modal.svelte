<script lang="ts">
	import { X } from 'lucide-svelte';
	import { fade, scale } from 'svelte/transition';
	import { clsx, type ClassValue } from 'clsx';
	import { twMerge } from 'tailwind-merge';

	function cn(...inputs: ClassValue[]) {
		return twMerge(clsx(inputs));
	}

	interface Props {
		open: boolean;
		title?: string;
		size?: 'sm' | 'md' | 'lg' | 'xl' | 'full';
		onClose: () => void;
		children?: import('svelte').Snippet;
		footer?: import('svelte').Snippet;
	}

	let { open, title, size = 'md', onClose, children, footer }: Props = $props();

	const sizes = {
		sm: 'max-w-sm',
		md: 'max-w-md',
		lg: 'max-w-lg',
		xl: 'max-w-xl',
		full: 'max-w-full m-4'
	};

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape' && open) {
			onClose();
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<!-- svelte-ignore a11y_no_static_element_interactions -->
		<div
			class="fixed inset-0 bg-black/50 backdrop-blur-sm"
			transition:fade={{ duration: 200 }}
			onclick={onClose}
		></div>

		<div
			class={cn(
				'relative w-full bg-background rounded-xl border border-border shadow-2xl flex flex-col max-h-[90vh]',
				sizes[size]
			)}
			transition:scale={{ start: 0.95, duration: 200 }}
		>
			<div class="flex items-center justify-between p-4 border-b">
				<h2 class="text-lg font-semibold">{title || ''}</h2>
				<button
					type="button"
					class="p-1 rounded-md hover:bg-muted transition-colors"
					onclick={onClose}
				>
					<X class="h-5 w-5" />
				</button>
			</div>

			<div class="p-4 overflow-y-auto flex-1">
				{@render children?.()}
			</div>

			{#if footer}
				<div class="p-4 border-t bg-muted/50 rounded-b-xl flex justify-end gap-2">
					{@render footer()}
				</div>
			{/if}
		</div>
	</div>
{/if}
