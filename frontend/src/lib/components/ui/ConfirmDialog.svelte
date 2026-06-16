<script lang="ts">
	import Modal from './Modal.svelte';
	import { clsx, type ClassValue } from 'clsx';
	import { twMerge } from 'tailwind-merge';

	function cn(...inputs: ClassValue[]) {
		return twMerge(clsx(inputs));
	}

	interface Props {
		open: boolean;
		title?: string;
		message: string;
		confirmText?: string;
		cancelText?: string;
		variant?: 'destructive' | 'default';
		onConfirm: () => void;
		onCancel: () => void;
	}

	let {
		open,
		title = 'Are you sure?',
		message,
		confirmText = 'Confirm',
		cancelText = 'Cancel',
		variant = 'default',
		onConfirm,
		onCancel
	}: Props = $props();

    const confirmVariants = {
        default: 'bg-primary text-primary-foreground hover:bg-primary/90',
        destructive: 'bg-destructive text-destructive-foreground hover:bg-destructive/90'
    };
</script>

<Modal {open} {title} size="sm" onClose={onCancel}>
	<p class="text-sm text-muted-foreground">{message}</p>

	{#snippet footer()}
		<button
			type="button"
			class="px-4 py-2 text-sm font-medium rounded-md hover:bg-muted transition-colors"
			onclick={onCancel}
		>
			{cancelText}
		</button>
		<button
			type="button"
			class={cn("px-4 py-2 text-sm font-medium rounded-md transition-colors", confirmVariants[variant])}
			onclick={onConfirm}
		>
			{confirmText}
		</button>
	{/snippet}
</Modal>
