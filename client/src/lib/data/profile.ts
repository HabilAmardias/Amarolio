import type { Education, SocialLink } from '#lib/types';

export const profile = {
	name: 'Muhammad Habil Amardias',
	headline: 'Application security & software engineer',
	location: 'Bogor / Jakarta, Indonesia',
	email: 'habilamar@gmail.com',
	intro:
		"I'm Muhammad Habil Amardias, an application security and software engineer. At Bank BRI's CISO Office, I review application designs and code, then help coordinate DAST and penetration testing. I studied mathematics at Universitas Indonesia; that training still shows up in how I work, especially when a system has too many moving parts to trust at a glance.",
	current: {
		org: 'Bank BRI · CISO Office Group',
		role: 'BFLP IT, Application Security Testing'
	},
	education: {
		degree: 'BSc in Mathematics',
		school: 'Universitas Indonesia',
		period: 'Aug 2020 — Aug 2024',
		gpa: '3.33 / 4.00',
		note: 'Mathematics trained me to name assumptions and follow a proof to its end. I still use both habits when I read a system.'
	} satisfies Education,
	socials: [
		{
			label: 'GitHub',
			href: 'https://github.com/HabilAmardias',
			icon: 'github'
		},
		{
			label: 'LinkedIn',
			href: 'https://www.linkedin.com/in/muhammad-habil-amardias/',
			icon: 'linkedin'
		},
		{
			label: 'Email',
			href: 'mailto:habilamar@gmail.com',
			icon: 'mail'
		}
	] satisfies SocialLink[]
};
