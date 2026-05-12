---
name: Citual Sentinel
colors:
  surface: '#f9f9ff'
  surface-dim: '#d3daef'
  surface-bright: '#f9f9ff'
  surface-container-lowest: '#ffffff'
  surface-container-low: '#f1f3ff'
  surface-container: '#e9edff'
  surface-container-high: '#e1e8fd'
  surface-container-highest: '#dce2f7'
  on-surface: '#141b2b'
  on-surface-variant: '#43474b'
  inverse-surface: '#293040'
  inverse-on-surface: '#edf0ff'
  outline: '#74777c'
  outline-variant: '#c4c7cc'
  surface-tint: '#51606e'
  primary: '#010f1b'
  on-primary: '#ffffff'
  primary-container: '#162531'
  on-primary-container: '#7d8c9b'
  inverse-primary: '#b9c8d8'
  secondary: '#3d674e'
  on-secondary: '#ffffff'
  secondary-container: '#bcebcb'
  on-secondary-container: '#416b52'
  tertiary: '#230400'
  on-tertiary: '#ffffff'
  tertiary-container: '#480f00'
  on-tertiary-container: '#f05827'
  error: '#ba1a1a'
  on-error: '#ffffff'
  error-container: '#ffdad6'
  on-error-container: '#93000a'
  primary-fixed: '#d4e4f5'
  primary-fixed-dim: '#b9c8d8'
  on-primary-fixed: '#0e1d29'
  on-primary-fixed-variant: '#3a4856'
  secondary-fixed: '#bfedcd'
  secondary-fixed-dim: '#a3d1b2'
  on-secondary-fixed: '#002111'
  on-secondary-fixed-variant: '#254f37'
  tertiary-fixed: '#ffdbd1'
  tertiary-fixed-dim: '#ffb59f'
  on-tertiary-fixed: '#3a0a00'
  on-tertiary-fixed-variant: '#862300'
  background: '#f9f9ff'
  on-background: '#141b2b'
  surface-variant: '#dce2f7'
typography:
  h1:
    fontFamily: manrope
    fontSize: 40px
    fontWeight: '700'
    lineHeight: '1.2'
    letterSpacing: -0.02em
  h2:
    fontFamily: manrope
    fontSize: 32px
    fontWeight: '600'
    lineHeight: '1.3'
    letterSpacing: -0.01em
  h3:
    fontFamily: manrope
    fontSize: 24px
    fontWeight: '600'
    lineHeight: '1.4'
    letterSpacing: '0'
  body-lg:
    fontFamily: inter
    fontSize: 18px
    fontWeight: '400'
    lineHeight: '1.6'
    letterSpacing: '0'
  body-md:
    fontFamily: inter
    fontSize: 16px
    fontWeight: '400'
    lineHeight: '1.5'
    letterSpacing: '0'
  body-sm:
    fontFamily: inter
    fontSize: 14px
    fontWeight: '400'
    lineHeight: '1.5'
    letterSpacing: '0'
  label-caps:
    fontFamily: inter
    fontSize: 12px
    fontWeight: '600'
    lineHeight: '1'
    letterSpacing: 0.05em
  mono-data:
    fontFamily: monospace
    fontSize: 14px
    fontWeight: '500'
    lineHeight: '1.4'
    letterSpacing: '0'
rounded:
  sm: 0.25rem
  DEFAULT: 0.5rem
  md: 0.75rem
  lg: 1rem
  xl: 1.5rem
  full: 9999px
spacing:
  unit: 8px
  xs: 4px
  sm: 8px
  md: 16px
  lg: 24px
  xl: 48px
  container-margin: 32px
  gutter: 24px
---

## Brand & Style

The design system is anchored in the concept of "Humanized Security." It bridges the gap between complex cyber-intelligence and enterprise usability. The visual style is **Corporate / Modern** with a lean towards **Glassmorphism** for data overlays, ensuring the platform feels technical yet approachable.

The aesthetic prioritizes clarity and calm. It avoids the "hacker-red" clichés of cybersecurity, instead using deep navies and muted greens to suggest a state of persistent, quiet protection. High-value interactions and AI-driven insights are highlighted with a vibrant orange, symbolizing energy and connectivity within the network.

