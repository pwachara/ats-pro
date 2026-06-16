<script lang="ts">
	import StatsCard from '$lib/components/ui/StatsCard.svelte';
	import Badge from '$lib/components/ui/Badge.svelte';
	import { Users, Briefcase, Building2, CheckCircle2 } from 'lucide-svelte';
	import { toast } from '$lib/stores/toast.svelte';

	const stats = [
		{ title: 'Total Candidates', value: '1,284', icon: Users, trend: { value: 12, isPositive: true } },
		{ title: 'Active Jobs', value: '42', icon: Briefcase, trend: { value: 5, isPositive: true } },
		{ title: 'Client Companies', value: '18', icon: Building2, trend: { value: 2, isPositive: true } },
		{ title: 'Placements', value: '156', icon: CheckCircle2, trend: { value: 8, isPositive: true } }
	];
</script>

<div class="space-y-8">
	<div>
		<h1 class="text-3xl font-bold tracking-tight">Dashboard</h1>
		<p class="text-muted-foreground">Welcome back to ATS Pro.</p>
	</div>

	<div class="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
		{#each stats as stat}
			<StatsCard {...stat} />
		{/each}
	</div>

	<div class="flex gap-4 items-center p-6 bg-card rounded-xl border border-border shadow-sm">
		<span class="font-medium">Testing components:</span>
		<Badge variant="success">Success</Badge>
		<Badge variant="warning">Warning</Badge>
		<Badge variant="destructive">Destructive</Badge>
		<Badge variant="info">Info</Badge>
		<Badge variant="outline">Outline</Badge>
		
		<button 
			class="ml-auto px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 transition-colors"
			onclick={() => toast.success('Components built successfully!')}
		>
			Test Toast
		</button>
	</div>
</div>
