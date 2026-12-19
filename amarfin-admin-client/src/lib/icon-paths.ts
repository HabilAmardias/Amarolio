export interface IconShape {
	d?: string;
	cx?: number;
	cy?: number;
	r?: number;
}

const iconShapes = {
	'arrow-right': [{ d: 'M5 12h14' }, { d: 'm13 6 6 6-6 6' }],
	'arrow-up-right': [{ d: 'M7 17 17 7' }, { d: 'M7 7h10v10' }],
	check: [{ d: 'M20 6 9 17l-5-5' }],
	wallet: [
		{
			d: 'M19 7V5a2 2 0 0 0-2-2H5a2 2 0 0 0 0 4h14a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7'
		},
		{ d: 'M16 12h.01' }
	],
	dashboard: [{ d: 'M4 4h7v7H4z' }, { d: 'M13 4h7v7h-7z' }, { d: 'M4 13h7v7H4z' }, { d: 'M13 13h7v7h-7z' }],
	tags: [
		{
			d: 'M12.6 2.6A2 2 0 0 0 11.2 2H4a2 2 0 0 0-2 2v7.2a2 2 0 0 0 .6 1.4l8.7 8.7a2.4 2.4 0 0 0 3.4 0l6.6-6.6a2.4 2.4 0 0 0 0-3.4z'
		},
		{ d: 'M7 7h.01' }
	],
	plus: [{ d: 'M12 5v14' }, { d: 'M5 12h14' }],
	pencil: [{ d: 'M17 3a2.85 2.85 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z' }],
	trash: [
		{ d: 'M3 6h18' },
		{ d: 'M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2' },
		{ d: 'm19 6-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6' }
	],
	chart: [{ d: 'M3 3v18h18' }, { d: 'm7 15 4-4 3 3 5-6' }],
	search: [{ cx: 11, cy: 11, r: 7 }, { d: 'm21 21-4.3-4.3' }],
	clock: [{ cx: 12, cy: 12, r: 9 }, { d: 'M12 7v5l3 2' }],
	shield: [
		{ d: 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z' },
		{ d: 'm9 12 2 2 4-4' }
	],
	globe: [{ cx: 12, cy: 12, r: 9 }, { d: 'M3 12h18' }, { d: 'M12 3a15 15 0 0 1 0 18 15 15 0 0 1 0-18z' }],
	menu: [{ d: 'M4 6h16' }, { d: 'M4 12h16' }, { d: 'M4 18h16' }],
	close: [{ d: 'M18 6 6 18' }, { d: 'm6 6 12 12' }],
	logout: [{ d: 'M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4' }, { d: 'm16 17 5-5-5-5' }, { d: 'M21 12H9' }],
	refresh: [{ d: 'M21 12a9 9 0 1 1-3-6.7' }, { d: 'M21 3v6h-6' }],
	chevron: [{ d: 'm6 9 6 6 6-6' }],
	alert: [{ d: 'M12 3 2 21h20L12 3z' }, { d: 'M12 9v5' }, { d: 'M12 18h.01' }],
	info: [{ cx: 12, cy: 12, r: 9 }, { d: 'M12 11v5' }, { d: 'M12 8h.01' }],
	sparkle: [
		{ d: 'M12 3v4' },
		{ d: 'M12 17v4' },
		{ d: 'M3 12h4' },
		{ d: 'M17 12h4' },
		{ d: 'M6.3 6.3 8 8' },
		{ d: 'M16 16l1.7 1.7' },
		{ d: 'M6.3 17.7 8 16' },
		{ d: 'M16 8l1.7-1.7' }
	],
	leaf: [
		{ d: 'M11 20A7 7 0 0 1 9.8 6.1C15.5 5 17 4.5 19 2c1 2 2 4.2 2 8 0 5.5-4.8 10-10 10z' },
		{ d: 'M2 21c0-3 1.9-5.4 4.5-6' }
	],
	loading: [{ d: 'M21 12a9 9 0 1 1-6.2-8.6' }]
} as const satisfies Record<string, readonly IconShape[]>;

export type IconName = keyof typeof iconShapes;

export const icons: Record<IconName, readonly IconShape[]> = iconShapes;
