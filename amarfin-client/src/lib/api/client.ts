import { VITE_SERVER_HOST } from '$app/env/public';
import { redirectToLogin, redirectToLogout } from '#lib/auth/redirect';
import { ApiError, type ErrorResponseBody, type ServerResponse } from './types';

const base = VITE_SERVER_HOST.replace(/\/+$/, '');

const UNAUTHENTICATED = 40101;
const FORBIDDEN = 40301;
const ACCESS_TOKEN_EXPIRED = 40102;

let refreshInFlight: Promise<boolean | null> | null = null;
let redirecting = false;

export function apiUrl(path: string): string {
	return `${base}${path}`;
}

async function readError(res: Response): Promise<ApiError> {
	let detail = `HTTP error ${res.status}`;
	let code: number | undefined;

	if (res.headers.get('content-type')?.includes('application/json')) {
		try {
			const body = (await res.json()) as ServerResponse<ErrorResponseBody>;
			detail = body?.data?.detail || detail;
			code = body?.data?.error_code;
		} catch {
		}
	}

	return new ApiError(detail, res.status, code);
}

function endSession(action: 'login' | 'logout'): void {
	if (redirecting) return;

	redirecting = true;

	if (action === 'login') {
		redirectToLogin(window.location.href);
	} else {
		redirectToLogout();
	}
}

async function refreshSession(): Promise<boolean | null> {
	if (!refreshInFlight) {
		refreshInFlight = (async () => {
			try {
				const res = await fetch(apiUrl('/api/v1/refresh'), {
					method: 'POST',
					credentials: 'include'
				});

				if (res.ok) return true;
				if (res.status === 401 || res.status === 403) return false;
				return null;
			} catch {
				return null;
			}
		})();

		refreshInFlight.finally(() => {
			refreshInFlight = null;
		});
	}

	return refreshInFlight;
}

export interface ApiRequestOptions {
	method?: 'GET' | 'POST' | 'PATCH' | 'DELETE';
	body?: unknown;
	expectedStatus?: number;
	onUnauthenticated?: 'login' | 'logout';
}

export async function apiFetch<T>(path: string, options: ApiRequestOptions = {}): Promise<T> {
	const {
		method = 'GET',
		body,
		expectedStatus = 200,
		onUnauthenticated = 'logout'
	} = options;

	const execute = () =>
		fetch(apiUrl(path), {
			method,
			credentials: 'include',
			headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
			body: body === undefined ? undefined : JSON.stringify(body)
		});

	let res = await execute();

	if (res.status === expectedStatus) {
		return ((await res.json()) as ServerResponse<T>).data;
	}

	let error = await readError(res);

	if (error.code === ACCESS_TOKEN_EXPIRED) {
		const refreshed = await refreshSession();

		if (refreshed === true) {
			res = await execute();

			if (res.status === expectedStatus) {
				return ((await res.json()) as ServerResponse<T>).data;
			}

			error = await readError(res);
		} else if (refreshed === false) {
			endSession('logout');
			throw error;
		} else {
			throw error;
		}
	}

	if (error.status === 403 || error.code === FORBIDDEN || error.code === ACCESS_TOKEN_EXPIRED) {
		endSession('logout');
	} else if (error.status === 401 || error.code === UNAUTHENTICATED) {
		endSession(onUnauthenticated);
	}

	throw error;
}
