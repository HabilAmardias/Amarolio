import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import process from 'node:process';
import { defineConfig, loadEnv } from 'vite';

export default defineConfig(({ command, mode }) => {
	const env = loadEnv(mode, process.cwd(), '');
	const port = Number(env.AMARFIN_CLIENT_PORT);

	if (command === 'serve' && !port) {
		throw new Error('AMARFIN_CLIENT_PORT is required in .env');
	}

	return {
		plugins: [
			sveltekit({
				compilerOptions: {
					runes: ({ filename }) =>
						filename.split(/[/\\]/).includes('node_modules') ? undefined : true
				},
				adapter: adapter(),
				csp: {
					mode: 'auto',
					directives: {
						'default-src': ['self'],
						'script-src': ['self'],
						'style-src': ['self', 'unsafe-inline'],
						'img-src': ['self', 'data:'],
						'font-src': ['self'],
						'connect-src': ['self', 'https:', 'http:'],
						'frame-ancestors': ['none'],
						'base-uri': ['self'],
						'form-action': ['self']
					}
				}
			})
		],
		server: command === 'serve' ? { port, strictPort: true } : undefined,
		preview: command === 'serve' ? { port, strictPort: true } : undefined
	};
});
