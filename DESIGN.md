---
name: PetalStudio — Paper & Twine
description: A warm paper-and-kraft florist storefront for hand-tied bouquets with custom labels.
colors:
  paper: "#efe9db"
  paper-shade: "#e7dfcd"
  card-paper: "#f6f1e5"
  ink: "#2b2b26"
  ink-soft: "#545246"
  moss: "#4a5a3a"
  moss-deep: "#37432b"
  tag-ochre: "#7a5a2e"
  faded-rose: "#8f7263"
  rule: "#cfc5ad"
  rule-strong: "#b7ac93"
  kraft: "#d9cba8"
  danger: "#8a3b2e"
typography:
  display:
    fontFamily: "Source Serif 4, Georgia, serif"
    fontSize: "clamp(2.4rem, 5.2vw, 4.6rem)"
    fontWeight: 400
    lineHeight: 0.96
    letterSpacing: "-0.01em"
  headline:
    fontFamily: "Source Serif 4, Georgia, serif"
    fontSize: "clamp(1.7rem, 3.2vw, 2.6rem)"
    fontWeight: 600
    lineHeight: 1.04
    letterSpacing: "-0.01em"
  title:
    fontFamily: "Source Serif 4, Georgia, serif"
    fontSize: "1.18rem"
    fontWeight: 600
    lineHeight: 1.2
  body:
    fontFamily: "Source Serif 4, Georgia, serif"
    fontSize: "18px"
    fontWeight: 400
    lineHeight: 1.62
  label:
    fontFamily: "Courier Prime, monospace"
    fontSize: "0.72rem"
    fontWeight: 400
    lineHeight: 1.4
    letterSpacing: "0.12em"
rounded:
  none: "0px"
  chip: "2px"
spacing:
  xs: "8px"
  sm: "14px"
  md: "22px"
  lg: "clamp(24px, 3vw, 34px)"
  xl: "clamp(44px, 6vw, 84px)"
components:
  button-solid:
    backgroundColor: "{colors.moss}"
    textColor: "#f2ecdd"
    rounded: "{rounded.chip}"
    padding: "0.8rem 1.15rem"
  button-solid-hover:
    backgroundColor: "{colors.moss-deep}"
    textColor: "#f2ecdd"
  button-ghost:
    backgroundColor: "{colors.card-paper}"
    textColor: "{colors.moss-deep}"
    rounded: "{rounded.chip}"
    padding: "0.5rem 0.7rem"
  card-bouquet:
    backgroundColor: "{colors.card-paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.none}"
    padding: "16px"
  nav-link:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink-soft}"
    padding: "0.35rem 0"
  chip-stamp:
    backgroundColor: "{colors.card-paper}"
    textColor: "{colors.moss}"
    rounded: "{rounded.chip}"
    padding: "0.1rem 0.35rem"
  tag-kraft:
    backgroundColor: "{colors.kraft}"
    textColor: "{colors.ink}"
    rounded: "{rounded.chip}"
    padding: "0.7rem 0.9rem"
  label-input:
    backgroundColor: "{colors.card-paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.none}"
    padding: "0.3rem 0.45rem"
---

# Design System: PetalStudio — Paper & Twine

## Overview

**Creative North Star: "The Florist's Worktable"**

PetalStudio is a warm, paper-and-kraft florist storefront for people buying bouquets as gifts. The design is built from the materials of the worktable: cream paper, card stock, kraft tags, twine, a fine serif for names, and a typewriter mono for the small data that helps a gift arrive correctly — prices, dates, stock, and the text on a personalized label.

The bouquet is the subject, not an archive. A photograph sits on a paper mat with a kraft tag tied to it; the tag carries the bouquet's name, price and — when the buyer writes one — the short custom label that will be printed and tied to the stems. The shop can be edited, scanned and ordered from quickly: paper, tags and type do the work, not chrome.

The system is calm, warm and precise. It reads by daylight on paper, not on a screen: cream grounds, faded moss and ochre inks, a fine serif for names and editorial copy, and Courier Prime reserved for the label layer. Nothing floats: surfaces are sheets and tags, and depth comes from paper resting on paper.

**Key Characteristics:**
- Paper ground with a fine, warm neutral; almost no pure white.
- One botanical serif (Source Serif 4) for bouquet names, headings and body; Courier Prime for tags, prices, dates and data.
- Square sheets and hairline rules, not rounded cards or pills.
- Kraft tags with a punched hole and twine as the signature object: hero tag, card price tag, and per-bouquet label.
- Real florist content — occasion lines, delivery promise, custom label text — at full fidelity. No herbarium codes, Latin binomials or accession numbers.

## Colors

A paper-and-kraft palette pulled from a florist's counter: warm cream, faded foliage green, dried-flower ochre, chalky rose, kraft board and ink rather than black.

