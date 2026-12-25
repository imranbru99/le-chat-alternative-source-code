package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"

	"github.com/imranbru99/le-chat-alternative-source-code/internal/platform"
)

type (
	// Row is a database record.
	Row = platform.Row
	ctx = platform.Ctx
)

// The row number of a passage is file*10000+position, so that all passages of a file are one range.
const perFile = 10000

const schema = `
CREATE TABLE IF NOT EXISTS chats(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, title TEXT NOT NULL, library_id INTEGER NOT NULL DEFAULT 0, assistant_id INTEGER NOT NULL DEFAULT 0, shared INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_chats ON chats(workspace_id,user_id,updated_at);
CREATE TABLE IF NOT EXISTS lines(id INTEGER PRIMARY KEY AUTOINCREMENT, chat_id INTEGER NOT NULL REFERENCES chats(id) ON DELETE CASCADE, role TEXT NOT NULL, text TEXT NOT NULL, sources TEXT NOT NULL DEFAULT '', engine TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_lines ON lines(chat_id,id);
CREATE TABLE IF NOT EXISTS files(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL, library_id INTEGER REFERENCES libraries(id) ON DELETE CASCADE, chat_id INTEGER REFERENCES chats(id) ON DELETE CASCADE, name TEXT NOT NULL, url TEXT NOT NULL DEFAULT '', size INTEGER NOT NULL, parts INTEGER NOT NULL, created_by INTEGER NOT NULL, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_files ON files(workspace_id,library_id);
CREATE VIRTUAL TABLE IF NOT EXISTS passages USING fts5(text, name, file_id UNINDEXED, tokenize='porter unicode61 remove_diacritics 2');
INSERT INTO passages(passages,rank) VALUES('secure-delete',1);
CREATE TRIGGER IF NOT EXISTS files_gone AFTER DELETE ON files BEGIN DELETE FROM passages WHERE rowid BETWEEN old.id*10000 AND old.id*10000+9999; END;
CREATE TABLE IF NOT EXISTS pages(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL, created_by INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, title TEXT NOT NULL, body TEXT NOT NULL, access TEXT NOT NULL DEFAULT 'private', link TEXT NOT NULL DEFAULT '', version INTEGER NOT NULL DEFAULT 1, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_pages ON pages(workspace_id,updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS ix_pages_link ON pages(link) WHERE link<>'';
CREATE TABLE IF NOT EXISTS versions(page_id INTEGER NOT NULL REFERENCES pages(id) ON DELETE CASCADE, version INTEGER NOT NULL, title TEXT NOT NULL, body TEXT NOT NULL, note TEXT NOT NULL, user_id INTEGER NOT NULL, created_at INTEGER NOT NULL, PRIMARY KEY(page_id,version));
`

type service struct{ a *platform.App }

// Setup registers modules and pages.
func Setup(_ context.Context, a *platform.App) error {
	s := &service{a}
	for _, m := range s.modules() {
		if err := a.AddResource(m); err != nil {
			return err
		}
	}
	if _, err := a.DB.Exec(schema); err != nil {
		return err
	}
	s.routes()
	s.pageRoutes()
	a.Dashboard = s.desk
	a.Starter = s.starter
	return nil
}

func token() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *service) modules() []*platform.Resource {
	return []*platform.Resource{
		{Key: "libraries", Title: "Libraries", Singular: "library", Order: "name", Desc: "Collections of files that chats and assistants can answer from. Everyone in the workspace can ask and read them.", Show: s.library, Fields: []platform.Field{
			{Name: "name", Label: "Name", Type: "text", Required: true, List: true},
			{Name: "about", Label: "What it contains", Type: "text", List: true},
		}},
		{Key: "assistants", Title: "Assistants", Singular: "assistant", Order: "name", Desc: "Ready-made roles with their own instructions and library.", Show: s.assistant, Fields: []platform.Field{
			{Name: "name", Label: "Name", Type: "text", Required: true, List: true},
			{Name: "about", Label: "What it helps with", Type: "text", List: true},
			{Name: "instructions", Label: "Instructions", Type: "textarea", Required: true, Help: "How it should answer, what to leave out, which tone to use."},
			{Name: "library_id", Label: "Library", Type: "ref", Ref: "libraries", List: true},
			{Name: "starters", Label: "Starter questions, one per line", Type: "textarea"},
			{Name: "status", Label: "Status", Type: "select", Options: []string{"active", "draft"}, Default: "active", List: true},
		}},
		{Key: "prompts", Title: "Prompts", Singular: "prompt", Order: "name", Desc: "Texts you use often. Insert them from the question box.", Fields: []platform.Field{
			{Name: "name", Label: "Name", Type: "text", Required: true, List: true},
			{Name: "text", Label: "Text", Type: "textarea", Required: true, List: true},
		}},
	}
}

