package company

import "testing"

func newSeededCompany(t *testing.T, employees ...Employee) *Company {
	t.Helper()
	c := NewCompany()
	for i, e := range employees {
		if err := c.AddEmployee(uint64(i), e); err != nil {
			t.Fatalf("setup AddEmployee(%d, %+v) failed: %v", i, e, err)
		}
	}
	return c
}

func TestCompany_AddEmployee(t *testing.T) {
	tests := []struct {
		name    string
		id      uint64
		e       Employee
		wantErr bool
	}{
		{
			"valid add",
			1,
			PartTimeEmployee{
				ID:          1,
				Name:        "John",
				HourlyRate:  676,
				HoursWorked: 67,
			}, false,
		},
		{
			"duplicate add",
			0,
			FullTimeEmployee{
				ID:            0,
				Name:          "Jane",
				MonthlySalary: 767,
			}, true,
		},
		{
			"nil add",
			1,
			nil,
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp := newSeededCompany(t, FullTimeEmployee{
				ID:            0,
				Name:          "Placeholder",
				MonthlySalary: 42,
			})
			if err := comp.AddEmployee(tt.id, tt.e); (err != nil) != tt.wantErr {
				t.Errorf("AddEmployee(%d, %+v) error = %v, wantErr: %v", tt.id, tt.e, err, tt.wantErr)
			}
			if !tt.wantErr && len(comp.Employees) != 2 {
				t.Errorf("got %d employees, want 2", len(comp.Employees))
			}
			if tt.wantErr && len(comp.Employees) != 1 {
				t.Errorf("got %d employees, want 1", len(comp.Employees))
			}
		})
	}
}

func TestEmployee_GetDetails(t *testing.T) {
	tests := []struct {
		wantDetails string
		e           Employee
	}{
		{
			"Employee (John): ID=1, Type=Part, Hourly Rate=676.00, Hours Worked=67.00",
			PartTimeEmployee{
				ID:          1,
				Name:        "John",
				HourlyRate:  676,
				HoursWorked: 67,
			},
		},
		{
			"Employee (Jane): ID=0, Type=Full, Monthly Salary=767.00",
			FullTimeEmployee{
				ID:            0,
				Name:          "Jane",
				MonthlySalary: 767,
			},
		},
	}

	for _, tt := range tests {
		if tt.e.GetDetails() != tt.wantDetails {
			t.Errorf("got %s, want %s", tt.e.GetDetails(), tt.wantDetails)
		}
	}
}
