import {default as events, eventsDisplay, formCancel, clearFields, toSeats} from "./event.js";
import {default as seats, addseat, formRemove, bookingForm, bookSeat} from "./seats.js";
import receipt from "./receipt.js";

const router = async () => {
	const routes = [
		{pathName:"/event", page:events},
		{pathName:"/seats", page:seats},
		{pathName:"/receipt", page:receipt}
	];

	const routeMatches = routes.map(route => {
		return{
			route:route,
			isMatch: location.pathname === route.pathName
		};
	});

	let match = routeMatches.find(routeMatch => routeMatch.isMatch);

	if (!match){
		match = {
			route: routes[0],
			isMatch: true
		};
	}

	const page = match.route.page;

	document.querySelector(".main-section").innerHTML = page();
};

window.addEventListener("popstate", router);

document.addEventListener("DOMContentLoaded", () => {
	document.body.addEventListener("click", event =>{

		var eventTarget = event.target;

		if (eventTarget.matches("[data-path]")){
			event.preventDefault();
			navigate(event.target.href);
		}

		if (eventTarget.classList.contains("filter-button")){
			clearFields();
			}

		if (eventTarget.classList.contains("events-tile")){
			var eventId = event.target.getAttribute("data-event");
			toSeats(eventId);
			formCancel(eventTarget.classList);
		}

		if (eventTarget.classList.contains("list-button")){
			var eventId = event.target.getAttribute("data-event");
			toSeats(eventId);
			formCancel(eventTarget.classList);
		}

		if (eventTarget.classList.contains("form-cancel")){
			formCancel(eventTarget.classList);
		}

		if (eventTarget.classList.contains("event-button")){
			addseat();
		}

		if (eventTarget.classList.contains("proceed-Button")){
			bookingForm();
		}

		if (eventTarget.classList.contains("seat")){
			bookSeat(event.target);
		}

		if (eventTarget.classList.contains("show-events")){
			eventsDisplay();
		}

		if (eventTarget.classList.contains("seats-cancel")){
			formRemove(0);
		}

		if (eventTarget.classList.contains("checkout-cancel")){
			formRemove(1);
		}

	});
});

const navigate = path => {
	history.pushState(null,null,path);
	router();
}