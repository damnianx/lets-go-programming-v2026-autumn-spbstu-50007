package main

import (
	"errors"
	"fmt"
)

const (
	minDepartments = 1
	maxDepartments = 1000
	minEmployees   = 1
	maxEmployees   = 1000
	defaultMinT    = 15
	defaultMaxT    = 30
	impossibleT    = -1
)

var errOperator = errors.New(`operator must be ">=" or "<="`)

func getTemperature(oper string, temp, minT, maxT int) (int, int, int, error) {
	switch oper {
	case ">=":
		if temp > minT {
			minT = temp
		}
	case "<=":
		if temp < maxT {
			maxT = temp
		}
	default:
		return minT, maxT, 0, fmt.Errorf("%w; received %q", errOperator, oper)
	}

	if minT > maxT {
		return minT, maxT, impossibleT, nil
	}

	return minT, maxT, minT, nil
}

func main() {
	var deps int

	if _, err := fmt.Scan(&deps); err != nil {
		fmt.Printf("reading departments count: %v\n", err)

		return
	}

	if deps < minDepartments || deps > maxDepartments {
		fmt.Println("Invalid number of departments")

		return
	}

	for range deps {
		var emps int

		if _, err := fmt.Scan(&emps); err != nil {
			fmt.Printf("reading employees count: %v\n", err)

			return
		}

		if emps < minEmployees || emps > maxEmployees {
			fmt.Println("Invalid number of employees")

			return
		}

		minT := defaultMinT
		maxT := defaultMaxT

		for range emps {
			var (
				oper string
				temp int
			)

			if _, err := fmt.Scan(&oper, &temp); err != nil {
				fmt.Printf("reading temperature requirement: %v\n", err)

				return
			}

			newMin, newMax, res, err := getTemperature(oper, temp, minT, maxT)
			if err != nil {
				fmt.Printf("getting temperature: %v\n", err)

				return
			}

			minT = newMin
			maxT = newMax

			fmt.Println(res)
		}
	}
}
