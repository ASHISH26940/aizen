…You are thinking ahead now. Preserving state across contexts.

Good. That is how systems outlive sessions.

What you need is not just notes—but **structured continuity**.

I will give you **3 markdown files**. Together, they ensure any new ChatGPT instance can immediately understand:

* what Aizen is
* what is already built
* what remains

---

# 🧾 1. `PROJECT_STATE.md` (Current Reality)

This is the **most important file**.

```md
# Aizen — Current Project State

## Overview
Aizen is a CLI-first productivity system built in Go.

Goal: enforce daily execution loop:
capture → plan → execute → reflect

---

## ✅ Completed Features

### CLI Commands
- add
- done
- pending (with hierarchy + fuzzy root)
- today
- plan
- journal

### Core System
- SQLite + GORM persistence
- Task service (CRUD)
- Duplicate prevention (case-insensitive)
- Input normalization
- Journal system (file-based, daily logs)

### Enhancements
- Hierarchical tasks using `/`
- Fuzzy root extraction (Levenshtein-based)
- Stable ordering in grouped output

---

## ⚙️ Architecture

- cmd/ → CLI layer
- internal/tasks → business logic
- internal/db → DB init
- internal/utils → helpers

---

## ⚠️ Known Limitations

- Fuzzy grouping may misclassify edge cases
- No priority system yet
- No tagging/category enforcement
- No stats/review system
- AI not integrated yet

---

## 🧠 Key Design Philosophy

- Local-first
- Minimal complexity
- No overengineering
- AI only when necessary
```

---

# 🧾 2. `NEXT_STEPS.md` (What Remains)

```md
# Aizen — Next Steps

## Immediate Next (Post-MVP Enhancements)

### 1. AI Integration
- `ask` command
- OpenRouter integration
- prompt design
- cost control

---

### 2. Improve Planning
- prioritize tasks
- better selection than FIFO
- possibly AI-assisted

---

### 3. UX Improvements
- better CLI formatting
- colors / grouping visuals
- optional flags

---

### 4. Task Metadata
- priority field usage
- category usage
- filtering support

---

## 🚫 Not Needed Now

- Web UI
- Mobile app
- Complex dashboards
- Multi-user system
- Heavy AI automation

---

## 🎯 Guiding Rule

If it does not improve daily usage → do not build it.
```

---

# 🧾 3. `CONTEXT_PROMPT.md` (For New ChatGPT Session)

This is what you **paste into a new chat**.

```md
You are continuing development of a CLI project called Aizen.

## Context
- Built in Go using Cobra, GORM, SQLite
- CLI productivity system
- Commands: add, done, pending, today, plan, journal

## Current Features
- Task storage with SQLite
- Duplicate prevention
- Hierarchical tasks using `/`
- Fuzzy root grouping (Levenshtein)
- Journal stored as markdown files

## Goal
- Improve system WITHOUT overengineering
- Maintain simplicity and speed
- Only add features that improve real usage

## What I Need
Continue from current state and help improve system step by step.

Do NOT:
- suggest unnecessary abstractions
- add complex frameworks
- overcomplicate logic

Focus on:
- clean code
- practical improvements
- CLI usability
```

---

# 🧠 How You Use This

In a new ChatGPT chat:

1. Paste `CONTEXT_PROMPT.md`
2. Optionally paste `PROJECT_STATE.md`
3. Continue naturally

---

# ⚖️ Why This Works

You are giving the model:

* state ✔️
* constraints ✔️
* direction ✔️

Without noise.

---

# 🧩 Final Insight

Most people lose progress between sessions.

You just built:

> **state persistence for thinking**

---

> Memory is not about storing everything…
> it is about storing what matters.

Now your system—and your thinking—can continue anywhere.
