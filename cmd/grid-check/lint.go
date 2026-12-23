package main

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Issue struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
	Fix      string `json:"fix"`
	Snippet  string `json:"snippet"`
}

type LintReport struct {
	Status       string  `json:"status"`
	Mode         string  `json:"mode"`
	FilesScanned int     `json:"files_scanned"`
	Fails        int     `json:"fails"`
	Warns        int     `json:"warns"`
	Issues       []Issue `json:"issues"`
}

var ignoreDirs = map[string]bool{
	".git": true, "node_modules": true, "dist": true, "build": true,
	".next": true, ".nuxt": true, ".svelte-kit": true, "target": true,
	"DerivedData": true, "Pods": true, "__pycache__": true, ".venv": true,
	"venv": true, ".expo": true, ".dart_tool": true, ".gradle": true,
}

var webExts = map[string]bool{
	".css": true, ".scss": true, ".sass": true, ".less": true,
	".html": true, ".htm": true, ".vue": true, ".svelte": true,
	".astro": true, ".svg": true,
}

var appExts = map[string]bool{
	".swift": true, ".dart": true, ".kt": true, ".kts": true,
}

var jsExts = map[string]bool{
	".jsx": true, ".tsx": true, ".js": true, ".ts": true,
}

var twTextLH = map[string]int{
	"xs": 16, "sm": 20, "base": 24, "lg": 28,
	"xl": 28, "2xl": 32, "3xl": 36, "4xl": 40,
}

var twSizePx = map[string]int{
	"3": 12, "3.5": 14, "4": 16, "5": 20,
	"6": 24, "7": 28, "8": 32, "9": 36, "10": 40,
}

