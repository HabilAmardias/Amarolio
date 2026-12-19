import { error } from '@sveltejs/kit';
import { projects } from '#lib/data/projects';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = ({ params }) => {
	const index = projects.findIndex((project) => project.slug === params.slug);
	const project = projects[index];

	if (!project) {
		error(404, 'Project not found');
	}

	return {
		project,
		next: projects[(index + 1) % projects.length]
	};
};
