<script>
	import {env} from "$env/dynamic/public";
	import {goto} from "$app/navigation";
	import Dialog from "$lib/components/dialog.svelte";
	let {form} = $props();

	let email = $state("");
	let password = $state("");

	let rMessage = $state("");
	let errorMessage = $state("");

	const address = env.PUBLIC_HTTPS;

	async function login(e){
		e.preventDefault();

		try{
			const loginRoute = new URL("/login", address).href;

			const response = await fetch(loginRoute, {
				method:"POST",
				headers:{"Content-Type" : "application/json"},
				body: JSON.stringify({email: email, password: password}),
				credentials: "include"
			});
			

			const rMessage = await response.json();
			if(response.ok){
				localStorage.setItem("Token", rMessage.token);
				goto("/panel/event");
			}else{
				throw new Error(rMessage.error);
			}

		} catch(error){
			errorMessage += error.message;
		}
	}

</script>

<div class="account-section">
	<form onsubmit={login} class="account-form">
		<h1 class="title">Login</h1>
		<label for="email" class="account-label">Email</label>
		<input 
			name="email"
			type="email"
			id="email"
			bind:value={email}
			required
			class="form-input"
		/>
		<label for="password" class="account-label">Password</label>
		<input 
			name="password"
			type="password"
			id="password"
			bind:value={password}
			required
			class="form-input"
		/>

		<button type="submit" class="account-button">Login</button>
	</form>
	<p><a href="/account">Create Account</a> if account doesn't exist.</p>

	{#if errorMessage}
		<Dialog {errorMessage} />
	{/if}
</div>