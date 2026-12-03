// Command midad-doctor scans a Laravel project for common production and
// security mistakes.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/midadcode/midad-doctor/internal/report"
	"github.com/midadcode/midad-doctor/internal/rules"
	"github.com/midadcode/midad-doctor/internal/scan"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the process exit, so tests can call it.
// Exit codes: 0 no findings at or above --fail-on, 1 findings, 2 usage or read error.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("midad-doctor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "text", "output format: text or json")
	failOn := fs.String("fail-on", "high", "lowest severity that makes the exit code 1: high, medium, low or none")
	list := fs.Bool("list-rules", false, "print the rules and exit")
	showVersion := fs.Bool("version", false, "print the version and exit")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: midad-doctor [flags] [path]")
		fmt.Fprintln(stderr, "Scans a Laravel project (default: the current directory). Nothing leaves your machine.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, "midad-doctor", version)
		return 0
	}
	if *list {
		for _, r := range rules.All() {
			fmt.Fprintf(stdout, "%s  %-6s  %s\n", r.ID, r.Severity, r.Title)
		}
		return 0
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintln(stderr, "midad-doctor: --format must be text or json")
		return 2
	}
	threshold := scan.Severity(0)
	if *failOn != "none" {
		s, ok := scan.ParseSeverity(*failOn)
		if !ok {
			fmt.Fprintln(stderr, "midad-doctor: --fail-on must be high, medium, low or none")
			return 2
		}
		threshold = s
	}
	root := "."
	if fs.NArg() > 1 {
		fs.Usage()
		return 2
	}
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "midad-doctor: %s is not a readable directory\n", root)
		return 2
	}
	p := &scan.Project{Root: root}
	if !p.Exists("artisan") && !p.Exists("composer.json") {
		fmt.Fprintln(stderr, "midad-doctor: this does not look like a Laravel project (no artisan or composer.json). Scanning anyway.")
	}
	findings := rules.Run(p, rules.All())
	if *format == "json" {
		if err := report.JSON(stdout, root, findings); err != nil {
			fmt.Fprintln(stderr, "midad-doctor:", err)
			return 2
		}
	} else {
		report.Text(stdout, root, findings)
	}
	if threshold > 0 {
		for _, f := range findings {
			if s, _ := scan.ParseSeverity(f.Severity); s >= threshold {
				return 1
			}
		}
	}
	return 0
}
