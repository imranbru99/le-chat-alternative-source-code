<p align="center"><img src="web/static/icon.svg" width="72" alt="Folio logo"></p>
<h1 align="center">Folio: Le Chat alternative in Go</h1>
<p align="center">A self-hosted AI workspace that answers from your own files and shows every source in the margin.<br>Full source code: public site, user panel, team roles, billing, support desk and admin.</p>

![An answer with its sources in the margin](docs/screenshots/answer.jpg)

## What it does

Ask a question about your handbooks, contracts or notes. Folio finds the matching passages, writes the answer and puts the text it used next to it.

- **Chat with sources**: answers appear while they are written, and every number opens the passage behind it
- **Libraries**: PDF, Word, Markdown, text, CSV, JSON and HTML files, notes and web pages, with full-text search
- **Attachments**: add files to one chat only; they stay as private as the chat
- **Links in a question**: paste an address and Folio reads the page first
- **Assistants** with their own instructions, library and starter questions
- **Pages**: turn an answer into a page, edit it by hand or say what to change
- **Versions**: compare every change line by line and restore any version; simultaneous edits are detected
- **Sharing**: chats start private, pages can be private, for the workspace or public under a link you can switch off
- **Prompts** the whole team can insert from the question box
- **Change the last question**, stop an answer, copy it, download pages as Markdown

## Screenshots

| Ask | Search without a model |
| --- | --- |
| ![Start page](docs/screenshots/desk.jpg) | ![Closest passages](docs/screenshots/live.jpg) |

| Library | Assistant |
| --- | --- |
| ![Library with search](docs/screenshots/search.jpg) | ![Assistant with starter questions](docs/screenshots/assistant.jpg) |

| Page | Compare versions |
| --- | --- |
| ![Page](docs/screenshots/page.jpg) | ![Changes between versions](docs/screenshots/versions.jpg) |

| Public site | Mobile |
| --- | --- |
| ![Home page](docs/screenshots/home.jpg) | <img src="docs/screenshots/mobile.jpg" width="260" alt="Answer on a phone"> |

The answers in the demo workspace are sample texts, so that you can look around before you connect a model.

## API example

```bash
curl -X POST http://127.0.0.1:8080/api/v1/ask \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"question": "How many holidays do we have?", "library": 1}'
```

The answer contains `chat`, `answer` and `sources`. Send `chat` to ask a follow-up.

Keep a file up to date from a script. A file with the same name is replaced:

```bash
curl -X PUT http://127.0.0.1:8080/api/v1/libraries/1/files \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"name": "Prices.md", "text": "# Prices\n\nSmall sign: 90 euros"}'
```

## Business features in every workspace

| Area | What is included |
| --- | --- |
| Public site | Home, features, pricing, about, FAQ, blog, contact, status, API docs, terms, privacy, sitemap |
| Accounts | Sign-up, sign-in, password reset, device list, rate limits |
| Teams | Several workspaces per user, email invitations, seat limits |
| Billing | Plans with enforced limits, invoices, manual payment approval, Stripe Checkout with signed webhooks |
| Support | Ticket threads between customers and staff |
| API | REST API, scoped keys (read-only or read and write), 120 requests a minute per key |
| Data | Search, filters and CSV export in every module |
| Administration | Users, workspaces, invoices, support desk, messages, blog, email log, audit log, settings |
| Live updates | Notifications over server-sent events |

## Roles

| Role | Access |
| --- | --- |
| Owner | Everything in the workspace, including plan and payments |
| Manager | Team, API keys, model connection, activity log, all modules |
| Editor | Add files, change libraries, assistants, prompts and shared pages, publish pages |
| Viewer | Ask questions in private chats, write own pages, read libraries and shared pages |
| Support (platform) | Users and workspaces (read), tickets, contact messages |
| Administrator (platform) | The whole installation |

## Quick start

You need Go 1.27 or newer, or Docker.

```bash
git clone https://github.com/imranbru99/le-chat-alternative-source-code.git
cd le-chat-alternative-source-code
go run . -demo
```

Open http://127.0.0.1:8080 and sign in with `owner@demo.test` and `demo-pass-2026`. The same password works for `admin@`, `support@`, `manager@`, `editor@` and `viewer@demo.test`. The `-demo` flag is for local testing only.

### Production

```bash
cp .env.example .env
# set BASE_URL, ADMIN_EMAIL and ADMIN_PASSWORD in .env
docker compose up -d --build
```

Put a reverse proxy with HTTPS in front of port 8080 and set `TRUST_PROXY=true` in `.env`, so that limits count each visitor and not the proxy. The proxy has to add the visitor's address to `X-Forwarded-For`, and port 8080 should be reachable only through it. Back up the `data` volume: it holds the database and the encryption key.

## Connecting a language model

Written answers need a model. Folio uses any endpoint that follows the OpenAI chat completions format (OpenAI, OpenRouter, Groq, vLLM, Ollama and others) and shows the answer while it is written. The model receives the question, the recent messages of the chat, the instructions of the assistant and the passages that were found, never a whole library. Without a model, Folio searches the chosen files and shows the closest passages.

Set it for the whole server with `LLM_BASE_URL`, `LLM_API_KEY` and `LLM_MODEL`, or per workspace under **Settings**. Keys are stored encrypted with AES-GCM.

To let workspaces use a model on a private address, set `ALLOW_PRIVATE_NETWORK=true`. It is off by default so that users cannot reach your internal network.

## Technology

- Go with the standard library HTTP server, router and templates
- SQLite in WAL mode with full-text search (FTS5) through a pure Go driver, so there is no CGO and no separate database
- Server-rendered pages with a small amount of plain JavaScript, no front-end build step
- One binary with every template and asset embedded
- PBKDF2 password hashing, cross-origin request protection, content security policy, private-address blocking for outgoing requests

```
main.go              start-up and shutdown
internal/platform    accounts, roles, billing, support, administration, module engine
internal/agent       model client and network safety
internal/app         product modules
web                  templates, styles, scripts
```

Run the checks with `go vet ./... && go test ./...`.

## Known limits

- One server process per database. SQLite suits small and medium teams, not multi-server clusters.
- Paid plans last one month and are renewed by a new payment. There is no automatic card renewal.
- The Docker files are provided as a starting point and were not run in the release checks.
- Stripe and email need your own accounts and keys. Test them with your credentials before launch.
- The terms and privacy pages are templates and need legal review.

## License

[MIT](LICENSE)

Folio is an independent project with its own code and design. It is not affiliated with, endorsed by or derived from Le Chat or Mistral AI. That name is used only to describe the kind of software this is an alternative to.

PDF text is read with [ledongthuc/pdf](https://github.com/ledongthuc/pdf) (BSD licence). Scanned pages without a text layer are not supported. Search matches words and word stems, not meaning, and stemming is made for English.

## Contact

Built and maintained by **Imran Ahmed**. For custom development, installation, integrations or a tailored version of this project:

- Contact: https://imrandev.bd/contact
- Website: https://imrandev.bd
- GitHub: https://github.com/imranbru99
