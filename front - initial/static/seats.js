export default function getHTML(){
    loadSeats();

    return`
    <div class ="eventArea">

      <!--seat distribution-->
      <div class="event">
      <div><p class="stage-text">Stage</P></div>
      <svg width="100%" height = "150">
            <path d="M10 80 Q 95 10 180 80" stroke ="black" fill="transparent"/>
        </svg>
        
        <div class ="event-seats">

        </div>
      </div>
      <div class="description">
         <div class="description-block">
            <div class="seat description-seat">    
            </div>
            <p class="description-text">Unoccupied</p>
         </div>
         <div class="description-block">
            <div class="seat select description-seat">
            </div>
            <p class="description-text">Selected</p>
         </div>
         <div class="description-block">
            <div class="seat booked description-seat">
            </div>
            <p class="description-text">Booked</p>
         </div>
      </div>
   </div>

    <div class="proceed">
      <button class="proceed-Button" >Proceed</button>
   </div>
   <p class="seatFunction"> </p>

   <!--booking form/s-->
   <div class ="form-section">
      <form class="edit-form edit-style">
         <h2 class = "form-title"> Details</h2>
         <div class="input-section">
         </div>
         <div class="form-inputs">
            <input class="form-button seats-cancel" type="button" value="Cancel">
            <input class="form-button event-button" value ="Proceed" type="button">
         </div>
      </form>
   </div>

   <!-- payment form to have seats, amount, number, options. Diffrent file-->
   <!--payment form-->

   <div class = "form-section">
      <div class ="checkout-group">
      </div>
   </div>`;
}

var editForm = document.getElementsByClassName("edit-form")[0];

async function loadSeats(){

    const customList = JSON.parse(localStorage.getItem('customEvent'));

    const seatsList = await getSeats(customList.eventId);

    localStorage.setItem('amount', customList.amount);
    localStorage.setItem('eventId', customList.eventId);

    seatBuilder(customList.capacity);
    seatDistribution(seatsList);
}

export function bookingForm(){
    var inputSection = document.getElementsByClassName("input-section")[0];
    
    if(pickedSeats.length > 1){
        pickedSeats.forEach((pickedSeat) => {
            inputSection.innerHTML += bookingTemplate(pickedSeat);
        });
    }else{
        inputSection.innerHTML = bookingTemplate(pickedSeats[0]);
    }

    displaySection(0);
}

function bookingTemplate(seat){
    return`<div class ="input-tile">
    <p><b>Selected Seat</b></p>
    <p class="form-values picked-seat">${seat}</p>
    <input class="form-values texts full-name" type="text" placeholder="Full Name">
    </div>`
}

function displaySection(i){
    document.getElementsByClassName("form-section")[i].style.display = "grid";
}

export function formRemove(i){
    if (i == 0) {
        document.getElementsByClassName("input-section")[0].innerHTML ="";
    }
    document.getElementsByClassName("form-section")[i].style.display = "none";
}

var seatArray = [];

var rows = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
var column = 1;
var rowIndex = 0;

function seatBuilder(capacity){
    console.log("capacity", capacity)

    for(var i = 0; i <= capacity; i++){
        if (column < 5){
            seatArray.push(rows[rowIndex]+column);
            column += 1;
        }else{
            column = 1;
            rowIndex += 1;
        }
    }
}

const pickedSeats = [];

function seatDistribution(seats){
    var event = document.getElementsByClassName("event-seats")[0];
    for (var i = 0; i < seatArray.length; i++){

        if(seatArray[i] == seatArray[0] || seatArray[i][1] == 1){
            var seatRow = document.createElement("div");
            seatRow.classList.add("seat-row"); 

            seatRow.classList.add(seatArray[i][0]);
            event.append(seatRow);
        }

        var seatPosition = seatArray[i][1];

        if(seatPosition % 2 == 1){
            var seatPair = document.createElement("div");
            seatPair.classList.add("seat-pair");
            seatRow.appendChild(seatPair);
        }

        var seatIndividual = document.createElement("div");
        seatIndividual.classList.add("seat");
        seatIndividual.textContent = seatArray[i];

        for (var t = 0; t < seats.length; t++){

            if(seatArray[i] == seats[t].seatNo){
                seatIndividual.classList.add("booked");
            }
        }
        seatPair.appendChild(seatIndividual);

        if (i == 20 && seatArray[i][1] == 4) {
            var seatPath = document.createElement("div");
            seatPath.classList.add("seat-path");
            coach.append(seatPath);
        }
    }
}


