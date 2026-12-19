import { VITE_AUTH_CLIENT_URL } from '$app/env/public';

const authClientUrl = VITE_AUTH_CLIENT_URL.replace(/\/+$/, '');

export function redirectToLogin(returnTo?: string): void {
	if (typeof window === 'undefined') return;

	const target = returnTo ?? window.location.origin;
	window.location.assign(`${authClientUrl}/login?redirect_uri=${encodeURIComponent(target)}`);
}

export function redirectToLogout(): void {
	if (typeof window === 'undefined') return;

	window.location.assign(
		`${authClientUrl}/logout?redirect_uri=${encodeURIComponent(window.location.origin)}`
	);
}
