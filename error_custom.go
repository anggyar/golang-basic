package main

import "fmt"

type validationError struct {
	Message string
}

func (v *validationError) Error() string {
	return v.Message
}

type notFoundError struct {
	Message string
}

func (n *notFoundError) Error() string {
	return n.Message
}

func SaveData(id string, data any) error {
	if id == "" {
		return &validationError{"Validation Error"}
	}

	if id != "Anggyar" {
		return &notFoundError{"Data Not Found"}
	}

	return  nil
}

func main() {
	err := SaveData("Anggyar", nil)
	if err != nil {
		// if validationErr, ok := err.(*validationError); ok {
		// 	fmt.Println("validation error", validationErr.Error())
		// } else if notFoundErr, ok := err.(*notFoundError); ok {
		// 	fmt.Println("Not found error", notFoundErr.Error())
		// } else {
		// 	fmt.Println("Unknown Error", err.Error())
		// }

		switch finalError := err.(type) {
		case *validationError:
			fmt.Println("Validation error", finalError.Error())
		case *notFoundError:
			fmt.Println("Not found error", finalError.Error())
		default:
			fmt.Println("Unknown error", finalError.Error())
		}	
	} else {
		fmt.Println("Sukses")
	}
}