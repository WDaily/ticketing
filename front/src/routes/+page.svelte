<script>
	import {env} from "$env/dynamic/public";
	import {onMount} from "svelte";
	import "$lib/style/events.css";
	import Dialog from "$lib/components/dialog.svelte";
	import Render from "$lib/components/image.svelte";
	let {form} = $props();

	let rMessage = $state("");
	let events = $state([]);
	let errorMessage = $state("");

	const address = env.PUBLIC_HTTPS;

	onMount( async() => {
		try{
			const eventsRoute = new URL("/events", address).href;
			const response = await fetch(eventsRoute,{
				credentials: "include"
			});		

			const rMessage = await response.json();
			if(!response.ok){
				throw new Error(rMessage.error);
			}else{
				events = rMessage;
			}

		} catch(error){
			errorMessage = error.message;
		}
	});

	let name = $state("");
	let date = $state("");

	async function filter(e){
		e.preventDefault();

		try{
			const filterRoute = new URL("/events/${name}/${date}", address).href;
			const response = await fetch(filterRoute, {
				credentials: "include"
			});
			
			const rMessage = await response.json();
			if(!response.ok){
				throw new Error(rMessage.error);
			}else{
				events = rMessage;
			}

		} catch(error){
			errorMessage = error.message;
		}
	}
</script>
<div class="main-section">
	<div class="display-section">
		<form onsubmit={filter} class="edit-form filter-form">
			<div class = "filter-header"> <h1>Filter Events</h1> </div>

			<div class="filter-inputs">      
				<input class="form-values texts" type="text" placeholder="Name" bind:value={name} required>
				<input class="form-values texts" type="text" placeholder="Date" bind:value={date} required>
			</div>

			<div class="form-inputs">
				<button class="form-button filter-button" type="submit"> Filter </button>
			</div>
	     </form>
	      
		<div class="events-section">
			{#if !errorMessage}
				<div class="view-section">
					{#each events as event}
						<div class="display-block">
							{#if event["image"]}
								<Render image={event["image"]}/>
					        {:else}
								<div class="image">
									<p>advertisement</p>
								</div>
							{/if}


							<div class="display-event">
								<div class="text-display">
									<p><b>{event["name"]}</b></p>
									<p class="event-field">Date: {event["date"]}</p>
									<p class="event-field">Time: {event["time"]}</p>
									<p class="event-field">Venue: {event["venue"]}</p>
									<p class="event-field">by: <i>{event["organiser"]}</i></p>
								</div>

								<div class="icon-display">
									<a href ="/{event['ID']}/seats" class="list-button">Book Seat</a>
								</div>
							</div>
						</div>
					{/each}
				</div>
			{:else}
			
				{#if events.length > 0}
					<Dialog {errorMessage} />
				{:else}
					<p>{errorMessage}</p>
				{/if}
			{/if}
		</div>
	</div>
</div>