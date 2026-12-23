package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(argv []string) int {
	if len(argv) == 0 || argv[0] == "-h" || argv[0] == "--help" {
		printRootUsage(os.Stdout)
		if len(argv) == 0 {
			return 2
		}
		return 0
	}
	switch argv[0] {
	case "lint":
		return runLintCmd(argv[1:])
	case "overlay":
		return runOverlayCmd(argv[1:])
	case "resolve":
		return runResolveCmd(argv[1:])
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown command %q (expected lint, overlay, or resolve)\n", argv[0])
		return 2
	}
}

func printRootUsage(w *os.File) {
	fmt.Fprintln(w, "Usage: grid-check <lint|overlay|resolve> [options]")
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  lint <paths...> [--mode auto|website|app] [--strict] [--json]")
	fmt.Fprintln(w, "  overlay <image> -o <output> --mode coarse|fine|single|som [options]")
	fmt.Fprintln(w, "  resolve --width W --height H --coarse CELL --fine CELL")
}

func runLintCmd(args []string) int {
	mode := "auto"
	strict := false
	asJSON := false
	var paths []string

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			fmt.Fprintln(os.Stdout, "Usage: grid-check lint <paths...> [--mode auto|website|app] [--strict] [--json]")
			return 0
		case a == "--strict":
			strict = true
		case a == "--json":
			asJSON = true
		case a == "--mode":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "Error: --mode requires a value")
				return 2
			}
			i++
			mode = args[i]
		case strings.HasPrefix(a, "--mode="):
			mode = strings.TrimPrefix(a, "--mode=")
		case a == "--":
			paths = append(paths, args[i+1:]...)
			i = len(args)
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "Error: unknown option %q\n", a)
			return 2
		default:
			paths = append(paths, a)
		}
	}

	if mode != "auto" && mode != "website" && mode != "app" {
		fmt.Fprintf(os.Stderr, "Error: invalid --mode %q (expected auto, website, or app)\n", mode)
		return 2
	}
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "Error: lint requires at least one path")
		return 2
	}

	report, err := executeLint(paths, mode, strict)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 2
	}

	if asJSON {
		enc, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(enc))
	} else {
		fmt.Printf("grid-check lint [%s] · mode=%s · files=%d · fails=%d · warns=%d\n",
			report.Status, report.Mode, report.FilesScanned, report.Fails, report.Warns)
		for _, iss := range report.Issues {
			fmt.Printf("  [%s] %s %s:%d — %s\n", iss.Severity, iss.Rule, iss.File, iss.Line, iss.Message)
			fmt.Printf("         fix: %s\n", iss.Fix)
		}
	}
	if report.Status == "PASS" {
		return 0
	}
	return 1
}

