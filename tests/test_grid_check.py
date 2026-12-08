import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "grid_check.py"
DOM_JS = ROOT / "scripts" / "dom_audit.js"

sys.path.insert(0, str(ROOT / "scripts"))
import grid_check as gc  # noqa: E402


class TestGridCheckWeb(unittest.TestCase):
    def _run(self, *args: str) -> subprocess.CompletedProcess:
        return subprocess.run(
            [sys.executable, str(SCRIPT), *args],
            capture_output=True,
            text=True,
        )

    def test_clean_web_responsive_and_false_positive_guards(self):
        with tempfile.TemporaryDirectory() as tmp:
            tsx = Path(tmp) / "Page.tsx"
            tsx.write_text(
                """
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
                """,
                encoding="utf-8",
            )
            css = Path(tmp) / "styles.css"
            css.write_text(
                """
                .hero { padding: 5%; margin: 10%; gap: calc(1rem + 2px); padding-left: var(--pad); }
                .card { padding: 16px 24px; gap: 8px; }
                """,
                encoding="utf-8",
            )
            svg = Path(tmp) / "clean-banner.svg"
            svg.write_text(
                '<svg x="0" y="0" viewBox="0,0,800,400"><rect x="0" y="0" width="800" height="400"/><text x="24" y="40">Safe</text></svg>',
                encoding="utf-8",
            )
            res = self._run("lint", tmp, "--mode", "auto", "--strict", "--json")
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            data = json.loads(res.stdout)
            self.assertEqual(data["fails"], 0)
            self.assertEqual(data["warns"], 0)

    def test_bad_web_catches_all_rules_including_css_and_half_steps(self):
        with tempfile.TemporaryDirectory() as tmp:
            tsx = Path(tmp) / "Bad.tsx"
            tsx.write_text(
                """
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
                """,
                encoding="utf-8",
            )
            css = Path(tmp) / "bad.css"
            css.write_text(
                ".badge { position: absolute; top: 1px; padding: 2px; gap: 5px; }\n",
                encoding="utf-8",
            )
            svg = Path(tmp) / "bad-banner.svg"
            svg.write_text(
                '<svg viewBox="0 0 800 400"><g transform="translate(4, 24)"><text x="790" y="40">Edge</text></g></svg>',
                encoding="utf-8",
            )
            res = self._run("lint", tmp, "--mode", "website", "--json")
            self.assertEqual(res.returncode, 1)
            data = json.loads(res.stdout)
            rules = {i["rule"] for i in data["issues"]}
            for expected in (
                "G01-OFF-GRID-SPACING",
                "G02-SUBGRID-ON-CONTAINER",
                "G03-ICON-LINEHEIGHT-MISMATCH",
                "G04-MISSING-FLEX-CENTER",
                "G05-ABSOLUTE-NUDGE",
                "G06-LAYOUT-GRID-VIOLATION",
                "G08-SVG-SAFE-ZONE",
            ):
                self.assertIn(expected, rules, f"Missing {expected} in {rules}")
            # CSS absolute + 2px spacing caught
            css_rules = {i["rule"] for i in data["issues"] if i["file"].endswith("bad.css")}
            self.assertIn("G05-ABSOLUTE-NUDGE", css_rules)
            self.assertIn("G01-OFF-GRID-SPACING", css_rules)
            # Inline ignore works
            self.assertFalse(any("ignored" in i["snippet"] for i in data["issues"]))


