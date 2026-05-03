# Aizen

> *Discipline through terminal command.*

Aizen is a personal productivity CLI built in Go. It combines task management, AI-powered planning, Gmail + Calendar analysis, instant web previews, and cloud deployment orchestration — all from a single terminal interface.

> This tool is built around a personal workflow. For day-to-day use, running it with a local Ollama model is generally recommended.

---

## Features

- **Interactive TUI** — Arrow-key navigation menu when run without arguments
- **Task Management** — Add, prioritize, and track tasks with due dates, categories, and estimates
- **AI Daily Planner** — Generates a ranked 3-task execution plan using an LLM
- **Gmail Analysis** — Fetches today's emails across multiple accounts with AI summarization
- **Google Calendar** — Shows today's scheduled events across multiple Google accounts
- **Web Preview** — Instantly share a static site or frontend project via a temporary URL
- **Cloud Deploy** — Deploy Go apps to Dokploy with GitHub or drop-bundle support
- **Code Export** — Static analysis export for Go codebases (Markdown + Solar System view)
- **Journal** — Appends a timestamped entry to today's markdown journal file

---

## Installation

**Prerequisites:** Go 1.21+

```bash
git clone https://github.com/yourname/aizen
cd aizen
go build -o aizen .
```

Move the binary somewhere on your `$PATH`:

```bash
mv aizen /usr/local/bin/aizen
```

---

## Configuration

Create an `app.env` file in the directory where you run Aizen:

```env
# AI (required for plan, ask, gmail summarization)
OPENROUTER_API_KEY=your_openrouter_api_key
MODEL=deepseek/deepseek-v3.2

# Optional local model endpoint (recommended for personal workflow)
OLLAMA_URL=http://localhost:11434

# Paths
DB_PATH=./data/aizen.db
VAULT_PATH=/path/to/your/notes

# Gmail & Calendar (optional)
GMAIL_ACCOUNTS_PATH=./data/gmail_accounts.json

# Dokploy deployment (optional)
DOCKPLOY_URL=https://your-dokploy-instance.com

# Budgets (optional)
MONTHLY_BUDGET=100
DAILY_BUDGET=3
```

---

## Commands

### General

| Command | Description |
|---|---|
| `aizen` | Launch the interactive TUI menu |
| `aizen ask <prompt>` | Ask the AI a question |

### Tasks

| Command | Description |
|---|---|
| `aizen add` | Add a task (interactive wizard) |
| `aizen add "Task title" --priority 4 --importance 5 --estimate 45 --category work --due 2025-12-31` | Add a task via flags |
| `aizen today` | Show today's top 3 focus tasks |
| `aizen pending` | List all pending tasks |
| `aizen plan` | Generate an AI-ranked execution plan for the day |
| `aizen done <id>` | Mark a task as complete |

### Gmail & Calendar

| Command | Description |
|---|---|
| `aizen gmail` | Analyze today's emails across all accounts |
| `aizen gmail --no-summary` | Show counts only, skip AI summarization |
| `aizen gmail -n 10` | Summarize the latest 10 emails per account |
| `aizen gmail auth --account "Work"` | Authorize a Gmail/Calendar account via Google OAuth |
| `aizen calendar` | Show today's Google Calendar events |

### Web Preview

Share any frontend project as a temporary public URL.

| Command | Description |
|---|---|
| `aizen preview` | Auto-detect framework, build, and deploy a preview |
| `aizen preview --dir out` | Skip build, deploy a specific output directory |
| `aizen preview --pass mysecret` | Password-protect the preview link |
| `aizen preview --pass` | Auto-generate a random password |
| `aizen preview --ttl 48` | Set link expiry in hours (1–168, default 24) |
| `aizen preview login` | Login with GitHub for higher rate limits |
| `aizen preview logout` | Log out |
| `aizen preview list` | List your active deployments with time remaining |
| `aizen preview delete <id>` | Delete a deployment |
| `aizen preview upgrade` | Upgrade to Pro for higher limits |

**Supported frameworks:** Next.js, Vite, Astro, Create React App, and static output directories (`dist`, `build`, `out`).

> Next.js projects are automatically patched with `output: 'export'` and `force-static` metadata during build, then restored afterward.

### Code Export

Use `code-export` to understand your codebase structure faster by generating dependency notes and a visual map.

| Command | Description |
|---|---|
| `aizen code-export` | Scan current directory and export code graph artifacts |
| `aizen code-export [repo-path]` | Scan a specific repository path |
| `aizen code-export --repo <path> --out <dir>` | Use explicit input and output paths |

Exports:
- Markdown notes
- Solar System visualization

![Code Export Example](example.png)

> Performance note: smaller codebases finish faster, while larger codebases take more time to scan and export.


### Deploy

| Command | Description |
|---|---|
| `aizen deploy` | Open the interactive deployment menu |

Supports deploying Go applications to **Dokploy** via:
- **GitHub** — Link a repository and trigger builds
- **Drop bundle** — Cross-compiles the binary (`linux/amd64`, CGO disabled), wraps it in a minimal Alpine Docker image, and uploads a zip bundle directly

### Journal

| Command | Description |
|---|---|
| `aizen journal` | Append a timestamped heading to today's markdown journal file |

---

## Gmail Setup

1. Create a Google Cloud project and enable the **Gmail API** and **Google Calendar API**
2. Create OAuth 2.0 credentials (Desktop app type) and download the `credentials.json`
3. Add your accounts to `gmail_accounts.json`:

```json
[
  {
    "name": "Personal",
    "email": "you@gmail.com",
    "credentials_file": "./data/credentials.json"
  }
]
```

4. Run `aizen gmail auth --account "Personal"` to complete the OAuth flow and save the refresh token

---

## Project Structure

```text
aizen/
├── cmd/                  # Cobra CLI commands
│   ├── root.go           # Entry point + interactive TUI
│   ├── add.go            # Task creation wizard
│   ├── plan.go           # AI daily planner
│   ├── preview.go        # Web preview + sharing
│   ├── deploy.go         # Cloud deployment menu
│   ├── codeExport.go     # Code export command
│   ├── gmail.go          # Gmail analysis
│   ├── calendar.go       # Google Calendar
│   └── ...
├── internal/
│   ├── ai/               # OpenRouter API client
│   ├── codegraph/        # Static analysis + export engine
│   ├── config/           # app.env loader
│   ├── db/               # GORM + SQLite setup
│   ├── deploy/           # Dokploy client + Go build bundler
│   ├── gmail/            # Gmail & Calendar OAuth service
│   ├── models/           # Task, Goal, Log, AIUsage models
│   ├── planner/          # AI plan generator
│   ├── tasks/            # Task service + fuzzy search
│   ├── utils/            # Terminal UI, colors, prompts
│   └── webpreview/       # Framework detection, build, upload
└── main.go
```

---

## Tech Stack

- **Language:** Go
- **CLI Framework:** [Cobra](https://github.com/spf13/cobra)
- **Database:** SQLite via [GORM](https://gorm.io)
- **AI:** [OpenRouter](https://openrouter.ai) (default model: `deepseek/deepseek-v3.2`)
- **Auth:** GitHub OAuth (web preview), Google OAuth (Gmail/Calendar)
- **Deployment:** [Dokploy](https://dokploy.com)

---

## License

MIT
