<script lang="ts">
    import '../app.css';
    import Sidebar from '$lib/components/layout/Sidebar.svelte';
    import TopBar from '$lib/components/layout/TopBar.svelte';
    import Toast from '$lib/components/ui/Toast.svelte';
    import { page } from '$app/stores';

    let { children } = $props();

    let sidebarCollapsed = $state(false);

    function toggleSidebar() {
        sidebarCollapsed = !sidebarCollapsed;
    }

    // Simple check for careers portal routes which shouldn't have the admin layout
    let isCareersPortal = $derived($page.url.pathname.startsWith('/careers'));
</script>

{#if isCareersPortal}
    <div class="min-h-screen bg-muted/30">
        {@render children()}
    </div>
{:else}
    <div class="flex min-h-screen bg-background text-foreground">
        <Sidebar collapsed={sidebarCollapsed} onToggle={toggleSidebar} />
        
        <div class="flex-1 flex flex-col min-w-0 overflow-hidden">
            <TopBar />
            
            <main class="flex-1 overflow-y-auto p-6">
                <div class="max-w-7xl mx-auto">
                    {@render children()}
                </div>
            </main>
        </div>
    </div>
{/if}

<Toast />
