---
aliases: [Technical Design Document, Aizen TDD]
tags: [project/aizen, docs/ttd]
created: 2026-04-17
---
````md
---
aliases: [Technical Design Document, Aizen TTD]
tags: [project/aizen, docs/ttd]
created: 2026-04-17
updated: 2026-04-17
status: active
version: Phase 1 MVP (Revised)
---

# Aizen — Technical Design Document (TTD)

# 1. Project Name

**Aizen**

# 2. Project Type

CLI-first strategic personal operating system

# 3. Technical Summary

Aizen is a local-first command-line productivity system built in Go.

It combines:

- fast CLI commands
- persistent task management
- AI-assisted planning
- journaling
- weekly reviews
- progress analytics
- Obsidian markdown integration
- low-cost cloud AI inference

The system prioritizes:

- speed
- simplicity
- maintainability
- low monthly AI spend
- single-user efficiency

---

# 4. Core Stack

| Layer | Technology |
|------|------------|
| Language | Go |
| CLI Framework | Cobra |
| Database | SQLite |
| ORM | GORM |
| Config | TOML |
| AI Provider | OpenRouter |
| Primary Model | DeepSeek V3.2 |
| Notes System | Obsidian Vault |
| HTTP API | Fiber (optional) |
| Logging | Zerolog / slog |
| Migrations | GORM AutoMigrate / goose |

---

# 5. Why This Stack

## Go

- single binary deployment
- fast startup
- excellent CLI ecosystem
- concurrency support
- ideal for system tools

## SQLite

- zero setup
- portable
- perfect for single user
- reliable local storage

## OpenRouter

- multi-model flexibility
- cheap pricing
- provider fallback possible

## Obsidian

- existing user workflow
- markdown ownership
- no vendor lock-in

---

# 6. Architecture Overview

```text
User
 ↓
Terminal
 ↓
Aizen CLI
 ↓
Command Router
 ├── Task Service
 ├── Planner Service
 ├── AI Service
 ├── Journal Service
 ├── Review Service
 ├── Stats Service
 └── Config Service
 ↓
SQLite Database
 ↓
(Optional) OpenRouter API
 ↓
DeepSeek V3.2
````

---

# 7. High Level Principles

## Local First

All core data stored locally.

## AI Optional Per Command

Only invoke model when needed.

## Fast by Default

Most commands should not touch network.

## Single User Optimized

No multi-user complexity.

## Low Cost by Design

Token-efficient prompts only.

---

# 8. Folder Structure

```text
aizen/
├── cmd/
│   ├── root.go
│   ├── add.go
│   ├── done.go
│   ├── plan.go
│   ├── ask.go
│   ├── journal.go
│   ├── review.go
│   ├── stats.go
│   └── config.go
│
├── internal/
│   ├── db/
│   ├── models/
│   ├── tasks/
│   ├── planner/
│   ├── ai/
│   ├── journal/
│   ├── review/
│   ├── stats/
│   ├── config/
│   ├── cache/
│   └── utils/
│
├── migrations/
├── data/
├── configs/
├── docs/
├── main.go
├── go.mod
└── README.md
```

---

# 9. Core Modules

---

# 9.1 CLI Layer

Handles:

- argument parsing
    
- command routing
    
- help output
    
- flags
    
- user interaction
    

Built using Cobra.

---

# 9.2 Task Service

Functions:

- create task
    
- update task
    
- complete task
    
- delete task
    
- pending list
    
- priorities
    
- tags
    

---

# 9.3 Planner Service

Inputs:

- pending tasks
    
- recent completions
    
- available hours
    
- task priorities
    

Outputs:

- top 3 tasks
    
- realistic schedule
    
- overload warnings
    

Can run locally first, AI-enhanced optionally.

---

# 9.4 AI Service

Responsible for:

- prompt generation
    
- OpenRouter API calls
    
- response cleanup
    
- retry logic
    
- cost logging
    
- token limits
    

---

# 9.5 Journal Service

Writes markdown files into Obsidian vault.

Example path:

```text
~/ObsidianVault/Daily/2026-04-17.md
```

Supports:

- append mode
    
- template mode
    
- AI reflection prompts
    

---

# 9.6 Review Service

Weekly summaries:

- tasks completed
    
- missed priorities
    
- streak consistency
    
- recommendations
    

---

# 9.7 Stats Service

Track:

- daily completions
    
- weekly totals
    
- category progress
    
- study streaks
    
- productivity trend
    

---

# 10. Database Schema

## tasks

|Field|Type|
|---|---|
|id|integer|
|title|text|
|status|text|
|priority|integer|
|category|text|
|created_at|datetime|
|completed_at|datetime|

---

## logs

|Field|Type|
|---|---|
|id|integer|
|action|text|
|meta|text|
|created_at|datetime|

---

## goals

|Field|Type|
|---|---|
|id|integer|
|title|text|
|progress|integer|
|status|text|

---

## ai_usage

|Field|Type|
|---|---|
|id|integer|
|prompt_tokens|integer|
|completion_tokens|integer|
|cost_inr|real|
|created_at|datetime|

---

# 11. CLI Commands

```bash
aizen add task revise dbms
aizen done 3
aizen pending
aizen today
aizen plan
aizen ask should I focus on Go today
aizen journal
aizen week review
aizen stats
aizen config
```

---

# 12. AI Request Flow

```text
User Command
 ↓
