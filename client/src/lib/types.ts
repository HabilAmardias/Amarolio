export type IconName =
	| 'arrow-left'
	| 'arrow-right'
	| 'arrow-up-right'
	| 'briefcase'
	| 'calendar'
	| 'check'
	| 'code'
	| 'database'
	| 'github'
	| 'graduation'
	| 'layers'
	| 'linkedin'
	| 'mail'
	| 'map-pin'
	| 'shield'
	| 'sparkles';

export interface SocialLink {
	label: string;
	href: string;
	icon: IconName;
}

export interface Education {
	degree: string;
	school: string;
	period: string;
	gpa: string;
	note: string;
}

export interface Experience {
	id: string;
	role: string;
	company: string;
	team?: string;
	period: string;
	location: string;
	current?: boolean;
	summary: string;
	highlights: string[];
	tags: string[];
}

export interface SkillGroup {
	title: string;
	description: string;
	icon: IconName;
	items: string[];
}

export type ProjectCategory = 'platform' | 'applications' | 'research';

export type Artwork = 'ecosystem' | 'links' | 'finance' | 'vision';

export interface ProjectLink {
	label: string;
	href: string;
	kind: 'source' | 'live';
}

export interface ProjectHighlight {
	value: string;
	label: string;
}

export interface ApproachPoint {
	title: string;
	detail: string;
}

export interface Project {
	slug: string;
	title: string;
	seoTitle?: string;
	category: ProjectCategory;
	focus: string;
	featured: boolean;
	summary: string;
	context: string;
	approach: ApproachPoint[];
	highlights: ProjectHighlight[];
	reflection: string;
	stack: string[];
	links: ProjectLink[];
	artwork: Artwork;
	accent: string;
}
