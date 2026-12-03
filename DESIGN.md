---
name: OficinaZPL (project page)
description: The GitHub Pages site as a shipping box ready to go out the door, every label on it printed by the app.
colors:
  kraft: "#e8d6bc"
  kraft-shadow: "#7a5530"
  ink: "#1b1d22"
  ink-soft: "#3a2c1e"
  label-white: "#ffffff"
  label-ink: "#2f2a25"
  caption-brown: "#4d4238"
  tape-red: "#e2432b"
  tape-red-deep: "#6f1a0d"
  handling-amber: "#f2b233"
typography:
  display:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "clamp(2.8rem, 6.4vw, 5.4rem)"
    fontWeight: 800
    lineHeight: 0.9
  headline:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "clamp(2.4rem, 5vw, 3.8rem)"
    fontWeight: 800
    lineHeight: 0.95
  marking:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "2.3rem"
    fontWeight: 800
    lineHeight: 1
  tape:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "2.6rem"
    fontWeight: 900
    lineHeight: 1
    letterSpacing: "0.08em"
  title:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "1.7rem"
    fontWeight: 900
    lineHeight: 1
    letterSpacing: "0.04em"
  button:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "1.65rem"
    fontWeight: 900
    lineHeight: 1
    letterSpacing: "0.02em"
  button-link:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "1.2rem"
    fontWeight: 800
    lineHeight: 1
    letterSpacing: "0.06em"
  nav:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "1.05rem"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "0.08em"
  lead:
    fontFamily: "Archivo, system-ui, sans-serif"
    fontSize: "1.15rem"
    fontWeight: 400
    lineHeight: 1.55
  body:
    fontFamily: "Archivo, system-ui, sans-serif"
    fontSize: "1.0625rem"
    fontWeight: 400
    lineHeight: 1.55
  caption:
    fontFamily: "Archivo, system-ui, sans-serif"
    fontSize: "0.9rem"
    fontWeight: 400
    lineHeight: 1.55
rounded:
  thermal: "2px"
  print: "3px"
  button: "4px"
  label: "6px"
  seal: "50%"
spacing:
  gutter: "1.5rem"
  gutter-mobile: "1.25rem"
  grid-gap: "1.6rem"
  intro-gap: "2.6rem"
  section: "5.5rem"
  section-mobile: "4.5rem"
  footer: "7rem"
components:
  button-download:
    backgroundColor: "{colors.label-white}"
    textColor: "{colors.ink}"
    typography: "{typography.button}"
    rounded: "{rounded.label}"
    padding: ".95rem 1.2rem 1rem"
  button-link:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.label-white}"
    typography: "{typography.button-link}"
    rounded: "{rounded.button}"
    padding: ".85rem 1.1rem"
  nav-language:
    textColor: "{colors.ink}"
    typography: "{typography.nav}"
    padding: ".4rem .6rem"
  tape:
    backgroundColor: "{colors.tape-red}"
    textColor: "{colors.label-white}"
    typography: "{typography.tape}"
    padding: ".75rem 0"
  thermal-label:
    backgroundColor: "{colors.label-white}"
    textColor: "{colors.label-ink}"
    rounded: "{rounded.thermal}"
  thermal-label-header:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.label-white}"
    typography: "{typography.title}"
    padding: ".7rem 1.1rem"
  shipping-label:
    backgroundColor: "{colors.label-white}"
    rounded: "{rounded.label}"
    padding: "14px 14px 10px"
    width: "min(370px, 33vw)"
  handling-panel-cell:
    textColor: "{colors.ink}"
    padding: "1.3rem 1.1rem 1.4rem"
  seal:
    textColor: "{colors.tape-red-deep}"
    rounded: "{rounded.seal}"
    size: "290px"
---

# Design System: OficinaZPL (project page)

> **Scope.** This system governs only the public project page in `docs/` (`docs/index.html`, `docs/en/index.html`, `docs/caixa.css`, `docs/img/`, `docs/fontes/`). The desktop app in `frontend/` has its own visual language; it is not described here, and nothing in this file applies to it. Do not carry kraft, tape or stencil into the app, and do not carry the app's styles into the page.

## Overview

**Creative North Star: "The Shipping Box"**