func runOverlayCmd(args []string) int {
	opts := overlayOpts{
		ShortSide: 512,
		Size:      "1280x800",
		Step:      80,
	}
	var positional []string

	nextVal := func(flag string, i *int) (string, error) {
		if *i+1 >= len(args) {
			return "", fmt.Errorf("%s requires a value", flag)
		}
		*i++
		return args[*i], nil
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		var val string
		var err error
		switch {
		case a == "-h" || a == "--help":
			fmt.Fprintln(os.Stdout, "Usage: grid-check overlay <image> -o <output> --mode coarse|fine|single|som [--cell C4] [--short-side 512] [--size 1280x800] [--step 80] [--opacity 0.45] [--boxes boxes.json]")
			return 0
		case a == "-o" || a == "--output":
			val, err = nextVal(a, &i)
			opts.Output = val
		case strings.HasPrefix(a, "-o="):
			opts.Output = strings.TrimPrefix(a, "-o=")
		case strings.HasPrefix(a, "--output="):
			opts.Output = strings.TrimPrefix(a, "--output=")
		case a == "--mode":
			val, err = nextVal(a, &i)
			opts.Mode = val
		case strings.HasPrefix(a, "--mode="):
			opts.Mode = strings.TrimPrefix(a, "--mode=")
		case a == "--cell":
			val, err = nextVal(a, &i)
			opts.Cell = val
		case strings.HasPrefix(a, "--cell="):
			opts.Cell = strings.TrimPrefix(a, "--cell=")
		case a == "--short-side":
			val, err = nextVal(a, &i)
			if err == nil {
				opts.ShortSide, err = strconv.Atoi(val)
			}
		case strings.HasPrefix(a, "--short-side="):
			opts.ShortSide, err = strconv.Atoi(strings.TrimPrefix(a, "--short-side="))
		case a == "--size":
			val, err = nextVal(a, &i)
			opts.Size = val
		case strings.HasPrefix(a, "--size="):
			opts.Size = strings.TrimPrefix(a, "--size=")
		case a == "--step":
			val, err = nextVal(a, &i)
			if err == nil {
				opts.Step, err = strconv.Atoi(val)
			}
		case strings.HasPrefix(a, "--step="):
			opts.Step, err = strconv.Atoi(strings.TrimPrefix(a, "--step="))
		case a == "--opacity":
			val, err = nextVal(a, &i)
			if err == nil {
				var f float64
				f, err = strconv.ParseFloat(val, 64)
				opts.Opacity = &f
			}
		case strings.HasPrefix(a, "--opacity="):
			var f float64
			f, err = strconv.ParseFloat(strings.TrimPrefix(a, "--opacity="), 64)
			opts.Opacity = &f
		case a == "--boxes":
			val, err = nextVal(a, &i)
			opts.Boxes = val
		case strings.HasPrefix(a, "--boxes="):
			opts.Boxes = strings.TrimPrefix(a, "--boxes=")
		case strings.HasPrefix(a, "-"):
			err = fmt.Errorf("unknown option %q", a)
		default:
			positional = append(positional, a)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 2
		}
	}

	if len(positional) != 1 || opts.Output == "" || opts.Mode == "" {
		fmt.Fprintln(os.Stderr, "Error: overlay requires <image>, -o/--output, and --mode")
		return 2
	}
	opts.Image = positional[0]

	meta, err := executeOverlay(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 2
	}
	enc, _ := json.MarshalIndent(meta, "", "  ")
	fmt.Println(string(enc))
	return 0
}

func runResolveCmd(args []string) int {
	var width, height int
	var hasW, hasH bool
	var coarse, fine string

	nextVal := func(flag string, i *int) (string, error) {
		if *i+1 >= len(args) {
			return "", fmt.Errorf("%s requires a value", flag)
		}
		*i++
		return args[*i], nil
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		var val string
		var err error
		switch {
		case a == "-h" || a == "--help":
			fmt.Fprintln(os.Stdout, "Usage: grid-check resolve --width W --height H --coarse CELL --fine CELL")
			return 0
		case a == "--width":
			val, err = nextVal(a, &i)
			if err == nil {
				width, err = strconv.Atoi(val)
				hasW = true
			}
		case strings.HasPrefix(a, "--width="):
			width, err = strconv.Atoi(strings.TrimPrefix(a, "--width="))
			hasW = true
		case a == "--height":
			val, err = nextVal(a, &i)
			if err == nil {
				height, err = strconv.Atoi(val)
				hasH = true
			}
		case strings.HasPrefix(a, "--height="):
			height, err = strconv.Atoi(strings.TrimPrefix(a, "--height="))
			hasH = true
		case a == "--coarse":
			coarse, err = nextVal(a, &i)
		case strings.HasPrefix(a, "--coarse="):
			coarse = strings.TrimPrefix(a, "--coarse=")
		case a == "--fine":
			fine, err = nextVal(a, &i)
		case strings.HasPrefix(a, "--fine="):
			fine = strings.TrimPrefix(a, "--fine=")
		default:
			err = errors.New("unknown argument: " + a)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 2
		}
	}

	if !hasW || !hasH || coarse == "" || fine == "" {
		fmt.Fprintln(os.Stderr, "Error: resolve requires --width, --height, --coarse, and --fine")
		return 2
	}
	res, err := resolveCoarseFine(width, height, coarse, fine)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 2
	}
	enc, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(enc))
	return 0
}
