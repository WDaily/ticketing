import { browser } from "$app/environment";

class S {
	Login = $state(false);

	constructor(){
		if(browser){
			this.Login = this.initialise("token");
		}
	}

	initialise(status){

		return document.cookie.split(";").some((item) => item.trim().startsWith(`${status}=`));
		//this.Login = status;
	}
}

export const Storage = new S();