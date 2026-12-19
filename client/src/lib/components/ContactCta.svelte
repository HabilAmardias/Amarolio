<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import { profile } from '#lib/data/profile';
</script>

<section id="contact" class="contact-section" aria-labelledby="contact-title">
	<div class="container">
		<div class="contact-panel glass">
			<span class="contact-watermark" aria-hidden="true">hello</span>
			<div class="contact-copy">
				<p class="eyebrow">Get in touch</p>
				<h2 id="contact-title">Something worth a closer look?</h2>
				<p>
					If you want to talk about application security, a role, or a project, email is the
					best way to reach me. I'm happy to hear what you're working on.
				</p>
			</div>
			<div class="contact-actions">
				<a class="btn btn--primary" href={`mailto:${profile.email}`}>
					Email me
					<Icon name="mail" size={18} />
				</a>
				<a
					class="contact-link"
					href="https://www.linkedin.com/in/muhammad-habil-amardias/"
					target="_blank"
					rel="noopener noreferrer"
				>
					Find me on LinkedIn
					<Icon name="arrow-up-right" size={16} />
				</a>
			</div>
		</div>
	</div>
</section>

<style>
	.contact-section {
		padding-block: clamp(2rem, 3vw, 3rem) clamp(4rem, 6vw, 5.5rem);
		position: relative;
	}

	.contact-panel {
		position: relative;
		display: grid;
		grid-template-columns: minmax(0, 1.2fr) minmax(220px, 0.65fr);
		align-items: end;
		gap: clamp(2rem, 5vw, 5rem);
		overflow: hidden;
		padding: clamp(1.7rem, 4vw, 4.25rem);
		border-radius: var(--radius-xl);
		background:
			radial-gradient(circle at 86% 20%, rgba(183, 227, 211, 0.16), transparent 38%),
			linear-gradient(135deg, rgba(216, 239, 231, 0.1), rgba(216, 239, 231, 0.035));
	}

	.contact-watermark {
		position: absolute;
		right: clamp(1rem, 4vw, 3.5rem);
		bottom: -0.3em;
		color: var(--mint);
		font-family: var(--font-display);
		font-size: clamp(8rem, 22vw, 20rem);
		font-style: italic;
		font-weight: 300;
		line-height: 0.8;
		opacity: 0.065;
		letter-spacing: -0.06em;
		pointer-events: none;
		user-select: none;
	}

	.contact-copy {
		position: relative;
		z-index: 1;
		display: grid;
		gap: 1.15rem;
		max-width: 680px;
	}

	h2 {
		max-width: 12ch;
		font-family: var(--font-display);
		font-size: clamp(2.6rem, 5vw, 5.1rem);
		font-weight: 400;
		line-height: 0.98;
		letter-spacing: -0.035em;
	}

	.contact-copy p:last-child {
		max-width: 54ch;
		color: var(--text-soft);
		line-height: 1.75;
	}

	.contact-actions {
		position: relative;
		z-index: 1;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 1rem;
		padding-bottom: 0.15rem;
	}

	.contact-link {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		min-height: 44px;
		color: var(--text-soft);
		font-size: 0.84rem;
		font-weight: 600;
		transition: color 200ms ease;
	}

	.contact-link:hover {
		color: var(--mint);
	}

	@media (max-width: 800px) {
		.contact-panel {
			grid-template-columns: 1fr;
			align-items: start;
		}

		.contact-actions {
			flex-direction: row;
			flex-wrap: wrap;
			align-items: center;
			gap: 0.85rem 1.3rem;
		}
	}
</style>
