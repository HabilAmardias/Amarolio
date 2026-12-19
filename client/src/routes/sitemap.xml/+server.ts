import { projects } from '#lib/data/projects';
import { site } from '#lib/site';

export function GET() {
	const paths = ['/', '/projects', '/experience', ...projects.map((project) => `/projects/${project.slug}`)];
	const urls = paths
		.map((path) => `<url><loc>${site.url}${path}</loc><changefreq>monthly</changefreq></url>`)
		.join('');
	const body = `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${urls}</urlset>`;

	return new Response(body, {
		headers: {
			'content-type': 'application/xml; charset=utf-8',
			'cache-control': 'public, max-age=3600'
		}
	});
}
