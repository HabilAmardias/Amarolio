import { defineEnvVars } from '@sveltejs/kit/env';

const requiredUrl = (name: string) => (value: string | undefined) => {
	if (!value) throw new Error(`${name} is required`);
	return value.replace(/\/+$/, '');
};

export const variables = defineEnvVars({
	VITE_SERVER_HOST: {
		public: true,
		static: true,
		schema: requiredUrl('VITE_SERVER_HOST'),
		description: 'Browser-facing API gateway URL.'
	},
	VITE_AUTH_CLIENT_URL: {
		public: true,
		static: true,
		schema: requiredUrl('VITE_AUTH_CLIENT_URL'),
		description: 'Base URL of the centralised Amarolio auth client.'
	},
	VITE_AMARFIN_CLIENT_URL: {
		public: true,
		static: true,
		schema: requiredUrl('VITE_AMARFIN_CLIENT_URL'),
		description: 'Canonical public URL of this site.'
	},
	VITE_CONTACT_EMAIL: {
		public: true,
		static: true,
		schema: (value) => {
			if (!value) throw new Error('VITE_CONTACT_EMAIL is required');
			return value;
		},
		description: 'Support contact shown in the footer.'
	},
	API_INTERNAL_URL: {
		schema: (value) => (value ?? '').replace(/\/+$/, ''),
		description: 'Server-only API base (Docker service URL); falls back to VITE_SERVER_HOST.'
	}
});
