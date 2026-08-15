<script>
	import { page } from "$app/stores";
	let { children } = $props();
	import "$lib/style/panel.css";

	const isActive = (href) => {
		return $page.url.pathname === href;
	};
</script>

<div class="panel">
	<div class="panel-section">
		<h1 class="panel-title">Panel</h1>
		<div class="panel-routes"> 
			<a class="routes" class:active={isActive("/panel/event")} href="/panel/event">Create Event</a>
			<a class="routes" class:active={isActive("/panel/events")} href="/panel/events">Events</a>
		</div>
	</div>

	{@render children()}
</div>