package views

import "html/template"

type Templates struct {
	NotesList  *template.Template
	NewNote    *template.Template
	NoteDetail *template.Template
	EditNote   *template.Template
}
