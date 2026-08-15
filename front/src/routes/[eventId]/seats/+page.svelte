<script>
	import {env} from "$env/dynamic/public";
	import {onMount} from "svelte";
	import {page} from "$app/state";
	import "$lib/style/seats.css";
	import Dialog from "$lib/components/dialog.svelte";
	import Render from "$lib/components/image.svelte";
	let {form} = $props();

	let event = $state([]);
	let errorEvent = $state("");
	let errorMessage  = $state("");

	let eventId = $derived(page.params.eventId);
	
	const address = env.PUBLIC_HTTPS;

	onMount( async() => {
		//e.preventDefault();

		const route = "event/" + eventId;
		try{
			const eventsRoute = new URL( route , address).href;
			const response = await fetch(eventsRoute,{
				credentials: "include"
			});		
			event = await response.json();

			if(!response.ok){
				throw new Error(event.error);
			}

		} catch(error){
			errorEvent = error.message;
		}
	});

	let name = $state("");
	let email = $state("");
	let tickets = $state([]);
	let rMessage = $state([]);
	let details = $state([]);
	let amount = $state([]);
	let purchase = $state();
	let select =$state();
	let cancel =$state();

	function changedSection(section, i){
		console.log(tickets);
		if(details.length > 0 ){
			
			for(var t = 0; t < details.length; t++){
				if(details[t]["sectionID"] != section["ID"] && tickets[i] != 0 && t == details.length-1){
					console.log("working");
					details.push({names: name, email: email, tickets: tickets[i], sectionID: section["ID"]});
					amount.push({sectionID:section["ID"], name: section["name"], amount: section["amount"], ticket: tickets[i]});
					total();
					break;
				}else if(amount[t]["sectionID"] == section["ID"] && tickets[i] != amount[t]["ticket"] && tickets[i] != 0){
					details[t]["tickets"] = tickets[i];
					amount[t]["ticket"] = tickets[i];
					total();
					break;
				} else if(amount[t]["sectionID"] == section["ID"] && tickets[i] == 0) {
					details.splice(t, 1);
					amount.splice(t, 1);
					total();
					break;
				}
			}
		}else if(tickets != 0) {
			details.push({names: name, email: email, tickets: tickets[i], sectionID: section["ID"]});
			amount.push({sectionID: section["ID"], name: section["name"], amount: section["amount"], ticket: tickets[i]});
			total();
		}
		console.log(details);
		console.log(amount);
	}

	function total(){
		let calculation = 0;
		select = 0;
		for(var r = 0; r < amount.length; r++){
			calculation += amount[r]["amount"] * amount[r]["ticket"];
			select += amount[r]["ticket"];
		}
		purchase = calculation;
	}

	let payments = $state("");

	function payment(e){
		e.preventDefault();

		cancel = "";
		payments = "processing";
	}
	async function reserve(){

		for(var t = 0; t < details.length; t++){
			details[t]["name"] = name;
			details[t][email] = email;
		}

		try{
			const seatsRoute = new URL("/event/seat", address).href;

			const response = await fetch(seatsRoute, {
				method:"POST",
				headers:{"Content-Type": "application/json"},
				body: JSON.stringify(details),
				credentials: "include"
			});
			
			const processing = await response.json();
			if(!response.ok){
				throw new Error(processing.error);
			}else{
				rMessage = processing;
			}

		} catch(error){
			errorMessage = error.message;
		} finally{
			cancel = "y";
		}
	}

	let number = $state();
	let pMessage = $state([]);

	async function process(e){
		e.preventDefault();

		await reserve();

		const route = "event/seat/"+ rMessage["seatids"] + "/payment";
		try{
			const processRoute = new URL(route, address).href;

			const response = await fetch(processRoute, {
				method:"POST",
				headers:{"Content-Type": "application/json"},
				body: JSON.stringify({amount: purchase, tickets: select, number: number}),
				credentials: "include"
			});
			
			pMessage = await response.json();
			if(!response.ok){
				throw new Error(pMessage.error);
			}else{

			}

		} catch(error){
			errorMessage += error.message;
		}
	}
</script>

<div class="seats-section">
	{#if !errorEvent}
		<div class="seats">
			<div>
				{#if event["image"]}
					<Render image={event["image"]}/>
				{:else}
					<div class="image">
					</div>
				{/if}
			</div>
			
			<hr>
			<div class="seats-block">
				<div class="event-details">
					<h1 class="seat-title">{event["name"]}</h1>
					<p>Organiser: {event["organiser"]}</p>
					<p>Venue: {event["venue"]}</p>
					<p>On: {event["date"]}</p>
					<p> {event["time"]}</p>

					<p>{event["description"]}</p>
				</div>

				<form onsubmit={payment} class="seats-form">
					<div class = "title"> 
						<h1 class="seat-title">Tickets</h1>
					</div>
					<input class="form-input" type="text" placeholder="Name" bind:value={name} required>
					<input class="form-input" type="email" placeholder="Email" bind:value={email} required>

					{#each event["section"] as section, i}
						<label for="section-{section['ID']}" class="account-label">{section["name"]}</label>
						<input
							id="section-{section['ID']}" 
							class="form-input" 
							type="number" 
							placeholder="{section['amount']} each" 
							bind:value={tickets[i]}
							min="0" 
							oninput={() => changedSection(section, i)}
						/>
					{/each}
					<div class="form-inputs">
						<input class="form-button filter-button" type="submit" value="Total: {purchase}" />
					</div>
				</form>
			</div>
		</div>
	{:else}
		<div>
			<p>Error: {errorEvent}</p>
		</div>
	{/if}

	{#if !errorMessage && payments && !cancel}
		<div class="purchase-section">
			<div class="purchase">
				<form onsubmit={process} class="purchase-form">
					<h1 class="seat-title">Processing</h1>
					<p class="topics">Totals</p>
					{#each amount as t}
						<div class="purchase-items">
							<p>{t["name"]}</p>
							<p>{t["amount"]} per ticket</p>
							<p>{t["ticket"]}</p>
						</div>
					{/each}
					<div>
						<p><span class="topics">Total:</span> {purchase}</p>
					</div>

					<div class="number-section">
						<label for="number" class="purchase-label">Phone:</label>
						<input
							id="number"
							class="form-values texts"
							type="number"
							bind:value={number}
							min="0"
							required
						/>
					</div>

					<div class="form-inputs">
						<input class="form-button checkout-cancel" type="button" value="Cancel" onclick={() => {
						cancel ="y"
						}} >
						<input class="form-button filter-button" type="submit" value="Process" />
					</div>
				</form>
			</div>
		</div>
	{:else if errorMessage}
		<Dialog {errorMessage} />
	{/if}
	
	{#if pMessage["status"]}
		<div class="purchase-section">
			<div class="processed">
				<p>Processed</p>
			</div>
		</div>
	{/if}
</div>