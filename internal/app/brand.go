// Package app contains the product modules.
package app

import "github.com/imranbru99/le-chat-alternative-source-code/internal/platform"

// Brand is the product description used on every page.
var Brand = platform.Brand{
	Name: "Folio", Tagline: "Answers with their sources in the margin",
	Description: "Folio is a self-hosted AI workspace for teams. Ask questions about your own files, see the exact passage behind every answer, and turn good answers into pages your team can edit.",
	Repo:        "https://github.com/imranbru99/le-chat-alternative-source-code",
	Features: []platform.Feature{
		{Icon: "chat", Title: "Chat with sources", Text: "Answers appear while they are written. Every numbered claim leads to the passage it came from, shown in the margin."},
		{Icon: "folder", Title: "Libraries", Text: "Collect PDF, Word, Markdown, text, CSV and HTML files, notes and web pages. Everyone in the workspace can ask them."},
		{Icon: "file", Title: "Pages", Text: "Turn an answer into a page. Edit it by hand or say what to change, compare versions and go back at any time."},
		{Icon: "users", Title: "Assistants", Text: "Give an assistant its instructions, a library and starter questions, and share it with the team."},
		{Icon: "globe", Title: "Links in a question", Text: "Paste a web address into your question and Folio reads the page before it answers."},
		{Icon: "share", Title: "Sharing you choose", Text: "Chats start private. Share one with the workspace, or publish a page under a link you can switch off."},
	},
	FAQ: []platform.QA{
		{Q: "Do I need a language model?", A: "For written answers, yes. Connect any endpoint that follows the OpenAI format: a hosted provider or a model on your own computer. Without one, Folio searches your library and shows the closest passages."},
		{Q: "Which files can I add?", A: "PDF with text, Word (.docx), Markdown, plain text, CSV, JSON and HTML, up to 5 MB each. Scanned PDFs without a text layer cannot be read."},
		{Q: "Who sees my chats?", A: "Only you, until you share a chat with the workspace. Libraries and assistants belong to the whole workspace."},
		{Q: "What is sent to the model provider?", A: "Your question, the recent messages of the chat, the assistant's instructions and the passages that were found. Whole libraries are never sent."},
		{Q: "Can the answers be wrong?", A: "Yes. A language model can misread a passage. That is why the sources stand next to the answer."},
		{Q: "Is Folio the same as Le Chat?", A: "No. It is an independent project with its own code and has no connection to Le Chat or Mistral AI."},
	},
	Plans: []platform.Plan{
		{Key: "free", Name: "Leaf", Blurb: "To try it with your own files.", Limits: map[string]int64{"questions": 200, "seats": 2, "files": 20}, Perks: []string{"200 questions a month", "20 files", "2 seats"}},
		{Key: "team", Name: "Quire", Blurb: "For teams that share knowledge.", Price: 2900, Limits: map[string]int64{"questions": 10000, "seats": 15, "files": 1000}, Perks: []string{"10,000 questions a month", "1,000 files", "15 seats"}},
		{Key: "org", Name: "Volume", Blurb: "For whole organisations.", Price: 14900, Limits: map[string]int64{"questions": -1, "seats": -1, "files": -1}, Perks: []string{"Unlimited questions", "Unlimited files", "Unlimited seats"}},
	},
	Nav: []platform.NavItem{
		{Href: "/app/chats", Label: "Chats", Icon: "chat", Min: "viewer"}, {Href: "/app/libraries", Label: "Libraries", Icon: "folder", Min: "viewer"}, {Href: "/app/pages", Label: "Pages", Icon: "file", Min: "viewer"}, {Href: "/app/assistants", Label: "Assistants", Icon: "users", Min: "viewer"}, {Href: "/app/prompts", Label: "Prompts", Icon: "list", Min: "viewer"},
	},
	Metrics: map[string]string{"questions": "questions"},
	Post: platform.Post{Title: "Ask where it says so", Summary: "The most useful question to a machine that knows everything.",
		Body: "A fluent answer sounds the same whether it is right or wrong. The way to tell them apart is to ask for the place in the document.\n\nOpen the source for every answer that costs money or trust: the notice period, the discount, the promise to a customer. For the rest a sample is enough. If one in ten samples is wrong, the documents are usually out of date, and that is worth knowing too.\n\nFolio puts the number of the source next to the sentence. A sentence without a number deserves your doubt."},
	About:     []string{"An answer you cannot check is a rumour. Folio puts the source next to the sentence.", "It is built for teams whose knowledge sits in handbooks, contracts and meeting notes, and who want to keep those files on their own server."},
	DocsIntro: "Ask your libraries from other apps and keep their files up to date.",
}
