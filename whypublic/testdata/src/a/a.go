package a

type unexported struct {
	internal string
}

type bad struct {
	Exposed string // want "struct bad has exported field Exposed"
	hidden  string
}

type multi struct {
	ExportedOne, ExportedTwo int // want "struct multi has exported field ExportedOne" // want "struct multi has exported field ExportedTwo"
}

type allowedTrailing struct {
	Exported bool // whypublic: used for JSON marshaling
}

type allowedDoc struct {
	// whypublic: legacy API compatibility
	Exported string
}

type allowedCase struct {
	Exported string // WhYpUbLiC: cross-case match
}

type embed struct {
	ExportedHelper  // want "struct embed has exported field ExportedHelper"
	*ExportedHelper // want "struct embed has exported field *ExportedHelper"
	// whypublic: embedding required for interface impl
	AnotherExported
	exportedHelper
	unexportedHelper
}

type ExportedHelper struct{}
type AnotherExported struct{}
type exportedHelper struct{}
type unexportedHelper struct{}
