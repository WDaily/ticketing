<script>
	import {env} from "$env/dynamic/public";
	import {goto} from "$app/navigation";
	import Dialog from "$lib/components/dialog.svelte";
	let {form} = $props();

	let username = $state("");
	let email = $state("");
	let password = $state("");
	let cpassword = $state("");

	let rMessage = $state("");
	let errorMessage = $state("");

	const address = env.PUBLIC_HTTPS;

	async function createAccount(e){
		e.preventDefault();

		if (password != cpassword){
			errorMessage += "password and confirm password must be the same";
		}

		try{
			const accountRoute = new URL("/create", address).href;

			const response = await fetch(accountRoute, {
				method:"POST",
				headers:{"Content-Type" : "application/json"},
				body: JSON.stringify({name: username, email: email, password: password}),
				credentials: "include"
			});
			
			const rMessage = await response.json();
			if(response.ok){ 	
				goto("/login");	
			}else{
				throw new Error(rMessage.error);
			}


		} catch(error){
			errorMessage += error.message;
		}
	}

</script>

<div class="account-section">
	<form onsubmit={createAccount} class="account-form">
		<h1 class="title">Create Account</h1>
		<label for="username" class="account-label">Username</label>
		<input 
			name="username"
			type="text"
			id="username"
			bind:value={username}
			required
			class="form-input"
		/>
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
		<label for="retry-password" class="account-label">Confirm Password</label>
		<input 
			name="cpassword"
			type="password"
			id="retry-password"
			bind:value={cpassword}
			required
			class="form-input"
		/>
		<button type="submit" class="account-button">Create Account</button>
	</form>
	<p>Already have an account? <a href="/login">Login</a> instead</p>
	{#if errorMessage}
		<Dialog {errorMessage} />
	{/if}
</div>