export function bookSeat(seat){

    if(!seat.classList.contains("select") && !seat.classList.contains("booked")){
        seat.classList.add("select");
        pickedSeats.push(seat.textContent);
    }
    else if(seat.classList.contains("select")){
        seat.classList.remove("select");

        for (var i = 0; i < pickedSeats.length; i++) {
            if (pickedSeats[i] == seat.textContent) {
                pickedSeats.splice(i,1);
            }
        }
    }
}

function setDetails(event){
    document.getElementsByClassName("eventArea")[0].innerHTML = `<p>${event.seatNo}</p>`;

}

export async function addseat(){
    const eventId = localStorage.getItem('eventId');
    var seatDetails = [];

    console.log("picked seats: ", pickedSeats);

    for(var i = 0; i < pickedSeats.length; i++){

        var names = document.getElementsByClassName("full-name")[i].value;
        var status = "selected"
            
        var  position = document.getElementsByClassName("picked-seat")[i].innerText;

        const seat = {passangerNames: names, booked: status, seatNo: position};
        const seatResponse = await addSeat(eventId, seat);

        seatDetails.push(seatResponse.Id);
    }

    var seatIds = seatDetails.join("-");

    paymentItems(seatIds);

    formRemove(0);
}

var paymentItem = document.getElementsByClassName("checkout");

function paymentItems(seatId){
    var amount = localStorage.getItem("amount");

    var total = pickedSeats.length * amount;
    displaySection(1);

    if (amount != 0){ 
        document.getElementsByClassName("checkout-group")[0].innerHTML = 
        `<form class="edit-form checkout-form" >
        <h2 class = "form-title"> Payment Processing</h2>
        <!--seats-->
        <p>Seats:</p>
        <p class="form-values checkout">${pickedSeats}</p>

        <!-- total amount-->
        <P>Total Amount:</p>
        <p class="form-values checkout">${total}</p>
        <div class="form-inputs">
        <input class="form-button checkout-cancel" type="button" value="Cancel">
        <a href="/receipt" data-path class="form-button checkout-button"> Submit </a>
        </div>
        </form>`;

        document.getElementsByClassName("checkout-button")[0].onclick = async function(){
            const paymentDetails = {totalSeats: pickedSeats.length, totalAmount: total};
            const record = await payment(seatId, paymentDetails);

            localStorage.setItem('recordDetails', JSON.stringify(record));
        }
    }
}


var server = "http://localhost:8050"

async function addSeat(eventId, seat){
    try{
        const resp = await fetch(`${server}/event/${eventId}/seat`, {
            method: "POST",
            headers: { "Content-Type" : "application/json"},
            body: JSON.stringify(seat)
        });

        const seatResponse = await resp.json();
        return seatResponse;
    } catch(error){
        console.error("Error occurred:", error);
    }
}

async function payment(seatId, details){
    try{
        const resp = await fetch(`${server}/event/seat/${seatId}/payment`,{
            method: "POST",
            headers:{ "Content-Type" : "application/json"},
            body: JSON.stringify(details)
        });
        const response = await resp.json();
        return response;
    } catch(error){
        console.error("Error occurred:", error);
    }
}

async function getSeats(eventId){
    try{
        const resp = await fetch(`${server}/event/${eventId}/seat`);
        const seats = await resp.json();
        return seats;
    } catch(error){
        console.error("Error occurred:", error);
    }
}