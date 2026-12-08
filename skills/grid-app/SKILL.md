---
name: grid-app
description: >-
  Native and cross-platform App UI grid QA branch of grid-check for SwiftUI, UIKit/AppKit,
  React Native/Expo, Flutter, Jetpack Compose, and Android XML apps. Enforces 8pt/4pt (dp)
  spacing, icon=lineHeight parity, 4/8/12-col responsive grids, 44pt/48dp touch targets,
  and 8x8 coarse-to-fine screenshot verification.
license: MIT
---

# Grid App (Mobile & Desktop App QA Branch)

Branch of [grid-check](../grid-check/SKILL.md) specialized for native & cross-platform apps (`SwiftUI`, `UIKit/AppKit`, `React Native/Expo`, `Flutter`, `Jetpack Compose`, `Android XML`). For Electron/Tauri webview UI (HTML/CSS/Tailwind), pair static linting with `--mode auto` (or [grid-website](../grid-website/SKILL.md)) and use Section 3 below for desktop screenshot verification. Theory & citations: [theory.md](../../references/theory.md).

## 1. App Grid Specification (`pt` / `dp` / Logical `px`)

- **Base Grid (`8pt/8dp`)**: Screen margins, card padding, section vertical rhythm → `8, 16, 24, 32, 48`.
- **Sub-grid (`4pt/4dp`)**: Icon-to-label gap, compact chip/tag spacing → `4, 8, 12`.
- **Banned**: Arbitrary non-4pt/dp spacing (`1, 2, 3, 5, 6, 7, 13, 15...`; `0` exempted; `1–2pt` dividers only) and manual coordinate nudging (`.offset(y: 1)`, `.offset(y = 1.dp)`, `Positioned(top: 1)`, `position: 'absolute'` for icon-label alignment).
- **Color Discipline (Anti-AI-Slop)**: Use system/matte basic technical neutrals (`label`/`systemBackground` or flat zinc/graphite). Ban default purple-blue gradients, glowing cyan/teal on dark backgrounds, candy 3D pastels, and glossy plastic glows.
- **Responsive Columns**:
  - Phone (`< 600pt/dp`): **4 columns**, gutter `16`, outer safe-area margin `>= 16`.
  - Tablet (`600–1023pt/dp`): **8 columns**, gutter `16–24`, outer margin `>= 24`.
  - Desktop / macOS / iPad Landscape (`>= 1024pt/dp`): **12 columns**, gutter `24`, outer margin `>= 24`.
- **Touch Target Guard**: Interactive controls `>= 44×44pt` (Apple HIG, `11×4`) or `>= 48×48dp` (Material/Android, `6×8`). Even when the visual icon is `20×20` or `24×24`, keep hit area `>= 44/48`.

## 2. Platform Icon + Text Alignment Patterns

Match the icon bounding frame to the text **`lineHeight`** inside a vertically centered row:

### SwiftUI (`pt`)
```swift
HStack(alignment: .center, spacing: 8) {
    Image(systemName: "checkmark.circle")
        .resizable().scaledToFit()
        .frame(width: 20, height: 20) // matches 14pt font / ~20pt lineHeight
    Text("Verified")
        .font(.system(size: 14))
        .lineSpacing(4)
}
.padding(.horizontal, 16)
.padding(.vertical, 12) // 44pt+ total button height
```

### React Native / Expo (logical `px`)
```tsx
<Pressable style={{ flexDirection: 'row', alignItems: 'center', gap: 8, minHeight: 48, paddingHorizontal: 16 }}>
  <Icon size={24} />
  <Text style={{ fontSize: 16, lineHeight: 24 }}>Continue</Text>
</Pressable>
```

### Flutter (logical `px`)
```dart
Row(
  mainAxisSize: MainAxisSize.min,
  crossAxisAlignment: CrossAxisAlignment.center,
  children: const [
    SizedBox.square(dimension: 20, child: Icon(Icons.check, size: 20)),
    SizedBox(width: 8),
    Text('Saved', style: TextStyle(fontSize: 14, height: 20 / 14)),
  ],
)
```

### Jetpack Compose (`dp` / `sp`)
```kotlin
Row(
    verticalAlignment = Alignment.CenterVertically,
    horizontalArrangement = Arrangement.spacedBy(8.dp),
    modifier = Modifier.heightIn(min = 48.dp).padding(horizontal = 16.dp),
) {
    Icon(Icons.Default.Check, contentDescription = null, modifier = Modifier.size(20.dp))
    Text("Saved", fontSize = 14.sp, lineHeight = 20.sp)
}
```

## 3. QA Gate Commands

Resolve `PLUGIN_ROOT` to the directory two levels above this `SKILL.md` (or `${CLAUDE_PLUGIN_ROOT}` in Claude Code).

### Step 1: Static Code Lint
```bash
python3 "$PLUGIN_ROOT/scripts/grid_check.py" lint <app_src_or_file> --mode app
```
Auto-detects `.swift`, `.dart`, `.kt`, `.xml` (`xmlns:android`), and React Native `.tsx/.jsx` (files importing `react-native`/`expo`). Use `--mode auto` for hybrid Electron/Tauri repos.

### Step 2: Simulator / Device Screenshot QA
When visually inspecting Simulator, Emulator, or macOS app captures (or driving GUI automation):
1. Prefer **Set-of-Mark (`SoM`)** from Accessibility Tree boxes (`python3 "$PLUGIN_ROOT/scripts/grid_check.py" overlay screen.png -o som.png --mode som --boxes ax_boxes.json`).
2. Otherwise use **2-Step Coarse-to-Fine `8×8` Grid** (`overlay --mode coarse`, then `overlay --mode fine --cell <C4>` cropping to `512px` short side, then `resolve` for exact tap coordinates).
