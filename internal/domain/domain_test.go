package domain

import "testing"

func TestCreateTaskInputNormalize(t *testing.T) {
	tests := []struct {
		in      CreateTaskInput
		wantErr error
	}{
		{CreateTaskInput{Title: "Test"}, nil},
		{CreateTaskInput{Title: " ", Status: StatusDone}, ErrBadTitle},
		{CreateTaskInput{Title: "Valid", Status: "bad"}, ErrBadStatus},
	}

	for _, tt := range tests {
		err := tt.in.Normalize()
		if err != tt.wantErr {
			t.Errorf("Normalize() got %v, want %v", err, tt.wantErr)
		}
	}
}
