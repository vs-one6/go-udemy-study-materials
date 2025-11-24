//nested user struct example
//  Struct Embedding:
// Go does not have classical inheritance like Java or C++.
// Instead, it uses *composition* via struct embedding.
// Here, Admin embeds User — meaning Admin gets all fields and methods of User.

//  Constructor Functions in Go:
// Go doesn’t have class constructors like OOP languages.
// Instead, we define functions (usually named NewTypeName) to return an initialized struct.

// Why Return a Pointer?
// Returning *Admin instead of Admin avoids copying the entire struct each time.
// It also allows modification of fields directly via the pointer.

// Default Values:
// We can assign default values for the embedded struct (User) within the constructor.

//  Accessing Embedded Fields:
// You can access embedded fields directly using `admin.fName`
// instead of `admin.User.fName` due to Go’s field promotion.
package main
type User struct{
		fName string
		lName string
		Age int
	}
type Admin struct{
	password string
	email string
	User // embedding the User struct
}
func NewUser(password,email string) ( User){
turn & User{
	password : password,
	email : email,	
	User : User{	
		fName : "defaultAdmin",
		lName : "default",	
		Age :0,	
	}
}
}
   