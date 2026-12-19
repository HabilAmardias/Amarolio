import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = () => {
	return {
		year: new Date().getFullYear()
	};
};