Need AI?
 ├── No → Local logic
 └── Yes
      ↓
Prompt Builder
 ↓
Token Check
 ↓
OpenRouter API
 ↓
Response Parser
 ↓
Display Result
 ↓
Log Cost
```

---

# 13. Cost Control Strategy

## Hard Constraints

Monthly budget:

```text
₹100 max
```

Daily target:

```text
₹3 max
```

## Methods

- short prompts
    
- low context memory
    
- concise outputs
    
- local commands first
    
- cache repeated asks
    
- summary instead of history dumps
    

---

# 14. Performance Targets

|Operation|Target|
|---|---|
|CLI startup|<100ms|
|Local command|<200ms|
|DB read|<100ms|
|Add task|<150ms|
|AI reply|<5 sec|
|Journal write|<300ms|

---

# 15. Config File Example

```toml
db_path = "~/.aizen/aizen.db"
vault_path = "~/ObsidianVault"
currency = "INR"
monthly_budget = 100
daily_budget = 3
model = "deepseek/deepseek-v3.2"
temperature = 0.4
max_tokens = 700
```

---

# 16. Error Handling

## AI Failure

Fallback:

- retry once
    
- show concise error
    
- suggest local alternatives
    

## No Internet

All local commands still work.

## DB Locked

Retry with backoff.

---

# 17. Security

- local SQLite only
    
- API key stored in env/config
    
- no unnecessary telemetry
    
- markdown files remain user-owned
    
- no cloud sync by default
    

---

# 18. Why ZeroClaw Removed From MVP

Observed during evaluation:

- unnecessary orchestration overhead
    
- slow trivial interactions
    
- higher token wrapper cost
    
- overkill for one-user CLI tool
    

May be reconsidered later for:

- background automation
    
- schedulers
    
- external integrations
    

---

# 19. Phase 1 Delivery Checklist

- CLI binary
    
- SQLite persistence
    
- task commands
    
- planner
    
- ask AI command
    
- Obsidian journal writer
    
- weekly review
    
- stats
    
- config system
    
- budget tracker
    

---

# 20. Future Phases

## Phase 2

- TUI dashboard
    
- reminders
    
- recurring tasks
    
- charts
    

## Phase 3

- mobile sync
    
- browser extension
    
- optional daemon mode
    

---

# 21. Final Engineering Rule

If code can solve it reliably, do not call AI.

If judgment is required, use AI carefully.

Everything else is waste.