package extractor

type FileTextFont struct {
	Family string
	Size   float64
}

type FileTextPosition struct {
	X float64
	Y float64
}

type FileText struct {
	Content  string
	Position FileTextPosition
	Font     FileTextFont
}
