<script>
	import {Spring} from "svelte/motion";
	let {maximum, value, name, size, width} = $props();
	let color = $state("teal");


	let radius = $derived((size-width)/2);
	let circumference = $derived((radius*2)*Math.PI);

	let percentage = $derived((Math.min(Math.max((value/maximum)*100, 0), 100)).toFixed(1));

	let animation = new Spring(Number(percentage), {
		stiffness: 0.05,
		damping: 0.5
	});

	$effect(() => {
		animation.target = percentage;
	});

	let outer = $derived(circumference - (animation.current/100)*circumference);

</script>

<div class="progress-section">
	<h1 class="progress-title">{name}</h1>
	<svg width={size} height={size} viewBox="0 0 {size} {size}">
		<circle 
			class="circle"
			cx={size / 2}
			cy={size / 2}
			r={radius}
			stroke-width={width}
			fill="transparent"
			stroke="#EBF3F1"
		/>
		<circle
			class="progress"
			cx={size / 2}
			cy={size / 2}
			r={radius}
			stroke={color}
			stroke-width={width}
			stroke-dasharray={circumference}
			stroke-dashoffset={outer}
			stroke-linecap="round"
			fill="transparent"
		/>

		<text x={size / 2} y={size/2} text-anchor="middle" class="progress-text">
			{percentage}%
		</text>
	</svg>

	<div class="titles">
		<p>{name}</p>
	</div>

</div>

<style>

	.progress-section{
		display: grid;
		place-items: center;
		margin: 1px;
	}

	svg{
		transform: rotate(-90deg);
		transform-origin: center;
	}

	.circle{
		fill: transparent;
	}

	.progress{

	}

	.progress-text{
		transform: rotate(90deg);
		transform-origin: center;
		font-weight: bold;
	}

	.progress-title{
		color: black;
		font-size: larger;
		margin: 0;
	}

</style>