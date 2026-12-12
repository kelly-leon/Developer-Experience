package deadlinks

import (
	"fmt"
)

func Print(deadLinks []DeadLink) {
	if len(deadLinks) == 0 {
		fmt.Println("✅ All links are alive and well!")
		return
	}

	fmt.Printf("❌ Found %d dead links:\n\n", len(deadLinks))
	for _, d := range deadLinks {
		fmt.Printf("  🔗 %s\n", d.Link.URL)
		fmt.Printf("     File:   %s\n", d.Link.FilePath)
		fmt.Printf("     Reason: %s\n\n", d.Reason)
	}
}
