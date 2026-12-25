// Command wineventledger summarizes an explicitly supplied Event Viewer export.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/harsh-h4x/WinEventLedger"
)

const version = "0.1.0"

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func openExport(path string) (*os.File, error) {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("input must be a readable regular local file (no symlinks)")
	}
	if st.Size() > wineventledger.MaxInputBytes {
		return nil, fmt.Errorf("XML input exceeds 8 MiB")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("input could not be opened")
	}
	st, err = f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("input must be a regular file")
	}
	return f, nil
}
func run(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("wineventledger", flag.ContinueOnError)
	fs.SetOutput(errOut)
	format := fs.String("format", "text", "text or json")
	v := fs.Bool("version", false, "print version")
	fs.Usage = func() {
		fmt.Fprintln(errOut, "Usage: wineventledger [options] supplied-export.xml")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *v {
		if _, err := fmt.Fprintln(out, version); err != nil {
			return 2
		}
		return 0
	}
	if fs.NArg() != 1 || (*format != "text" && *format != "json") {
		fs.Usage()
		return 2
	}
	f, err := openExport(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(errOut, "error:", err)
		return 2
	}
	defer f.Close()
	r, err := wineventledger.Summarize(f)
	if err != nil {
		fmt.Fprintln(errOut, "error:", err)
		return 2
	}
	if *format == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if err = enc.Encode(r); err != nil {
			fmt.Fprintln(errOut, "error: report write failed")
			return 2
		}
	} else {
		if err = renderText(out, r); err != nil {
			fmt.Fprintln(errOut, "error: report write failed")
			return 2
		}
	}
	return 0
}
func renderText(out io.Writer, r wineventledger.Report) error {
	if _, err := fmt.Fprintf(out, "Events: %d\nProvider groups: %d\n", r.Events, len(r.Providers)); err != nil {
		return err
	}
	if r.Events > 0 {
		if _, err := fmt.Fprintf(out, "UTC range: %s .. %s\n", r.FirstUTC, r.LastUTC); err != nil {
			return err
		}
	} else if _, err := fmt.Fprintln(out, "UTC range: (empty export)"); err != nil {
		return err
	}
	for _, e := range r.EventIDs {
		if _, err := fmt.Fprintf(out, "Event ID %d: %d\n", e.EventID, e.Count); err != nil {
			return err
		}
	}
	for _, g := range r.Providers {
		if _, err := fmt.Fprintf(out, "Provider %s: %d\n", g.Label, g.Count); err != nil {
			return err
		}
		for _, e := range g.EventIDs {
			if _, err := fmt.Fprintf(out, "  Event ID %d: %d\n", e.EventID, e.Count); err != nil {
				return err
			}
		}
	}
	return nil
}
