---
name: ui-craft
description: Trigger: build or review a screen, landing page, dashboard, form or component; when it looks generic or AI-made; which numbers and which motion to use.
---

# Skill: ui-craft

## When

A screen, a landing, a dashboard, a form or a component is to be built or reviewed, or something looks generic. The references ship with this skill: load the one the situation names, and only that one.

## Rules

- **Content first**: the real copy, the longest name, the biggest number, before any layout.
- **One thing wins the screen**, and size, weight, colour and space carry the hierarchy in that order of cheapness.
- **A screen has a direction, chosen and named**: three differ in strategy, one is taken, and its tradeoff is said in a sentence before the first file.
- **Layout from the numbers**; breakpoints by content, never by device.
- **Type**: a scale, two families at most, one display size that earns its weight.
- **Colour**: derive it from the subject and write one sentence that names why; 60-30-10 with the accent for the action or signal, a neutral ramp tinted with it, no default token by inertia; contrast measured, never estimated.
- **Detail**: one radius per level, one shadow per elevation, a 1px border at rest, one icon family.
- **States first**: empty, loading, error, disabled and focus for every control, each with its copy.
- **Remove**: cut until it breaks, then put back one thing.

## Decision gates

| Situation | Load |
|---|---|
| the screen looks generic and you need the tell and its replacement | `references/the-tells.md` |
| choosing a scale, spacing, radius, contrast or layout | `references/the-numbers.md` |
| search, filters, a large collection or a comparison | `references/browse-and-compare.md` |
| what the screen is for, and the words it uses | `references/task-and-content.md` |
| an empty, loading, error or zero state, and its copy | `references/states-and-copy.md` |
| a transition, a gesture or anything that moves | `references/motion.md` |
| a model in the loop: answering, calling a tool, taking an action | `references/ai-native.md` |
| the look of the whole thing: which direction, and what it costs | `references/art-direction.md` |
| what the product's signature move is, and when it repeats | `references/motion-identity.md` |
| a surface that floats, blurs or sits over content | `references/depth-and-material.md` |
| the markup, the keyboard, or the screen narrowing | `references/accessible-and-adaptive.md` |
| things that belong together, and what is allowed to lead | `references/grouping-and-emphasis.md` |
| the last pass before calling it done | `references/the-read.md` |

## Output

The winner and why, the files changed, the five states covered, the contrast measured, the motion chosen or dropped, and what is left open. For a collection, the representation and the loading pattern chosen. A review returns one finding per defect with the fix it needs.

## References

- `references/the-tells.md` — the catalogue: what reads as AI-made, and what replaces it.
- `references/the-numbers.md` — the scale, spacing, radius, contrast and layout numbers.
- `references/browse-and-compare.md` — search, filters, the loading pattern and the return to the place.
- `references/task-and-content.md` — the job the screen serves, the truthful content, the label that predicts.
- `references/states-and-copy.md` — the six states, with the sentence each one says.
- `references/motion.md` — when motion earns its place, and the timings that keep it calm.
- `references/ai-native.md` — the surface a model is inside: streaming, tools, approval, generative UI.
- `references/art-direction.md` — four axes, three directions, and the one the brief earns.
- `references/motion-identity.md` — the one move the product is remembered by, and what it may carry.
- `references/depth-and-material.md` — the four jobs of depth, and what translucency costs.
- `references/accessible-and-adaptive.md` — the markup, the keyboard path, and what survives a narrow screen.
- `references/grouping-and-emphasis.md` — proximity before containers, and the one thing allowed to lead.
- `references/the-read.md` — the last pass: the winner, the states, the measured contrast, the worst content.

## Never

- Ship a screen you have not looked at, or use motion to decorate a layout that does not work.
- Depend on a skill the project does not ship, or install anything during a critique: this page is complete on its own and read-only means read-only.