// shortcut: regex static lint skips CSS vars and runtime cascade, pair with scripts/dom_audit.js for rendered layout
var (
	reCSSSpacing       = regexp.MustCompile(`(?i)\b(padding(?:-(?:top|right|bottom|left|inline|block))?|margin(?:-(?:top|right|bottom|left|inline|block))?|(?:row-|column-)?gap)\s*:\s*([^;}{/\n]+)`)
	rePx               = regexp.MustCompile(`(-?\d+(?:\.\d+)?)px\b`)
	reTwArbSpacing     = regexp.MustCompile(`(?:[a-z0-9-]+:)*-?(?:p|px|py|pt|pr|pb|pl|ps|pe|m|mx|my|mt|mr|mb|ml|ms|me|gap|gap-x|gap-y|space-x|space-y)-\[(\d+(?:\.\d+)?)px\]`)
	reTwHalfStep       = regexp.MustCompile(`(?:[a-z0-9-]+:)*-?(?:p|px|py|pt|pr|pb|pl|ps|pe|m|mx|my|mt|mr|mb|ml|ms|me|gap|gap-x|gap-y|space-x|space-y)-(0\.5|1\.5|2\.5|3\.5)\b`)
	reTwSubgridCont    = regexp.MustCompile(`(?:[a-z0-9-]+:)*-?(?:p|px|py|pt|pr|pb|pl|ps|pe|m|mx|my|mt|mr|mb|ml|ms|me)-(5|7|9|11)\b`)
	reJSXStyleSpacing  = regexp.MustCompile(`\b(padding(?:Top|Right|Bottom|Left|Horizontal|Vertical)?|margin(?:Top|Right|Bottom|Left|Horizontal|Vertical)?|(?:row|column)?[Gg]ap)\s*:\s*(?:(['"])(\d+(?:\.\d+)?)px(['"])|(\d+(?:\.\d+)?))`)
	reJSXStyleLine     = regexp.MustCompile(`^\s*(?:padding|margin|gap|rowGap|columnGap)\w*\s*:`)
	reIconHint         = regexp.MustCompile(`(?:<svg\b|<[A-Z]\w*Icon\b|\bIcon\s*\(|\bdata-icon\b|<i\s+class[^>]*icon|Image\(\s*systemName:|Icons\.)`)
	reIconArbPx        = regexp.MustCompile(`(?:\b(?:w|h|size)-\[(\d+(?:\.\d+)?)px\]|\b(?:width|height)\s*=\s*['"](\d+(?:\.\d+)?)(?:px)?['"]|\bsize\s*=\s*\{(\d+(?:\.\d+)?)\})`)
	reFlexAttr         = regexp.MustCompile("class(?:Name)?\\s*=\\s*([\"'`])([^\"'`]*\\b(?:inline-)?flex\\b[^\"'`]*)([\"'`])")
	reAbsNudgeWeb1     = regexp.MustCompile(`\bposition\s*:\s*absolute\b[^}\n]*\b(?:top|bottom|left|right)\s*:\s*-?[1-3]px\b`)
	reAbsPosJS         = regexp.MustCompile(`\bposition\s*:\s*['"]absolute['"]`)
	reAbsNudgePropJS   = regexp.MustCompile(`\b(?:top|bottom|left|right)\s*:\s*(?:['"])?-?[1-3](?:px)?(?:['"])?`)
	reAbsNudgeWeb3     = regexp.MustCompile(`\b(?:absolute|relative)\b[^"'\n]*(?:\b-?(?:top|bottom|translate-y)-\[[1-3]px\]|\b-?(?:top|bottom|translate-y)-(?:0\.5|px)\b|\b-mt-0\.5\b)`)
	reIconAbs          = regexp.MustCompile(`(?:position\s*:\s*absolute|\babsolute\b)`)
	reIconEdge         = regexp.MustCompile(`(?:top|bottom|left|right|translate-y)`)
	reGridCols         = regexp.MustCompile(`(?:([a-z0-9-]+):)?grid-cols-(\d+)\b`)
	reTwGap            = regexp.MustCompile(`(?:([a-z0-9-]+):)?gap-(\d+(?:\.\d+)?|\[\d+px\])`)
	reLeading          = regexp.MustCompile(`\bleading-(\d+)\b`)
	reTextSize         = regexp.MustCompile(`\btext-(xs|sm|base|lg|xl|2xl|3xl|4xl)\b`)
	reSelfCenter       = regexp.MustCompile(`\bself-center\b`)
	reCloseTag         = regexp.MustCompile(`</(?:button|a|span|label|li|div)\s*>`)
	reIconTwSize       = regexp.MustCompile(`\b(?:size|w)-(3\.5|3|4|5|6|7|8|9|10)\b`)
	reIconArbWidth     = regexp.MustCompile(`\b(?:size|w)-\[(\d+)px\]`)
	reIconAttrWidth    = regexp.MustCompile(`(?:\bsize\s*=\s*\{(\d+)\}|\bwidth\s*=\s*['"](\d+)(?:px)?['"])`)
	reRNImport         = regexp.MustCompile(`from\s+['"](?:react-native|expo|@expo/)`)
	reSVGViewBox       = regexp.MustCompile(`viewBox\s*=\s*["']\s*[\d.-]+[\s,]+[\d.-]+[\s,]+([\d.]+)[\s,]+([\d.]+)\s*["']`)
	reSVGContentTag    = regexp.MustCompile(`<(text|g|image)\b([^>]*)>`)
	reSVGAttrX         = regexp.MustCompile(`\bx\s*=\s*["']([\d.]+)["']`)
	reSVGAttrY         = regexp.MustCompile(`\by\s*=\s*["']([\d.]+)["']`)
	reSVGTranslate     = regexp.MustCompile(`transform\s*=\s*["'][^"']*translate\(\s*([\d.]+)(?:[\s,]+([\d.]+))?\s*\)`)

	// App patterns
	// shortcut: single-line regex scanning in lintApp may miss multiline Flutter EdgeInsets or Compose Modifier chains, add AST parser if needed
	reSwiftSpacing   = regexp.MustCompile(`(?:\.padding\(\s*(?:\.[a-zA-Z]+,\s*)?(\d+(?:\.\d+)?)\s*\)|\bspacing\s*:\s*(\d+(?:\.\d+)?))`)
	reFlutterEdge    = regexp.MustCompile(`EdgeInsets\.(?:all|symmetric|only|fromLTRB)\(([^)]+)\)`)
	reFlutterSized   = regexp.MustCompile(`SizedBox\(([^)]+)\)`)
	reFlutterWH      = regexp.MustCompile(`\b(width|height)\s*:\s*(\d+(?:\.\d+)?)`)
	reComposeDp      = regexp.MustCompile(`(?:\.padding\(([^)]+)\)|spacedBy\(\s*(\d+(?:\.\d+)?)\.dp)`)
	reDpVal          = regexp.MustCompile(`(\d+(?:\.\d+)?)\.dp\b`)
	reAndroidXMLDp   = regexp.MustCompile(`android:(?:layout_margin\w*|padding\w*)\s*=\s*"(\d+(?:\.\d+)?)dp"`)
	reNumLiteral     = regexp.MustCompile(`\d+(?:\.\d+)?`)
	reAppOffsetCall  = regexp.MustCompile(`\.offset\(([^)\n]*)\)`)
	reAppOffsetArg   = regexp.MustCompile(`\b(?:[xy]\s*[:=]\s*)?-?[1-3](?:\.0)?(?:\.dp)?`)
	reAppPositioned  = regexp.MustCompile(`\bPositioned\([^)\n]*(?:top|bottom|left|right)\s*:\s*-?[1-3](?:\.0)?\b`)
	reAppAbsPos      = regexp.MustCompile(`position\s*:\s*['"]absolute['"][^}\n]*(?:top|bottom)\s*:\s*-?[1-3]\b`)
	reAppIconSize    = regexp.MustCompile(`(?:\bIcon\([^)\n]*\bsize\s*:\s*(\d+(?:\.\d+)?)|\.size\(\s*(\d+(?:\.\d+)?)\.dp|\bsize\s*=\s*\{(\d+(?:\.\d+)?)\}|\.frame\(\s*width\s*:\s*(\d+(?:\.\d+)?),\s*height\s*:\s*(\d+(?:\.\d+)?))`)
	reAppLineHeight  = regexp.MustCompile(`\blineHeight\s*[:=]\s*(\d+)(?:\.sp)?\b`)
	reAppHStackBad   = regexp.MustCompile(`HStack\(\s*alignment\s*:\s*\.(?:top|bottom|firstTextBaseline|lastTextBaseline)`)
	reAppComposeBad  = regexp.MustCompile(`verticalAlignment\s*=\s*Alignment\.(?:Top|Bottom)\b`)
	reAppRNRowBad    = regexp.MustCompile(`flexDirection\s*:\s*['"]row['"][^}\n]*alignItems\s*:\s*['"](?:flex-start|flex-end|baseline)['"]`)
	reAppFlutterBad  = regexp.MustCompile(`CrossAxisAlignment\.(?:start|end|baseline)\b`)
	reAppFlutterRow  = regexp.MustCompile(`\bRow\s*\(`)
	reTouchWrap      = regexp.MustCompile(`\b(Button|IconButton|Pressable|TouchableOpacity|TouchableHighlight)\b`)
	reTouchSize      = regexp.MustCompile(`(?:\.frame\(\s*width\s*:\s*(\d+),\s*height\s*:\s*(\d+)\)|\.size\(\s*(\d+)\.dp\)|\b(?:width|minWidth)\s*:\s*(\d+)[^}\n]*\b(?:height|minHeight)\s*:\s*(\d+))`)
)

func isWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func isWordOrDash(b byte) bool {
	return isWordByte(b) || b == '-'
}

func isWordDotDash(b byte) bool {
	return isWordByte(b) || b == '.' || b == '-'
}

func isWordOrDot(b byte) bool {
	return isWordByte(b) || b == '.'
}

func isOff4Grid(val float64) bool {
	aval := math.Abs(val)
	if aval == 0.0 {
		return false
	}
	rounded := math.RoundToEven(aval)
	if math.Abs(aval-rounded) > 1e-6 {
		return true
	}
	return int(rounded)%4 != 0
}

func isSubgridContainer(val float64) bool {
	aval := math.Abs(val)
	if aval <= 12.0 {
		return false
	}
	rounded := math.RoundToEven(aval)
	if math.Abs(aval-rounded) > 1e-6 {
		return false
	}
	iv := int(rounded)
	return iv%4 == 0 && iv%8 != 0
}

func nearestGrid(val float64, step int) int {
	n := int(math.RoundToEven(math.Abs(val)/float64(step))) * step
	if n < step {
		return step
	}
	return n
}

func clipSnippet(s string) string {
	if len(s) <= 120 {
		return s
	}
	r := []rune(s)
	if len(r) <= 120 {
		return s
	}
	return string(r[:120])
}

func detectFileMode(path, text, requestedMode string) string {
	base := filepath.Base(path)
	if strings.HasSuffix(base, ".min.css") || strings.HasSuffix(base, ".min.js") {
		return ""
	}
	ext := strings.ToLower(filepath.Ext(path))
	if requestedMode == "website" {
		if webExts[ext] || jsExts[ext] {
			return "website"
		}
		return ""
	}
	if requestedMode == "app" {
		if appExts[ext] || jsExts[ext] || ext == ".xml" {
			return "app"
		}
		return ""
	}
	if appExts[ext] {
		return "app"
	}
	if ext == ".xml" {
		if strings.Contains(text, "xmlns:android") {
			return "app"
		}
		return ""
	}
	if webExts[ext] {
		return "website"
	}
	if jsExts[ext] {
		if reRNImport.MatchString(text) || strings.Contains(text, "StyleSheet.create(") {
			return "app"
		}
		for _, tok := range []string{"className=", "class=", "<svg", "style={{", "styled."} {
			if strings.Contains(text, tok) {
				return "website"
			}
		}
	}
	return ""
}

func collectFiles(paths []string) ([]string, error) {
	var out []string
	for _, raw := range paths {
		st, err := os.Stat(raw)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("Path not found: %s", raw)
			}
			return nil, err
		}
		if !st.IsDir() {
			out = append(out, raw)
			continue
		}
		var walkErr error
		walkErr = filepath.WalkDir(raw, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if p != raw {
					name := d.Name()
					if ignoreDirs[name] || strings.HasPrefix(name, ".") {
						return filepath.SkipDir
					}
				}
				return nil
			}
			out = append(out, p)
			return nil
		})
		if walkErr != nil {
			return nil, walkErr
		}
	}
	sort.Strings(out)
	return out, nil
}

func extractIconPx(line string) (int, bool) {
	if m := reIconTwSize.FindStringSubmatch(line); m != nil {
		if v, ok := twSizePx[m[1]]; ok {
			return v, true
		}
	}
	if m := reIconArbWidth.FindStringSubmatch(line); m != nil {
		if v, err := strconv.Atoi(m[1]); err == nil {
			return v, true
		}
	}
	if m := reIconAttrWidth.FindStringSubmatch(line); m != nil {
		raw := m[1]
		if raw == "" {
			raw = m[2]
		}
		if v, err := strconv.Atoi(raw); err == nil {
			return v, true
		}
	}
	return 0, false
}

func findFlexAttr(line string) (string, bool) {
	for _, m := range reFlexAttr.FindAllStringSubmatch(line, -1) {
		if m[1] == m[3] {
			return m[2], true
		}
	}
	return "", false
}

func collectDirectFlexWindow(lines []string, startIdx int) []string {
	out := []string{lines[startIdx]}
	limit := startIdx + 6
	if limit > len(lines) {
		limit = len(lines)
	}
	for j := startIdx + 1; j < limit; j++ {
		cur := lines[j]
		if _, ok := findFlexAttr(cur); ok {
			break
		}
		out = append(out, cur)
		if reCloseTag.MatchString(cur) {
			break
		}
	}
	return out
}

