package main 


import(

"fmt"
"strings"
"crypto/rand"
"errors"
)


func getUserInput() (string, string){  /// go doesnt allow multiple return statements so use a tuple
	var Username string
	fmt.Println("Enter a username:")
	fmt.Scan(&Username)


	var password string
	fmt.Println("Make a password:")
	fmt.Scan(&password)

	password = strings.TrimSpace(password)  /// no white spaces in the password input
	Username = strings.TrimSpace(Username)

	return Username , password
	
	}

	func validateUserinput(Username , password string) bool {
		if len(Username) < 12 {
			fmt.Println("Username must be 12 characters long")
			return false
		}

		if len(password) < 12 {
			fmt.Println("Password must be 12 characters long")
			return false
		}

		return true 
	}



	func Getemail() (string, error){
		var Email string
		fmt.Println("Enter a valid email address:")
		fmt.Scan(&Email)

		Email = strings.TrimSpace(Email)


		if !isValidEmail(Email){
			return "", errors.New("Invalid E-mail address: must contain @ and a valid domain")
		}
		return Email, nil /// nil means no error returned back after email inputted
}

func IsvalidEmail(Email string) bool{
	if !strings.Contains(Email, "@"){  ////// !strings is a short cut to make sure email contains @ sign
		return false
	}

	return true
}


type User struct {
	Username string
	Password string
	Email string
}


//----Methods on User struct ---

func (u *User) validate() error{
	if len(u.Username) < 12 {
		return errors.New(Username must be at least 12 characters long)
	}

	if len(u.Password) < 12 {
		return errors.New("Password must be 12 characters or more. Try again")
	}

	return nil
}

func (u *User) SetEmail(email string) error{
	email = strings.TrimSpace(email)
	if !isValidEmail(email){
		return errors.new("Invalid email address must contain: @")
	}
	u.Email = email
	return nil 
}

func registeruser() User{
	for {
		var user User
		username,password := GetUserInput()
		user = User{Username: username, Password:password}

		if err := user.validate(); err != nil{
			fmt.Println("Error:",err)
			fmt.Println("Please try again.\n")
			continue ///repeat loop until use field is correct
		}
		break
	}
	return user
}

func askForEmail(user *User){
	
	for{
		email,err := Getemail
		if err != nil{
			fmt.Println("Error:",err)
			fmt.Println("Please try again\n")
			continue
		}
		user.Email = email
		break
	}
}

func searchForUsers(users []User, search string){
	found := false
	for _u := range users{
		if u.Username == search{
			fmt.Println("User found:",u.Username, "With email:",u.Email)
			found = true
			break

		}
		if !found{
			fmt.Println("No username found",search)
		}
	}
}

func reverseSearchUsers(users []User, search string){
	found := false
	for _, u := range users{

		//// search email gets you username
		if u.Email == search{
			fmt.Println("We found username:", u.Username,"Associated with",u.Email)
			found = true
			break
		} 
			//// search username gets you email
		if u.Username == search{
				fmt.Println("We found email:",u.Email,"Associated with:",u.Username)
				found = true
				break
			}
		}
		if !found{
			fmt.Println("No username or email found matchinh your search:",search)
			
		}
	}


	type Admin struct{
		AdminName string
		AdminpassKey int
	}

	func (a *Admin) registeradmin(){
		fmt.Println("Enter Admin name:")
		fmt.Scan(&a.AdminName)

		a.AdminName = strings.TrimSpace(a.AdminName) /////// when using structs we MUST stick to methods only no local variables

		fmt.Println("Set your admin passKey:")
		fmt.Scan(&a.AdminpassKey)

		

}

func (a *Admin) validateadmin(Passkey int) (bool){
	
	if a.AdminpassKey == Passkey{
		fmt.Println("Welcome: ",a.AdminName)
		return true
	}
	fmt.Println("Invalid admin Passkey.")
	return false


}


func main(){
	
	
	user := registeruser
	
	askForEmail(&User)

	fmt.Println("Welcome:",user.Username)
	fmt.Println("Your email is set to:", user.Email)


	////// manage list of users

	var users []User

	users = append(users, User)

	newUsers := User{username:username, Password:password,Email:email }
	users = append(users, newUsers)

	users := User[]{
		{Username:"Topslime444", Password:"1920123", Email:"Slimegetem2@mail.com"}
	}

	fmt.Println("All current users:",users)
	fmt.Println("Total users:",len(users))

	for i,u := range users{
		fmt.Println("User #",i,"->", u.Username, u.Email)
	}

		///// search for username

		var search string
		fmt.Println("Enter a user to search:")
		fmt.Scan(&search)

		searchForUsers(users,search)

		var search string
		fmt.Println("Enter an email or username to search")
		fmt.Scan(&search)

		reverseSearchUsers(users, search)

		var admin Admin

		admin.registeradmin()

		var Inputpasskey int
		fmt.Println("To login enter your passkey:")
		fmt.Scan(&InputpassKey)

		if admin.validateadmin(Inputpasskey){
			fmt.Println("Access granted:")
		}else{
			fmt.Println("Access denied")
		}



}