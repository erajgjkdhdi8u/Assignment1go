package company

import "fmt"

type Employee interface{ GetDetails() string }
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
type Company struct{ Employees map[uint64]Employee }

func NewCompany() *Company { return &Company{Employees: make(map[uint64]Employee)} }
func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d, Name: %s, Full-time salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}
func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d, Name: %s, Part-time rate: %.2f, Hours: %.2f", e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee already exists")
	}
	c.Employees[id] = e
	return nil
}
func (c *Company) ListEmployees() {
	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}
func Run() {
	c := NewCompany()
	e1 := FullTimeEmployee{1, "Alikhan", 300000}
	e2 := PartTimeEmployee{2, "Dias", 2000, 80}
	if err := c.AddEmployee(e1.ID, e1); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(e2.ID, e2); err != nil {
		fmt.Println("Error:", err)
	}
	c.ListEmployees()
	if err := c.AddEmployee(e1.ID, e1); err != nil {
		fmt.Println("Error:", err)
	}
}
