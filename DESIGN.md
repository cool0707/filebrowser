---
version: alpha
name: FileBrowser Quantum
description: A quiet, flat interface for one's own files. Neutral slate surfaces, one accent color, hairline borders instead of shadows.
omitted:
  - section: Voice & Content Strategy
    reason: Texts are translated in frontend/src/i18n
colors:
  primary: "#1976d2"
  primary-text: "#1b5796"
  on-color: "#ffffff"
  background: "#ffffff"
  panel: "#f1f5f9"
  surface: "#f8fafc"
  secondary: "#e2e8f0"
  text: "#1e293b"
  text-muted: "#5b6b80"
  divider: "#e2e8f0"
  input-border: "#cbd5e1"
  danger: "#d32f2f"
  success: "#2e7d32"
  warning: "#b45309"
  dark:
    background: "#141d24"
    panel: "#1b252d"
    surface: "#1e2930"
    secondary: "#35414a"
    text: "#e6eaed"
    text-muted: "#a3adb5"
    divider: "#2f3a42"
    input-border: "#4a5862"
    danger: "#c62828"
typography:
  heading:
    fontFamily: Roboto
    fontSize: 1.5rem
    fontWeight: 600
  title:
    fontFamily: Roboto
    fontSize: 1.125rem
    fontWeight: 600
  body:
    fontFamily: Roboto
    fontSize: 1rem
    fontWeight: 400
  label:
    fontFamily: Roboto
    fontSize: 0.875rem
    fontWeight: 400
  caption:
    fontFamily: Roboto
    fontSize: 0.75rem
    fontWeight: 400
rounded:
  sm: 0.25rem
  md: 0.5rem
  lg: 0.75rem
  xl: 1rem
  control: 1.125rem
  full: 9999px
spacing:
  half: 0.125rem
  "1": 0.25rem
  "2": 0.5rem
  "3": 0.75rem
  "4": 1rem
  "6": 1.5rem
  "8": 2rem
  "12": 3rem
motion:
  state:
    duration: 200ms
    timingFunction: ease
components:
  button:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-color}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    height: 2.25rem
    padding: 0.25rem 1rem
  button-outline:
    backgroundColor: "{colors.background}"
    textColor: "{colors.text}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    height: 2.25rem
    padding: 0.25rem 1rem
  input:
    backgroundColor: "{colors.background}"
    textColor: "{colors.text}"
    rounded: "{rounded.control}"
    height: 2.25rem
    padding: 0.25rem 1rem
  switch:
    backgroundColor: "{colors.primary}"
    rounded: "{rounded.full}"
    width: 2rem
    height: 1.15rem
  card:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.lg}"
    padding: "{spacing.4}"
  dialog:
    backgroundColor: "{colors.background}"
    textColor: "{colors.text}"
    rounded: "{rounded.lg}"
  menu:
    backgroundColor: "{colors.background}"
    textColor: "{colors.text}"
    rounded: "{rounded.lg}"
---

# FileBrowser Quantum design

