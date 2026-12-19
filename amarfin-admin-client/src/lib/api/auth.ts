import { apiFetch } from './client';
import { ApiError, type User } from './types';

export async function fetchMe(): Promise<User | null> {
	try {
		return await apiFetch<User>('/api/v1/me', { onUnauthenticated: 'login' });
	} catch (error) {
		if (error instanceof ApiError && error.code === 40102) throw error;

		if (
			error instanceof ApiError &&
			(error.status === 401 ||
				error.status === 403 ||
				error.code === 40101 ||
				error.code === 40301)
		) {
			return null;
		}

		throw error;
	}
}
