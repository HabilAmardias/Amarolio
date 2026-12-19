import type { Project, ProjectCategory } from '#lib/types';

export const projectCategories: { id: 'all' | ProjectCategory; label: string }[] = [
	{ id: 'all', label: 'All work' },
	{ id: 'platform', label: 'Platform' },
	{ id: 'applications', label: 'Applications' },
	{ id: 'research', label: 'AI & research' }
];

export const categoryLabels: Record<ProjectCategory, string> = {
	platform: 'Shared platform',
	applications: 'Application',
	research: 'AI & research'
};

export const projects: Project[] = [
	{
		slug: 'amarolio',
		title: 'Amarolio',
		category: 'platform',
		focus: 'Shared platform',
		featured: true,
		summary:
			'A monorepo for a small internet ecosystem: a portfolio, URL shortener, identity service, and personal finance tracker. Each product has its own shape; a shared gateway and auth layer hold the edges together.',
		context:
			'Amarolio started as a portfolio and grew into a place to work through the parts of a product that are easy to skip in a demo: sign-in, sessions, redirects, authorization, timezone-aware reports, and deployment. The repository now holds several services and clients that share one domain and one identity flow.',
		approach: [
			{
				title: 'One front door',
				detail:
					'A Go gateway on Fiber v3 fronts the clients. It verifies JWT cookies, checks Cloudflare Turnstile on protected actions, and limits requests per caller.'
			},
			{
				title: 'Identity in one place',
				detail:
					'The auth service handles email verification, OTP sign-in, refresh tokens, and password reset. Passwords are hashed with Argon2id; session cookies are scoped to .amarolio.id.'
			},
			{
				title: 'Each product owns its data',
				detail:
					"Amary resolves short links with PostgreSQL and a Redis cache. Amarfin stores transactions and categories in SQLite and groups totals in the caller's IANA timezone."
			},
			{
				title: 'Built to be started again',
				detail:
					'Makefile targets and Docker Compose files hold the local stack together, with separate build configuration for each client.'
			}
		],
		highlights: [
			{ value: '4', label: 'Products on one domain' },
			{ value: '2', label: 'Database engines in use' },
			{ value: '1', label: 'Shared identity flow' }
		],
		reflection:
			'Building the boundaries was more useful than any one service: deciding what the gateway should know, what auth should own, and what each product should keep for itself.',
		stack: [
			'Go',
			'Gin',
			'Fiber v3',
			'SvelteKit',
			'React',
			'TypeScript',
			'PostgreSQL',
			'SQLite',
			'Redis',
			'Docker'
		],
		links: [
			{
				label: 'Source on GitHub',
				href: 'https://github.com/HabilAmardias/Amarolio',
				kind: 'source'
			}
		],
		artwork: 'ecosystem',
		accent: '#b8e5d4'
	},
	{
		slug: 'amary',
		title: 'Amary',
		category: 'applications',
		focus: 'URL shortener',
		featured: true,
		summary:
			'A URL shortener with an edge: Base62 codes, custom aliases, visit histories, and expiry rules that change when you sign in.',
		context:
			'Short links hide a lot behind a redirect: collisions, unknown slugs, expiry, and a need to answer quickly. Amary makes those cases part of the product instead of treating them as cleanup.',
		approach: [
			{
				title: 'Short by construction',
				detail:
					'Links use Base62 IDs; signed-in users can also set a custom code. Anonymous links expire after 24 hours, while signed-in users choose their own expiry.'
			},
			{
				title: 'Fast on repeat lookups',
				detail:
					'Redis caches link resolution. PostgreSQL keeps the canonical link and visit records, so the cache can be rebuilt without losing history.'
			},
			{
				title: 'Separate jobs',
				detail:
					'A React client handles shortening and link management. A small redirect app resolves a slug and forwards the visitor.'
			}
		],
		highlights: [
			{ value: '24 h', label: 'Anonymous link lifetime' },
			{ value: 'Base62', label: 'Generated short codes' },
			{ value: 'Redis', label: 'Resolution cache' }
		],
		reflection:
			"The short path is the product. Every extra hop or cache miss shows up in someone's browser, so the unglamorous parts (expiry, collisions, redirects) have to be explicit.",
		stack: ['Go', 'Gin', 'React', 'TypeScript', 'PostgreSQL', 'Redis', 'Docker'],
		links: [
			{
				label: 'Open Amary',
				href: 'https://amary.amarolio.id',
				kind: 'live'
			},
			{
				label: 'Source on GitHub',
				href: 'https://github.com/HabilAmardias/Amarolio/tree/master/amary',
				kind: 'source'
			}
		],
		artwork: 'links',
		accent: '#e4c798'
	},
	{
		slug: 'amarfin',
		title: 'Amarfin',
		category: 'applications',
		focus: 'Personal finance',
		featured: true,
		summary:
			'A personal finance tracker built around a simple question: what did I spend, in my timezone, over this period?',
		context:
			'A finance app has to make its numbers trustworthy before it makes them pretty. For Amarfin, that meant deciding what the API should own, how permissions should work, and how a total should change with the period and timezone.',
		approach: [
			{
				title: 'The API owns the ledger',
				detail:
					"A Go service on SQLite stores transactions, categories, and schedules. Totals for the day, week, or month are grouped in the caller's IANA timezone."
			},
			{
				title: 'Access has a default',
				detail:
					"The user role can read categories; category writes belong to the admin console. The split is enforced by the API's role-based access rules."
			},
			{
				title: 'Two clients, one session',
				detail:
					'The SvelteKit client server-renders its landing page and drives the dashboard and transaction views. The admin client covers category management. Both use the shared auth flow and retry an expired access token only after a refresh succeeds.'
			},
			{
				title: 'Lists that continue',
				detail:
					'Transaction history uses cursor pagination. Adding, editing, and deleting a transaction happen in dialogs on the list.'
			}
		],
		highlights: [
			{ value: '3', label: 'Views: day, week, month' },
			{ value: 'IANA', label: 'Timezone-aware grouping' },
			{ value: 'RBAC', label: 'User and admin roles' }
		],
		reflection:
			'Clear totals depend on unglamorous details: time zones, permissions, and what happens when a session expires halfway through a request. Most of the interesting work lived there.',
		stack: ['Go', 'SvelteKit', 'React', 'TypeScript', 'SQLite', 'Docker'],
		links: [
			{
				label: 'Open Amarfin',
				href: 'https://amarfin.amarolio.id',
				kind: 'live'
			},
			{
				label: 'Source on GitHub',
				href: 'https://github.com/HabilAmardias/Amarolio/tree/master/amarfin',
				kind: 'source'
			}
		],
		artwork: 'finance',
		accent: '#a7cbdf'
	},
	{
		slug: 'cpe-vision-transformer',
		title: 'CPE and a convolutional stem for Vision Transformers',
		seoTitle: 'CPE for Vision Transformers',
		category: 'research',
		focus: 'Vision research',
		featured: true,
		summary:
			'A deep learning experiment on chest X-rays: if a Vision Transformer needs help sensing position, how much does the way we provide it matter?',
		context:
			'Vision Transformers start without a built-in sense of where a patch sits. This notebook compares a convolutional stem with Conditional Position Encodings while training a Tuberculosis-versus-Normal classifier.',
		approach: [
			{
				title: 'Data and labels',
				detail:
					'The experiment uses chest X-rays labelled Tuberculosis or Normal, drawn from the chest X-ray database cited in the repository.'
			},
			{
				title: 'Model changes',
				detail:
					'The Vision Transformer uses a convolutional stem and Conditional Position Encodings (CPE), trained with AdamW at a batch size of 50.'
			},
			{
				title: 'Evaluation by class',
				detail:
					'Validation and test results are reported with confusion-matrix counts and macro F1, not accuracy alone.'
			}
		],
		highlights: [
			{ value: '0.0642', label: 'Best validation BCE loss' },
			{ value: '99%', label: 'Validation and test accuracy' },
			{ value: '0.98 / 0.97', label: 'Macro F1, validation / test' }
		],
		reflection:
			'Accuracy on a held-out test set is a useful check, not proof that a model belongs in a clinic. I came away more interested in evaluation and failure analysis than in chasing another decimal point.',
		stack: [
			'Jupyter Notebook',
			'Vision Transformer',
			'Conditional Position Encoding',
			'AdamW',
			'Deep learning'
		],
		links: [
			{
				label: 'Source on GitHub',
				href: 'https://github.com/HabilAmardias/CPE-and-Convolutional-Stem-for-Vision-Transformer',
				kind: 'source'
			}
		],
		artwork: 'vision',
		accent: '#c2d8a6'
	}
];

export const featuredProjects = projects.filter((project) => project.featured);

export const siteSections = [
	{ id: 'work', label: 'Work', href: '/projects' },
	{ id: 'experience', label: 'Experience', href: '/experience' },
	{ id: 'skills', label: 'Skills', href: '/#skills' }
] as const;
