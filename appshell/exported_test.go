package appshell

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

const (
	exportedKindType   = "type"
	exportedKindFunc   = "func"
	exportedKindConst  = "const"
	exportedKindVar    = "var"
	exportedKindMethod = "method"
	exportedKindField  = "field"

	exportedGeneratedSuffix = "_templ.go"
	exportedTestSuffix      = "_test.go"
)

// exportedNoteList returns the exported symbols the design note section 4.2 lists,
// transcribed from its code blocks as one sorted list; any other symbol fails until the note is revised.
func exportedNoteList() []string {
	return strings.Split(
		strings.TrimSpace(strings.ReplaceAll(`		const AccessAllow, const AccessHide, const AccessLock,
		const AssetScript, const AssetStylesheet, const CSPNoInline,
		const CSPNonce, const DrawerTriggerAboveHeader, const DrawerTriggerInHeader,
		const HeaderHistoryRestore, const MobileDrawer, const MobileRail,
		const MobileStrip, const NavBoost, const NavPartialSwap,
		const NavPlain, const RuntimesBoth, const RuntimesDatastar,
		const RuntimesHTMX, const RuntimesNone, const SlotFooter,
		const SlotHeaderAction, const SlotHeaderStatus, const SlotTail,
		const ThemeCookie, const ThemePreload, const ThemeScript,
		field Asset.Defer, field Asset.Kind, field Asset.Nonced,
		field Asset.URL, field Config.BodyClass, field Config.Brand,
		field Config.CSP, field Config.CSRFHeaders, field Config.ContentRegion,
		field Config.DatastarSrc, field Config.ErrorView, field Config.HTMXSrc,
		field Config.HeadExtra, field Config.HeaderBar, field Config.LockBanner,
		field Config.LockView, field Config.MobileNav, field Config.NavSurfaces,
		field Config.NavWiring, field Config.NavigationPolicy, field Config.Nonce,
		field Config.PageProps, field Config.Partial, field Config.Runtimes,
		field Config.Theme, field Config.Title, field Config.Wrap,
		field Link.Description, field Link.Href, field Link.ID,
		field Link.Icon, field Link.Nav, field Link.Requires,
		field Link.Title, field NavEntry.AlsoActive, field NavEntry.Badge,
		field NavEntry.Label, field NavEntry.Order, field NavEntry.Section,
		field NavProjection.Mobile, field NavProjection.Palette, field NavProjection.Request,
		field NavProjection.Rows, field NavProjection.Sidebar, field NavSelection.Mobile,
		field NavSelection.Palette, field NavSelection.Rows, field NavSelection.Sidebar,
		field NavSurfaces.DrawerTrigger, field NavSurfaces.MobileBrand, field NavSurfaces.MobileFooter,
		field NavSurfaces.MobileTitle, field NavSurfaces.SidebarAriaLabel, field NavSurfaces.SidebarClass,
		field Page.CarryParams, field Page.Description, field Page.Href,
		field Page.ID, field Page.Icon, field Page.Nav,
		field Page.Pattern, field Page.Render, field Page.Requires,
		field Page.Title, field PageMeta.Active, field PageMeta.Description,
		field PageMeta.Href, field PageMeta.ID, field PageMeta.Icon,
		field PageMeta.Locked, field PageMeta.Order, field PageMeta.Section,
		field PageMeta.SectionLabel, field PageMeta.Title, field Section.ID,
		field Section.Label, field Section.Order, field SlotContribution.Assets,
		field SlotContribution.Order, field SlotContribution.Render, func Any,
		func ByQueryParam, func ByRuntimeHeader, func ByURLPrefix,
		func MuxRouter, func New, func NotSecFetchNavigate,
		method Builder.Build, method Builder.Contribute, method Builder.Gate,
		method Builder.Link, method Builder.Page, method Builder.Section,
		method Builder.Slot, method Contributor.Mount, method Contributor.Name,
		method Router.Handle, method Shell.Frame, method Shell.IsPartial,
		method Shell.Mount, method Shell.Nav, method Shell.PageMeta,
		method Shell.Region, type Access, type Asset,
		type AssetKind, type Builder, type CSPPosture,
		type Config, type Contributor, type DrawerTriggerPlacement,
		type Gate, type GateName, type Link,
		type MobileNav, type NavEntry, type NavProjection,
		type NavSelection, type NavSurfaces, type NavWiring,
		type Page, type PageID, type PageMeta,
		type PartialDetector, type Router, type Runtimes,
		type Section, type SectionID, type Shell,
		type Slot, type SlotContribution, type ThemePolicy`, "\n\t\t", " ")),
		", ",
	)
}

