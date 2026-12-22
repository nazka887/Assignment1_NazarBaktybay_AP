package company

import (
	"fmt"
	"sort"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID     uint64
	Name   string
	Salary uint64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-time] ID: %d, Name: %s, Salary: %d KZT", e.ID, e.Name, e.Salary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  uint64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Part-time] ID: %d, Name: %s, Rate: %d KZT/h, Hours: %.1f, Pay: %.2f KZT",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, float64(e.HourlyRate)*e.HoursWorked)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, employee Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = employee
	return nil
}

func (c *Company) ListEmployees() []string {
	ids := make([]uint64, 0, len(c.Employees))
	for id := range c.Employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	details := make([]string, 0, len(ids))
	for _, id := range ids {
		details = append(details, c.Employees[id].GetDetails())
	}
	return details
}
