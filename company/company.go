package company

import (
	"errors"
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if e == nil {
		return errors.New("employee cannot be nil")
	}
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with id %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, e := range c.Employees {
		fmt.Println(e.GetDetails())
	}
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Employee (%s): ID=%d, Type=Full, Monthly Salary=%.2f", f.Name, f.ID, f.MonthlySalary)
}

func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Employee (%s): ID=%d, Type=Part, Hourly Rate=%.2f, Hours Worked=%.2f", p.Name, p.ID, p.HourlyRate, p.HoursWorked)
}
