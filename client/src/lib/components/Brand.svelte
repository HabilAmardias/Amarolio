<a class="brand" href="/">
	<span class="brand-mark" aria-hidden="true">A</span>
	<span class="brand-type">
		<span class="brand-name">Amarolio</span>
		<span class="brand-sub">Muhammad Habil</span>
	</span>
</a>

<style>
	.brand {
		display: inline-flex;
		align-items: center;
		gap: 0.7rem;
		min-height: 44px;
		border-radius: 999px;
		padding: 0.15rem 0.5rem 0.15rem 0.2rem;
		color: var(--text);
	}

	.brand-mark {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border: 1px solid rgba(221, 242, 234, 0.22);
		border-radius: 13px;
		background:
			linear-gradient(145deg, rgba(183, 227, 211, 0.22), rgba(183, 227, 211, 0.05)),
			rgba(183, 227, 211, 0.05);
		box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.18);
		color: var(--mint);
		font-family: var(--font-display);
		font-size: 1.35rem;
		font-weight: 500;
		line-height: 1;
		transition: transform 250ms var(--ease-out);
	}

	.brand:hover .brand-mark {
		transform: rotate(-5deg) translateY(-1px);
	}

	.brand-type {
		display: grid;
		gap: 0.05rem;
		line-height: 1.1;
	}

	.brand-name {
		font-family: var(--font-display);
		font-size: 1.13rem;
		font-weight: 500;
		letter-spacing: -0.015em;
	}

	.brand-sub {
		font-family: var(--font-mono);
		font-size: 0.57rem;
		letter-spacing: 0.11em;
		text-transform: uppercase;
		color: var(--text-faint);
	}
</style>
