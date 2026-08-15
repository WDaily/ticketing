<script>
	import {env} from "$env/dynamic/public";
	import {goto} from "$app/navigation";
	import "$lib/style/event.css";
	import Dialog from "$lib/components/dialog.svelte";
	import { Custom } from "$lib/package/refresh.js";
	let {form} = $props();


	function fileChange(event){
        const targetImage = event.target.files[0];
        processImage(targetImage);
    }

        let isDragOver = $state(false);
        let previewImage = $state("");
        let fileInput = $state(null);

    function triggerFileInput(){
        if (fileInput) fileInput.click();
    }

    function dragEnter(e){
        e.preventDefault();
        isDragOver = true;
    }

    function dragOver(e){
        e.preventDefault();
        isDragOver = true;
    }

    function dragLeave(){
        isDragOver = false;
    }

    function handleDrop(e){
        e.preventDefault();
        isDragOver = false;

        const file = event.dataTransfer?.files?.[0];

        processImage(file);
    }

    function processImage(imageFile){
        if(!imageFile) return;

        const image = new Image();

        image.src = URL.createObjectURL(imageFile);

        image.onload = function(){
        	const width = this.width;
        	const height = this.height;

        	URL.revokeObjectURL(image.src);

        	if(width < 1080 || height < 1920){
        		errorMessage = `Image should be within size limits. Current is ${width} x ${height}`; 
        	}else{
		        const reader = new FileReader();
		        reader.readAsDataURL(imageFile);
		        reader.onloadend = () =>{
		            poster = reader.result;
		        };
	        }
        }
    }

    function removeImage(e){
        e.stopPropagation();
        poster = "";
        if(fileInput) fileInput.value = "";
    }

	//event
	let event = $state("");
	let organiser = $state("");
	let date = $state("");
	let time = $state("");
	let venue = $state("");
	let total = $state();
	let sectionNumber = $state();


	//let sections = $derived(Array(sectionNumber).fill('').map(() => ({name: "", capacity: 0, amount: 0})));

	let sections = $state([]);
	$effect(() => {
		const current = Number(sectionNumber);

		if(sections.length < current){
			for(let t = sections.length; t < current; t++){
				sections.push({name:"", capacity: 0, amount: 0});
			}
		}else if(sections.length > current){
			sections.length = current;
		}
	});

	let sectionName = $state("");
	let capacity = $state("");
	let amount = $state("");
	let poster = $state();
	let paragraph = $state();

	let rMessage = $state("");
	let errorMessage = $state("");

	const address = env.PUBLIC_HTTPS;

	async function createEvent(e){
		e.preventDefault();

		try{
			const eventRoute = new URL("/user/event", address).href;

			total = 0;
			for(var t = 0; t < sections.length; t++){
				total += sections[t].capacity;
			}

			const response = await Custom(eventRoute, {
				method:"POST",
				headers:{
					"Content-Type" : "application/json",
				},
				body: JSON.stringify({image: poster, name: event, description: paragraph, organiser: organiser, date: date, time: time, venue: venue, capacity: total, section: sections}),
				credentials: "include"
			});
			

			rMessage = await response.json();

			if(response.ok){
				goto("/panel/events");
			}else{
				throw new Error(rMessage.error);
			}

		} catch(error){
			errorMessage += error.message;
		}
	}

</script>
<div class="event-section">
	<div class="account-section">
		<form onsubmit={createEvent} class="account-form">
			<h1 class="title"> Create Event</h1>

			<div class="image-input">
				{#if !poster}
		            <button
		                class="form-group drop-zone"

		                class:drag-over={isDragOver}
		                onclick={triggerFileInput}
		                ondragenter={dragEnter}
		                ondragover={dragOver}
		                ondragleave={dragLeave}
		                ondrop={handleDrop}
		                type="button"
		            >
		                <p class="text"><strong>Drag and Drop your image</strong> here, or click to pick</p>

		                <input name="image" type="file" id="destinationImage" class="file-input" onchange={fileChange} accept="image/*" bind:this={fileInput} >
		            </button>
		        {:else}
		            <div class="preview-container">
		                <button class="remove-btn" onclick={removeImage} type="button">Remove</button>
		                <img src={poster} alt="uploaded file" class="preview-image">
		            </div>
		        {/if}
			</div>
			<label for="event-name" class="account-label">Event Name</label>
			<input 
				name="event"
				type="text"
				id="event-name"
				bind:value={event}
				required
				class="form-input"
			/>

			<label for="paragraph" class="account-label">Description</label>
			<textarea id="paragraph" class="form-input" bind:value={paragraph} placeholder="Write a summary of your event" cols=5>
			</textarea>
			<label for="organiser-name" class="account-label">Organised By</label>
			<input 
				name="organiser"
				type="text"
				id="organiser-name"
				bind:value={organiser}
				required
				class="form-input"
			/>
			<label for="event-date" class="account-label">Date</label>
			<input 
				name="date"
				type="date"
				id="event-date"
				bind:value={date}
				required
				class="form-input"
			/>
			<label for="event-time" class="account-label">Time</label>
			<input 
				name="time"
				type="time"
				id="event-time"
				bind:value={time}
				required
				class="form-input"
			/>
			<label for="event-venue" class="account-label">Venue</label>
			<input 
				name="venue"
				type="text"
				id="event-venue"
				bind:value={venue}
				required
				class="form-input"
			/>

			<label for="event-section" class="account-label">Sections</label>
			<input 
				name="section"
				type="number"
				id="event-section"
				bind:value={sectionNumber}
				min="0"
				max="5"
				required
				class="form-input"
			/>

			{#if sectionNumber > 0}
				{#each sections as section, i}
					<p class ="section-title">Section {i + 1} of {sectionNumber}</p>
					<label for="section-name" class="account-label">Section Name</label>
					<input 
						name="name"
						type="text"
						id="section-name"
						bind:value={section["name"]}
						required
						class="form-input"
					/>
					<label for="section-capacity" class="account-label">Capacity</label>
					<input 
						name="capacity"
						type="number"
						id="section-capacity"
						bind:value={section["capacity"]}
						min="0"
						required
						class="form-input"
					/>

					<label for="section-amount" class="account-label">Amount</label>
					<input 
						name="amount"
						type="number"
						id="section-amount"
						bind:value={section["amount"]}
						min="0"
						required
						class="form-input"
					/>
				{/each}
			{/if}

			<button type="submit" class="account-button">Create</button>
		</form>
	</div>

	{#if errorMessage}
		<Dialog {errorMessage} />
	{/if}
</div>