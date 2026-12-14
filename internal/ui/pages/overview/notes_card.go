package overview

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/session"
)

// NotesCard shows the notes kept with the server in its editor.
type NotesCard struct {
	session *session.Session
	edit    *giode.ButtonElement
}
