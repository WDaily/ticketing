export default function getHTML(){
	return`<div class="display-section">
      <form class="edit-form filter-form">
      <div class = "filter-header"> <h1>Filter Events</h1> </div>
       
         <input class="form-values texts" type="text" placeholder="Name" autocomplete>
         <input class="form-values texts" type="text" placeholder="Date" autocomplete>
         <div class="form-inputs">
            <input class="form-button filter-button" type="button" value="Filter" >
         </div>
      </form>
      
      <div class="events-section">
      <div class="view">
         <button class="show-events">View All</button>
      </div>
      <div class="view-section">

      </div>
      <div class ="form-section form-style">
      <div class = "events-display">
         <div class="edit-form edit-style events">
            
          </div>
          <input class="form-button form-cancel" type="button" value="Cancel">
          </div>
      </div>
   </div>
   </div>`;
}

var formValue = document.getElementsByClassName("form-values");

export function clearFields(){
	eventList();

	document.getElementsByClassName("form-section")[0].style.display = "grid";
}

export function formCancel(name){
	if(name.contains("form-cancel")){

		document.getElementsByClassName("events")[0].innerHTML ="";

		document.getElementsByClassName("form-section")[0].style.display = "none";
	} else {
		document.getElementsByClassName("view-section")[0].innerHTML = "";
	}
}

export async function eventsDisplay(){

	var viewSection = document.getElementsByClassName("view-section")[0];
	
	var eventsList = await getEvents();

	if (eventsList == null) {

		viewSection.innerHTML = `<p> EventS list currently unavailable. </p>`;

	} else {
		eventsList.forEach((event) => {
			viewSection.innerHTML += `<div class="display-block">
            <div class="text-display">
               <p><b>${event.name}</b></p>
               <p>by:<i> ${event.organiser}</i></p>
               <p>Amount: ${event.amount}</p>
            </div>
            <div class="icon-display">
               <a href ="/seats" data-path data-event="${event.ID}" class="list-button">Book Seat</a>
            </div>
         </div>`;
		});
	}
}

async function eventList(){ 
	var editForm = document.getElementsByClassName("edit-form")[0];
	var name = formValue[0].value;
	var date = formValue[1].value;

	const eventsList = await filteredEvents(name, date);
	

	if(eventsList == null || name.length < 1){
		
		document.getElementsByClassName("events")[0].innerHTML = `<p> Event unavailable for the picked name and date.</p>`;
	}else{
		eventsList.forEach((eventDetails) =>{
		
			document.getElementsByClassName("events")[0].innerHTML += `
			<div class="display">
			<div class="text-display">
			<h1>${eventDetails.name}</h1>
			<p> ${eventDetails.capacity} </p> <p>${eventDetails.amount}</p>
			</div>
			<div class="icon-display">
			<a href="/seats" class ="events-tile" data-event="${eventDetails.ID}" data-path>Book</a>
			</div>
			</div>`;
		});
	}
	formValue[0].value = "";
	formValue[1].value = "";
}

export async function toSeats(eventId){
	const customDetails = await customEvent(eventId);

	localStorage.setItem('customEvent', JSON.stringify(customDetails));
}




const server = "http://localhost:8050"

async function filteredEvents(name, date){
	try{
		const resp = await fetch(`${server}/events/${name}/${date}`);
		const events = await resp.json();
		return events;
		
	} catch(error){
		console.error("Error occurred:", error);
	}
}

async function customEvent(eventId){
	try{
		const resp = await fetch(`${server}/event/${eventId}`);
		const event = await resp.json();
		return event;
	} catch(error){
		console.error("Error occurred:", error);
	}
}

async function getEvents(){
	try{
		const resp = await fetch(`${server}/events`);
		const eventsList = await resp.json();
		return eventsList;
	} catch(error){
		console.error("Error occurred:", error);
	}
}
