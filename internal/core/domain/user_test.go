package domain

import (
	"testing"
)

func TestUser_FullName(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
		want      string
	}{
		{
			name:      "standard name",
			firstName: "Terry",
			lastName:  "Medhurst",
			want:      "Terry Medhurst",
		},
		{
			name:      "single character names",
			firstName: "A",
			lastName:  "B",
			want:      "A B",
		},
		{
			name:      "empty first name",
			firstName: "",
			lastName:  "Medhurst",
			want:      " Medhurst",
		},
		{
			name:      "empty last name",
			firstName: "Terry",
			lastName:  "",
			want:      "Terry ",
		},
		{
			name:      "both empty",
			firstName: "",
			lastName:  "",
			want:      " ",
		},
		{
			name:      "names with special characters",
			firstName: "José",
			lastName:  "García-López",
			want:      "José García-López",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := User{FirstName: tc.firstName, LastName: tc.lastName}
			if got := u.FullName(); got != tc.want {
				t.Errorf("FullName() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUser_Status(t *testing.T) {
	tests := []struct {
		name string
		age  int
		want string
	}{
		{name: "newborn", age: 0, want: "Rookie"},
		{name: "young adult", age: 25, want: "Rookie"},
		{name: "boundary below", age: 49, want: "Rookie"},
		{name: "boundary exact", age: 50, want: "Rookie"},
		{name: "boundary above", age: 51, want: "Veteran"},
		{name: "senior", age: 80, want: "Veteran"},
		{name: "negative age edge case", age: -1, want: "Rookie"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := User{Age: tc.age}
			if got := u.Status(); got != tc.want {
				t.Errorf("Status() for age %d = %q, want %q", tc.age, got, tc.want)
			}
		})
	}
}
