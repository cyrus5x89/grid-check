# Platform Icon + Text Alignment Patterns

Match the icon bounding frame to the text `lineHeight` inside a vertically centered row, and keep interactive hit targets at least `44x44pt` (Apple HIG) or `48x48dp` (Material / Android).

## SwiftUI (`pt`)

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

## React Native / Expo (logical `px`)

```tsx
<Pressable style={{ flexDirection: 'row', alignItems: 'center', gap: 8, minHeight: 48, paddingHorizontal: 16 }}>
  <Icon size={24} />
  <Text style={{ fontSize: 16, lineHeight: 24 }}>Continue</Text>
</Pressable>
```

## Flutter (logical `px`)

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

## Jetpack Compose (`dp` / `sp`)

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