### Primary
- **Faded Moss** (#4a5a3a): the single action colour. Filled add-to-cart buttons, active navigation, the "în stoc" stamp. Its deep variant (#37432b) is the hover and the dark note band.
- **Moss Deep** (#37432b): hover states and the closing "etichete" band ground.

### Secondary
- **Tag Ochre** (#7a5a2e): tag annotations, occasion metadata, small data accents and hover ink on ghost buttons. Never used as a large fill.
- **Kraft** (#d9cba8): the card of a physical tag — hero tag, price tag and custom-label chip.

### Tertiary
- **Chalk Rose** (#8f7263): a quiet accent for occasional metadata and the quiet note; sparing, never a background.

### Neutral
- **Paper** (#efe9db): the page ground.
- **Paper Shade** (#e7dfcd): alternating section bands.
- **Card Paper** (#f6f1e5): cards, panels, inputs and photo mats.
- **Ink** (#2b2b26): primary text, headings, tag text.
- **Ink Soft** (#545246): secondary body, labels, nav resting state.
- **Hairline Rule** (#cfc5ad): 1px rules, dashed card dividers, table borders.
- **Rule Strong** (#b7ac93): tag borders, control borders on hover, scrollbar.
- **Danger** (#8a3b2e): destructive actions and payment warnings, outlined rather than filled.

### Named Rules
**The Paper, Not Chrome Rule.** Colour lives on paper, not in gradients. No gradient fills, no glass, no glow, no coloured text. A panel is a paper tint or a moss band, never a wash.

**The One-Action Rule.** Moss is the only solid action fill. If two things on a screen are solid moss, they are the same kind of action. Every other action is a 1px-bordered ghost.

**The Tag Rule.** A kraft tag is a product detail, not decoration. It carries a real name, price or personalized label, and it is how the customer's words travel from the screen to the bouquet.

## Typography

**Display Font:** Source Serif 4 (with Georgia, serif)
**Body Font:** Source Serif 4 (with Georgia, serif)
**Label/Mono Font:** Courier Prime (with monospace)

**Character:** A working florist's serif — slightly dry, optical, comfortable at reading size — paired with a typewriter mono for anything that belongs on a tag. The pairing says "shop counter" without costume: the serif does the writing, the mono does the labelling.

### Hierarchy
- **Display** (400, `clamp(2.4rem, 5.2vw, 4.6rem)`, 0.96): the bouquet name on the hero, set in italic serif. One per page.
- **Headline** (600, `clamp(1.7rem, 3.2vw, 2.6rem)`, 1.04): section titles ("Alege după ocazie", "Buchete de sezon").
- **Title** (600, `1.18rem`, 1.2): panel titles and table emphasis.
- **Card title** (400 italic, `1.42rem`, 1.05): bouquet names on cards.
- **Body** (400, `18px`, 1.62, max ~46ch in columns): editorial copy and descriptions.
- **Label** (400/700, `0.72rem`, tracking `0.1–0.16em`, uppercase): tags, prices, dates, stock stamps, table headers, metadata.
- **UI small** (`0.875rem`) and **UI base** (`1rem`): dense admin tables, helper text and form hints, always at or above the 11px legibility floor.

### Named Rules
**The Annotation Rule.** Courier Prime is the label layer, never a costume for body or headlines. It appears only for etichete, prices, dates, stock, order numbers and measured captions. If a line is prose a visitor reads as a sentence, it stays in Source Serif 4.

**The Tag Voice Rule.** A personalized label is set in the serif, not the mono: it is the customer's words. The mono only frames it (the "Etichetă" kicker, the price, the save action).

## Layout

A single centred sheet at `max-width: 1180px`, with `clamp(20px, 4vw, 46px)` side padding. The hero is a two-track paper layout — the mounted photograph (≈1.02fr) and the record/description column (≈0.86fr) — collapsing to one column at 900px. The photograph sits on a card-paper mat, with a kraft tag tied over its lower corner. Sections stack on a steady vertical rhythm driven by `clamp` spacing steps (section padding `clamp(44px, 6vw, 84px)`); more space above a heading than below it. The occasion index is a real table that drops its description column under 720px; bouquet cards run 3 → 2 → 1 columns. Content is dense but never crowded: hairline rules and dashed dividers carry structure so cards can stay square and quiet.

## Elevation & Depth

Flat paper at rest. Depth is the physics of paper and tag: the hero photograph sits on a mat with a soft, low shadow (`0 18px 40px -30px rgba(50,45,30,.6)`); bouquet cards lift faintly off the ground (`0 20px 40px -34px rgba(50,45,30,.55)`); the kraft tag carries a small contact shadow. There are no hard offset shadows, no glows, no blur-as-decoration. On hover a mounted image scales gently inside its frame; the sheet itself does not jump.

### Shadow Vocabulary
- **Paper mat** (`0 18px 40px -30px rgba(50,45,30,.6)`): the hero photo mount and major lifted sheets.
- **Bouquet card** (`0 20px 40px -34px rgba(50,45,30,.55)`): product cards standing slightly off the paper.
- **Tag** (`0 8px 18px -12px rgba(50,45,30,.65)`): the kraft tag's small contact shadow.

### Named Rules
**The Tied, Not Floating Rule.** A surface may lift only as much as a sheet or a tag does. Shadows are broad, low-contrast and directional (down); a panel that needs a stronger shadow is mis-shaped and should be a band or a rule instead.

## Shapes

Square and thin. Sheets are rectangles with 0px radius; chips and stamps are near-square (2px). Structure comes from 1px rules and dashed dividers inside cards. The one repeated "organic" gesture is the slight rotation of a kraft tag (-3deg to -1deg); everything else is ruled and rectangular, like a counter covered in paper.

## Components

Warm, tactile and restrained: controls look like stamped labels and paper tags, not pills or floating buttons.

### Buttons
- **Shape:** near-square (2px radius); no pill.
- **Primary (solid):** moss `#4a5a3a` fill, paper `#f2ecdd` text, Courier/small-caps label, padding `0.8rem 1.15rem`; hover deepens to `#37432b`; active nudges down 1px. Used once per sheet as the order action ("Adaugă în coș").
- **Ghost / card action:** card-paper ground, moss text, 1px moss border, padding `0.5rem 0.7rem`; hover fills moss with paper text. Used for "Adaugă" on bouquet cards.
- **Destructive:** card-paper ground, danger text, 1px danger border; hover tints the paper. Never a solid red block.
- **Focus:** 2px moss outline at 3px offset on every control.

### Kraft Tag (signature component)
A small kraft rectangle with a punched hole and a thin twine, rotated slightly. It carries:
- **Hero tag:** the bouquet name, price, and "legat manual" / occasion note, mounted over the photo's lower corner.
- **Price tag:** the price on each bouquet card photo.
- **Custom label:** the customer's short text, shown as a tag chip in the cart, checkout summary, order and admin order.

The tag is the system's identity in one object: the bouquet is photographed, priced and named, and the customer's words are physically tied to it.

### Chips
- **Stock stamp:** Courier uppercase in moss, 1px moss border, 2px radius, no fill beyond card paper ("ÎN STOC" / "EPUIZAT").
- **Tags:** hairline-bordered, ink-soft, small caps; never filled with colour except kraft for a real label.

### Cards / Containers
- **Corner Style:** square (0px).
- **Background:** card paper `#f6f1e5` on paper or paper shade.
- **Shadow Strategy:** bouquet-card shadow only (see Elevation).
- **Border:** 1px hairline `#cfc5ad`; internal data separated by a top hairline and dashed dividers.
- **Internal Padding:** `15–16px` body, `0.55–0.6rem` card header.

### Navigation
The shop header is a 62px sticky bar on paper with a 1px hairline bottom: the wordmark in serif weight 600 with a "florărie · atelier" mono descriptor, then Courier uppercase links (ink-soft) that gain a moss underline on hover. Mobile collapses the links into a paper menu drawer with the wordmark, cart count and a drawn hamburger.

### Forms
Inputs are card-paper fields with a hairline border and square corners; focus is a 2px moss outline. Labels sit above the input in Courier small caps. The custom label field is a real form field, not a decorative tag: a short text input and a "Salvează" ghost action, with the current text shown on a kraft chip once saved.

## Do's and Don'ts

### Do:
- **Do** keep the ground on paper or paper shade; use card paper to mount content on it.
- **Do** set bouquet names and editorial copy in Source Serif 4 and reserve Courier Prime for etichete, prices, dates, stock stamps and metadata.
- **Do** use one solid moss action per sheet; make every other action a 1px-bordered ghost.
- **Do** use kraft tags for real names, prices and personalized labels; one tag per bouquet.
- **Do** lift sheets only with the broad, low, downward shadow in the vocabulary; keep corners square (0px).
- **Do** keep the custom label at 60 characters, single line, printed on kraft and tied to the bouquet.

### Don't:
- **Don't** use herbarium, archive, Latin-binomial or accession-number language; the subject is a bouquet, not a specimen.
- **Don't** round cards into pills or use large radii; the counter is square.
- **Don't** apply gradients, glass, glow, coloured text or hard offset shadows; depth is paper and tag, not chrome.
- **Don't** use Courier for prose or headlines; keep italic serif for bouquet names and true editorial accents.
- **Don't** introduce a second saturated fill colour; moss is the only solid action tone, with ochre and kraft kept to ink and labels.
- **Don't** let a tag, twine or price chip decorate a standard hero-and-card-grid layout; the tag is a real product detail.

## Accessibility & Inclusion

No product-specific requirement beyond sensible web defaults (WCAG AA contrast, keyboard focus, responsive layout). Romanian copy only. Functional text, including tags and table labels, stays at or above 11px. Reduced-motion preferences disable entrance and hover motion.
