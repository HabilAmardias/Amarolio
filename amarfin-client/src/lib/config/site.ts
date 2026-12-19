import {
	VITE_AMARFIN_CLIENT_URL,
	VITE_AUTH_CLIENT_URL,
	VITE_CONTACT_EMAIL,
	VITE_SERVER_HOST
} from '$app/env/public';

export const site = {
	name: 'Amarfin',
	shortName: 'Amarfin',
	title: 'Amarfin — Your money, calmly in view',
	description:
		'Amarfin is a calm personal finance tracker for income, spending and categories. Clear daily, weekly and monthly totals, with one secure Amarolio sign-in.',
	url: VITE_AMARFIN_CLIENT_URL,
	authUrl: VITE_AUTH_CLIENT_URL,
	apiUrl: VITE_SERVER_HOST,
	email: VITE_CONTACT_EMAIL,
	locale: 'en',
	themeColor: '#F3F1EC'
} as const;

export const navigation = [
	{ label: 'Features', href: '#features' },
	{ label: 'How it works', href: '#how-it-works' },
	{ label: 'Insights', href: '#insights' },
	{ label: 'FAQ', href: '#faq' }
] as const;
