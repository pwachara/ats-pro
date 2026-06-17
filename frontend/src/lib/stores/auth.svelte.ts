import { pb } from '$lib/pocketbase';
import type { AuthModel } from 'pocketbase';

class AuthStore {
	user = $state<AuthModel>(pb.authStore.model);
	loading = $state(false);
	error = $state<string | null>(null);

	constructor() {
		// Synchronize the user state with the PocketBase auth store
		pb.authStore.onChange((token, model) => {
			this.user = model;
		});
	}

	get isAuthenticated() {
		return !!this.user && pb.authStore.isValid;
	}

	async login(email: string, password: string) {
		this.loading = true;
		this.error = null;
		try {
			await pb.collection('users').authWithPassword(email, password);
		} catch (e: any) {
			this.error = e.message || 'Failed to login';
			throw e;
		} finally {
			this.loading = false;
		}
	}

	logout() {
		pb.authStore.clear();
	}
}

export const auth = new AuthStore();