func hasAbsNudgeWeb(line string) bool {
	if reAbsNudgeWeb1.MatchString(line) || reAbsNudgeWeb3.MatchString(line) {
		return true
	}
	for _, posLoc := range reAbsPosJS.FindAllStringIndex(line, -1) {
		tail := line[posLoc[1]:]
		if closeIdx := strings.IndexByte(tail, '}'); closeIdx != -1 {
			tail = tail[:closeIdx]
		}
		for _, propLoc := range reAbsNudgePropJS.FindAllStringIndex(tail, -1) {
			end := propLoc[1]
			if end == len(tail) || (!isWordByte(tail[end]) && tail[end] != '%') {
				return true
			}
		}
	}
	return false
}

func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func lintWebsite(fstr string, lines []string) []Issue {
	var issues []Issue
	ext := strings.ToLower(filepath.Ext(fstr))

	var svgW, svgH float64
	if ext == ".svg" {
		end := 20
		if end > len(lines) {
			end = len(lines)
		}
		if m := reSVGViewBox.FindStringSubmatch(strings.Join(lines[:end], "\n")); m != nil {
			svgW, _ = strconv.ParseFloat(m[1], 64)
			svgH, _ = strconv.ParseFloat(m[2], 64)
		}
	}

	for i, line := range lines {
		idx := i + 1
		if strings.Contains(line, "grid-check-ignore") {
			continue
		}
		stripped := strings.TrimSpace(line)
		if stripped == "" || strings.HasPrefix(stripped, "//") || strings.HasPrefix(stripped, "/*") ||
			strings.HasPrefix(stripped, "*") || strings.HasPrefix(stripped, "<!--") {
			continue
		}
		snip := clipSnippet(stripped)

		// G01 & G02: CSS spacing properties
		for _, m := range reCSSSpacing.FindAllStringSubmatch(line, -1) {
			prop := strings.ToLower(m[1])
			rhs := m[2]
			if strings.Contains(rhs, "calc(") || strings.Contains(rhs, "var(") {
				continue
			}
			for _, loc := range rePx.FindAllStringSubmatchIndex(rhs, -1) {
				if loc[0] > 0 && isWordDotDash(rhs[loc[0]-1]) {
					continue
				}
				full := rhs[loc[0]:loc[1]]
				val, err := strconv.ParseFloat(rhs[loc[2]:loc[3]], 64)
				if err != nil {
					continue
				}
				if isOff4Grid(val) {
					issues = append(issues, Issue{
						Rule: "G01-OFF-GRID-SPACING", Severity: "FAIL", File: fstr, Line: idx,
						Message: fmt.Sprintf("CSS `%s` uses off-grid `%s` (not multiple of 4px).", prop, full),
						Fix:     fmt.Sprintf("Snap to %dpx (or 8px base: %dpx).", nearestGrid(val, 4), nearestGrid(val, 8)),
						Snippet: snip,
					})
				} else if !strings.HasSuffix(prop, "gap") && isSubgridContainer(val) {
					issues = append(issues, Issue{
						Rule: "G02-SUBGRID-ON-CONTAINER", Severity: "WARN", File: fstr, Line: idx,
						Message: fmt.Sprintf("CSS `%s: %s` uses 4px sub-grid on outer container spacing.", prop, full),
						Fix:     fmt.Sprintf("Prefer 8px base grid: %dpx.", nearestGrid(val, 8)),
						Snippet: snip,
					})
				}
			}
		}

		// G01: Inline JS/JSX style spacing
		if jsExts[ext] && (strings.Contains(line, "style={{") || reJSXStyleLine.MatchString(line)) {
			for _, loc := range reJSXStyleSpacing.FindAllStringSubmatchIndex(line, -1) {
				prop := line[loc[2]:loc[3]]
				var rawN string
				if loc[4] != -1 {
					q1 := line[loc[4]:loc[5]]
					q2 := line[loc[8]:loc[9]]
					if q1 != q2 {
						continue
					}
					rawN = line[loc[6]:loc[7]]
				} else if loc[10] != -1 {
					end := loc[1]
					if end < len(line) && (isWordByte(line[end]) || line[end] == '%') {
						continue
					}
					rawN = line[loc[10]:loc[11]]
				}
				val, err := strconv.ParseFloat(rawN, 64)
				if err == nil && isOff4Grid(val) {
					issues = append(issues, Issue{
						Rule: "G01-OFF-GRID-SPACING", Severity: "FAIL", File: fstr, Line: idx,
						Message: fmt.Sprintf("Inline style `%s: %s` is off the 4px sub-grid.", prop, rawN),
						Fix:     fmt.Sprintf("Use %d (or 8px base: %d).", nearestGrid(val, 4), nearestGrid(val, 8)),
						Snippet: snip,
					})
				}
			}
		}

		// G01: Tailwind arbitrary pixel spacing
		for _, loc := range reTwArbSpacing.FindAllStringSubmatchIndex(line, -1) {
			if loc[0] > 0 && isWordOrDash(line[loc[0]-1]) {
				continue
			}
			val, err := strconv.ParseFloat(line[loc[2]:loc[3]], 64)
			if err == nil && isOff4Grid(val) {
				ng := nearestGrid(val, 4)
				issues = append(issues, Issue{
					Rule: "G01-OFF-GRID-SPACING", Severity: "FAIL", File: fstr, Line: idx,
					Message: fmt.Sprintf("Tailwind `%s` breaks the 4px sub-grid.", line[loc[0]:loc[1]]),
					Fix:     fmt.Sprintf("Use standard Tailwind token (%dpx = unit %d).", ng, ng/4),
					Snippet: snip,
				})
			}
		}

		// G01: Tailwind half-step spacing
		for _, loc := range reTwHalfStep.FindAllStringSubmatchIndex(line, -1) {
			if loc[0] > 0 && isWordOrDash(line[loc[0]-1]) {
				continue
			}
			stepF, err := strconv.ParseFloat(line[loc[2]:loc[3]], 64)
			if err == nil {
				stepVal := stepF * 4
				ng := nearestGrid(stepVal, 4)
				issues = append(issues, Issue{
					Rule: "G01-OFF-GRID-SPACING", Severity: "FAIL", File: fstr, Line: idx,
					Message: fmt.Sprintf("Tailwind `%s` resolves to %dpx (off 4px sub-grid).", line[loc[0]:loc[1]], int(stepVal)),
					Fix:     fmt.Sprintf("Use an integer Tailwind unit (%d = %dpx).", ng/4, ng),
					Snippet: snip,
				})
			}
		}

		// G02: Tailwind container 5/7/9/11 padding/margin
		for _, loc := range reTwSubgridCont.FindAllStringSubmatchIndex(line, -1) {
			if loc[0] > 0 && isWordOrDash(line[loc[0]-1]) {
				continue
			}
			n, err := strconv.Atoi(line[loc[2]:loc[3]])
			if err == nil {
				px := n * 4
				ng := nearestGrid(float64(px), 8)
				issues = append(issues, Issue{
					Rule: "G02-SUBGRID-ON-CONTAINER", Severity: "WARN", File: fstr, Line: idx,
					Message: fmt.Sprintf("Tailwind `%s` (%dpx) uses 4px sub-grid on outer spacing.", line[loc[0]:loc[1]], px),
					Fix:     fmt.Sprintf("Prefer 8px base grid (%dpx = unit %d).", ng, ng/4),
					Snippet: snip,
				})
			}
		}

		// G03: Off-grid icon size
		if reIconHint.MatchString(line) {
			for _, m := range reIconArbPx.FindAllStringSubmatch(line, -1) {
				rawN := m[1]
				if rawN == "" {
					rawN = m[2]
				}
				if rawN == "" {
					rawN = m[3]
				}
				if rawN != "" {
					val, err := strconv.ParseFloat(rawN, 64)
					if err == nil && isOff4Grid(val) {
						issues = append(issues, Issue{
							Rule: "G03-ICON-LINEHEIGHT-MISMATCH", Severity: "FAIL", File: fstr, Line: idx,
							Message: fmt.Sprintf("Icon size `%spx` is off 4px grid (often sized to font-size instead of line-height).", rawN),
							Fix:     fmt.Sprintf("Match text line-height (16, 20, 24, 28, or 32px; nearest: %dpx).", nearestGrid(val, 4)),
							Snippet: snip,
						})
					}
				}
			}
		}

		// G03 + G04: Flex icon+text container audit
		if cls, ok := findFlexAttr(line); ok && !strings.Contains(cls, "flex-col") {
			winLines := collectDirectFlexWindow(lines, i)
			window := strings.Join(winLines, "\n")
			if reIconHint.MatchString(window) {
				if !strings.Contains(cls, "items-center") && !reSelfCenter.MatchString(window) {
					issues = append(issues, Issue{
						Rule: "G04-MISSING-FLEX-CENTER", Severity: "FAIL", File: fstr, Line: idx,
						Message: "Flex container with icon+text is missing `items-center`.",
						Fix:     "Use `inline-flex items-center gap-2` to lock icon and text vertical centers.",
						Snippet: snip,
					})
				}
				lh := 0
				if lm := reLeading.FindStringSubmatch(window); lm != nil {
					if lv, err := strconv.Atoi(lm[1]); err == nil && lv >= 3 && lv <= 12 {
						lh = lv * 4
					}
				} else if tm := reTextSize.FindStringSubmatch(window); tm != nil {
					lh = twTextLH[tm[1]]
				}
				isz := 0
				for _, wline := range winLines {
					if reIconHint.MatchString(wline) {
						if px, found := extractIconPx(wline); found {
							isz = px
							break
						}
					}
				}
				if lh > 0 && isz > 0 && isz != lh {
					issues = append(issues, Issue{
						Rule: "G03-ICON-LINEHEIGHT-MISMATCH", Severity: "FAIL", File: fstr, Line: idx,
						Message: fmt.Sprintf("Icon bounding box (%dpx) does not match paired text line-height (%dpx).", isz, lh),
						Fix:     fmt.Sprintf("Set icon box to %dx%dpx (`size-%d shrink-0`) or adjust text line-height.", lh, lh, lh/4),
						Snippet: snip,
					})
				}
			}
		}

		// G05: Absolute positioning / tiny pixel nudge
		if hasAbsNudgeWeb(line) || (reIconHint.MatchString(line) && reIconAbs.MatchString(line) && reIconEdge.MatchString(line)) {
			issues = append(issues, Issue{
				Rule: "G05-ABSOLUTE-NUDGE", Severity: "FAIL", File: fstr, Line: idx,
				Message: "Detected `position: absolute` or tiny pixel nudge used for icon/text alignment.",
				Fix:     "Remove absolute/pixel nudge and wrap icon + text in `inline-flex items-center`.",
				Snippet: snip,
			})
		}

		// G06: Layout grid columns & breakpoint-matched gutter
		type gapInfo struct{ full, tok string }
		gapByBP := map[string]gapInfo{}
		for _, loc := range reTwGap.FindAllStringSubmatchIndex(line, -1) {
			if loc[0] > 0 && isWordOrDash(line[loc[0]-1]) {
				continue
			}
			if loc[1] < len(line) && isWordOrDash(line[loc[1]]) {
				continue
			}
			bp := ""
			if loc[2] != -1 {
				bp = line[loc[2]:loc[3]]
			}
			gapByBP[bp] = gapInfo{full: line[loc[0]:loc[1]], tok: line[loc[4]:loc[5]]}
		}
		for _, loc := range reGridCols.FindAllStringSubmatchIndex(line, -1) {
			if loc[0] > 0 && isWordOrDash(line[loc[0]-1]) {
				continue
			}
			bp := ""
			if loc[2] != -1 {
				bp = line[loc[2]:loc[3]]
			}
			cols, err := strconv.Atoi(line[loc[4]:loc[5]])
			if err != nil {
				continue
			}
			if cols == 5 || cols == 7 || cols == 9 || cols == 10 || cols == 11 {
				issues = append(issues, Issue{
					Rule: "G06-LAYOUT-GRID-VIOLATION", Severity: "WARN", File: fstr, Line: idx,
					Message: fmt.Sprintf("Non-standard layout grid `%s`.", line[loc[0]:loc[1]]),
					Fix:     "Use 12 columns (`grid-cols-12 gap-6`) on desktop or 4 columns (`grid-cols-4 gap-4`) on mobile.",
					Snippet: snip,
				})
			} else if cols == 12 {
				if matched, ok := gapByBP[bp]; ok {
					if matched.tok != "6" && matched.tok != "8" && matched.tok != "[24px]" && matched.tok != "[32px]" {
						issues = append(issues, Issue{
							Rule: "G06-LAYOUT-GRID-VIOLATION", Severity: "WARN", File: fstr, Line: idx,
							Message: fmt.Sprintf("12-column desktop grid uses `%s` instead of standard 24px gutter.", matched.full),
							Fix:     "Use `gap-6` (24px gutter) for 12-column desktop layout grids.",
							Snippet: snip,
						})
					}
				}
			} else if cols == 4 {
				if matched, ok := gapByBP[bp]; ok {
					if matched.tok != "4" && matched.tok != "6" && matched.tok != "[16px]" && matched.tok != "[24px]" {
						issues = append(issues, Issue{
							Rule: "G06-LAYOUT-GRID-VIOLATION", Severity: "WARN", File: fstr, Line: idx,
							Message: fmt.Sprintf("4-column mobile grid uses `%s` instead of standard 16px gutter.", matched.full),
							Fix:     "Use `gap-4` (16px gutter) for 4-column mobile layout grids.",
							Snippet: snip,
						})
					}
				}
			}
		}

		// G08: SVG Banner / Poster safe-zone
		if ext == ".svg" && svgW >= 200 && svgH >= 100 {
			for _, tm := range reSVGContentTag.FindAllStringSubmatch(line, -1) {
				attrs := tm[2]
				violated := false
				if xm := reSVGAttrX.FindStringSubmatch(attrs); xm != nil {
					if v, err := strconv.ParseFloat(xm[1], 64); err == nil && (v < 16 || v > svgW-16) {
						violated = true
					}
				}
				if ym := reSVGAttrY.FindStringSubmatch(attrs); ym != nil {
					if v, err := strconv.ParseFloat(ym[1], 64); err == nil && (v < 16 || v > svgH-16) {
						violated = true
					}
				}
				if trm := reSVGTranslate.FindStringSubmatch(attrs); trm != nil {
					tx, err1 := strconv.ParseFloat(trm[1], 64)
					ty := 0.0
					if trm[2] != "" {
						ty, _ = strconv.ParseFloat(trm[2], 64)
					}
					if err1 == nil && (tx < 16 || ty < 16 || tx > svgW-16 || ty > svgH-16) {
						violated = true
					}
				}
				if violated {
					issues = append(issues, Issue{
						Rule: "G08-SVG-SAFE-ZONE", Severity: "WARN", File: fstr, Line: idx,
						Message: fmt.Sprintf("SVG `<%s>` sits inside the 16px outer safe zone.", tm[1]),
						Fix:     "Maintain safe-zone padding >= 16px-24px from all canvas edges and group icon + text before aligning.",
						Snippet: snip,
					})
					break
				}
			}
		}
	}

	return issues
}

