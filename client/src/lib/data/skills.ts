import type { SkillGroup } from '#lib/types';

export const skillGroups: SkillGroup[] = [
	{
		title: 'Security & assurance',
		description: 'Looking at how a system is designed, implemented, and tested.',
		icon: 'shield',
		items: [
			'Security design review',
			'Security code review',
			'DAST orchestration',
			'Penetration testing coordination'
		]
	},
	{
		title: 'Languages',
		description: 'The languages I use to build services, clients, queries, and experiments.',
		icon: 'code',
		items: ['Go', 'Python', 'TypeScript', 'JavaScript', 'SQL', 'HTML', 'CSS']
	},
	{
		title: 'Systems & data',
		description: 'Frameworks, storage, and the practical parts that hold a product together.',
		icon: 'layers',
		items: [
			'SvelteKit',
			'React',
			'Gin',
			'Fiber v3',
			'Web APIs',
			'PostgreSQL',
			'SQLite',
			'Redis',
			'Docker',
			'Data structures & algorithms',
			'Object-oriented programming'
		]
	},
	{
		title: 'AI & research',
		description: "Methods I've used in experiments and applied AI work.",
		icon: 'sparkles',
		items: [
			'Deep learning',
			'Vision Transformers',
			'Conditional Position Encodings',
			'LLMs',
			'RAG',
			'AI agents',
			'Data pipelines',
			'Jupyter Notebook'
		]
	}
];