The page is a corrugated shipping box seen from above, ready to go out the door. The kraft board is the ground; black box markings carry the big statements; every piece of content sits on a white thermal label stuck to the box; a single red FRÁGIL packing tape crosses the lid and reappears as short strips that open each side of the box. The labels are real: the feature visuals are labels rendered by the app itself, shown at a proportional size (4px per mm), not illustrations of labels.

Density is that of a packed box: few, large statements, generous kraft between them, and objects that sit slightly askew because a person stuck them on by hand. Motion is almost absent; the one moment is the shipping label "coming out of the printer" once when it scrolls into view. The page has one material and one theme; the build defines no dark mode. The direction ("Caixa de expedição", seed 38da56f3a4846a92) was chosen by the user and explicitly refuses the split hero with a laptop mock and a row of feature cards.

**Key Characteristics:**
- Kraft corrugated ground with a fiber-noise layer and faint vertical flutes, drawn in CSS (inline SVG data URIs).
- Heavy condensed industrial type: Big Shoulders Display (solid, 900) for headings, box markings, tape, label headers and buttons, Archivo for reading text.
- White thermal labels with a soft lift shadow carry all content; their headers are solid black bands.
- One red tape band is the section divider; it is never a button or a text color.
- Small hand-applied rotations on every stuck-on object; hover straightens them.
- Real app output as proof: fictional shipping label, feature labels, an app screenshot taped to the box.

## Colors

A material palette: cardboard, printer ink, label stock, packing tape and one handling-mark amber. Nothing is decorative color for its own sake.

### Primary
- **Packing Tape Red** (tape-red): the FRÁGIL tape band and its section strips, the two strips taping the app screenshot at the corners (at 85% opacity), and text selection. Taken from the orange-red of the app icon.
- **Deep Tape Red** (tape-red-deep): only the rubber-stamp seal ("Grátis / e de código aberto") and its double ring.

### Secondary
- **Handling Amber** (handling-amber): only the "this side up" arrow mark above the printers panel.

### Neutral
- **Kraft** (kraft): the page ground everywhere. **Kraft Shadow** (kraft-shadow) draws the corrugation flutes at 11% opacity.
- **Box Ink** (ink): all box markings, headings, nav, the label-header bands, the printers panel rules, the dispenser bar above the shipping label, the "your system" border on the download label, link buttons, focus outlines.
- **Soft Ink** (ink-soft): reading text placed directly on kraft (lead lines, intros, panel descriptions, footer).
- **Label White** (label-white): every label surface, download labels, the screenshot sheet; text on tape and on black bands.
- **Label Ink** (label-ink): list text inside thermal labels.
- **Caption Brown** (caption-brown): captions and small print on white labels (figure captions, download-label sublines).

### Named Rules
**The One Tape Rule.** Red belongs to tape. It marks the tape band, the section strips and taped corners, and nothing else: never a button fill, a link color or a heading color.

**The Amber Is A Handling Mark Rule.** Amber appears only as the handling arrows. It is never a highlight, badge or hover color.

**The Ink On Kraft, Ink On White Rule.** Text is either ink on kraft or ink on white label stock; colored text is limited to the stamp seal and the alternate tape words.

## Typography

