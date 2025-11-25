package model

import "time"

type User struct {
    ID        int64    `json:"id" db:"id"`
    FirstName string    `json:"firstName" db:"first_name"`
    LastName  string    `json:"lastName" db:"last_name"`
    Username  string    `json:"username" db:"username"`
    Email     string    `json:"email" db:"email"`
    Password  string    `json:"-" db:"password_hash"` // secure
    CreatedAt time.Time `json:"createdAt" db:"created_at"`
    UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

func DummyUsers() []User {
    return []User{
        {
            ID:        1,
            FirstName: "John",
            LastName:  "Doe",
            Username:  "johndoe",
            Email:     "john@example.com",
        },
        {
            ID:        2,
            FirstName: "Jane",
            LastName:  "Smith",
            Username:  "janesmith",
            Email:     "jane@example.com",
        },
    }
}