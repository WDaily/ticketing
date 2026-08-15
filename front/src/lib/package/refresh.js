import {goto} from "$app/navigation";
import {env} from "$env/dynamic/public";

const address = env.PUBLIC_HTTPS;

const t = new URL("/refresh", address).href;

export async function Custom(route, options = {}){
	const token = localStorage.getItem("Token");
	options.headers = {
		"Authorization": `Bearer ${token}`,
		...options.headers
	};
	console.log("starting");
	let response = await fetch(route, options);
	
	if(response.status == 401){

		const r = await fetch(t, {
			credentials: "include"
		});

		console.log("retried");

		const message = await r.json();

		if(r.ok){
			localStorage.setItem("Token", message.token);
			options.headers["Authorization"] = `Bearer ${message.token}`;
			response = await fetch(route, options);
		}else{
			goto("/login");
		}
	}

	return response;
}