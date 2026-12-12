package portkill

import (
	"fmt"
	"os"
	"text/tabwriter"
)

type Process struct {
	Port int
	PID  int
	Name string
}

func printPorts(processes []Process) {
	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "PORT\tPID\tPROCESS NAME")
	for _, process := range processes {
		fmt.Fprintf(writer, "%d\t%d\t%s\n", process.Port, process.PID, process.Name)
	}
	writer.Flush()
}
