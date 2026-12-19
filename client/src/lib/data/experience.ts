import type { Experience } from '#lib/types';

export const experiences: Experience[] = [
	{
		id: 'bank-bri',
		role: 'BFLP IT · Application Security Testing',
		company: 'Bank Rakyat Indonesia (Persero) Tbk',
		team: 'CISO Office Group · Application Security Testing Team',
		period: 'Apr 2026 — Present',
		location: 'Jakarta, Indonesia',
		current: true,
		summary:
			'I review application designs and source code in the CISO Office Group, and coordinate the testing that follows.',
		highlights: [
			'Run security design reviews for banking applications, looking for architectural gaps early in the development lifecycle.',
			'Conduct security code reviews, validate remediation, and support compliance with enterprise application security standards.',
			'Coordinate end-to-end DAST and penetration testing workflows across IT and engineering stakeholders.',
			'Take part in the BRILiaN Future Leader Program (BFLP) IT, with a focus on technical depth, risk thinking, and cross-functional communication.'
		],
		tags: ['Security design review', 'Security code review', 'DAST', 'Pentest coordination']
	},
	{
		id: 'indomobil',
		role: 'System Development',
		company: 'PT Indomobil Finance Indonesia',
		period: 'Jul 2025 — Apr 2026',
		location: 'Jakarta, Indonesia',
		summary: 'Built and maintained internal tools for core financing operations.',
		highlights: [
			'Developed and maintained internal application solutions for core financial services operations and business unit requirements.',
			'Reviewed, updated, and maintained source code against technical specifications and operational standards.',
			'Worked with cross-functional teams to analyze operational needs, resolve technical issues, and meet delivery timelines.'
		],
		tags: ['Internal systems', 'Source code', 'Cross-functional delivery']
	},
	{
		id: 'sea-labs',
		role: 'SeaLabs Bootcamp Program Trainee',
		company: 'Sea Labs Indonesia (Shopee)',
		period: 'Feb 2025 — Jul 2025',
		location: 'Jakarta, Indonesia',
		summary: 'Completed intensive full-time training in software engineering foundations.',
		highlights: [
			'Covered data structures, algorithms, complexity analysis, and object-oriented programming.',
			'Built up backend and frontend fundamentals: database queries, Web API development, HTML, CSS, and JavaScript.',
			'Worked through structured coding assessments, system-logic challenges, and collaborative engineering exercises.'
		],
		tags: ['Data structures & algorithms', 'Web fundamentals', 'Backend basics']
	}
];
