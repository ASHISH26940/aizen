---
aliases: [Product Requirements Document, Aizen PRD]
tags: [project/aizen, docs/prd]
created: 2026-04-17
---
---
aliases: [Product Requirements Document, Aizen PRD]
tags: [project/aizen, docs/prd]
created: 2026-04-17
updated: 2026-04-17
status: active
version: Phase 1 MVP (Revised)
---

# Aizen — Product Requirements Document (PRD)

# 1. Product Name

**Aizen**

# 2. Product Type

CLI-first strategic personal operating system

# 3. Product Summary

Aizen is a fast personal productivity companion built for Kai.

It transforms scattered intention into consistent execution through a command-line interface designed for speed, clarity, and discipline.

Aizen combines:

- natural language CLI commands
- task management
- daily planning
- journaling
- progress tracking
- weekly reviews
- AI reasoning assistance
- accountability systems
- Obsidian integration

It is **not** a generic chatbot.  
It is **not** a bloated agent framework.  
It is a practical system for daily operation.

---

# 4. Product Vision

Build a system that converts:

- confusion → clarity
- procrastination → action
- emotional inconsistency → reliable systems
- scattered effort → momentum
- forgotten goals → measurable progress
- ideas → execution

---

# 5. Primary User

## Kai

Profile:

- BTech CSE student
- Fedora Linux user
- uses terminal daily
- does DSA in C++
- learning Go backend
- uses Obsidian for notes
- budget conscious
- values speed and utility
- wants discipline without friction

---

# 6. Core Problems To Solve

## Current Pain Points

- forgetting tasks
- no reliable daily execution system
- inconsistent routines
- weak accountability
- mental clutter
- too many priorities at once
- goals drift over time
- reflections not captured
- productivity systems abandoned due to friction

---

# 7. Product Philosophy

## Core Rule

**Use AI only where intelligence matters.  
Use code for everything else.**

## Meaning

AI should be used for:

- planning
- summarization
- prioritization
- strategic advice
- reflection
- learning help
- decision making

Traditional code should handle:

- CRUD tasks
- storing notes
- reminders
- statistics
- streaks
- filtering
- file writing
- repetitive logic

---

# 8. Product Goals (Phase 1 MVP)

## Must Achieve

- instant CLI interaction
- task logging in seconds
- clear daily plan generation
- progress visibility
- weekly review workflow
- Obsidian markdown journaling
- low AI cost (< ₹100/month)
- useful enough to use daily
- minimal friction
- motivational but disciplined tone

---

# 9. Non Goals (Do NOT Build Now)

Avoid wasting time on:

- voice assistant
- browser agents
- autonomous swarms
- WhatsApp bot
- Telegram bot
- heavy GUI dashboards
- multi-user SaaS
- cloud sync complexity
- local LLM hosting
- smart home integration
- social sharing
- plugin marketplace

---

# 10. Product Personality — Aizen

Aizen should feel like a composed strategist.

## Tone

- calm
- precise
- sharp
- concise
- confident
- emotionally detached
- useful
- disciplined

## Example Responses

### Planning

> Only three tasks matter today. Begin with the hardest.

### Reflection

> Progress exists. Consistency does not.

### Motivation

> Mood is irrelevant. Systems are not.

### Warning

> You are mistaking motion for progress.

---

# 11. Core Features

---

# 11.1 CLI Command Interface

Natural language + direct commands.

## Examples

```bash
aizen plan
aizen today
aizen add task revise dbms
aizen add task solve 3 arrays
aizen done 2
aizen pending
aizen ask why am I procrastinating
aizen journal
aizen week review
aizen stats
```



