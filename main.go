package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func main() {
	pathValue := flag.String("path", os.Getenv("PATH"), "PATH value to audit")
	separator := flag.String("separator", string(os.PathListSeparator), "separator used in the PATH value")
	asJSON := flag.Bool("json", false, "print machine-readable JSON")
	cleanOnly := flag.Bool("clean", false, "print only the cleaned PATH")
	keepInvalid := flag.Bool("keep-invalid", false, "keep invalid entries when cleaning")
	quiet := flag.Bool("quiet", false, "suppress the default human-readable report")
	strict := flag.Bool("strict", false, "exit with status 1 when issues are found")
	flag.Parse()

	report := Audit(*pathValue, *separator)
	report.Cleaned = report.CleanedPath(*keepInvalid)

	if *cleanOnly {
		fmt.Println(report.Cleaned)
	} else if *asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	} else if !*quiet {
		printReport(report)
	}

	if *strict && report.Issues > 0 {
		os.Exit(1)
	}
}

func printReport(report Report) {
	fmt.Printf("PATH audit: %d entries, %d issues\n\n", len(report.Entries), report.Issues)
	for _, entry := range report.Entries {
		display := entry.Raw
		if display == "" {
			display = "(empty)"
		}
		fmt.Printf("%3d. %-40s %s", entry.Index, display, entry.Status)
		if entry.Message != "" {
			fmt.Printf(": %s", entry.Message)
		}
		fmt.Println()
	}
	fmt.Printf("\nCleaned PATH:\n%s\n", report.Cleaned)
}