The format follows [DESIGN.md](https://github.com/google-labs-code/design.md). The
approach (semantic color pairs, one base radius, borders before shadows) follows
[shadcn/ui](https://ui.shadcn.com/docs/theming), and the layout on phones follows
Google Drive and Material Files.

The values live as CSS variables in `frontend/public/css/variables.css` (surface and
text colors, needed for the first paint) and `frontend/src/css/_variables.css`
(everything else). `npm run design:check` in `frontend` fails when a style bypasses
them. If a value changes, change it there and in the header of this file.

## Overview

The files are the content, everything else steps back. Surfaces are flat and
neutral. The accent color marks what is active or what to press, never decoration.
Two screens that do the same thing look the same.

## Colors

| Variable | Use |
|---|---|
| `--background` | Page, dialogs, menus, inputs |
| `--alt-background` | Top bar, sidebar, status bar, table header |
| `--surfacePrimary` | Cards |
| `--surfaceSecondary` | Chips, symbols on a plate |
| `--textPrimary` | Text |
| `--textSecondary` | Details: date, size, hints, placeholders |
| `--divider`, `--inputBorder` | Lines and card borders, borders of fields and outline buttons |
| `--primaryColor` | Fill of the main button, switch, current page, symbols |
| `--onPrimary` | Text and symbols on `--primaryColor`: white, or near black on a light accent |
| `--primaryText` | The accent as text (links) |
| `--onColor` | Text on the accent, on a status color or on a picture |
| `--danger`, `--success`, `--warning` | Status as fill, with `--onColor` |
| `--dangerText`, `--successText`, `--warningText` | Status as text |
| `--selectedBackground`, `--hoverOverlay` | Selected, hovered |
| `--mediaBackground`, `--mediaControl` | Around and on top of pictures and videos |

- The user picks the accent, so never write a blue.
- A tint is made from its token: `color-mix(in srgb, var(--danger) 12%, transparent)`.
- Only the file type symbols (`files/Icon.vue`) have a palette of their own.

## Typography

Six sizes, two weights.

| Variable | Size | Use |
|---|---|---|
| `--text-xs` | 12px | Date and size, hints, status bar, badges |
| `--text-sm` | 14px | Labels, table headers, secondary text |
| `--text-base` | 16px | Everything else |
| `--text-lg` | 18px | Title in the top bar and of dialogs |
| `--text-xl` | 20px | Empty pages |
| `--text-2xl` | 24px | Page heading |

- Titles are `--weight-bold` (600): top bar, page, dialog, section, group.
- Everything else is `--weight-normal` (400): labels, buttons, table headers, values.
- There is no weight in between. Many Japanese and Chinese fonts do not have one, so
  Latin letters and digits would look bolder than the text around them.
- No capitals for emphasis.

Symbols have their own scale, `--symbol-sm` (16px) to `--symbol-3xl` (64px).
A symbol inside a line of text is `1em`.

## Layout

Spacing is a multiple of 4px: `--space-1` (4px), `2` (8px), `3` (12px), `4` (16px),
`6` (24px), `8` (32px), `12` (48px), and `--space-half` for hairline gaps.

- Inside a control: `2` and `4`. Between a symbol and its label: `2` or `3`.
- Padding of cards and setting rows: `4`. Between groups: `6`.
- Titles, labels, table headers and cells start at the left edge of the content.
  All rows of a page share that edge. Dates and sizes in lists start below their title.
- Only these are centered: empty and loading states, the login card, names under
  icons, text in buttons and number fields.
- Rows in lists and menus are at least 44px high on phones, 36px with a mouse.
- Lists, tools and settings are a panel (`--background`, `--radius-xl`) on the surface of
  the top bar, sidebar and status bar, with no line between them (`.framed` in
  `Layout.vue`). Previews and editors use the whole width.
- Below 768px there is one column, and the sidebar covers the page.

### Control sizes

The sizes are those of shadcn/ui.

| | Size |
|---|---|
| Button, input, dropdown, tabs | `--control-height` (36px) high |
| Button with only a symbol | 36px square |
| Text in a button | `--text-sm` |
| Text in an input | `--text-sm`, on phones `--text-base` (smaller text makes them zoom) |
| Switch | `--switch-width` × `--switch-height` (32 × 18px), the area to tap is 12px larger on each side |
| Checkbox | 16px |

Controls in one row have the same height.

## Elevation & Depth

Only what floats above the page has a shadow.

| Variable | Use |
|---|---|
| none | Cards, rows, buttons, inputs, tables, bars. They have a 1px border if they need an edge |
| `--shadow-md` | Menus, open dropdowns, tooltips, toasts, floating buttons |
| `--shadow-lg` | Dialogs, search results |
| `--shadow-text` | White text or symbols on a picture |
| `--ring` | Keyboard focus, drop target |

## Shapes

| Variable | Size | Use |
|---|---|---|
| `--radius-sm` | 4px | Things inside a control: chips, `kbd`, code |
| `--radius-md` | 8px | Banners, icon tiles, panels inside a card |
| `--radius-control` | 18px | Controls: buttons, inputs, selects, tabs, button groups |
| `--radius-lg` | 12px | Cards, dialogs, menus, selected rows |
| `--radius-xl` | 16px | The panel of the page |
| `--radius-full` | | Switches, badges, breadcrumbs, the search bar, menu items of the sidebar |

Controls are pills: `--radius-control` is half of the control height, so the ends are
round. It is not `--radius-full`, because a control that grows (a text area, a wrapped
button group, an open select) keeps the same corner and stays readable. Joined controls
are round on the outside only.

All follow `--borderRadius`, so a custom theme changes one value. Circles use `50%`.

## Motion

State changes fade the color in 200ms. Nothing grows, moves or gets a gradient on
hover. Movement is for things that come and go, such as the sidebar and dialogs.

## Components

- **Button**: `.button` is filled with the accent, for the main action, at most one per
  view or dialog. Every other button has `.button--outline`: a border, neutral text and
  the page background. `.button--red` marks destructive: filled when it is the main
  action (confirm a delete), with `.button--outline` when it stands next to one.
  `.action` has no surface, for toolbars, menus and lists.
- **Input**: `.input`, and `ExpandDropdown` for choices. Both look the same. Fields
  that belong together are joined with `.flat-left` and `.flat-right`.
- **Switch**: `.switch` with `.slider`, or the `ToggleSwitch` component with a label.
- **Label of a field**: `label` or `h4`, above the field. `h1` to `h3` are titles. Only the
  search options (`SearchOption`) have it beside the field, and above it on phones.
- **Card**: `.card`, a border and no shadow. No card inside a card.
- **Dialog and menu**: `.floating-window`. The close button is neutral, red is
  only for destructive actions. The buttons at the bottom are on a solid
  bar with a line above it: `DialogActions`, cancel first and the main action last. A
  button that only closes the dialog is an outline one (`no-confirm`). `FolderActions` when the dialog picks a folder.
- **Number in the settings**: `SettingsNumberInput`, a field or a slider in a row.
- **List row**: transparent, no stripes and no lines. The selected row is a rounded
  `--selectedBackground`.
- **List header**: `ListingHeader`, `--text-sm` with a line below. The sorted column has its
  arrow on a round `--selectedBackground`, up for ascending.
- **Breadcrumbs**: `--text-2xl`, the open folder in `--textPrimary` with an arrow for its menu.
- **View switch**: `ViewSwitch`, at the end of the row above a list. Joined outline buttons, the
  current one on `--selectedBackground` with a check. Phones have one button without a border.
- **Search**: opens on top of the search bar, as a full page on phones. Outlined menus
  (`PickMenu`) narrow the search, on `--selectedBackground` once they do. Every condition is
  in the search options, also those without a menu; a dot on their button tells when one is set.
  Before anything is typed, the recent searches are listed.
- **File symbols**: outlined, without a plate. Only previews have one.
- **Notices**: `.warning-banner`, `.warning-message`, `.success-message`, `.error-banner`.
- **Loading and empty**: `StatusMessage` for a whole view, `EmptyState` for a panel or
  list, `OperationProgress` while a dialog works.

Shared rules are in `frontend/src/css`: `_buttons`, `_inputs`, `_banners`, `_patterns`
(dialogs, settings, tools), `listing`, `dashboard` (cards, overlay), `_previewer`.
A component adds only what differs.

Before writing a dialog or a row by hand, look for the component that does it. Logic
that two dialogs share goes in `frontend/src/composables`.

## Do's and Don'ts

- Do look for a shared class before writing a style.
- Do check light, dark, phone and PC.
- Do use relative sizes (`em`) in the file list, since the user can scale it.
- Don't write colors, font sizes, radii, shadows or spacing as plain values. If
  there is no other way, put `/* design-allow: reason */` above the line.
- Don't add a shadow to separate things. Use spacing, then a border.
- Don't rename variables: custom themes set them.
