<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import { profile } from '#lib/data/profile';

	const education = profile.education;
</script>

<article class="education-card glass" aria-labelledby="education-title">
	<div class="education-top">
		<p class="eyebrow">Education</p>
		<span class="education-icon" aria-hidden="true">
			<Icon name="graduation" size={21} />
		</span>
	</div>

	<h2 id="education-title">{education.degree}</h2>
	<p class="school">{education.school}</p>

	<dl>
		<div>
			<dt>Period</dt>
			<dd>{education.period}</dd>
		</div>
		<div>
			<dt>GPA</dt>
			<dd>{education.gpa}</dd>
		</div>
	</dl>

	<p class="education-note">{education.note}</p>
</article>

<style>
	.education-card {
		display: grid;
		gap: 0.9rem;
		padding: clamp(1.4rem, 2.4vw, 2rem);
		border-radius: var(--radius-lg);
	}

	.education-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
	}

	.education-icon {
		display: grid;
		place-items: center;
		width: 42px;
		height: 42px;
		border-radius: 14px;
		border: 1px solid var(--glass-border);
		background: rgba(210, 237, 227, 0.07);
		color: var(--mint);
	}

	h2 {
		margin-top: 0.15rem;
		font-family: var(--font-display);
		font-size: clamp(1.8rem, 2.6vw, 2.4rem);
		font-weight: 400;
		line-height: 1.02;
		letter-spacing: -0.025em;
	}

	.school {
		color: var(--mint);
		font-size: 0.9rem;
		font-weight: 600;
		letter-spacing: 0.005em;
	}

	dl {
		display: grid;
		gap: 0.65rem;
		margin-top: 0.25rem;
		padding-top: 1rem;
		border-top: 1px solid rgba(222, 242, 235, 0.09);
	}

	dl div {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 1rem;
	}

	dt {
		color: var(--text-faint);
		font-family: var(--font-mono);
		font-size: 0.64rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
	}

	dd {
		margin: 0;
		color: var(--text-soft);
		font-size: 0.82rem;
		font-weight: 600;
		text-align: right;
	}

	.education-note {
		margin-top: 0.2rem;
		color: var(--text-soft);
		font-size: 0.86rem;
		line-height: 1.72;
	}
</style>
