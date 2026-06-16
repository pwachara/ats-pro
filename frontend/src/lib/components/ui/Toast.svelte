<script lang="ts">
    import { toast, type ToastMessage } from '$lib/stores/toast.svelte';
    import { clsx, type ClassValue } from 'clsx';
    import { twMerge } from 'tailwind-merge';
    import { X, CheckCircle, AlertCircle, Info, AlertTriangle } from 'lucide-svelte';
    import { fade, fly } from 'svelte/transition';

    function cn(...inputs: ClassValue[]) {
        return twMerge(clsx(inputs));
    }

    const variants = {
        success: 'bg-green-50 border-green-200 text-green-800',
        error: 'bg-red-50 border-red-200 text-red-800',
        info: 'bg-blue-50 border-blue-200 text-blue-800',
        warning: 'bg-yellow-50 border-yellow-200 text-yellow-800'
    };

    const icons = {
        success: CheckCircle,
        error: AlertCircle,
        info: Info,
        warning: AlertTriangle
    };
</script>

<div class="fixed bottom-4 right-4 z-50 flex flex-col gap-2 w-full max-w-sm">
    {#each toast.messages as msg (msg.id)}
        {@const Icon = icons[msg.variant]}
        <div
            in:fly={{ x: 20, duration: 300 }}
            out:fade={{ duration: 200 }}
            class={cn(
                'flex items-start gap-3 p-4 rounded-lg border shadow-lg',
                variants[msg.variant]
            )}
        >
            <div class="flex-shrink-0 mt-0.5">
                <Icon class="h-5 w-5" />
            </div>
            <div class="flex-1 text-sm font-medium">
                {msg.message}
            </div>
            <button
                type="button"
                class="flex-shrink-0 -mt-1 -mr-1 p-1 rounded-md hover:bg-black/5 transition-colors"
                onclick={() => toast.remove(msg.id)}
            >
                <X class="h-4 w-4" />
            </button>
        </div>
    {/each}
</div>
