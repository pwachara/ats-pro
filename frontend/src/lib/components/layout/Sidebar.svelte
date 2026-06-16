<script lang="ts">
	import { 
		LayoutDashboard, 
		Building2, 
		Briefcase, 
		Users, 
		Kanban, 
		Calendar, 
		Bell, 
		Settings,
		ChevronLeft,
		ChevronRight,
		Globe,
		LogOut
	} from 'lucide-svelte';
	import { page } from '$app/stores';
	import { clsx, type ClassValue } from 'clsx';
	import { twMerge } from 'tailwind-merge';

	function cn(...inputs: ClassValue[]) {
		return twMerge(clsx(inputs));
	}

	interface Props {
		collapsed?: boolean;
		onToggle?: () => void;
	}

	let { collapsed = false, onToggle }: Props = $props();

	const navItems = [
		{ href: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
		{ href: '/companies', label: 'Companies', icon: Building2 },
		{ href: '/jobs', label: 'Jobs', icon: Briefcase },
		{ href: '/candidates', label: 'Candidates', icon: Users },
		{ href: '/pipeline', label: 'Pipeline', icon: Kanban },
		{ href: '/interviews', label: 'Interviews', icon: Calendar },
		{ href: '/notifications', label: 'Notifications', icon: Bell },
		{ href: '/careers', label: 'Careers Portal', icon: Globe },
		{ href: '/settings', label: 'Settings', icon: Settings },
	];

    function isActive(href: string) {
        return $page.url.pathname.startsWith(href);
    }
</script>

<aside
	class={cn(
		'flex flex-col border-r bg-background transition-all duration-300 ease-in-out h-screen sticky top-0',
		collapsed ? 'w-16' : 'w-64'
	)}
>
	<div class="p-4 flex items-center justify-between border-b h-16">
		{#if !collapsed}
			<span class="text-xl font-bold tracking-tight text-primary">ATS Pro</span>
		{/if}
		<button
			onclick={onToggle}
			class="p-1 rounded-md hover:bg-muted transition-colors ml-auto"
		>
			{#if collapsed}
				<ChevronRight class="h-5 w-5" />
			{:else}
				<ChevronLeft class="h-5 w-5" />
			{/if}
		</button>
	</div>

	<nav class="flex-1 overflow-y-auto p-2 space-y-1 mt-2">
		{#each navItems as item}
			<a
				href={item.href}
				class={cn(
					'flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-colors',
					isActive(item.href)
						? 'bg-primary text-primary-foreground'
						: 'text-muted-foreground hover:bg-muted hover:text-foreground'
				)}
				title={collapsed ? item.label : ''}
			>
				<item.icon class="h-5 w-5 flex-shrink-0" />
				{#if !collapsed}
					<span>{item.label}</span>
				{/if}
			</a>
		{/each}
	</nav>

	<div class="p-2 border-t space-y-1">
		<button
			class={cn(
				'flex items-center gap-3 w-full px-3 py-2 rounded-lg text-sm font-medium text-red-600 hover:bg-red-50 transition-colors'
			)}
		>
			<LogOut class="h-5 w-5 flex-shrink-0" />
			{#if !collapsed}
				<span>Logout</span>
			{/if}
		</button>
	</div>
</aside>
