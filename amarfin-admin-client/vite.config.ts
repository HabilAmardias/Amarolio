import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import process from 'node:process';
import { defineConfig, loadEnv } from 'vite';

export default defineConfig(({ command, mode }) => {
	const env = loadEnv(mode, process.cwd(), '');
	const port = Number(env.AMARFIN_ADMIN_PORT);

	if (command === 'serve' && !port) {
		throw new Error('AMARFIN_ADMIN_PORT is required in .env');
	}

	return {
		plugins: [
			sveltekit({
				compilerOptions: {
					runes: ({ filename }) =>
						filename.split(/[/\\]/).includes('node_modules') ? undefined : true
				},
				adapter: adapter({
					fallback: '200.html'
				})
			})
		],
		server: command === 'serve' ? { port, strictPort: true } : undefined,
		preview: command === 'serve' ? { port, strictPort: true } : undefined
	};
});