class TestGridCheckApp(unittest.TestCase):
    def _run(self, *args: str) -> subprocess.CompletedProcess:
        return subprocess.run(
            [sys.executable, str(SCRIPT), *args],
            capture_output=True,
            text=True,
        )

    def test_clean_app_frameworks_no_false_positives(self):
        with tempfile.TemporaryDirectory() as tmp:
            Path(tmp, "Clean.swift").write_text(
                """
                Button(action: {}) {
                    HStack(alignment: .center, spacing: 8) {
                        Image(systemName: "star")
                            .frame(width: 20, height: 20)
                        Text("OK")
                    }
                    .padding(.horizontal, 16)
                }
                .frame(width: 150, height: 44)
                """,
                encoding="utf-8",
            )
            Path(tmp, "clean.dart").write_text(
                """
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
                """,
                encoding="utf-8",
            )
            Path(tmp, "Clean.kt").write_text(
                """
                IconButton(onClick = {}, modifier = Modifier.size(48.dp)) {
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        Icon(Icons.Default.Check, null, modifier = Modifier.size(20.dp))
                        Text("OK", lineHeight = 20.sp)
                    }
                }
                """,
                encoding="utf-8",
            )
            Path(tmp, "layout.xml").write_text(
                '<LinearLayout xmlns:android="http://schemas.android.com/apk/res/android" android:padding="16dp" android:layout_marginTop="8dp"/>',
                encoding="utf-8",
            )
            Path(tmp, "pom.xml").write_text("<project><name>not-android</name></project>", encoding="utf-8")

            res = self._run("lint", tmp, "--mode", "auto", "--strict", "--json")
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            data = json.loads(res.stdout)
            self.assertEqual(data["files_scanned"], 4)  # pom.xml skipped
            self.assertEqual(data["fails"], 0)
            self.assertEqual(data["warns"], 0)

    def test_bad_app_frameworks_caught(self):
        with tempfile.TemporaryDirectory() as tmp:
            Path(tmp, "Bad.swift").write_text(
                """
                HStack(alignment: .top, spacing: 5) {
                    Image(systemName: "star")
                        .frame(width: 24, height: 15)
                        .offset(x: 0, y: 1)
                }
                """,
                encoding="utf-8",
            )
            Path(tmp, "bad.dart").write_text(
                """
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(Icons.star, size: 14),
                    SizedBox(width: 5, height: 8),
                    Padding(padding: EdgeInsets.all(13)),
                  ],
                );
                """,
                encoding="utf-8",
            )
            Path(tmp, "Bad.kt").write_text(
                """
                IconButton(onClick = {}, modifier = Modifier.size(44.dp)) {
                    Icon(Icons.Default.Check, null, modifier = Modifier.padding(7.dp).size(15.dp).offset(y = 1.dp))
                }
                """,
                encoding="utf-8",
            )
            Path(tmp, "bad_layout.xml").write_text(
                '<View xmlns:android="http://schemas.android.com/apk/res/android" android:padding="13dp"/>',
                encoding="utf-8",
            )
            Path(tmp, "BadRN.tsx").write_text(
                """
                import { Pressable, Text } from 'react-native';
                export const Row = () => (
                  <Pressable style={{ flexDirection: 'row', alignItems: 'flex-start', gap: 5, width: 32, height: 32 }}>
                    <CheckIcon size={16} />
                    <Text style={{ fontSize: 16, lineHeight: 24, position: 'absolute', top: 1 }}>Go</Text>
                  </Pressable>
                );
                """,
                encoding="utf-8",
            )
            res = self._run("lint", tmp, "--mode", "auto", "--json")
            self.assertEqual(res.returncode, 1)
            issues = json.loads(res.stdout)["issues"]
            by_file = {}
            for i in issues:
                by_file.setdefault(Path(i["file"]).name, set()).add(i["rule"])

            # Swift: reports 15 (not 24) + G01 + G04 + G05
            self.assertTrue({"G01-OFF-GRID-SPACING", "G03-ICON-LINEHEIGHT-MISMATCH", "G04-MISSING-FLEX-CENTER", "G05-ABSOLUTE-NUDGE"} <= by_file["Bad.swift"])
            self.assertTrue(any("`15`" in i["message"] for i in issues if i["file"].endswith("Bad.swift") and i["rule"] == "G03-ICON-LINEHEIGHT-MISMATCH"))
            # Flutter: SizedBox(width: 5, height: 8) + EdgeInsets(13) + Row CrossAxisAlignment.start + Icon 14
            self.assertTrue({"G01-OFF-GRID-SPACING", "G03-ICON-LINEHEIGHT-MISMATCH", "G04-MISSING-FLEX-CENTER"} <= by_file["bad.dart"])
            # Compose: 44.dp < 48dp Android touch target + chained .size(15.dp) + .offset(y = 1.dp) + padding(7.dp)
            self.assertTrue({"G01-OFF-GRID-SPACING", "G03-ICON-LINEHEIGHT-MISMATCH", "G05-ABSOLUTE-NUDGE", "G07-APP-TOUCH-TARGET"} <= by_file["Bad.kt"])
            # Android XML
            self.assertIn("G01-OFF-GRID-SPACING", by_file["bad_layout.xml"])
            # React Native
            self.assertTrue({"G01-OFF-GRID-SPACING", "G03-ICON-LINEHEIGHT-MISMATCH", "G04-MISSING-FLEX-CENTER", "G05-ABSOLUTE-NUDGE", "G07-APP-TOUCH-TARGET"} <= by_file["BadRN.tsx"])

    def test_non_ui_ts_skipped_in_auto(self):
        with tempfile.TemporaryDirectory() as tmp:
            util = Path(tmp) / "math.ts"
            util.write_text("export const add = (a: number, b: number) => a + b;\n", encoding="utf-8")
            res = self._run("lint", str(util), "--mode", "auto", "--json")
            self.assertEqual(res.returncode, 0)
            self.assertEqual(json.loads(res.stdout)["files_scanned"], 0)


