// Package model includes the data structures used on the project 
// and its functions  
package model

// Item is the item itself
type Item struct {
	Name  string  `json:"name"`
	Quantity float32 `json:"price"`
}

// ValidationErrors helps formatting long errors 
type ValidationErrors struct {
	Errors []string `json:"errors"`
}

// Validate handles the struct-side errors and the logic
// errors, such as empty name, price < 0, etc.
func (i Item) Validate() *ValidationErrors {
	var errors []string

	if i.Name == "" {
		errors = append(errors, "field name cannot be empty")
	}
	if len(i.Name) > 150 {
		errors = append(errors, "field name is large")
	}
	if i.Quantity <= 0 {
		errors = append(errors, "Quantity cannot be zero")
	}
	// add more error checks while the API grows

	if len(errors) == 0 {
		return nil
	} 

	return &ValidationErrors{
		Errors: errors,
	}
}
