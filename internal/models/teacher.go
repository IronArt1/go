package models

type Teacher struct {
	ID        int    `json:"id,omitempty" db:"id,omitempty" search:"true"`
	FirstName string `json:"first_name,omitempty" db:"first_name,omitempty" search:"true"`
	LastName  string `json:"last_name,omitempty" db:"last_name,omitempty" search:"true"`
	Email     string `json:"email,omitempty" db:"email,omitempty" search:"true"`
	Class     string `json:"class,omitempty" db:"class,omitempty" search:"true"`
	Subject   string `json:"subject,omitempty" db:"subject,omitempty" search:"true"`
}

type AllowedTypes interface {
	Teacher | Student | Exec | []Teacher | []Student | []Exec
}
