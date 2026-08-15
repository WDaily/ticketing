export default function getHTML(){
	receiptDetails();
	return`<div class = "receipt-section">
   </div>`;
}

async function receiptDetails(){

    const record = JSON.parse(localStorage.getItem('recordDetails'));


	var receipts = await generateReceipt(localStorage.getItem('eventId'), record.Id);
	var receiptSection = document.getElementsByClassName("receipt-section")[0];

	if (receipts.length > 1){
		receipts.forEach((receipt) =>{
			receiptSection.innerHTML += receiptTemplate(receipt);
		});
	}else{
		receiptSection.innerHTML = receiptTemplate(receipts);
	}
}

function receiptTemplate(receipt){

	return `<div class = "receipt">
	<div class="names">
	<div class ="name-information"><p class ="name-title">${receipt.name}</p>
	<p class ="name-text">${receipt.organiser}</p>
	</div></div>
	<hr>
	<div class = "passanger-Information"><div class ="passanger-Block">
	<p class ="information-title">Passanger Names:</p>
	<p class="information">${receipt.passangerNames}</i> </div>
	<div class ="passanger-Block">
	<p class ="information-title"> Seat:</p>
	<p class="information">${receipt.seatNo}</p>
	</div>
	</div>
	<div class = "passanger-Information"><div class ="passanger-Block">
	<p class ="information-title">Date:</p>
	<p class="information">${receipt.date}</p></div>
	<div class ="passanger-Block">
	<p class ="information-title">Time: </p>
	<p class="information">${receipt.time}</p></div>
	</div>
	<div class = "passanger-Information"> <div class ="passanger-Block">
	<p class ="information-title"> Registration </p>
	<p class="information">{receipt.eventReg}</p></div> <div class ="passanger-Block">
	<p class ="information-title">Amount:</p>
	<p class="information">${receipt.amount} per seat.</p></div>
	</div>
	<div class ="passanger-Information">
	<p class ="information-title"> Total Amount: </p>
	<p class ="">${receipt.amount}</p> </div>
	<div class ="passanger-Information">
	<p class ="receipt-text"> Privacy Policy</p>
	</div>
	</div>
	</div>`;
}

var server = "http://localhost:8050"

async function generateReceipt(eventId, paymentId){
    try{ 
        const resp = await fetch(`${server}/event/${eventId}/seat/payment/${paymentId}`);
        const receipt = await resp.json();
        return receipt;
    } catch(error){
        console.error("Error occurred:", error);
    }
}