func texts(s string) []string {
	out := []string{}
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// addFile stores the passages of a text. Exactly one of library and chat is set.
func (s *service) addFile(ws Row, library, chat, user int64, name, url, text string) (int64, error) {
	if lim, ok := s.a.PlanOf(ws).Limits["files"]; ok && lim >= 0 && s.a.DB.Int("SELECT COUNT(*) FROM files WHERE workspace_id=?", ws.I("id")) >= lim {
		return 0, platform.UserError(fmt.Sprintf("Your plan includes %d files. Remove some or upgrade.", lim))
	}
	ps := Passages(text)
	if len(ps) == 0 {
		return 0, platform.UserError("There is no text to add.")
	}
	if len(ps) >= perFile {
		ps = ps[:perFile-1]
	}
	name = platform.Trunc(160, strings.TrimSpace(name))
	if name == "" {
		name = "Note"
	}
	tx, err := s.a.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	null := func(n int64) any {
		if n == 0 {
			return nil
		}
		return n
	}
	res, err := tx.Exec("INSERT INTO files(workspace_id,library_id,chat_id,name,url,size,parts,created_by,created_at) VALUES(?,?,?,?,?,?,?,?,?)", ws.I("id"), null(library), null(chat), name, url, len(text), len(ps), user, platform.Now())
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for i, p := range ps {
		if _, err := tx.Exec("INSERT INTO passages(rowid,text,name,file_id) VALUES(?,?,?,?)", id*perFile+int64(i)+1, p, name, id); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit()
}

var starterAssistants = []Row{
	{"name": "Plain writer", "about": "Rewrites drafts so that everyone understands them", "instructions": "Rewrite what the user sends in plain words. Keep the meaning, the facts and the language. Use short sentences and the active voice. Return the new text first, then list in one or two lines what you changed.", "starters": "Rewrite this for our customers:\nShorten this to five sentences:"},
	{"name": "Meeting notes", "about": "Turns raw notes into decisions and tasks", "instructions": "Turn raw notes into three parts: Decisions, Tasks (a table with task, person and date) and Open questions. Never invent a person or date. Write “not named” when it is missing.", "starters": "Here are my notes from today:"},
}

func (s *service) starter(ws, owner int64) error {
	base := func(r Row) Row {
		out := Row{"workspace_id": ws, "created_by": owner, "created_at": platform.Now(), "status": "active"}
		for k, v := range r {
			out[k] = v
		}
		return out
	}
	for _, r := range starterAssistants {
		if _, err := s.a.DB.Insert("assistants", base(r)); err != nil {
			return err
		}
	}
	for _, p := range [][2]string{{"Summarise with risks", "Summarise this in five sentences. Then name the three biggest risks and what they depend on."}, {"Compare as a table", "Compare these options in a table with the columns cost, effort, risk and who decides."}, {"Reply kindly but firmly", "Write a short, friendly reply that says no and offers one alternative."}} {
		r := base(Row{"name": p[0], "text": p[1]})
		delete(r, "status")
		if _, err := s.a.DB.Insert("prompts", r); err != nil {
			return err
		}
	}
	return nil
}

const handbook = `# Studio handbook

## Working hours

The studio is open from 8:00 to 19:00. Core time is 10:00 to 15:00, from Monday to Thursday. Friday has no core time and no internal meetings.

## Working from elsewhere

Everyone can work from another place in the same country for up to three days a week. Tell your project lead by noon the day before. Working from abroad is possible for up to 20 working days a year. It needs approval from Amira Haddad four weeks ahead, because insurance and tax have to be checked.

## Holidays

You have 28 days of paid holiday a year. Ten of them should be taken in one piece. Unused days move to the next year and expire on 31 March. Requests go to your project lead. For more than five days in a row, ask at least six weeks ahead.

## Sick leave

Write to the studio address before 9:30. A doctor's note is needed from the fourth day.`

const expenses = `# Travel and expenses

## Trains and flights

Take the train when the journey takes less than six hours. Second class is standard. First class is fine on journeys of more than three hours if the ticket costs no more than 30 euros extra. Flights need approval from the project lead.

## Hotels and meals

Hotels may cost up to 140 euros a night, in capital cities up to 180 euros. Meals are paid with a daily rate of 32 euros. If a client invites you, the rate is halved.

## Getting your money back

Upload receipts within 30 days. Expenses are paid with the next salary. Receipts above 250 euros need the full name and address of the studio.`

const notes = `# Client meeting, Harbour Museum, 8 December

Present: Amira Haddad, Jonas Weil, Petra Lindqvist (museum)

The museum wants to open the new wing on 14 May. Signs for the ground floor come first and must be ready for a test walk on 3 April. The upper floor can follow in June.

Petra Lindqvist asked for every sign in Swedish, English and Arabic. The Arabic text is set right to left and needs its own proofreader. The museum pays for proofreading.

The budget is 86,000 euros. Printing is not included. Jonas Weil sends a corrected offer by 18 December.

Open: who approves the pictograms, and whether the café is part of the project.`

var marked = regexp.MustCompile(`\{([^}]+)\}`)

// number replaces {words} by the number of the source that contains these words.
func number(s string, ss []Source) string {
	return marked.ReplaceAllStringFunc(s, func(m string) string {
		for i, x := range ss {
			if strings.Contains(x.Text, m[1:len(m)-1]) {
				return fmt.Sprintf("[%d]", i+1)
			}
		}
		return ""
	})
}

// Seed adds sample records for the demo.
func Seed(a *platform.App, ws, owner int64) error {
	s, now := &service{a}, platform.Now()
	if err := s.starter(ws, owner); err != nil {
		return err
	}
	w, err := a.DB.One("SELECT * FROM workspaces WHERE id=?", ws)
	if err != nil {
		return err
	}
	libs := map[string]int64{}
	for _, l := range [][2]string{{"Studio handbook", "How we work: hours, holidays, travel"}, {"Harbour Museum", "Notes and agreements for the sign project"}} {
		if libs[l[0]], err = a.DB.Insert("libraries", Row{"workspace_id": ws, "created_by": owner, "created_at": now, "name": l[0], "about": l[1]}); err != nil {
			return err
		}
	}
	for _, f := range [][3]string{{"Studio handbook", "Handbook 2026.md", handbook}, {"Studio handbook", "Travel and expenses.md", expenses}, {"Harbour Museum", "Meeting 8 December.md", notes}} {
		if _, err := s.addFile(w, libs[f[0]], 0, owner, f[1], "", f[2]); err != nil {
			return err
		}
	}
	guide, err := a.DB.Insert("assistants", Row{"workspace_id": ws, "created_by": owner, "created_at": now, "name": "Studio guide", "about": "Answers questions about how the studio works", "instructions": "Answer questions of colleagues from the handbook. Be brief. Name the person to ask when the handbook does.", "library_id": libs["Studio handbook"], "starters": "Can I work from Portugal in February?\nHow much may a hotel in Paris cost?\nWhen do my unused holidays expire?", "status": "active"})
	if err != nil {
		return err
	}
	chat := func(title, lib string, assistant, ago int64, shared int, qa ...string) error {
		id, err := a.DB.Insert("chats", Row{"workspace_id": ws, "user_id": owner, "title": title, "library_id": libs[lib], "assistant_id": assistant, "shared": shared, "created_at": now - ago, "updated_at": now - ago})
		for i := 0; i+1 < len(qa) && err == nil; i += 2 {
			src := s.find(ws, libs[lib], 0, qa[i])
			if _, err = a.DB.Insert("lines", Row{"chat_id": id, "role": "you", "text": qa[i], "created_at": now - ago}); err == nil {
				_, err = a.DB.Insert("lines", Row{"chat_id": id, "role": "folio", "text": number(qa[i+1], src), "sources": pack(src), "engine": "sample", "created_at": now - ago})
			}
		}
		return err
	}
	if err := chat("Languages of the museum signs", "Harbour Museum", 0, 2*86400, 1, "Which languages do the museum signs need?", "Every sign is needed in **Swedish, English and Arabic** {Swedish, English}. The Arabic text runs right to left and needs its own proofreader, paid by the museum {proofreader}."); err != nil {
		return err
	}
	if err := chat("Working from Lisbon in February", "Studio handbook", guide, 300, 0,
		"I want to work from Lisbon for two weeks in February. What do I have to do?", "You can. Working from abroad is possible for up to **20 working days a year**, and two weeks use ten of them {20 working days}.\n\n1. Ask **Amira Haddad** for approval at least **four weeks ahead**, because insurance and tax have to be checked {20 working days}.\n2. Keep the core time from 10:00 to 15:00, Monday to Thursday {Core time}.",
		"And does the studio pay for the hotel?", "Your sources only cover hotels on business trips: up to 140 euros a night, in capital cities up to 180 euros {140 euros}. They do not say that a stay you choose yourself is paid. Ask your project lead before you book."); err != nil {
		return err
	}
	first := "# Test walk on 3 April\n\nThe museum opens the new wing on 14 May. We walk the ground floor with test signs before that.\n\n## Who comes\n\n- Petra Lindqvist, museum\n- Jonas Weil, studio\n\n## What has to be ready\n\n- Ground floor signs in three languages\n- Arabic text, proofread"
	second := strings.Replace(first, "- Jonas Weil, studio", "- Jonas Weil, studio\n- A visitor who uses a wheelchair", 1) + "\n- A decision on the pictograms\n\n| Task | Person | Date |\n| --- | --- | --- |\n| Corrected offer | Jonas Weil | 18 December |\n| Arabic proofreader | not named | February |\n| Print test signs | not named | 27 March |"
	id, err := a.DB.Insert("pages", Row{"workspace_id": ws, "created_by": owner, "title": "Test walk on 3 April", "body": second, "access": "team", "version": 2, "created_at": now - 90000, "updated_at": now - 7200})
	if err != nil {
		return err
	}
	for i, v := range []string{first, second} {
		if _, err := a.DB.Insert("versions", Row{"page_id": id, "version": i + 1, "title": "Test walk on 3 April", "body": v, "note": []string{"Created", "Edited"}[i], "user_id": owner, "created_at": now - 90000 + int64(i)*82800}); err != nil {
			return err
		}
	}
	return nil
}
