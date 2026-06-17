<script lang="ts">
	import { auth } from '$lib/stores/auth.svelte';
	import { goto } from '$app/navigation';
	import Badge from '$lib/components/ui/Badge.svelte';

	let email = $state('');
	let password = $state('');

	async function handleLogin(e: SubmitEvent) {
		e.preventDefault();
		try {
			await auth.login(email, password);
			goto('/dashboard');
		} catch (err) {
			// Error is handled in the store and displayed via auth.error
		}
	}
</script>

<div class="min-h-screen flex items-center justify-center bg-muted/30 p-4">
	<div class="w-full max-w-md bg-background rounded-xl border border-border shadow-xl overflow-hidden">
		<div class="p-8 border-b border-border bg-card">
			<h1 class="text-2xl font-bold text-center text-primary">ATS Pro</h1>
			<p class="text-muted-foreground text-center mt-2">Login to your recruiter account</p>
		</div>

		<form onsubmit={handleLogin} class="p-8 space-y-6">
			{#if auth.error}
				<div class="flex justify-center">
					<Badge variant="destructive" class="w-full justify-center py-2 text-sm">
						{auth.error}
					</Badge>
				</div>
			{/if}

			<div class="space-y-2">
				<label for="email" class="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70">
					Email
				</label>
				<input
					id="email"
					type="email"
					bind:value={email}
					required
					placeholder="recruiter@example.com"
					class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
				/>
			</div>

			<div class="space-y-2">
				<label for="password" class="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70">
					Password
				</label>
				<input
					id="password"
					type="password"
					bind:value={password}
					required
					placeholder="••••••••"
					class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
				/>
			</div>

			<button
				type="submit"
				disabled={auth.loading}
				class="inline-flex items-center justify-center rounded-md text-sm font-medium transition-colors focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 bg-primary text-primary-foreground hover:bg-primary/90 h-10 px-4 py-2 w-full"
			>
				{#if auth.loading}
					Logging in...
				{:else}
					Login
				{/if}
			</button>
		</form>
		
		<div class="p-4 bg-muted/50 border-t border-border text-center">
			<p class="text-xs text-muted-foreground">
				Self-hosted ATS Pro v1.0
			</p>
		</div>
	</div>
</div>
