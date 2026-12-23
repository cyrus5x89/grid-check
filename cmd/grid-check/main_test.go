package main

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func makeTestPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c := color.RGBA{240, 244, 248, 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestLintCleanWeb(t *testing.T) {
	tmp := t.TempDir()
	writeFile(t, tmp, "Page.tsx", `
		export function Page() {
		  return (
		    <div className="grid grid-cols-4 gap-4 lg:grid-cols-12 lg:gap-6 p-6">
		      <div className="flex justify-between gap-4">
		        <p>Choose an icon</p>
		        <img src="/favicon.png" width="30" />
		        <button className="inline-flex items-center gap-2 px-4 py-2 text-sm leading-5">
		          <svg className="size-5 shrink-0" />
		          <span>Save</span>
		        </button>
		      </div>
		      <div className="p-4"><button className="inline-flex items-center gap-2 text-base leading-6"><svg className="size-6 shrink-0" /><span>Go</span></button></div>
		    </div>
		  );
		}
	`)
	writeFile(t, tmp, "styles.css", `
		.hero { padding: 5%; margin: 10%; gap: calc(1rem + 2px); padding-left: var(--pad); }
		.card { padding: 16px 24px; gap: 8px; }
	`)
	writeFile(t, tmp, "clean-banner.svg",
		`<svg x="0" y="0" viewBox="0,0,800,400"><rect x="0" y="0" width="800" height="400"/><text x="24" y="40">Safe</text></svg>`)

	rep, err := executeLint([]string{tmp}, "auto", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Status != "PASS" || rep.Fails != 0 || rep.Warns != 0 {
		b, _ := json.MarshalIndent(rep, "", "  ")
		t.Fatalf("expected PASS with 0 issues, got:\n%s", b)
	}
}

func TestLintBadWebAllRules(t *testing.T) {
	tmp := t.TempDir()
	writeFile(t, tmp, "Bad.tsx", `
		export function Bad() {
		  return (
		    <div className="grid grid-cols-5 gap-3 p-5 px-[13px] gap-0.5 ps-2.5" style={{ paddingTop: '13px' }}>
		      <button className="inline-flex gap-2 text-base leading-6">
		        <svg width="16" className="absolute top-[1px]" />
		        <span>Broken</span>
		      </button>
		      <span className="p-[13px]">ignored {/* grid-check-ignore */}</span>
		    </div>
		  );
		}
	`)
	writeFile(t, tmp, "bad.css", ".badge { position: absolute; top: 1px; padding: 2px; gap: 5px; }\n")
	writeFile(t, tmp, "bad-banner.svg",
		`<svg viewBox="0 0 800 400"><g transform="translate(4, 24)"><text x="790" y="40">Edge</text></g></svg>`)

	rep, err := executeLint([]string{tmp}, "website", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Status != "FAIL" {
		t.Fatalf("expected FAIL, got %s", rep.Status)
	}
	rules := map[string]bool{}
	cssRules := map[string]bool{}
	for _, iss := range rep.Issues {
		rules[iss.Rule] = true
		if strings.HasSuffix(iss.File, "bad.css") {
			cssRules[iss.Rule] = true
		}
		if strings.Contains(iss.Snippet, "ignored") {
			t.Fatalf("grid-check-ignore line was not skipped: %+v", iss)
		}
	}
	for _, want := range []string{
		"G01-OFF-GRID-SPACING",
		"G02-SUBGRID-ON-CONTAINER",
		"G03-ICON-LINEHEIGHT-MISMATCH",
		"G04-MISSING-FLEX-CENTER",
		"G05-ABSOLUTE-NUDGE",
		"G06-LAYOUT-GRID-VIOLATION",
		"G08-SVG-SAFE-ZONE",
	} {
		if !rules[want] {
			t.Errorf("missing expected rule %s in %v", want, rules)
		}
	}
	if !cssRules["G05-ABSOLUTE-NUDGE"] || !cssRules["G01-OFF-GRID-SPACING"] {
		t.Errorf("expected G01 & G05 in bad.css, got %v", cssRules)
	}
	// Multi-property JS/Swift G05 regression tests (no RE2 greedy miss)
	if !hasAbsNudgeWeb(`style={{ position: 'absolute', top: 1, left: 16 }}`) {
		t.Errorf("expected hasAbsNudgeWeb to catch top: 1 before left: 16")
	}
	if !hasAppAbsNudge(`.offset(x: 1, y: 10)`) {
		t.Errorf("expected hasAppAbsNudge to catch x: 1 before y: 10")
	}
}

func TestLintAppCleanAndBad(t *testing.T) {
	cleanDir := t.TempDir()
	writeFile(t, cleanDir, "Clean.swift", `
		Button(action: {}) {
		    HStack(alignment: .center, spacing: 8) {
		        Image(systemName: "star")
		            .frame(width: 20, height: 20)
		        Text("OK")
		    }
		    .padding(.horizontal, 16)
		}
		.frame(width: 150, height: 44)
	`)
	writeFile(t, cleanDir, "clean.dart", `
		Column(
		  crossAxisAlignment: CrossAxisAlignment.start,
		  children: [
		    Row(
		      crossAxisAlignment: CrossAxisAlignment.center,
		      children: [
		        Icon(Icons.check, size: 20),
		        SizedBox(width: 8, height: 20),
		        Text('OK'),
		      ],
		    ),
		    Padding(padding: EdgeInsets.all(16)),
		  ],
		);
	`)
	writeFile(t, cleanDir, "Clean.kt", `
		IconButton(onClick = {}, modifier = Modifier.size(48.dp)) {
		    Row(
		        verticalAlignment = Alignment.CenterVertically,
		        horizontalArrangement = Arrangement.spacedBy(8.dp),
		    ) {
		        Icon(Icons.Default.Check, null, modifier = Modifier.size(20.dp))
		        Text("OK", lineHeight = 20.sp)
		    }
		}
	`)
	writeFile(t, cleanDir, "layout.xml",
		`<LinearLayout xmlns:android="http://schemas.android.com/apk/res/android" android:padding="16dp" android:layout_marginTop="8dp"/>`)
	writeFile(t, cleanDir, "pom.xml", `<project><name>not-android</name></project>`)

	cleanRep, err := executeLint([]string{cleanDir}, "auto", true)
	if err != nil {
		t.Fatal(err)
	}
	if cleanRep.Status != "PASS" || cleanRep.FilesScanned != 4 || cleanRep.Fails != 0 || cleanRep.Warns != 0 {
		b, _ := json.MarshalIndent(cleanRep, "", "  ")
		t.Fatalf("unexpected clean app report:\n%s", b)
	}

	badDir := t.TempDir()
	writeFile(t, badDir, "Bad.swift", `
		HStack(alignment: .top, spacing: 5) {
		    Image(systemName: "star")
		        .frame(width: 24, height: 15)
		        .offset(x: 0, y: 1)
		}
	`)
	writeFile(t, badDir, "bad.dart", `
		Row(
		  crossAxisAlignment: CrossAxisAlignment.start,
		  children: [
		    Icon(Icons.star, size: 14),
		    SizedBox(width: 5, height: 8),
		    Padding(padding: EdgeInsets.all(13)),
		  ],
		);
	`)
	writeFile(t, badDir, "Bad.kt", `
		IconButton(onClick = {}, modifier = Modifier.size(44.dp)) {
		    Icon(Icons.Default.Check, null, modifier = Modifier.padding(7.dp).size(15.dp).offset(y = 1.dp))
		}
	`)
	writeFile(t, badDir, "bad_layout.xml",
		`<View xmlns:android="http://schemas.android.com/apk/res/android" android:padding="13dp"/>`)
	writeFile(t, badDir, "BadRN.tsx", `
		import { Pressable, Text } from 'react-native';
		export const Row = () => (
		  <Pressable style={{ flexDirection: 'row', alignItems: 'flex-start', gap: 5, width: 32, height: 32 }}>
		    <CheckIcon size={16} />
		    <Text style={{ fontSize: 16, lineHeight: 24, position: 'absolute', top: 1 }}>Go</Text>
		  </Pressable>
		);
	`)
	writeFile(t, badDir, "math.ts", "export const add = (a: number, b: number) => a + b;\n")

	badRep, err := executeLint([]string{badDir}, "auto", false)
	if err != nil {
		t.Fatal(err)
	}
	if badRep.Status != "FAIL" || badRep.FilesScanned != 5 {
		t.Fatalf("expected FAIL across 5 files, got status=%s files=%d", badRep.Status, badRep.FilesScanned)
	}
	byFile := map[string]map[string]bool{}
	foundSwift15 := false
	for _, iss := range badRep.Issues {
		bn := filepath.Base(iss.File)
		if byFile[bn] == nil {
			byFile[bn] = map[string]bool{}
		}
		byFile[bn][iss.Rule] = true
		if bn == "Bad.swift" && iss.Rule == "G03-ICON-LINEHEIGHT-MISMATCH" && strings.Contains(iss.Message, "`15`") {
			foundSwift15 = true
		}
	}
	if !foundSwift15 {
		t.Errorf("expected Bad.swift G03 to report `15`")
	}
	check := func(file string, wants ...string) {
		for _, w := range wants {
			if !byFile[file][w] {
				t.Errorf("%s missing rule %s (got %v)", file, w, byFile[file])
			}
		}
	}
	check("Bad.swift", "G01-OFF-GRID-SPACING", "G03-ICON-LINEHEIGHT-MISMATCH", "G04-MISSING-FLEX-CENTER", "G05-ABSOLUTE-NUDGE")
	check("bad.dart", "G01-OFF-GRID-SPACING", "G03-ICON-LINEHEIGHT-MISMATCH", "G04-MISSING-FLEX-CENTER")
	check("Bad.kt", "G01-OFF-GRID-SPACING", "G03-ICON-LINEHEIGHT-MISMATCH", "G05-ABSOLUTE-NUDGE", "G07-APP-TOUCH-TARGET")
	check("bad_layout.xml", "G01-OFF-GRID-SPACING")
	check("BadRN.tsx", "G01-OFF-GRID-SPACING", "G03-ICON-LINEHEIGHT-MISMATCH", "G04-MISSING-FLEX-CENTER", "G05-ABSOLUTE-NUDGE", "G07-APP-TOUCH-TARGET")
}

func TestResolveAndOverlayModes(t *testing.T) {
	r, err := resolveCoarseFine(800, 800, "A1", "A1")
	if err != nil {
		t.Fatal(err)
	}
	center := r["center"].(map[string]int)
	if center["x"] != 6 || center["y"] != 6 {
		t.Fatalf("expected bankers-rounded center {6,6}, got %+v", center)
	}

	r2, err := resolveCoarseFine(1920, 1080, "C4:D5", "H8")
	if err != nil {
		t.Fatal(err)
	}
	cb := r2["coarse_bbox"].([]int)
	tb := r2["target_bbox"].([]int)
	if cb[0] != 480 || cb[1] != 405 || cb[2] != 960 || cb[3] != 675 || tb[2] != 960 || tb[3] != 675 {
		t.Fatalf("unexpected resolve bbox: coarse=%v target=%v", cb, tb)
	}
	if _, err := resolveCoarseFine(1920, 1080, "Z9", "A1"); err == nil {
		t.Fatalf("expected error for invalid cell Z9")
	}

	tmp := t.TempDir()
	src := filepath.Join(tmp, "screen.png")
	makeTestPNG(t, src, 2560, 1600)

	// Coarse
	mCoarse, err := executeOverlay(overlayOpts{Image: src, Output: filepath.Join(tmp, "coarse.png"), Mode: "coarse"})
	if err != nil {
		t.Fatal(err)
	}
	if len(mCoarse["cells"].(map[string][]int)) != 64 {
		t.Fatalf("expected 64 coarse cells")
	}

	// Fine
	mFine, err := executeOverlay(overlayOpts{Image: src, Output: filepath.Join(tmp, "fine.png"), Mode: "fine", Cell: "C4:D5", ShortSide: 512})
	if err != nil {
		t.Fatal(err)
	}
	rs := mFine["resized_size"].([]int)
	if min(rs[0], rs[1]) != 512 {
		t.Fatalf("expected short side 512, got %v", rs)
	}

	// Single
	mSingle, err := executeOverlay(overlayOpts{Image: src, Output: filepath.Join(tmp, "single.png"), Mode: "single", Size: "1280x800", Step: 80})
	if err != nil {
		t.Fatal(err)
	}
	osize := mSingle["output_size"].([]int)
	if osize[0] != 1280 || osize[1] != 800 || len(mSingle["warnings"].([]string)) != 0 {
		t.Fatalf("unexpected single overlay meta: %+v", mSingle)
	}
	if _, err := executeOverlay(overlayOpts{Image: src, Output: filepath.Join(tmp, "bad.png"), Mode: "single", Size: "0x800", Step: 80}); err == nil {
		t.Fatalf("expected error on 0x800")
	}

	// Retina SoM
	boxesPath := writeFile(t, tmp, "boxes.json", `{"viewport":{"width":1280,"height":800,"devicePixelRatio":2},"somBoxes":[{"id":1,"x":100,"y":50,"w":80,"h":40}]}`)
	mSom, err := executeOverlay(overlayOpts{Image: src, Output: filepath.Join(tmp, "som.png"), Mode: "som", Boxes: boxesPath})
	if err != nil {
		t.Fatal(err)
	}
	sc := mSom["scale"].([]float64)
	marks := mSom["marks"].([]map[string]any)
	bbox := marks[0]["bbox"].([]int)
	if sc[0] != 2.0 || sc[1] != 2.0 || bbox[0] != 200 || bbox[1] != 100 || bbox[2] != 360 || bbox[3] != 180 {
		t.Fatalf("unexpected Retina SoM output: scale=%v bbox=%v", sc, bbox)
	}
	if _, err := executeOverlay(overlayOpts{Image: src, Output: filepath.Join(tmp, "som2.png"), Mode: "som", Boxes: filepath.Join(tmp, "nope.json")}); err == nil {
		t.Fatalf("expected error on missing boxes file")
	}
}
