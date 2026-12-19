<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import { profile } from '#lib/data/profile';
</script>

<section class="hero" aria-labelledby="hero-title">
	<div class="container hero-grid">
		<div class="hero-copy">
			<p class="eyebrow hero-eyebrow">{profile.headline}</p>

			<h1 id="hero-title">
				<span class="hero-title-main">
					<span class="title-chunk">I look closely</span>
					<span class="title-chunk">at how software</span>
					<span class="title-chunk">works.</span>
				</span>
				<span class="hero-title-accent">
					<span class="title-chunk">Then I look for</span>
					<span class="title-chunk">where it breaks.</span>
				</span>
			</h1>

			<div class="hero-lower">
				<p class="hero-lede">{profile.intro}</p>

				<div class="hero-side">
					<div class="hero-actions">
						<a class="btn btn--primary" href="/projects">
							See selected work
							<Icon name="arrow-right" size={18} />
						</a>
						<a class="btn btn--ghost" href="/experience">Experience</a>
					</div>

					<p class="hero-current">
						<span class="status-dot" aria-hidden="true"></span>
						<span class="hero-current-label">Now</span>
						<span>{profile.current.role} · {profile.current.org}</span>
					</p>
				</div>
			</div>
		</div>
	</div>
</section>

<style>
	.hero {
		position: relative;
		isolation: isolate;
		padding-block: clamp(3.6rem, 7vw, 6.8rem) 0;
	}

	.hero::before {
		position: absolute;
		top: 8%;
		right: -14vw;
		z-index: -1;
		width: min(52vw, 640px);
		aspect-ratio: 1;
		border: 1px solid rgba(181, 226, 211, 0.12);
		border-radius: 50%;
		box-shadow:
			0 0 0 38px rgba(183, 227, 211, 0.022),
			0 0 0 76px rgba(183, 227, 211, 0.015);
		content: '';
		pointer-events: none;
	}

	.hero-grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
	}

	.hero-copy {
		display: grid;
		gap: clamp(1.1rem, 1.9vw, 1.6rem);
	}

	.hero-eyebrow {
		color: var(--mint);
	}

	h1 {
		display: grid;
		gap: 0.075em;
		font-family: var(--font-display);
		font-size: clamp(3.05rem, 6.4vw, 6.75rem);
		font-weight: 400;
		line-height: 0.93;
		letter-spacing: -0.041em;
		text-wrap: balance;
	}

	.hero-title-accent {
		padding-left: clamp(0.35rem, 2.1vw, 1.65rem);
		color: var(--mint);
		font-style: italic;
	}

	.hero-lower {
		display: grid;
		grid-template-columns: minmax(0, 1.25fr) minmax(220px, 0.55fr);
		align-items: end;
		gap: clamp(2rem, 5vw, 5.5rem);
		margin-top: 0.45rem;
	}

	.hero-lede {
		max-width: 59ch;
		color: var(--text-soft);
		font-size: clamp(1rem, 1.33vw, 1.075rem);
		line-height: 1.82;
	}

	.hero-side {
		display: grid;
		align-content: end;
		gap: 1rem;
	}

	.hero-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
	}

	.hero-current {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.45rem 0.68rem;
		color: var(--text-faint);
		font-size: 0.72rem;
		font-weight: 600;
		line-height: 1.65;
	}

	.hero-current-label {
		color: var(--mint);
		font-family: var(--font-mono);
		font-size: 0.6rem;
		letter-spacing: 0.12em;
		text-transform: uppercase;
	}

	.status-dot {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--mint);
		box-shadow: 0 0 0 3px rgba(183, 227, 211, 0.1);
	}

	@media (prefers-reduced-motion: no-preference) {
		.hero-copy > * {
			animation: hero-rise 720ms var(--ease-out) both;
		}

		.hero-copy > :nth-child(1) {
			animation-delay: 80ms;
		}

		.hero-copy > :nth-child(2) {
			animation-delay: 140ms;
		}

		.hero-copy > :nth-child(3) {
			animation-delay: 210ms;
		}
	}

	@keyframes hero-rise {
		from {
			opacity: 0;
			transform: translateY(18px);
		}

		to {
			opacity: 1;
			transform: translateY(0);
		}
	}

	@media (max-width: 900px) {
		.hero {
			padding-top: clamp(2.8rem, 7vw, 4.5rem);
		}

		.hero::before {
			right: -34vw;
			width: 80vw;
		}

		.hero-lower {
			grid-template-columns: 1fr;
			gap: 1.6rem;
		}
	}

	@media (max-width: 520px) {
		.hero::before {
			display: none;
		}

		h1 {
			font-size: clamp(2.75rem, 13vw, 3.75rem);
		}

		.title-chunk {
			display: block;
		}

		.hero-title-accent {
			padding-left: 0.2rem;
		}
	}
</style>
