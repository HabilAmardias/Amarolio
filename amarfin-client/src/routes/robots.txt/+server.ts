import { site } from '#lib/config/site';

export const prerender = false;

export function GET() {
	const body = `User-agent: *
Allow: /
Disallow: /app
Disallow: /transactions
Disallow: /login
Disallow: /logout

Sitemap: ${site.url}/sitemap.xml
`;

	return new Response(body, {
		headers: {
			'content-type': 'text/plain; charset=utf-8',
			'cache-control': 'public, max-age=3600'
		}
	});
}
