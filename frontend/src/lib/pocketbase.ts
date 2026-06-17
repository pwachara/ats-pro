import PocketBase from 'pocketbase';

const url = import.meta.env.VITE_POCKETBASE_URL || 'http://127.0.0.1:8090';
export const pb = new PocketBase(url);

// PocketBase by default uses localStorage to persist the auth state
// in the browser. The SDK handles token refresh automatically
// when calling any collection service if a token is present.

export const login = async (email: string, password: string) => {
	return await pb.collection('users').authWithPassword(email, password);
};

export const logout = () => {
	pb.authStore.clear();
};

export const getUser = () => {
	return pb.authStore.model;
};

export const isAuthenticated = () => {
	return pb.authStore.isValid;
};
