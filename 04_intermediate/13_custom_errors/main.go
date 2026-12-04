package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("project not found")

type CustomError struct {
	Message string
	Code    int
	Cause   error
}

func (e *CustomError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("Error: %s (Code: %d): %v", e.Message, e.Code, e.Cause)
	}
	return fmt.Sprintf("Error: %s (Code: %d)", e.Message, e.Code)
}

func (e *CustomError) Unwrap() error {
	return e.Cause
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

func lookupProject() error {
	return fmt.Errorf("lookup project: %w", ErrNotFound)
}

func wrapError() error {
	cause := errors.New("database unavailable")
	return &CustomError{
		Message: "could not load project",
		Code:    2,
		Cause:   cause,
	}
}

func wrapErrorWithContext() error {
	return fmt.Errorf("load project details: %w", wrapError())
}

func validateName(name string) error {
	if name == "" {
		return &ValidationError{Field: "name", Message: "must not be empty"}
	}
	return nil
}

func main() {
	customErr := &CustomError{Message: "This is a custom error", Code: 1}
	fmt.Println("Custom error:", customErr)

	notFoundErr := lookupProject()
	fmt.Println("Sentinel error:", notFoundErr)
	fmt.Println("errors.Is matches ErrNotFound:", errors.Is(notFoundErr, ErrNotFound))

	wrappedErrWithContext := wrapErrorWithContext()
	fmt.Println("Wrapped custom error:", wrappedErrWithContext)
	var foundCustomErr *CustomError
	if errors.As(wrappedErrWithContext, &foundCustomErr) {
		fmt.Printf("errors.As found custom error with code %d\n", foundCustomErr.Code)
		fmt.Println("errors.Is matches underlying cause:", errors.Is(wrappedErrWithContext, foundCustomErr.Cause))
	}

	if err := validateName(""); err != nil {
		fmt.Println("Validation error:", err)
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			fmt.Println("Invalid field:", validationErr.Field)
		}
	}
}