// TestExportedSet fails when the package exports a symbol the note does not list or omits one it lists.
func TestExportedSet(t *testing.T) {
	t.Parallel()

	want := exportedNoteList()
	sort.Strings(want)

	got := exportedSymbols(t, ".")
	sort.Strings(got)

	for _, symbol := range got {
		if strings.HasPrefix(symbol, exportedKindVar+" ") {
			t.Errorf(
				"the package declares an exported variable; gochecknoglobals forbids it and the note lists none: %s",
				symbol,
			)
		}
	}

	added := exportedOnlyIn(want, got)
	if len(added) > 0 {
		t.Errorf(
			"exported by the package but not listed in design note section 4.2 (added; revise the design note section 4.2 first):\n%s",
			strings.Join(added, "\n"),
		)
	}

	removed := exportedOnlyIn(got, want)
	if len(removed) > 0 {
		t.Errorf("listed in design note section 4.2 but not exported by the package (removed):\n%s",
			strings.Join(removed, "\n"))
	}
}

// exportedOnlyIn returns the sorted symbols of missingFrom that absentFrom does not hold.
func exportedOnlyIn(missingFrom, absentFrom []string) []string {
	return slices.DeleteFunc(slices.Clone(missingFrom), func(symbol string) bool {
		return slices.Contains(absentFrom, symbol)
	})
}

// exportedSourceFilter skips test files and generated files.
func exportedSourceFilter(info fs.FileInfo) bool {
	name := info.Name()

	return !strings.HasSuffix(name, exportedTestSuffix) && !strings.HasSuffix(name, exportedGeneratedSuffix)
}

// exportedSymbols returns every exported symbol of the package's non-test, non-generated files.
func exportedSymbols(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}

	fset := token.NewFileSet()
	var files []*ast.File
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			t.Fatalf("stat %s: %v", filepath.Join(dir, entry.Name()), err)
		}

		if !exportedSourceFilter(info) {
			continue
		}

		file, err := parser.ParseFile(fset, filepath.Join(dir, entry.Name()), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", filepath.Join(dir, entry.Name()), err)
		}

		files = append(files, file)
	}

	var symbols []string
	for _, file := range files {
		for _, decl := range file.Decls {
			symbols = append(symbols, exportedDeclSymbols(decl)...)
		}
	}

	return symbols
}

// exportedDeclSymbols collects the exported symbols of one top level declaration.
func exportedDeclSymbols(decl ast.Decl) []string {
	switch node := decl.(type) {
	case *ast.FuncDecl:
		if !node.Name.IsExported() {
			return nil
		}

		if node.Recv == nil {
			return []string{exportedKindFunc + " " + node.Name.Name}
		}

		return exportedMethodSymbols(node)
	case *ast.GenDecl:
		var symbols []string
		for _, spec := range node.Specs {
			symbols = append(symbols, exportedSpecSymbols(node.Tok, spec)...)
		}

		return symbols
	default:
		return nil
	}
}

// exportedSpecSymbols collects the exported symbols of one spec of a const, var or type declaration.
func exportedSpecSymbols(tok token.Token, spec ast.Spec) []string {
	switch node := spec.(type) {
	case *ast.ValueSpec:
		kind := exportedKindConst
		if tok == token.VAR {
			kind = exportedKindVar
		}

		var symbols []string
		for _, name := range node.Names {
			if name.IsExported() {
				symbols = append(symbols, kind+" "+name.Name)
			}
		}

		return symbols
	case *ast.TypeSpec:
		if !node.Name.IsExported() {
			return nil
		}

		symbols := []string{exportedKindType + " " + node.Name.Name}
		for _, field := range exportedTypeFields(node.Type) {
			kind := exportedKindField
			if _, isInterface := node.Type.(*ast.InterfaceType); isInterface {
				kind = exportedKindMethod
			}

			symbols = append(symbols, kind+" "+node.Name.Name+"."+field.Name)
		}

		return symbols
	default:
		return nil
	}
}

// exportedTypeFields returns the exported names of the fields of a struct or an interface body.
func exportedTypeFields(expr ast.Expr) []*ast.Ident {
	var fields []*ast.Field
	switch node := expr.(type) {
	case *ast.StructType:
		fields = node.Fields.List
	case *ast.InterfaceType:
		fields = node.Methods.List
	default:
		return nil
	}

	var names []*ast.Ident
	for _, field := range fields {
		names = append(names, slices.DeleteFunc(slices.Clone(field.Names), func(name *ast.Ident) bool {
			return !name.IsExported()
		})...)
	}

	return names
}

// exportedMethodSymbols records an exported method of an exported named type.
func exportedMethodSymbols(decl *ast.FuncDecl) []string {
	receiver := exportedReceiverName(decl.Recv)
	if !ast.IsExported(receiver) {
		return nil
	}

	return []string{exportedKindMethod + " " + receiver + "." + decl.Name.Name}
}

// exportedReceiverName returns the type name of a method receiver.
func exportedReceiverName(recv *ast.FieldList) string {
	expr := recv.List[0].Type
	if pointer, isPointer := expr.(*ast.StarExpr); isPointer {
		expr = pointer.X
	}

	if ident, isIdent := expr.(*ast.Ident); isIdent {
		return ident.Name
	}

	return ""
}
