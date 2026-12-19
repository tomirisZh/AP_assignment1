package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("FullTime #%d %s | salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	total := e.HourlyRate * e.HoursWorked
	return fmt.Sprintf("PartTime #%d %s | rate: %.2f | hours: %.1f | total: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, total)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	for _, emp := range c.employees {
		fmt.Println(emp.GetDetails())
	}
}

func RunDemo() {
	comp := NewCompany()

	_ = comp.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Iris", MonthlySalary: 500000})
	_ = comp.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Arman", HourlyRate: 5000, HoursWorked: 40})
	if err := comp.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Lisa", MonthlySalary: 100}); err != nil {
		fmt.Println("Error:", err)
	}

	comp.ListEmployees()
}
