package appshell

const (
	attributionOwnerApp     = "app"
	attributionOwnerUnnamed = "unnamed contributor"
)

// sectionDecl is a Section declaration with the name of the contributor that recorded it.
type sectionDecl struct {
	section Section
	owner   string
}

// gateDecl is a Gate declaration with the name of the contributor that recorded it.
type gateDecl struct {
	name  GateName
	gate  Gate
	owner string
}

// pageDecl is a Page declaration with the name of the contributor that recorded it.
type pageDecl struct {
	page  Page
	owner string
}

// linkDecl is a Link declaration with the name of the contributor that recorded it.
type linkDecl struct {
	link  Link
	owner string
}

// slotDecl is a Slot contribution with the name of the contributor that recorded it.
type slotDecl struct {
	slot         Slot
	contribution SlotContribution
	owner        string
}

// Builder is the mutable boot stage: the app records sections, gates, pages, links
// and slot contributions on it, directly or through a Contributor, until Build
// freezes the records into a Shell. Record methods never validate and never return
// an error. A Builder is not safe for concurrent use.
type Builder struct {
	cfg      Config
	owner    string
	sections []sectionDecl
	gates    []gateDecl
	pages    []pageDecl
	links    []linkDecl
	slots    []slotDecl
}

// New returns a Builder for the given Config. Records made outside any Contribute
// call are attributed to the app.
func New(cfg Config) *Builder {
	return &Builder{
		cfg:      cfg,
		owner:    attributionOwnerApp,
		sections: nil,
		gates:    nil,
		pages:    nil,
		links:    nil,
		slots:    nil,
	}
}

// Section records the section under the current contributor. It never validates
// and never returns an error.
func (b *Builder) Section(s Section) {
	b.sections = append(b.sections, sectionDecl{section: s, owner: b.owner})
}

// Gate records the gate under the given name and the current contributor. A nil
// gate is recorded as is. It never validates and never returns an error.
func (b *Builder) Gate(name GateName, gate Gate) {
	b.gates = append(b.gates, gateDecl{name: name, gate: gate, owner: b.owner})
}

// Page records the page under the current contributor. It never validates and
// never returns an error.
func (b *Builder) Page(p Page) {
	b.pages = append(b.pages, pageDecl{page: p, owner: b.owner})
}

// Link records the link under the current contributor. It never validates and
// never returns an error.
func (b *Builder) Link(l Link) {
	b.links = append(b.links, linkDecl{link: l, owner: b.owner})
}

// Slot records the contribution to the slot under the current contributor. It
// never validates and never returns an error.
func (b *Builder) Slot(id Slot, c SlotContribution) {
	b.slots = append(b.slots, slotDecl{slot: id, contribution: c, owner: b.owner})
}

// Contribute runs the contributor's Mount with the contributor's Name as the
// attribution owner of every record Mount makes. The previous owner is restored
// afterwards, also when Mount panics. A nil contributor does nothing, and a
// contributor with an empty name is recorded as unnamed.
func (b *Builder) Contribute(contributor Contributor) {
	if contributor == nil {
		return
	}

	previous := b.owner

	b.owner = contributor.Name()
	if b.owner == "" {
		b.owner = attributionOwnerUnnamed
	}
	defer func() { b.owner = previous }()

	contributor.Mount(b)
}

// Build is the one error gate. It validates every record, including the ones made
// inside a contributor, and returns a Rejection that names every problem at once.
// Nothing is validated before it runs, and it mutates nothing: it is idempotent,
// so the same records give the same error or an equivalent Shell on every call.
func (b *Builder) Build() (*Shell, error) {
	problems := b.problems()
	if len(problems) > 0 {
		return nil, invalidRejection(problems)
	}

	return newShell(b.cfg, b.freeze()), nil
}
