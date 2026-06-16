<script lang="ts">
	import { Bell, User, Search } from 'lucide-svelte';
	import { clsx, type ClassValue } from 'clsx';
	import { twMerge } from 'tailwind-merge';

	function cn(...inputs: ClassValue[]) {
		return twMerge(clsx(inputs));
	}
</script>

<header class="h-16 border-b bg-background flex items-center justify-between px-6 sticky top-0 z-10">
	<div class="relative w-full max-w-md">
		<Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
		<input
			type="text"
			placeholder="Search candidates, jobs..."
			class="w-full pl-10 pr-4 py-2 text-sm border-none bg-muted/50 rounded-lg focus:ring-1 focus:ring-primary outline-hidden"
		/>
	</div>

	<div class="flex items-center gap-4">
		<button class="relative p-2 rounded-full hover:bg-muted transition-colors">
			<Bell class="h-5 w-5 text-muted-foreground" />
			<span class="absolute top-2 right-2 w-2 h-2 bg-red-500 rounded-full border-2 border-background"></span>
		</button>
		
		<div class="h-8 w-px bg-border"></div>

		<button class="flex items-center gap-2 p-1.5 rounded-lg hover:bg-muted transition-colors">
			<div class="h-8 w-8 rounded-full bg-primary flex items-center justify-center text-primary-foreground font-semibold text-xs">
				JD
			</div>
			<div class="text-left hidden md:block">
				<p class="text-sm font-semibold leading-none">John Doe</p>
				<p class="text-xs text-muted-foreground mt-0.5">Admin</p>
			</div>
		</button>
	</div>
</header>
