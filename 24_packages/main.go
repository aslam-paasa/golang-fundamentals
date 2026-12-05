package main

/**
 * Packages in Go
 * - Packages organize code into reusable modules.
 * - A package can contain functions, structs, variables, and methods.
 * - We can import packages to use their functionality in another file.
 * - Go supports built-in packages, custom packages, and external packages.
 */

/**
 * 1. Importing Packages
 *    - import includes packages in the current file.
 *    - fmt is a built-in package used for printing and formatting.
 *    - auth is a custom package used for authentication.
 *    - user is a custom package containing user-related code.
 *    - color is an external package used to print colored terminal output.
 *    - The package path tells Go where the package is located.
 */

import (
	"fmt"

	"github.com/codersgyan/podcast/auth"
	"github.com/codersgyan/podcast/user"
	"github.com/fatih/color"
)

/**
 * 2. Calling Functions from Another Package
 *    - PackageName.FunctionName() calls an exported function.
 *    - LoginWithCredentials() accepts a username and password.
 *    - Exported functions start with an uppercase letter.
 *    - Functions starting with lowercase letters are private to their package.
 */
func main() {
	auth.LoginWithCredentials("codersgyan", "secret")

	/**
	 * 3. Getting Data from a Package
	 *    - GetSession() calls a function from the auth package.
	 *    - The returned value is stored in the session variable.
	 *    - Package functions can return data for use in other packages.
	 */
	session := auth.GetSession()

	fmt.Println("session", session)

	/**
	 * 4. Creating a Struct from Another Package
	 *    - user.User refers to the User struct in the user package.
	 *    - user is the package name.
	 *    - User is the exported struct name.
	 *    - Email is an exported field that can be accessed outside its package.
	 *    - Exported fields start with an uppercase letter.
	 */
	user := user.User{
		Email: "user@email.com",
		// Name:  "John Doe",
	}

	/**
	 * 5. Accessing Struct Fields
	 *    - user.Email accesses the Email field of the User struct.
	 *    - user.Name accesses the Name field if it is defined and exported.
	 *    - fmt.Println() prints the field values.
	 */
	// fmt.Println(user.Email, user.Name)

	/**
	 * 6. Using an External Package
	 *    - color.Green() calls a function from the fatih/color package.
	 *    - It prints the given text in green color in the terminal.
	 *    - External packages provide ready-made functionality.
	 */
	color.Green(user.Email)
}
