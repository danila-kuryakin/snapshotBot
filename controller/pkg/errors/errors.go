package errors

import (
	"errors"
	"fmt"
)

var ErrorUserNotFound = errors.New(fmt.Sprint("user id not found"))
var ErrorDataNotFound = errors.New("data not found")
