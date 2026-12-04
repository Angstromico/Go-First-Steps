package main

import "fmt"

type CustomError struct {
	Message string
	Code    int
}

func (e *CustomError) Error() string {
	return fmt.Sprintf("Error: %s (Code: %d)", e.Message, e.Code)
}

// Wrapped errors examples:
func wrapError() error {
	originalErr := &CustomError{"Original error", 2}
	return fmt.Errorf("Wrapped error: %w", originalErr)
}

// Another example of wrapping errors with additional context
func wrapErrorWithContext() error {
	originalErr := &CustomError{"Original error with context", 3}
	return fmt.Errorf("Additional context: %w", originalErr)
}

func main() {
	err := &CustomError{"This is a custom error", 1}
	fmt.Println(err)

	wrappedErr := wrapError()
	fmt.Println(wrappedErr)

	wrappedErrWithContext := wrapErrorWithContext()
	fmt.Println(wrappedErrWithContext)
}