> **Ground tone.** The kraft is a pastel kraft (#e8d6bc), chosen by the user over the darker #c89b67; flutes and fibres are kept faint to match.

**Display Font:** Big Shoulders Display 900 (with Arial Narrow, sans-serif). The stencil cut was tried and dropped by the user for legibility; headings stay solid.
**Body Font:** Archivo (with system-ui, sans-serif)
**Label Font:** Big Shoulders Display, variable 100-900 (with Arial Narrow, sans-serif)

**Character:** Big Shoulders Display, solid and heavy, is the paint on the box and the print on tape and label headers; Archivo is the plain instructions a person reads. All three are self-hosted WOFF2 subsets (latin and latin-ext) in `docs/fontes/`, and the stencil latin file is preloaded.

### Hierarchy
- **Display** (Big Shoulders Display 900, clamp(2.8rem, 6.4vw, 5.4rem), line-height 0.9, tracking .01em, uppercase, max 13ch, balanced): the single page headline on the box lid.
- **Headline** (Big Shoulders Display 900, clamp(2.4rem, 5vw, 3.8rem), 0.95, tracking .01em, uppercase, max 18ch, balanced): one per box side (section).
- **Marking** (Big Shoulders Display 900, 2.3rem, uppercase): the printer-language names in the handling panel; the seal uses the same face at 3.1rem.
- **Tape** (Display 900, 2.6rem, 0.08em, uppercase): words on the tape; 1.5rem on section strips, 1.7rem on the lid tape under 900px. Alternate words are a pale pink (#ffe3dc).
- **Title** (Display 900, 1.7rem, 0.04em, uppercase): white text in the black header band of a thermal label (1.6rem on the "E ainda" list).
- **Button** (Display 900, 1.65rem, 0.02em, uppercase): the OS name on download labels; 1.4rem under 900px.
- **Nav** (Display 700, 1.05rem, 0.08em, uppercase): top navigation and the language switch.
- **Lead** (Archivo 400, 1.15rem, 1.55): the lid's supporting line (max 36rem) and section intros (max 40rem); 1rem on the lid under 900px.
- **Body** (Archivo 400, 1.0625rem, 1.55): all reading text.
- **Caption** (Archivo, 0.78-0.95rem): figure captions, download sublines, notes, footer.

### Named Rules
**The Solid Paint Rule.** Headings are never stencil-cut (the user found it hard to read); the heavy solid face is for markings painted on the box: the headline, section headlines, the printers panel names and the seal. Text printed on a label or tape uses Big Shoulders Display instead.

**The Archivo Reads Rule.** Anything longer than a few words is Archivo in sentence case. Condensed caps never carry a paragraph.

## Layout

A single column of "box sides" on a 1240px centered container with 1.5rem gutters (1.25rem under 900px). Sections open 5.5rem apart (4.5rem under 900px); the footer starts 7rem below the last side.

- **Lid (first viewport):** headline and lead in the left two thirds; the fictional 10x15 shipping label absolutely placed at the right (min(370px, 33vw), rotated 2.2deg), with a min-height so the tape always passes below it in either language. The tape crosses the full viewport width under the headline; download labels sit under the tape. Nothing else floats on the lid: the section below starts right after the downloads, with no second tape strip.
- **Section strips:** each side opens with a short tape strip (min(36rem, 70vw)) bleeding off the viewport edge, alternating left, right, left, right down the page.
- **Feature labels:** a 12-column grid (gap 2.4rem x 1.6rem) with deliberately uneven spans and vertical offsets so the labels read as stuck on by hand; the "E ainda" list label spans columns 2-11.
- **Printers:** a 5-column ruled panel; **Install:** 3 equal label columns (gap 1.6rem); **Origin:** 1.15fr / 0.85fr text and seal.
- **Under 900px:** everything stacks to one column; on the lid the order becomes headline, tape, downloads, then the shipping label (download before example); the amber arrows and the nav links except the language switch are hidden; the printers panel becomes 2 columns; the screenshot swaps to a phone-cropped image.
- Horizontal overflow is clipped on `html` and `body` because the tape intentionally bleeds past the viewport.

## Elevation & Depth

Depth is physical: paper labels lifted a few millimeters off cardboard. One soft two-layer shadow is shared by every stuck-on object; there are no hard offset shadows and no tonal surface layers.

### Shadow Vocabulary
- **Label lift** (`box-shadow: 0 2px 2px rgba(0,0,0,.14), 0 10px 22px rgba(0,0,0,.22)`, token `--sombra-etiqueta`): shipping label, download labels, feature label images, thermal labels, screenshot sheet, .
- **Label lifted on hover** (`box-shadow: 0 4px 4px rgba(0,0,0,.16), 0 16px 28px rgba(0,0,0,.26)`): download labels under the pointer.
- **Tape** (`box-shadow: 0 3px 6px rgba(0,0,0,.22)`) plus a subtle top-sheen gradient: the tape band.
- **Dispenser bar** (`box-shadow: 0 2px 3px rgba(0,0,0,.3)`): the black bar the shipping label hangs from.

### Named Rules
**The One Lift Rule.** Every object stuck on the box uses the same label-lift shadow. A stronger shadow exists only as the hover response of a download label.

## Shapes

Paper geometry. Corners are nearly square: thermal labels and the list label 2px, feature label images and inline code 3px, link buttons 4px, the shipping label and download labels 6px (die-cut label stock). The seal is a circle with a 7px double ring. Thermal labels carry a 2px ink frame; the printers panel is drawn with 3px ink rules; list items inside labels are separated by 1px dashed rules (#b9b0a4).

Nothing sits perfectly straight: stuck-on objects are rotated by small amounts (roughly -1deg to +2.2deg for labels, -2deg to +1.6deg for tape strips, -0.3 to -0.4deg for the sheet and list label), with larger tilts reserved for the two accents (FRÁGIL label -7deg, seal -9deg).

### Named Rules
**The Hand-Applied Rule.** Labels and tape carry a small, varied rotation, never the same angle twice in a row. Straightening to 0deg is the hover state, not the resting state.

## Components

### Buttons
- **Download label** (primary action): a small white thermal label, 6px corners, label-lift shadow, slight rotation (-1deg, +0.8deg, -0.4deg in sequence), min width 13rem. OS name in Button type, a one-line Archivo subline in caption brown. Hover straightens to 0deg, rises 3px and deepens the shadow over 0.3s (`cubic-bezier(.16,1,.3,1)`). The visitor's detected OS gets a 2px ink border, moves to the first position and gains "o seu sistema" / "your system" in its subline. Under 900px the labels flex to fill the row (min 9rem).
- **Link button** (secondary actions, origin section): solid ink block, white Display 800 caps, 4px corners; hover goes to pure black.
- **Text links:** inherit color, 2px underline offset 0.18em; focus is a 3px ink outline offset 3px.

### Navigation
Brand mark (40px app icon plus "OficinaZPL" in Display 800, 1.6rem) left; Nav-type uppercase links right, underline on hover. The language switch is boxed in a 2px ink frame and is the only nav item kept under 900px.

### Packing Tape (signature)
Full-bleed red band, rotated -1.2deg, words spaced 2.2rem apart, decorative (`aria-hidden`). It crosses the lid, closes the page in the footer (rotated 0.8deg), and appears as short edge-bleeding strips with section-specific words (handling marks, printer languages, OS names, license) that open each side.

### Thermal Label (signature)
White label stock, 2px ink frame, 2px corners, label-lift shadow, slight rotation. A solid ink header band holds the Title in white; the body holds an ordered or bulleted list in label ink. Used for the three install steps and the "E ainda" extras list.

### Shipping Label (signature)
The app-rendered fictional 10x15 label hanging from a black dispenser bar, white margin, 6px corners, rotated 2.2deg, with a caption. Once per visit, when 35% visible, it "prints": the image unclips top-to-bottom while sliding down 30px over 1.2s, the caption following 0.5s later. Without JavaScript, with reduced motion, or without IntersectionObserver it simply shows.

### Feature Labels
Real labels rendered by the app at 4px per mm, white with 3px corners and label-lift shadow, each with its own small rotation; the heading lives on the label image and is repeated as visually hidden text, with an Archivo description beneath.

### Taped Sheet
The app screenshot on a white sheet (10px margin, max 1060px), rotated -0.4deg, held by two red tape strips across its top corners.

### Handling Panel
The printer-language table drawn like the handling-marks box printed on cartons: 3px ink frame and dividers, solid Display marking, bold Archivo line, Archivo description. Amber "this side up" arrows sit above it on desktop.

### Seal
A circular rubber stamp in deep tape red with a double ring, rotated -9deg: "Grátis" in Display 900 over a Display caps line.

## Do's and Don'ts

### Do:
- **Do** put every piece of content either on kraft as ink, or on a white label stuck to the box.
- **Do** use real output from the app (labels, screenshots with fictional data) as the visuals.
- **Do** open each new section with a tape strip, alternating the side it bleeds from.
- **Do** give stuck-on objects the shared label-lift shadow and a small, varied rotation.
- **Do** keep the first-viewport order on phones as headline, tape, downloads, then the example label.
- **Do** gate any new motion behind `prefers-reduced-motion: no-preference` and let it run once, as the shipping label does.

### Don't:
- **Don't** use a split hero with a laptop mock or a row of feature cards (the direction refuses it).
- **Don't** use red for anything but tape, or amber for anything but handling arrows.
- **Don't** set paragraphs in condensed caps, and don't bring back a stencil face for headings.
- **Don't** add hard offset shadows; depth is the soft label lift only.
- **Don't** apply this system to the desktop app in `frontend/`.
