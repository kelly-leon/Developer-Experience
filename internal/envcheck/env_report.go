package envcheck

import (
	"fmt"
	"sort"
)

func Print(missing, unused, undocumented []string) {
	sort.Strings(missing)
	sort.Strings(unused)
	sort.Strings(undocumented)

	if len(missing) > 0 {
		fmt.Println("❌ Missing from .env.example (used in code):")
		for _, k := range missing {
			fmt.Printf("   - %s\n", k)
		}
	}
	if len(unused) > 0 {
		fmt.Println("⚠️  Unused in code (present in .env.example):")
		for _, k := range unused {
			fmt.Printf("   - %s\n", k)
		}
	}
	if len(undocumented) > 0 {
		fmt.Println("📝 In .env but not documented in .env.example:")
		for _, k := range undocumented {
			fmt.Printf("   - %s\n", k)
		}
	}
	if len(missing)+len(unused)+len(undocumented) == 0 {
		fmt.Println("✅ Environment variables look good.")
	}
}
