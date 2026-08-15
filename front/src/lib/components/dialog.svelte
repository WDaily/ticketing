<script>
	import "$lib/style/events.css";

	let {errorMessage} = $props();

</script>


<div class ="form-section">
	<div class = "events-display">
		<div class="edit-form edit-style events">
			<p>{errorMessage}</p>
		</div>
		<input class="form-button form-cancel" type="button" value="Cancel" onclick={() => {errorMessage = ""}}>
	</div>
</div>

<style>
	.form-section{
		display:grid;
		place-items: center;
		justify-items: center;
		align-content:center;
		position:fixed;
		height:100%;
		width:100%;
		top:0;
		left:0;
		background-color:rgba(0,0,0,0.5);
		/*display:none;*/
	}

	.events-display{
		width: fit-content;
		border:1px solid;
		background-color: ivory;
		border-radius:10px;
	}

	.events{
		width:fit-content;
		border:none;
		margin: 5px;
		padding: 5px;
	}

	.form-cancel{
		margin:10px;
	}
</style>