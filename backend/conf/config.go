package conf

import (
	"errors"
	"os"
)

//get enviroment variables
//WHY DOESNT CONST WORK??

// database
var DATABASE_URL string = os.Getenv("DATABASE_URL")

// auth
var SECRET_KEY string = os.Getenv("SECRET_STRING")

// ports
var BACKEND_PORT string = os.Getenv("BACKEND_PORT")

// Validate reports settings the server must not start with.
func Validate() error {
	// Tokens are signed with this: whoever can guess it can log in as anyone.
	if len(SECRET_KEY) < 32 {
		return errors.New("SECRET_STRING must be at least 32 characters, e.g. from: openssl rand -hex 32")
	}
	return nil
}
