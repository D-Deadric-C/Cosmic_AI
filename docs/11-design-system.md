# 11 — UI/UX Design System ("Cosmic Design Language")

Dark-mode-first, glassmorphism, modern-SaaS. Inspiration: ChatGPT (focused
chat), Claude (calm typography), Cursor (code density), Linear (speed + keyboard),
Notion AI (blocks + structure).

## Principles

1. **Content first, chrome second** — the conversation/code/document is the hero.
2. **Calm surface, vivid moments** — neutral dark canvas; color reserved for AI,
   actions, and state.
3. **Fast & keyboard-native** — command palette (`⌘K`), shortcuts everywhere.
4. **Responsive by reflow** — same components adapt across mobile↔desktop.
5. **Motion with meaning** — subtle, 150–250 ms, eased; never decorative-only.

## Color tokens (dark, primary theme)

| Token | Hex | Use |
|-------|-----|-----|
| `bg/base` | `#0A0B0F` | app background |
| `bg/elevated` | `#12141B` | panels |
| `glass/fill` | `rgba(255,255,255,0.04)` | glass surfaces |
| `glass/stroke` | `rgba(255,255,255,0.08)` | glass borders |
| `text/primary` | `#ECEDEF` | body |
| `text/muted` | `#9AA0AA` | secondary |
| `brand/500` | `#6D5EF8` | primary (cosmic violet) |
| `brand/grad` | `#6D5EF8 → #22D3EE` | hero gradient |
| `accent/cyan` | `#22D3EE` | links/AI |
| `success` | `#34D399` · `warning` `#FBBF24` · `danger` `#F87171` |

A light theme mirrors the same tokens. All colors meet WCAG AA contrast.

## Typography

- **UI / body:** Inter. **Code:** JetBrains Mono.
- Scale (px): 12, 13, 14 (base), 16, 18, 20, 24, 32, 40. Line-height 1.5 body /
  1.25 headings. Tabular numerals in the dashboard.

## Spacing, radius, elevation

- 4-pt spacing grid (4/8/12/16/24/32/48).
- Radius: 8 (controls), 12 (cards), 16 (sheets), 999 (pills).
- Glass elevation = blur(20px) + 1px inner stroke + soft shadow; depth via blur
  + opacity, not heavy shadows.

## Core components

GlassCard · GradientButton · IconButton · Input/Textarea · Select · Tabs ·
NavigationRail/BottomNav · CommandPalette · ChatBubble (user/assistant/tool) ·
StreamingCursor · CodeBlock (syntax highlight + copy) · MarkdownView ·
ModelPicker · ProviderCard (status dot) · CitationChip · UsageStat ·
Toast/Snackbar · Skeleton/Shimmer · EmptyState. Implemented in
`frontend/lib/shared/widgets/`.

## Key screens

- **Chat workspace** — left: chats/folders; center: streaming thread + composer
  (model picker, attach, voice, templates); right (optional): sources/memory.
- **Code Studio** — file explorer · Monaco editor · AI diff panel · terminal.
- **Documents** — viewer + AI side panel (summarize/rewrite/cite/highlights).
- **Knowledge Base** — collections grid, upload dropzone, semantic search.
- **Agents** — agent gallery → run timeline (plan/steps/tools live).
- **Dashboard** — usage, tokens, cost, providers, activity (charts).
- **Settings** — profile, providers (BYO keys), routing policy, memory, theme.

## Motion

Page transitions: shared-axis 200 ms. Streaming: blinking caret + fade-in
tokens. Lists: stagger 30 ms. Loading: shimmer skeletons (never spinners for
content). Reduced-motion respected.

## Accessibility

Full keyboard nav + visible focus rings; semantic labels for screen readers;
AA contrast; hit targets ≥ 44px on touch; honors system text scaling.
