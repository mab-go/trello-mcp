// Command banner draws trello-mcp's banner, with Pinax: a kanban board drawn as a
// print, marked up in red pencil to move a card to DONE, and the drawing revised, the
// card in DONE, clouded, and marked revision B. Say the word. The board keeps up.
//
// It writes banner.svg, for the top of the repository's README, social.svg, for its
// social preview, and mark.svg, the drawing in small, into the directory -out names.
// With -check it writes nothing, and fails if any file there differs from what it
// would write.
package main

import (
	"github.com/mab-go/pinax"
	"github.com/mab-go/pinax/lettering"
)

func main() {
	pinax.Main(
		pinax.File{Name: "banner.svg", Draw: func() ([]byte, error) { return sheet(1680, 720) }},
		pinax.File{Name: "social.svg", Draw: func() ([]byte, error) { return sheet(1280, 640) }},
		pinax.File{Name: "mark.svg", Draw: func() ([]byte, error) {
			body, err := mark()
			if err != nil {
				return nil, err
			}
			return pinax.Mark("trello-mcp", body), nil
		}},
	)
}

// block is what the title block says.
var block = pinax.TitleBlock{
	Name: "TRELLO-MCP",
	Note: "Say the word. The board keeps up.",
	Cells: [3]pinax.Cell{
		{Caption: "REV", Value: "B"},
		{Caption: "VIA", Value: "stdio"},
		{Caption: "BY", Value: "your agent"},
	},
}

// sheet returns the scene on a sheet w by h, as large as it goes.
func sheet(w, h float64) ([]byte, error) {
	faces, err := lettering.Standard()
	if err != nil {
		return nil, err
	}
	d, err := scene(faces)
	if err != nil {
		return nil, err
	}
	revs, err := revisionBlock(faces, w)
	if err != nil {
		return nil, err
	}
	notes, err := notesBlock(faces, w)
	if err != nil {
		return nil, err
	}
	return pinax.Page{
		Width:  w,
		Height: h,
		Title: "trello-mcp: Say the word. The board keeps up. A kanban board drawn as a print, a card" +
			" marked up in red pencil to move to DONE, and the drawing revised: the card in DONE," +
			" clouded, and marked revision B.",
		Faces: faces,
		Body:  d.SVG(pinax.Fit(d, w, h)),
		Block: block,
		Over:  revs + notes,
	}.SVG()
}
