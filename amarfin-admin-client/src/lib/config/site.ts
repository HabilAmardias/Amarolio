import {
	VITE_AMARFIN_ADMIN_URL,
	VITE_AMARFIN_CLIENT_URL,
	VITE_AUTH_CLIENT_URL,
	VITE_CONTACT_EMAIL,
	VITE_SERVER_HOST
} from '$app/env/public';
import type { IconName } from '#lib/icon-paths';

export const site = {
	name: 'Amarfin Admin',
	title: 'Amarfin Admin — category console',
	description: 'Internal console for the Amarfin transaction-category taxonomy.',
	url: VITE_AMARFIN_ADMIN_URL,
	publicUrl: VITE_AMARFIN_CLIENT_URL,
	authUrl: VITE_AUTH_CLIENT_URL,
	apiUrl: VITE_SERVER_HOST,
	email: VITE_CONTACT_EMAIL
} as const;

export interface NavItem {
	label: string;
	href: string;
	icon: IconName;
}

export const navigation: NavItem[] = [
	{ label: 'Categories', href: '/categories', icon: 'tags' },
	{ label: 'Settings', href: '/settings', icon: 'shield' }
];
