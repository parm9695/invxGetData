# Design System Document: The Thai Stock Research

## 1. Overview & Creative North Star
### Creative North Star: "The Silent Architect"
This design system moves away from the chaotic, high-density interfaces typical of retail finance. Instead, it adopts the persona of an elite, private digital vault. The "Silent Architect" philosophy prioritizes **intentional void** (whitespace) and **chromatic depth** over structural lines. 

To achieve a bespoke, premium feel, the system rejects standard "box-in-box" layouts. We use **Asymmetric Weighting**—where large typography headers are offset against compact data visualizations—and **Tonal Recess**, where hierarchy is defined by the perceived physical depth of layers rather than borders. The goal is a futuristic interface that feels like a singular, carved piece of dark obsidian rather than a collection of digital widgets.

---

## 2. Colors & Atmospheric Depth

The palette is rooted in the deep shadows of `surface` (#0b1326), punctuated by the "digital glow" of neon accents.

### The "No-Line" Rule
**Explicit Instruction:** Do not use 1px solid borders to define sections. Conventional lines clutter the visual field. Instead, define boundaries through:
- **Tonal Shifts:** Place a `surface-container-low` (#131b2e) card against a `surface` (#0b1326) background.
- **Negative Space:** Use the Spacing Scale (specifically levels 8 and 10) to create "invisible" gutters that separate content.

### Surface Hierarchy & Nesting
Treat the UI as a series of nested physical layers. 
- **Base Level:** `surface` (The foundation).
- **Secondary Level:** `surface-container-low` (General layout sections).
- **Focus Level:** `surface-container-high` (Interactive modules).
- **Active Level:** `surface-container-highest` (Popovers and active modals).

### The "Glass & Gradient" Rule
To achieve the requested futuristic aesthetic, floating elements (like hover cards or navigation bars) must utilize **Glassmorphism**:
- **Background:** `surface_variant` (#2d3449) at 60% opacity.
- **Effect:** `backdrop-filter: blur(12px)`.
- **Signature Texture:** Primary CTAs should use a subtle linear gradient from `primary_fixed_dim` (#00dce5) to `tertiary_fixed_dim` (#4edea3) at a 135° angle. This creates a "bioluminescent" pulse that flat colors cannot replicate.

---

## 3. Typography: The Editorial Voice

We utilize a dual-sans-serif approach to balance futuristic geometry with high-readability financial data.

- **Display & Headlines (`Space Grotesk`):** This is our "Editorial" voice. The geometric apertures of Space Grotesk convey technical precision. Use `display-lg` for portfolio totals and `headline-md` for section titles. Ensure generous letter-spacing (-0.02em) for a tighter, high-end feel.
- **Body & Labels (`Manrope`):** This is our "Utility" voice. Manrope’s modern proportions ensure that dense investment data remains legible at small scales (`body-sm` and `label-md`).
- **Hierarchy Tip:** Use `primary` (#e9feff) for high-importance headlines and `secondary` (#b9c8de) for secondary descriptors. Never use pure white; the slight blue tint in our "white" tokens maintains the "slate" atmosphere.

---

## 4. Elevation & Depth

### The Layering Principle
Avoid traditional drop shadows for static elements. Depth is achieved via **Tonal Layering**. If a card needs to feel "raised," shift its token from `surface-container` to `surface-container-high`.

### Ambient Shadows
For floating elements (modals/tooltips), use an **Ambient Glow Shadow**:
- **Offset:** 0px 24px
- **Blur:** 48px
- **Color:** `surface_tint` (#00dce5) at 6% opacity.
This mimics the light of the screen reflecting off a surface rather than a dirty grey shadow.

### The "Ghost Border" Fallback
If contrast is required for accessibility (e.g., in high-glare environments), use a **Ghost Border**:
- **Token:** `outline_variant` (#3a494a) at 15% opacity. It must feel like a "hint" of an edge, not a containment line.

---

## 5. Components

### Buttons
- **Primary:** Gradient fill (`primary_fixed_dim` to `tertiary_fixed_dim`). Text: `on_primary_fixed` (#002021). Shape: `md` (0.375rem).
- **Secondary:** Glassmorphic background (`surface_variant` at 20% opacity). Ghost Border applied.
- **Tertiary:** Text only using `primary` token with a hover state that triggers a subtle `surface_bright` (#31394d) underline.

### Input Fields
- **Container-less Design:** Avoid the "box" look. Use a `surface-container-lowest` (#060e20) background with a bottom-only `outline_variant` (#3a494a). 
- **Focus State:** The bottom border transitions to `primary_container` (#00f5ff) with a soft 4px outer glow.

### Cards & Lists
- **Rule:** Absolute prohibition of divider lines. 
- **Implementation:** Use a `2` (0.7rem) spacing increment between list items. For investment lists, alternating rows can use a `surface-container-low` background to guide the eye without the "prison bars" effect of dividers.

### Data Visualization (The Pulse)
- **Trend Lines:** Use `tertiary_fixed` (#6ffbbe) for growth and `error` (#ffb4ab) for loss. Lines should have a 2px width and a subtle `drop-shadow` glow of their own color.

---

## 6. Do’s and Don’ts

### Do:
- **Embrace the Dark:** Use `surface_dim` (#0b1326) as the primary canvas. It makes the neon accents pop with futuristic energy.
- **Use Wide Gutters:** Let the data breathe. If a layout feels "crowded," double the spacing token rather than adding a border.
- **Layer Text:** Use `on_surface_variant` (#b9caca) for labels to create a sophisticated hierarchy against `on_surface` (#dae2fd) titles.

### Don’t:
- **Don't use 100% Opaque Borders:** This immediately breaks the "premium" feel and makes the UI look like a standard dashboard template.
- **Don't use Sharp Corners:** Always use at least `DEFAULT` (0.25rem) or `md` (0.375rem) roundedness to soften the "futuristic" edge into "sophisticated" territory.
- **Don't Over-accents:** Use `primary` and `tertiary` (cyan/emerald) sparingly. They are for "action" and "success" signals only. If the screen is 50% cyan, it is no longer a premium platform; it is a toy.