# ADR 0009 — Pixel-art scenes replace the shadow-puppet stage

## Context

Scenes were staged as a wayang-kulit shadow-puppet play drawn in SVG (jointed puppets, gunungan, oil lamp, audience, Gaussian blur for depth). The design said "not pixel art, nothing resembling 1in8b" to keep the game visually distinct. In practice the SVG puppets are costly to render on weak phones (blur filters, layered ornament) and slow to extend with new costumes and props.

## Decision

Replace the shadow-puppet stage with a pixel-art diorama (setting plus Figures) in a clean cutover: the SVG puppet atlas and renderer are deleted, with no switch between styles. The engine's scene descriptor (`Picture`) does not change; only the web renderer and its atlas do.

The game keeps its own visual identity (superseded in part by ADR 0010, which allows 1in8b's patterns and layout): palette, composition and sprites are designed for this game, never drawn from 1in8b screenshots. Two traits carry over from the stage: the light colour follows the Realm in the Afterlife (cold blue Underworld, red Hell, gold Heavenly Court), and depth is shown by shadow (far Figures are dark, colourless silhouettes, never blurred).

## Considered options

- Keep the stage and redraw it in pixels: most distinct, but keeps the heavy frame and the puppet-joint work.
- Optimise the SVG puppets (drop blur, simplify ornament): lighter, but leaves new art as costly as before.
