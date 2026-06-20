// Package model includes the data structures used on the project 
// and its functions  
package model

// Item is the item itself
type Item struct {
	ID uint `json:"id,omitempty" db:"ID"`
	Name  string  `json:"name" db:"Name"`
	Quantity int `json:"quantity" db:"Quantity"`
}

type CreateItemRequest struct {
	Name  string  `json:"name"`
	Quantity int `json:"quantity"`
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

func (r CreateItemRequest) ToItem() Item {
	return Item{
		Name: r.Name,
		Quantity: r.Quantity,
	}
}
