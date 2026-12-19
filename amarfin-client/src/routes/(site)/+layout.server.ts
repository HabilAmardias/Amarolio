import { redirect } from '@sveltejs/kit';
import { API_INTERNAL_URL } from '$app/env/private';
import { VITE_SERVER_HOST } from '$app/env/public';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ cookies, fetch }) => {
	const apiBase = (API_INTERNAL_URL || VITE_SERVER_HOST).replace(/\/+$/, '');
	const token = cookies.get('auth_token');
	let signedIn = false;

	if (token) {
		try {
			const res = await fetch(`${apiBase}/api/v1/me`, {
				headers: { cookie: `auth_token=${token}` },
				signal: AbortSignal.timeout(1500)
			});
			signedIn = res.ok;
		} catch {
			signedIn = false;
		}
	}

	if (signedIn) {
		redirect(303, '/app');
	}

	return {
		signedIn,
		year: new Date().getFullYear()
	};
};
