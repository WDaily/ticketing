<script>
	import {env} from "$env/dynamic/public";
	import {onMount} from "svelte";

	import "$lib/style/display.css";
	import Render from "$lib/components/image.svelte";
	import { Custom } from "$lib/package/refresh.js"
	let {form} = $props();

	let uMessage = $state([]);
	let errorMessage = $state("");

	const address = env.PUBLIC_HTTPS;

	onMount( async() => {
		try{
			const eventsRoute = new URL("/user/events", address).href;
			const response = await Custom(eventsRoute,{
				headers:{},
				credentials: "include"
			});		
			uMessage = await response.json();

			if(!response.ok){
				throw new Error(uMessage.error)
			}

		} catch(error){
			errorMessage += error.message;
		}
	});
</script>

<div class="events-section">
	{#if !errorMessage}
		<div class="created-events">
			<h1 class="events-title">Events</h1>
			<div class="user-events">
				{#each uMessage as event}
					<div class="event">
						{#if event["image"]}
							<Render image={event["image"]}/>
						{:else}
							<div class="image">
							</div>
						{/if}
						<div class="event-block">
							<div class="event-details">
								<p class="event-title">Event Information</p>
								<p class="event-field">{event["name"]}</p>
								<p class="event-field">Organised by: {event["organiser"]}</p>
								<p class="event-field">Venue: {event["venue"]}</p>
								<p class="event-field">Date: {event["date"]}</p>
							</div>

							<div class="event-actions">
								<a href="/panel/events/analytics/{event['ID']}" class="event-analytics">Analytics</a>
							</div>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{:else}
		<div class="response">
			<p>error: {errorMessage}</p>
		</div>
	{/if}
</div>