- **Visual Motifs:** Use circular arcs to represent perimeter defense, and dot-grid patterns to represent network nodes.
- **Tone:** Authoritative but never alarming; sophisticated but never opaque.

## Colors

The palette is designed for prolonged professional use, reducing eye strain while maintaining clear semantic signaling.

- **Primary (Dark Navy):** Used for navigation sidebars, headers, and deep structural elements. It provides the "anchor" for the interface.
- **Secondary (Muted Green):** Used for "Safe" states, growth metrics, and secondary actions. It evokes trust and stability.
- **Tertiary/Accent (Orange):** Reserved strictly for AI-driven nodes, critical alerts, and primary Call-to-Actions (CTAs). Its high contrast against the navy and white ensures immediate visual hierarchy.
- **Neutrals:** The soft background (#F7FAF8) prevents the "starkness" of pure white, while dark text (#111827) ensures AA/AAA accessibility compliance.

## Typography

This design system utilizes **Manrope** for headings to provide a modern, geometric, and professional character. **Inter** is used for all functional UI and body text due to its exceptional readability in data-heavy environments.

- **Hierarchy:** Maintain generous vertical rhythm. Use `label-caps` for table headers and small eyebrow text.
- **Data Display:** For IP addresses, hash values, and code snippets, fallback to a clean Monospaced font to differentiate technical data from narrative content.

## Layout & Spacing

The layout follows a **Fixed Grid** system for the main content area (max-width 1440px) to ensure readability on ultra-wide enterprise monitors.

- **Rhythm:** An 8px linear scale drives all spacing decisions.
- **Grid:** A 12-column system is used for dashboards. Secondary sidebars (filters/details) should occupy 3 columns, while primary content occupies 9.
- **Margins:** Page layouts must maintain a minimum 32px outer margin to provide visual "breathing room" that reinforces the calm brand personality.

## Elevation & Depth

Depth is used to signify functional layers. This design system avoids heavy drop shadows in favor of **Ambient Shadows** and **Tonal Layering**.

- **Level 0 (Background):** #F7FAF8.
- **Level 1 (Cards/Base UI):** White (#FFFFFF) with a 1px border (#E5E7EB) and a very soft 4px blur shadow at 2% opacity.
- **Level 2 (Hover/Active):** White with an 8px blur shadow at 5% opacity and a slight lift (-2px Y-offset).
- **Level 3 (Overlays/Modals):** Glassmorphism effect. Use a backdrop-filter (blur: 12px) with a semi-transparent white fill (80% opacity) to maintain context of the underlying data.

## Shapes

The shape language is **Rounded**, balancing technical precision with human friendliness.

- **Standard Elements:** Buttons, inputs, and small cards use a 0.5rem (8px) corner radius.
- **Large Containers:** Dashboard widgets and main content panels use 1rem (16px).
- **Interactive Nodes:** Elements representing AI entities or network points should be fully circular (pill-shaped) to distinguish them from structural UI.

## Components

- **Buttons:**
    - *Primary:* Orange (#F25A29) background with white text. Use a subtle inner-glow gradient to add dimension.
    - *Secondary:* Dark Navy outline with Navy text.
    - *Ghost:* Muted Green text with no background for low-priority actions.
- **Input Fields:** Use the soft background (#F7FAF8) for the field fill with a 1px border. On focus, the border transitions to Muted Green with a soft outer glow.
- **Cards:** White base, 16px padding, and 1px light gray border. Use "Security Shield" icons as subtle watermarks in the corner of sensitive data cards.
- **Chips/Status:** Use the Muted Green for "Active/Secure" statuses, Orange for "In-Progress/AI-Analyzing", and a neutral gray for "Inactive".
- **Network Nodes:** Use a 2px stroke weight for connecting lines between nodes, using a dash-array animation to represent data flow.
- **Sidebars:** Primary navigation should use the Dark Navy (#162531) with high-contrast active states using the Orange accent for a vertical indicator bar.