class TestVisualAndDom(unittest.TestCase):
    def test_resolve_cli_and_math(self):
        r = gc.resolve_coarse_fine(800, 800, "A1", "A1")
        self.assertEqual(r["coarse_bbox"], [0, 0, 100, 100])
        self.assertEqual(r["center"], {"x": 6, "y": 6})

        cli_ok = subprocess.run(
            [sys.executable, str(SCRIPT), "resolve", "--width", "1920", "--height", "1080", "--coarse", "C4:D5", "--fine", "H8"],
            capture_output=True, text=True,
        )
        self.assertEqual(cli_ok.returncode, 0)
        d = json.loads(cli_ok.stdout)
        self.assertEqual(d["coarse_bbox"], [480, 405, 960, 675])
        self.assertEqual(d["target_bbox"][2:], [960, 675])

        cli_bad = subprocess.run(
            [sys.executable, str(SCRIPT), "resolve", "--width", "1920", "--height", "1080", "--coarse", "Z9", "--fine", "A1"],
            capture_output=True, text=True,
        )
        self.assertEqual(cli_bad.returncode, 2)

    def test_overlays_and_retina_som(self):
        try:
            from PIL import Image
        except ImportError:
            self.skipTest("Pillow not installed")

        with tempfile.TemporaryDirectory() as tmp:
            tmp_p = Path(tmp)
            src = tmp_p / "screen.png"
            # Retina 2x screenshot of 1280x800 viewport -> 2560x1600 physical px
            Image.new("RGB", (2560, 1600), (240, 244, 248)).save(src)

            # Coarse 8x8
            out_coarse = tmp_p / "coarse.png"
            r1 = subprocess.run(
                [sys.executable, str(SCRIPT), "overlay", str(src), "-o", str(out_coarse), "--mode", "coarse"],
                capture_output=True, text=True, check=True,
            )
            self.assertEqual(len(json.loads(r1.stdout)["cells"]), 64)

            # Fine crop scaled to short side 512px
            out_fine = tmp_p / "fine.png"
            r2 = subprocess.run(
                [sys.executable, str(SCRIPT), "overlay", str(src), "-o", str(out_fine), "--mode", "fine", "--cell", "C4:D5"],
                capture_output=True, text=True, check=True,
            )
            self.assertEqual(min(json.loads(r2.stdout)["resized_size"]), 512)

            # Single-pass 1280x800 + invalid --size returns exit 2 cleanly
            out_single = tmp_p / "single.png"
            r3 = subprocess.run(
                [sys.executable, str(SCRIPT), "overlay", str(src), "-o", str(out_single), "--mode", "single", "--size", "1280x800", "--step", "80"],
                capture_output=True, text=True, check=True,
            )
            m3 = json.loads(r3.stdout)
            self.assertEqual(m3["output_size"], [1280, 800])
            self.assertEqual(m3["warnings"], [])

            r_bad_size = subprocess.run(
                [sys.executable, str(SCRIPT), "overlay", str(src), "-o", str(out_single), "--mode", "single", "--size", "0x800"],
                capture_output=True, text=True,
            )
            self.assertEqual(r_bad_size.returncode, 2)

            # Retina SoM scaling (logical 1280x800 -> physical 2560x1600 = 2.0x)
            boxes = tmp_p / "boxes.json"
            boxes.write_text(json.dumps({
                "viewport": {"width": 1280, "height": 800, "devicePixelRatio": 2},
                "somBoxes": [{"id": 1, "x": 100, "y": 50, "w": 80, "h": 40}],
            }), encoding="utf-8")
            out_som = tmp_p / "som.png"
            r4 = subprocess.run(
                [sys.executable, str(SCRIPT), "overlay", str(src), "-o", str(out_som), "--mode", "som", "--boxes", str(boxes)],
                capture_output=True, text=True, check=True,
            )
            m4 = json.loads(r4.stdout)
            self.assertEqual(m4["scale"], [2.0, 2.0])
            self.assertEqual(m4["marks"][0]["bbox"], [200, 100, 360, 180])

            # Missing boxes file returns exit 2 (not traceback)
            r_missing = subprocess.run(
                [sys.executable, str(SCRIPT), "overlay", str(src), "-o", str(out_som), "--mode", "som", "--boxes", str(tmp_p / "nope.json")],
                capture_output=True, text=True,
            )
            self.assertEqual(r_missing.returncode, 2)
            self.assertNotIn("Traceback", r_missing.stderr)

    def test_dom_audit_js_runtime_behavior(self):
        # Execute dom_audit.js against a lightweight mock DOM in Node
        harness = f"""
        const {{ auditGrid }} = require({json.dumps(str(DOM_JS))});
        function mkEl(tag, rect, cs, opts = {{}}) {{
          const el = {{
            tagName: tag.toUpperCase(),
            id: opts.id || "",
            className: opts.className || "",
            textContent: opts.textContent || "",
            children: [],
            childNodes: [],
            parentElement: null,
            _cs: Object.assign({{ display: "block", visibility: "visible", opacity: "1", flexDirection: "row", alignItems: "stretch", lineHeight: "20px", fontSize: "14px", paddingTop: "0px", paddingRight: "0px", paddingBottom: "0px", paddingLeft: "0px", marginTop: "0px", marginRight: "0px", marginBottom: "0px", marginLeft: "0px", gap: "0px", columnGap: "0px", gridTemplateColumns: "none" }}, cs),
            getBoundingClientRect: () => ({{ left: rect.x, top: rect.y, right: rect.x + rect.w, bottom: rect.y + rect.h, width: rect.w, height: rect.h }}),
            getAttribute: (k) => (opts.attrs || {{}})[k] || null,
          }};
          return el;
        }}
        function attach(parent, child) {{ child.parentElement = parent; parent.children.push(child); return child; }}

        // 1. Clean inline-flex icon+text button
        const okBtn = mkEl("button", {{ x: 16, y: 16, w: 120, h: 40 }}, {{ display: "inline-flex", alignItems: "center", columnGap: "8px", paddingLeft: "16px" }}, {{ id: "okBtn", textContent: "Save" }});
        const okIcon = attach(okBtn, mkEl("svg", {{ x: 32, y: 26, w: 20, h: 20 }}, {{}}));
        attach(okBtn, mkEl("span", {{ x: 60, y: 26, w: 40, h: 20 }}, {{ lineHeight: "20px" }}, {{ textContent: "Save" }}));

        // 2. Misaligned button (drifted icon + wrong size + odd padding)
        const badBtn = mkEl("button", {{ x: 16, y: 80, w: 120, h: 40 }}, {{ display: "flex", alignItems: "flex-start", columnGap: "5px", paddingLeft: "13px" }}, {{ id: "badBtn", textContent: "Edit" }});
        const badIcon = attach(badBtn, mkEl("svg", {{ x: 29, y: 82, w: 14, h: 14 }}, {{}}));
        attach(badBtn, mkEl("span", {{ x: 48, y: 90, w: 40, h: 24 }}, {{ lineHeight: "24px" }}, {{ textContent: "Edit" }}));

        // 3. Stacked card (icon above taller text -> must NOT flag as row drift)
        const card = mkEl("div", {{ x: 200, y: 16, w: 160, h: 100 }}, {{ display: "flex", flexDirection: "column", alignItems: "flex-start", gap: "8px" }}, {{ id: "card", textContent: "Title" }});
        const cardIcon = attach(card, mkEl("svg", {{ x: 200, y: 16, w: 24, h: 24 }}, {{}}));
        attach(card, mkEl("span", {{ x: 200, y: 48, w: 120, h: 48 }}, {{ lineHeight: "24px" }}, {{ textContent: "Title" }}));

        // 4. Accessible icon-only button with 1x1 .sr-only label -> must NOT flag
        const srBtn = mkEl("button", {{ x: 400, y: 16, w: 44, h: 44 }}, {{ display: "inline-flex", alignItems: "center" }}, {{ id: "srBtn", textContent: "Close" }});
        const srIcon = attach(srBtn, mkEl("svg", {{ x: 412, y: 28, w: 20, h: 20 }}, {{}}));
        attach(srBtn, mkEl("span", {{ x: 412, y: 28, w: 1, h: 1 }}, {{ clip: "rect(0px, 0px, 0px, 0px)" }}, {{ textContent: "Close" }}));

        global.window = {{ innerWidth: 1280, innerHeight: 800, devicePixelRatio: 2 }};
        global.getComputedStyle = (el) => el._cs;
        global.document = {{
          querySelectorAll: (sel) => {{
            if (sel.includes("svg")) return [okIcon, badIcon, cardIcon, srIcon];
            if (sel.includes("main")) return [okBtn, badBtn, srBtn];
            return [okBtn, badBtn, srBtn];
          }},
        }};

        const res = auditGrid();
        const bySel = (s) => res.issues.filter((i) => i.selector === s).map((i) => i.rule);
        if (bySel("#okBtn").length !== 0) throw new Error("okBtn should have 0 issues: " + JSON.stringify(bySel("#okBtn")));
        if (bySel("#card").length !== 0) throw new Error("stacked card should have 0 issues: " + JSON.stringify(bySel("#card")));
        if (bySel("#srBtn").length !== 0) throw new Error("sr-only button should have 0 issues: " + JSON.stringify(bySel("#srBtn")));
        const badRules = new Set(bySel("#badBtn"));
        for (const r of ["G04-MISSING-FLEX-CENTER", "G04-VERTICAL-CENTER-DRIFT", "G03-ICON-LINEHEIGHT-MISMATCH", "G01-OFF-GRID-SPACING"]) {{
          if (!badRules.has(r)) throw new Error("Missing " + r + " on #badBtn: " + JSON.stringify([...badRules]));
        }}
        if (res.viewport.devicePixelRatio !== 2 || res.somBoxes.length !== 3) throw new Error("Unexpected viewport/somBoxes");
        console.log("DOM_AUDIT_OK");
        """
        res = subprocess.run(["node", "-e", harness], capture_output=True, text=True)
        self.assertEqual(res.returncode, 0, res.stderr + res.stdout)
        self.assertIn("DOM_AUDIT_OK", res.stdout)


if __name__ == "__main__":
    unittest.main()