func hasAppAbsNudge(line string) bool {
	if reAppPositioned.MatchString(line) || reAppAbsPos.MatchString(line) {
		return true
	}
	for _, callMatch := range reAppOffsetCall.FindAllStringSubmatch(line, -1) {
		inner := callMatch[1]
		for _, argLoc := range reAppOffsetArg.FindAllStringIndex(inner, -1) {
			if argLoc[1] == len(inner) || !isWordOrDot(inner[argLoc[1]]) {
				return true
			}
		}
	}
	return false
}

func lintApp(fstr string, lines []string) []Issue {
	var issues []Issue
	ext := strings.ToLower(filepath.Ext(fstr))
	minTouch := 44
	if ext == ".kt" || ext == ".kts" || ext == ".xml" {
		minTouch = 48
	}

	type spacingVal struct {
		label string
		val   float64
	}

	for i, line := range lines {
		idx := i + 1
		if strings.Contains(line, "grid-check-ignore") {
			continue
		}
		stripped := strings.TrimSpace(line)
		if stripped == "" || strings.HasPrefix(stripped, "//") || strings.HasPrefix(stripped, "/*") ||
			strings.HasPrefix(stripped, "*") || strings.HasPrefix(stripped, "<!--") {
			continue
		}
		snip := clipSnippet(stripped)

		var vals []spacingVal
		switch ext {
		case ".swift":
			for _, m := range reSwiftSpacing.FindAllStringSubmatch(line, -1) {
				raw := m[1]
				if raw == "" {
					raw = m[2]
				}
				if v, err := strconv.ParseFloat(raw, 64); err == nil {
					vals = append(vals, spacingVal{m[0], v})
				}
			}
		case ".dart":
			for _, m := range reFlutterEdge.FindAllStringSubmatch(line, -1) {
				inner := m[1]
				for _, loc := range reNumLiteral.FindAllStringIndex(inner, -1) {
					if (loc[0] > 0 && isWordOrDot(inner[loc[0]-1])) || (loc[1] < len(inner) && isWordOrDot(inner[loc[1]])) {
						continue
					}
					tok := inner[loc[0]:loc[1]]
					if v, err := strconv.ParseFloat(tok, 64); err == nil {
						vals = append(vals, spacingVal{fmt.Sprintf("EdgeInsets(%s)", tok), v})
					}
				}
			}
			for _, m := range reFlutterSized.FindAllStringSubmatch(line, -1) {
				for _, wh := range reFlutterWH.FindAllStringSubmatch(m[1], -1) {
					if v, err := strconv.ParseFloat(wh[2], 64); err == nil {
						vals = append(vals, spacingVal{fmt.Sprintf("SizedBox(%s: %s)", wh[1], wh[2]), v})
					}
				}
			}
		case ".kt", ".kts":
			for _, m := range reComposeDp.FindAllStringSubmatch(line, -1) {
				if m[1] != "" {
					for _, dm := range reDpVal.FindAllStringSubmatch(m[1], -1) {
						if v, err := strconv.ParseFloat(dm[1], 64); err == nil {
							vals = append(vals, spacingVal{dm[1] + ".dp", v})
						}
					}
				} else if m[2] != "" {
					if v, err := strconv.ParseFloat(m[2], 64); err == nil {
						vals = append(vals, spacingVal{m[2] + ".dp", v})
					}
				}
			}
		case ".xml":
			for _, m := range reAndroidXMLDp.FindAllStringSubmatch(line, -1) {
				if v, err := strconv.ParseFloat(m[1], 64); err == nil {
					vals = append(vals, spacingVal{m[0], v})
				}
			}
		default:
			if jsExts[ext] {
				for _, loc := range reJSXStyleSpacing.FindAllStringSubmatchIndex(line, -1) {
					prop := line[loc[2]:loc[3]]
					var rawN string
					if loc[4] != -1 {
						if line[loc[4]:loc[5]] != line[loc[8]:loc[9]] {
							continue
						}
						rawN = line[loc[6]:loc[7]]
					} else if loc[10] != -1 {
						end := loc[1]
						if end < len(line) && (isWordByte(line[end]) || line[end] == '%') {
							continue
						}
						rawN = line[loc[10]:loc[11]]
					}
					if v, err := strconv.ParseFloat(rawN, 64); err == nil {
						vals = append(vals, spacingVal{fmt.Sprintf("%s: %s", prop, rawN), v})
					}
				}
			}
		}

		for _, sv := range vals {
			if isOff4Grid(sv.val) {
				issues = append(issues, Issue{
					Rule: "G01-OFF-GRID-SPACING", Severity: "FAIL", File: fstr, Line: idx,
					Message: fmt.Sprintf("App spacing `%s` is off the 4pt/dp sub-grid.", sv.label),
					Fix:     fmt.Sprintf("Snap to %d (or 8pt/dp base: %d).", nearestGrid(sv.val, 4), nearestGrid(sv.val, 8)),
					Snippet: snip,
				})
			}
		}

		// G03: Off-grid icon size & icon vs lineHeight mismatch
		ctxStart := idx - 3
		if ctxStart < 0 {
			ctxStart = 0
		}
		iconCtx := strings.Join(lines[ctxStart:idx], "\n")
		if reIconHint.MatchString(iconCtx) {
			for _, m := range reAppIconSize.FindAllStringSubmatch(line, -1) {
				var nums []float64
				for _, g := range m[1:] {
					if g != "" {
						if v, err := strconv.ParseFloat(g, 64); err == nil {
							nums = append(nums, v)
						}
					}
				}
				foundBad := false
				for _, v := range nums {
					if isOff4Grid(v) {
						issues = append(issues, Issue{
							Rule: "G03-ICON-LINEHEIGHT-MISMATCH", Severity: "FAIL", File: fstr, Line: idx,
							Message: fmt.Sprintf("App icon size `%g` breaks the 4pt/dp grid.", v),
							Fix:     fmt.Sprintf("Match paired text lineHeight (16, 20, 24, 28, or 32; nearest: %d).", nearestGrid(v, 4)),
							Snippet: snip,
						})
						foundBad = true
						break
					}
				}
				if !foundBad && len(nums) > 0 {
					isz := int(math.RoundToEven(nums[0]))
					wEnd := idx + 3
					if wEnd > len(lines) {
						wEnd = len(lines)
					}
					win := strings.Join(lines[ctxStart:wEnd], "\n")
					if lhm := reAppLineHeight.FindStringSubmatch(win); lhm != nil {
						if lh, err := strconv.Atoi(lhm[1]); err == nil && isz != lh {
							issues = append(issues, Issue{
								Rule: "G03-ICON-LINEHEIGHT-MISMATCH", Severity: "FAIL", File: fstr, Line: idx,
								Message: fmt.Sprintf("Icon size (%d) does not match paired text lineHeight (%d).", isz, lh),
								Fix:     fmt.Sprintf("Set icon frame to %dx%d to match text lineHeight.", lh, lh),
								Snippet: snip,
							})
						}
					}
				}
			}
		}

		// G04: Row container misaligned
		prevStart := idx - 4
		if prevStart < 0 {
			prevStart = 0
		}
		prevCtx := strings.Join(lines[prevStart:idx], "\n")
		isRowMisaligned := reAppHStackBad.MatchString(line) ||
			reAppComposeBad.MatchString(line) ||
			reAppRNRowBad.MatchString(line) ||
			(reAppFlutterBad.MatchString(line) && reAppFlutterRow.MatchString(prevCtx))
		if isRowMisaligned {
			wEnd := idx + 6
			if wEnd > len(lines) {
				wEnd = len(lines)
			}
			win := strings.Join(lines[i:wEnd], "\n")
			if reIconHint.MatchString(win) {
				issues = append(issues, Issue{
					Rule: "G04-MISSING-FLEX-CENTER", Severity: "FAIL", File: fstr, Line: idx,
					Message: "App row containing icon+text is not vertically centered.",
					Fix:     "Center align row (`alignment: .center` / `CrossAxisAlignment.center` / `Alignment.CenterVertically` / `alignItems: 'center'`).",
					Snippet: snip,
				})
			}
		}

		// G05: Manual pixel offset / absolute nudge
		if hasAppAbsNudge(line) {
			issues = append(issues, Issue{
				Rule: "G05-ABSOLUTE-NUDGE", Severity: "FAIL", File: fstr, Line: idx,
				Message: "Detected manual tiny offset / absolute positioning hack for alignment.",
				Fix:     "Remove manual offset and use centered row + icon box equal to text lineHeight.",
				Snippet: snip,
			})
		}

		// G07: Small touch target
		if reTouchWrap.MatchString(line) {
			var targetNums []int
			jEnd := idx + 4
			if jEnd > len(lines) {
				jEnd = len(lines)
			}
			for j := i; j < jEnd; j++ {
				cand := lines[j]
				if j > i && reIconHint.MatchString(cand) {
					continue
				}
				if j > i && reIconHint.MatchString(lines[j-1]) && strings.Contains(cand, ".frame(") {
					continue
				}
				if tm := reTouchSize.FindStringSubmatch(cand); tm != nil {
					for _, g := range tm[1:] {
						if g != "" {
							if v, err := strconv.Atoi(g); err == nil {
								targetNums = append(targetNums, v)
							}
						}
					}
					break
				}
			}
			if len(targetNums) > 0 {
				minVal := targetNums[0]
				for _, v := range targetNums[1:] {
					if v < minVal {
						minVal = v
					}
				}
				if minVal < minTouch {
					unit := "pt"
					if minTouch == 48 {
						unit = "dp"
					}
					issues = append(issues, Issue{
						Rule: "G07-APP-TOUCH-TARGET", Severity: "WARN", File: fstr, Line: idx,
						Message: fmt.Sprintf("Interactive control sized at %d%s (< %d%s minimum).", minVal, unit, minTouch, unit),
						Fix:     fmt.Sprintf("Keep hit target >= %d%s while centering the 20-24%s icon inside.", minTouch, unit, unit),
						Snippet: snip,
					})
				}
			}
		}
	}

	return issues
}

func executeLint(paths []string, mode string, strict bool) (LintReport, error) {
	files, err := collectFiles(paths)
	if err != nil {
		return LintReport{}, err
	}
	issues := make([]Issue, 0)
	scanned := 0

	for _, fp := range files {
		raw, err := os.ReadFile(fp)
		if err != nil || !utf8.Valid(raw) {
			continue
		}
		text := string(raw)
		fmode := detectFileMode(fp, text, mode)
		if fmode == "" {
			continue
		}
		scanned++
		lines := splitLines(text)
		if fmode == "website" {
			issues = append(issues, lintWebsite(fp, lines)...)
		} else {
			issues = append(issues, lintApp(fp, lines)...)
		}
	}

	fails, warns := 0, 0
	for _, iss := range issues {
		if iss.Severity == "FAIL" {
			fails++
		} else if iss.Severity == "WARN" {
			warns++
		}
	}
	status := "PASS"
	if fails > 0 || (strict && warns > 0) {
		status = "FAIL"
	}

	return LintReport{
		Status:       status,
		Mode:         mode,
		FilesScanned: scanned,
		Fails:        fails,
		Warns:        warns,
		Issues:       issues,
	}, nil
}
