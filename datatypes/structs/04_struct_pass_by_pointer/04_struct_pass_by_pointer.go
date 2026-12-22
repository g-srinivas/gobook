package main

import "fmt"

type CoffeeMachine struct {
	Status         string
	Model          string
	OperationHours int
}

func markAsOutOfService(machine *CoffeeMachine) {
	machine.Status = "Out of Service"
}

func main() {
	machine := CoffeeMachine{
		Status:         "Operational",
		Model:          "CM-1000",
		OperationHours: 500,
	}
	markAsOutOfService(&machine)

	fmt.Println(machine)
}
