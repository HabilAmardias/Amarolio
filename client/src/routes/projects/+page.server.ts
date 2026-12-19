import { projectCategories, projects } from '#lib/data/projects';
import type { ProjectCategory } from '#lib/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = ({ url }) => {
	const requested = url.searchParams.get('focus');
	const activeCategory: 'all' | ProjectCategory =
		projectCategories.find((category) => category.id === requested)?.id ?? 'all';

	const categories = projectCategories.map((category) => ({
		...category,
		count:
			category.id === 'all'
				? projects.length
				: projects.filter((project) => project.category === category.id).length
	}));

	return {
		projects:
			activeCategory === 'all'
				? projects
				: projects.filter((project) => project.category === activeCategory),
		categories,
		activeCategory,
		totalCount: projects.length
	};
};
