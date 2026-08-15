<script>
	import {env} from "$env/dynamic/public";
	import {onMount} from "svelte";

	import {page} from "$app/state";
	import "$lib/style/analytics.css";
	import Progress from "$lib/components/progress.svelte";
	import { Custom } from "$lib/package/refresh.js";

	import {Plot, BarY, RuleY, Line, Text} from "svelteplot";
	let {form} = $props();

	let uMessage = $state([]);
	let errorMessage = $state("");

	let eventId = $derived(page.params.eventId);
	
	const address = env.PUBLIC_HTTPS;

	onMount( async() => {
		const route = "user/event/"+eventId+"/tickets";
		try{
			const eventsRoute = new URL(route, address).href;
			const response = await Custom(eventsRoute,{
				headers: {},
				credentials: "include"
			});		
			uMessage = await response.json();

			if(!response.ok){
				throw new Error(uMessage.error)
			}

		} catch(error){
			errorMessage = error.message;
		}

		progress();
		ticket();
	});

	let total = $state();
	let current = $state();


	function progress(){
		total = 0;
		current = 0;
		for(var t = 0; t < uMessage.length; t++){
			total += uMessage[t]["capacity"] * uMessage[t]["amount"];
			current += TotalTicketsperSection(uMessage[t]["seats"]) * uMessage[t]["amount"];
		}
	}

	function TotalTicketsperSection(section){
		let ttps = 0;
		for(var q = 0; q < section.length; q++){
			ttps += section[q]["tickets"];
		}

		return ttps;
	}

	let tickets = $state([]);
	let booking = $state([]);

	function ticket(){
		const items = [];
		for(var t = 0; t < uMessage.length; t++){
			const percentage = Math.min(Math.max((TotalTicketsperSection(uMessage[t]["seats"]) /uMessage[t]["capacity"])*100, 0), 100).toFixed(1);


			tickets.push({section: uMessage[t]["name"], tickets: Number(percentage)});

			for(var b = 0; b < uMessage[t]["seats"].length; b++){

				items.push({tickets: uMessage[t]["seats"][b]["tickets"], time: new Date(uMessage[t]["seats"][b]["createdAt"]).toISOString()});
			}
		}

		const map = new Map();

		for(const value of items){
			const current = map.get(value.time) || 0;
			map.set(value.time, current + value.tickets/*, value.time*/);
		}

		booking = Array.from(map, ([time, tickets/*, time*/]) => ({time: new Date(time), tickets/*, time*/}));
		console.log(items);
		console.log(booking);
	}
</script>

<div class="analytics-section">
	{#if !errorMessage}
		<h1 class="analytics-title">Events</h1>
		<div class="progress-block">
			<div class="progress">
				<Progress maximum={total} value={current} name="Amount" size=150 width=21 />
			</div>

			<div class="sections-block">
				<h1 class="other-title">Sections</h1>
				<div class="sections">
					{#each uMessage as section}
						<Progress maximum={section["amount"]*section["capacity"]} value={TotalTicketsperSection(section["seats"])*section["amount"]} name={section["name"]} size=100 width=21 />
					{/each}
				</div>
			</div>
		</div>
		<div class="progress-charts">
			<div class="progress-chart">
				<h1 class="other-title">Tickets Selling Rate</h1>

				<Plot x={{label: "Section"}} y={{label: "ticket selling rate (%)", domain: [0, 100]/*, ticks: [0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100]*/}} /*maxWidth="100px"*/>
					<RuleY data={[0]}/>
					<BarY data={tickets} x="section" y="tickets" fill="teal"/>

					<Text data={tickets} x="section" y="tickets" text="tickets" lineAnchor="bottom" dy={-5} />
				</Plot>

			</div>

			<div class="progress-chart">
				<h1 class="other-title">Time Tickets Sold</h1>

				<Plot x={{label: "Time"}} y={{label:"Tickets"}} /*maxWidth="150px"*/>
					<Line data={booking} x="time" y="tickets" />
				</Plot>
			</div>
		</div>
	{:else}
		<div class="error-container">
			<p class="error-message">{errorMessage}</p>
		</div>
	{/if}
</div>