Filed 2026-12-04 as LarsArtmann/templ-components#107: https://github.com/LarsArtmann/templ-components/issues/107
Drafted: 2026-12-04 · for LarsArtmann/templ-components

## Title

icons: `NameIsValid` and `AllIconNames` reject three alias names that `Icon` renders

## Body

````markdown
> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## Symptom

A boot-time validator built on `icons.NameIsValid` rejects `icons.HandThumbUp` (CV app) and `icons.ArrowPath` (bank-sync app) with "unknown icon" — while `@icons.Icon(icons.HandThumbUp, …)` renders fine in the same app. Seen 2026-12-04 in two apps; identical at tag `v1.28.0` and on `master` `d20c9aab`.

## Root cause

`NameIsValid` only looks at `iconPathData`, and three of the four alias names are not keys there:

```go
// icons/icon_names.go:141-150 (v1.28.0)
// NameIsValid reports whether v is one of the defined icon names.
func NameIsValid(v Name) bool {
	if v == Spinner {
		return true
	}

	_, ok := iconPathData[v]

	return ok
}
```

The names are exported consts (`icons/icon_names.go:86,87,97`: `ArrowPath`, `Bars3`, `HandThumbUp`) and live only in the alias table:

```go
// icons/icon_paths.go:121-129 (v1.28.0)
// iconAliases maps duplicate-name constants to their canonical entry.
//
//nolint:gochecknoglobals // Alias table for duplicate icon names
var iconAliases = map[Name]Name{
	Bars3:       Menu,
	ArrowPath:   Refresh,
	MapPin:      Location,
	HandThumbUp: ThumbUp,
}
```

Rendering resolves them (`icons/icon.templ:41` → `iconPaths`), which is why the icon shows up:

```go
// icons/icon_paths.go:163-165 (v1.28.0)
	if alias, ok := iconAliases[name]; ok {
		name = alias
	}
```

`AllIconNames` has the same gap — it iterates `iconPathData` and appends `Spinner` (`icons/icon_names.go:121-133`), so a gallery or validator driven by it never sees the aliases either.

Run against `v1.28.0`:

```
hand-thumb-up valid=false
arrow-path   valid=false
bars-3       valid=false
map-pin      valid=true
102                      // len(AllIconNames())
```

`MapPin` passes because it is also a real `iconPathData` key (`icons/icon_paths.go:75`), separate from the alias entry — so it is the one alias that is unaffected.

| Name          | `Icon` renders | `NameIsValid` | in `AllIconNames` |
| ------------- | -------------- | ------------- | ----------------- |
| `HandThumbUp` | yes            | `false`       | no                |
| `ArrowPath`   | yes            | `false`       | no                |
| `Bars3`       | yes            | `false`       | no                |
| `MapPin`      | yes            | `true`        | yes               |

## Ask

**Make both functions consistent with what is rendered:**

- [ ] `NameIsValid` resolves `iconAliases` first (same lookup as `iconPaths` at `icons/icon_paths.go:163`).
- [ ] `AllIconNames` includes the alias names that are not already `iconPathData` keys.
- [ ] A test that asserts `NameIsValid` for every exported `Name` const that renders as something other than `Question` — `TestAllExportedNameConstsHavePathDataOrAreSpecial` (`icons/icon_names_test.go:141`) already walks that set and could carry the assertion.

If aliases are meant to be render-only and not valid input, say so in the doc comment of `NameIsValid` and `AllIconNames` instead — today it reads as "one of the defined icon names", and they are defined.

💘 Generated with Crush
````

## Manager notes

Verified 2026-12-04, read-only:

- Module cache `github.com/larsartmann/templ-components/icons@v1.28.0`: `icon_names.go:86,87,97` (alias consts `ArrowPath`, `Bars3`, `HandThumbUp`; `MapPin` at `:70`), `:121-133` (`allIconNames`, iterates `iconPathData` + `Spinner` only), `:141-150` (`NameIsValid`); `icon_paths.go:124-129` (`iconAliases`), `:156-173` (`iconPaths`, alias lookup at `:163-165`, `Question` fallback at `:168-170`); `icon.templ:27` and `:41` call `iconPaths(name)`.
- Correction to the handed-over finding: `MapPin` is a real `iconPathData` key (`icon_paths.go:75`) in addition to being in `iconAliases`, so it passes `NameIsValid` and is listed by `AllIconNames`. Three names are affected, not four. Proven by executing a probe against `v1.28.0` (output quoted in the body), not by grep alone.
- `master` = local `origin/master` `d20c9aab824a8cc6c55b00cf283e3ee0e6a42c1f` (2026-12-01, no fetch): `NameIsValid`, `allIconNames`, `iconAliases` identical to v1.28.0 at the same lines. Not fixed.
- Gate 5 (`gh search issues --include-prs`, open and closed separately, for `NameIsValid`, `icon alias`, `AllIconNames`, `icons alias`, `iconAliases`): all empty, exit 0. `--state all` is rejected by the installed `gh`; open+closed covers the same set.
- Not verified: the "two apps" impact is the manager's observation, not reproduced here; probe source is in `/tmp/asv3-icons/probe/` (scratch, not kept).
