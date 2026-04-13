package main

import (
	"fmt"
	"slices"
	"time"
)

const iterations int = 10000

func variant1() {
	for range iterations {
		data := []string{
			"Account_Deactivation_Admin",
			"Computers",
			"Deleted Accounts",
			"Entitlement Manager",
			"PasswordResetAdmins",
			"www",
		}

		_ = slices.Contains(data, "foobar")
	}
}

func variant2() {
	for range iterations {
		switch "foobar" {
		case
			"Account_Deactivation_Admin",
			"Computers",
			"Deleted Accounts",
			"Entitlement Manager",
			"PasswordResetAdmins",
			"www":
		}
	}
}

func variant3() {
	data := []string{
		"Account_Deactivation_Admin",
		"Computers",
		"Deleted Accounts",
		"Entitlement Manager",
		"PasswordResetAdmins",
		"www",
	}

	dataMap := make(map[string]struct{}, 6)
	for _, element := range data {
		dataMap[element] = struct{}{}
	}

	for range iterations {
		_, _ = dataMap["foobar"]
	}
}

func measure(i int, f func()) {
	start := time.Now()
	f()
	elapsed := time.Since(start)

	fmt.Printf("Variant %d: %s\n", i, elapsed)
}

func main() {
	measure(1, variant1)
	measure(2, variant2)
	measure(3, variant3)
}
