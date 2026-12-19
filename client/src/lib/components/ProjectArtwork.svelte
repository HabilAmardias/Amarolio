<script lang="ts">
	import type { Project } from '#lib/types';

	let { project }: { project: Project } = $props();
</script>

<div
	class="artwork artwork--{project.artwork}"
	style:--accent={project.accent}
	aria-hidden="true"
>
	{#if project.artwork === 'ecosystem'}
		<svg viewBox="0 0 560 350" fill="none" xmlns="http://www.w3.org/2000/svg">
			<circle class="orbit" cx="280" cy="175" r="128" stroke-dasharray="2 8" />
			<circle class="orbit orbit--soft" cx="280" cy="175" r="82" />
			<path class="connector" d="M280 175 105 60M280 175 426 64M280 175 472 172M280 175 376 292M280 175 118 282" />

			<g transform="translate(41 41)">
				<rect class="node" width="113" height="38" rx="19" />
				<text x="56.5" y="24" text-anchor="middle">gateway</text>
			</g>
			<g transform="translate(380 40)">
				<rect class="node" width="90" height="38" rx="19" />
				<text x="45" y="24" text-anchor="middle">amary</text>
			</g>
			<g transform="translate(441 153)">
				<rect class="node" width="78" height="38" rx="19" />
				<text x="39" y="24" text-anchor="middle">auth</text>
			</g>
			<g transform="translate(327 272)">
				<rect class="node" width="101" height="38" rx="19" />
				<text x="50.5" y="24" text-anchor="middle">amarfin</text>
			</g>
			<g transform="translate(64 265)">
				<rect class="node" width="110" height="38" rx="19" />
				<text x="55" y="24" text-anchor="middle">portfolio</text>
			</g>

			<circle class="center-halo" cx="280" cy="175" r="58" />
			<circle class="center-ring" cx="280" cy="175" r="58" stroke="var(--accent)" />
			<text class="art-serif center-letter" x="280" y="174" text-anchor="middle">A</text>
			<text class="tiny center-label" x="280" y="198" text-anchor="middle">amarolio.id</text>
		</svg>
	{:else if project.artwork === 'links'}
		<svg viewBox="0 0 560 350" fill="none" xmlns="http://www.w3.org/2000/svg">
			<rect class="panel" x="36" y="48" width="318" height="66" rx="24" />
			<text class="tiny" x="60" y="73">long url</text>
			<text class="url-text" x="60" y="97">example.com/reports/q4/final...</text>

			<path class="flow" d="M360 83c70-8 116 30 83 72-24 30-61 42-110 50" stroke="var(--accent)" />
			<circle cx="385" cy="79" r="3" fill="var(--accent)" />
			<circle cx="432" cy="112" r="2" fill="var(--accent)" opacity=".55" />
			<circle cx="413" cy="160" r="2.5" fill="var(--accent)" opacity=".7" />

			<rect x="204" y="194" width="318" height="92" rx="31" fill="var(--accent)" />
			<text class="tiny dark-text" x="232" y="222">amary.id</text>
			<text class="short-code dark-text" x="232" y="262">/q8K2m</text>
			<path class="link-arrow dark-stroke" d="M483 239h16m0 0-8-8m8 8-8 8" />

			<rect class="pill" x="56" y="254" width="116" height="36" rx="18" />
			<text class="pill-text" x="114" y="277" text-anchor="middle">expires in 24h</text>
			<rect class="pill" x="398" y="63" width="126" height="36" rx="18" />
			<text class="pill-text" x="461" y="86" text-anchor="middle">Base62 codes</text>
		</svg>
	{:else if project.artwork === 'finance'}
		<svg viewBox="0 0 560 350" fill="none" xmlns="http://www.w3.org/2000/svg">
			<g transform="translate(42 42)">
				<rect class="panel" width="476" height="266" rx="30" />
				<text class="tiny" x="27" y="34">this period</text>
				<text class="art-serif" x="25" y="86">IDR</text>
				<text class="tiny money-note" x="123" y="82">in your timezone</text>
				<line class="rule" x1="27" y1="107" x2="447" y2="107" />

				<g transform="translate(28 135)">
					<rect x="0" y="50" width="30" height="48" rx="8" fill="var(--accent)" opacity=".32" />
					<rect x="45" y="26" width="30" height="72" rx="8" fill="var(--accent)" opacity=".55" />
					<rect x="90" y="6" width="30" height="92" rx="8" fill="var(--accent)" opacity=".9" />
					<text class="tiny" x="0" y="122">day</text>
					<text class="tiny" x="44" y="122">week</text>
					<text class="tiny" x="87" y="122">month</text>
				</g>

				<circle class="donut-track" cx="342" cy="146" r="57" />
				<circle
					cx="342"
					cy="146"
					r="57"
					stroke="var(--accent)"
					stroke-width="12"
					stroke-linecap="round"
					stroke-dasharray="206 359"
					transform="rotate(-90 342 146)"
				/>
				<text class="donut-value" x="342" y="146" text-anchor="middle">totals</text>
				<text class="tiny" x="342" y="166" text-anchor="middle">by category</text>
				<rect class="pill" x="263" y="220" width="158" height="30" rx="15" />
				<text class="pill-text" x="342" y="240" text-anchor="middle">day · week · month</text>
			</g>
		</svg>
	{:else}
		<svg viewBox="0 0 560 350" fill="none" xmlns="http://www.w3.org/2000/svg">
			<g>
				{#each Array(20) as _, index (index)}
					{@const column = index % 5}
					{@const row = Math.floor(index / 5)}
					{@const lit = [0, 3, 7, 8, 11, 12, 13, 16, 18].includes(index)}
					<rect
						class={['vision-cell', { 'vision-cell--lit': lit }]}
						x={32 + column * 66}
						y={46 + row * 66}
						width="54"
						height="54"
						rx="14"
						fill="var(--accent)"
						fill-opacity={lit ? (index === 12 ? 0.92 : 0.3) : 0.055}
						stroke="var(--accent)"
						stroke-opacity={index === 12 ? 1 : 0.16}
					/>
				{/each}
			</g>
			<path class="attention-line" d="M190 154 222 186 205 235 283 250 275 222" stroke="var(--accent)" />

			<line class="rule" x1="427" y1="90" x2="427" y2="259" />
			<text class="tiny" x="455" y="110">position</text>
			<text class="art-serif" x="454" y="163">CPE</text>
			<text class="tiny" x="455" y="224">+ conv stem</text>
			<text class="tiny right-note" x="455" y="255">stability for ViT</text>
			<text class="tiny" x="32" y="322">20 patches / 350 px</text>
		</svg>
	{/if}
</div>

<style>
	.artwork {
		position: relative;
		isolation: isolate;
		overflow: hidden;
		width: 100%;
		aspect-ratio: 16 / 10;
		border: 1px solid rgba(219, 240, 232, 0.11);
		border-radius: 23px;
		background:
			radial-gradient(ellipse at 50% 42%, rgba(211, 239, 228, 0.105), transparent 58%),
			linear-gradient(145deg, rgba(22, 49, 42, 0.8), rgba(7, 20, 17, 0.92));
	}

	.artwork::before {
		content: '';
		position: absolute;
		inset: 0;
		z-index: 0;
		background-image: radial-gradient(rgba(222, 242, 235, 0.24) 0.65px, transparent 0.8px);
		background-size: 15px 15px;
		opacity: 0.4;
		mask-image: radial-gradient(ellipse at 50% 50%, black, transparent 80%);
		-webkit-mask-image: radial-gradient(ellipse at 50% 50%, black, transparent 80%);
	}

	svg {
		position: relative;
		z-index: 1;
		display: block;
		width: 100%;
		height: 100%;
	}

	text {
		font-family: var(--font-mono);
		fill: var(--text);
		font-size: 10px;
		letter-spacing: 0.03em;
	}

	.tiny {
		fill: var(--text-faint);
		font-size: 8px;
		letter-spacing: 0.13em;
		text-transform: uppercase;
	}

	.art-serif {
		font-family: var(--font-display);
		font-size: 44px;
		font-weight: 400;
		letter-spacing: -0.03em;
		text-transform: none;
	}

	.orbit {
		stroke: rgba(212, 239, 229, 0.17);
		stroke-width: 1;
	}

	.orbit--soft {
		stroke: rgba(212, 239, 229, 0.08);
	}

	.connector {
		stroke: var(--accent);
		stroke-opacity: 0.27;
		stroke-width: 1;
		stroke-dasharray: 2 7;
	}

	.node {
		fill: rgba(6, 20, 17, 0.82);
		stroke: rgba(220, 241, 233, 0.17);
	}

	.center-halo {
		fill: var(--accent);
		fill-opacity: 0.08;
	}

	.center-ring {
		stroke-width: 1.25;
		stroke-opacity: 0.55;
	}

	.center-letter {
		fill: var(--accent);
		font-size: 67px;
		letter-spacing: 0;
	}

	.center-label {
		fill: var(--text-soft);
	}

	.panel {
		fill: rgba(7, 22, 18, 0.72);
		stroke: rgba(222, 242, 235, 0.16);
	}

	.url-text {
		fill: var(--text-soft);
		font-size: 13px;
	}

	.flow {
		stroke-opacity: 0.72;
		stroke-width: 1.4;
		stroke-dasharray: 3 7;
		stroke-linecap: round;
	}

	.short-code {
		font-family: var(--font-display);
		font-size: 40px;
		letter-spacing: -0.03em;
	}

	.dark-text {
		fill: #112019;
	}

	.dark-stroke {
		stroke: #112019;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.pill {
		fill: rgba(9, 27, 22, 0.7);
		stroke: rgba(222, 242, 235, 0.18);
	}

	.pill-text {
		fill: var(--text-soft);
		font-size: 9px;
		letter-spacing: 0.03em;
	}

	.link-arrow {
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.rule {
		stroke: rgba(222, 242, 235, 0.12);
		stroke-width: 1;
	}

	.money-note {
		fill: var(--amber);
	}

	.donut-track {
		stroke: rgba(221, 240, 233, 0.12);
		stroke-width: 12;
	}

	.donut-value {
		font-family: var(--font-display);
		font-size: 25px;
		letter-spacing: -0.02em;
	}

	.vision-cell {
		transition: fill-opacity 300ms ease;
	}

	.vision-cell--lit {
		filter: drop-shadow(0 0 10px rgba(194, 216, 166, 0.22));
	}

	.attention-line {
		stroke-width: 1.1;
		stroke-opacity: 0.55;
		stroke-dasharray: 2 6;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.right-note {
		fill: var(--text-soft);
	}
</style>
