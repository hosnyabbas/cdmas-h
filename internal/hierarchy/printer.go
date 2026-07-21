package hierarchy

import "fmt"

// Print displays the generated hierarchy.
func Print(h *Hierarchy) {

	fmt.Println("\n========== GENERATED HIERARCHY ==========")

	fmt.Printf("Mission: %s\n", h.Mission)

	for _, d := range h.Domains {

		fmt.Printf("\nDomain: %s\n", d.Name)

		if d.Coordinator != "" {
			fmt.Printf("Coordinator: %s\n", d.Coordinator)
		}

		fmt.Println("Roles:")

		for _, r := range d.Roles {
			fmt.Printf("  - %s\n", r.Name)
		}
	}
}
