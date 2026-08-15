<script>
	import favicon from '$lib/assets/favicon.svg';
	import { env } from "$env/dynamic/public";
	import Footer from "$lib/components/footer.svelte";
	import { Storage } from "$lib/package/memory.svelte.js";
	 
	import "../app.css";

	import { page } from "$app/stores";
	import { goto } from "$app/navigation";

	let { children } = $props();

	const current = $derived($page.url.pathname);

	$effect(() => {
		const login = Storage.Login;
		const route = current.startsWith("/panel");

		if(!login && route){
			goto("/login");
		}
	});

	const address = env.PUBLIC_HTTPS;

	async function Logout(e){
		e.preventDefault();

		try{
			const logoutRoute = new URL("/logout", address).href;

			const response = await fetch(logoutRoute,{
				method:"POST",
				credentials: "include"
			});

			const message = response.json();

			if(response.ok || response.status == 400){
				goto("/");
			}else{
				throw new Error(message.error);
			}
		}catch(err){
			console.log(err.message);
		}finally{
			Storage.Login = false;
		}
	}

</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<header class="header">
	<h1 class="brand">tickets</h1>
	{#if Storage.Login}
		<button type="button" class="header-title" onclick={Logout}>Logout</button>
	{:else}
		<a class="header-title" href="/login">Create Event</a>
	{/if}
</header>

{@render children()}

<Footer/>