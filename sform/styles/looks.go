package styles

// looks: the package's styles in the order of the list. A style changes only the --sf-* variables; controls have
// no style classes of their own (ADR 0052). TestContrast checks the contrast of the text, the shades and the
// accent.
var looks = []look{
	{name: "coffee", en: "Coffee", pl: "Kawowy", vars: `
  --sf-bg: #efe6da; --sf-surface: #fbf6ee; --sf-text: #3b2a1e; --sf-muted: #7a6351; --sf-line: #c9b39b;
  --sf-accent: #8a4b1f; --sf-accent-text: #ffffff; --sf-err: #b91c1c; --sf-ok: #15803d; --sf-warn: #cf7004; --sf-warn-text: #ad5700; --sf-info: #8a4b1f; color-scheme: light; --sf-radius: 0.75rem;
  --sf-font: Georgia, "Times New Roman", serif;
  /* Georgia ma cyfry różnej szerokości (także z tabular-nums), więc liczby i daty w tabelach biorą krój systemu. */
  --sf-figures: system-ui, -apple-system, "Segoe UI", sans-serif;`},
	{name: "rainy-day", en: "Rainy day", pl: "Deszczowy", families: []string{"Noto Sans"}, vars: `
  --sf-bg: #dfe5ea; --sf-surface: #eef2f5; --sf-text: #24313c; --sf-muted: #5c6b78; --sf-line: #a9b6c2;
  --sf-accent: #3d6480; --sf-accent-text: #ffffff; --sf-err: #b91c1c; --sf-ok: #14773a; --sf-warn: #cf7004; --sf-warn-text: #ad5700; --sf-info: #3d6480; color-scheme: light; --sf-radius: 0;
  /* Pisma z systemu: Optima na macOS, Candara na Windows; bez nich Noto Sans z pakietu. */
  --sf-font: Optima, Candara, "Gill Sans", "Noto Sans", sans-serif;
  /* Liczby i daty w tabelach: Optima ma cyfry równej szerokości, Candara nie na pewno, więc po niej Segoe UI. */
  --sf-figures: Optima, "Segoe UI", system-ui, sans-serif;`},
	// Storm: greys without blue, darker than Rainy day.
	{name: "storm", en: "Storm", pl: "Burza", families: []string{"Encode Sans"}, vars: `
  --sf-bg: #cfd2d5; --sf-surface: #e8eaec; --sf-text: #1f2327; --sf-muted: #4c5359; --sf-line: #72797f;
  --sf-accent: #434d57; --sf-accent-text: #ffffff; --sf-err: #a31515; --sf-ok: #14602c; --sf-warn: #c96a00; --sf-warn-text: #a35200; --sf-info: #2f5573;
  color-scheme: light; --sf-radius: 0.125rem; --sf-font: "Encode Sans", "Segoe UI", system-ui, sans-serif;`},
	// Graphite: dark, but warm and without navy, with an amber accent.
	{name: "graphite", en: "Graphite", pl: "Grafit", dark: true, families: []string{"IBM Plex Sans"}, vars: `
  --sf-bg: #26282b; --sf-surface: #33363a; --sf-text: #ececea; --sf-muted: #b3b5b6; --sf-line: #888c90;
  --sf-accent: #e3a63b; --sf-accent-text: #241a05; --sf-err: #ff9a91; --sf-ok: #7fd694; --sf-warn: #f3bd5a; --sf-warn-text: #f3bd5a; --sf-info: #8fc1e8;
  color-scheme: dark; --sf-radius: 0.25rem; --sf-font: "IBM Plex Sans", "Segoe UI", system-ui, sans-serif;`},
	// Laboratory: white and a muted green, high contrast for long work with forms.
	{name: "laboratory", en: "Laboratory", pl: "Laboratorium", families: []string{"Source Serif 4"}, vars: `
  --sf-bg: #eaf1ef; --sf-surface: #ffffff; --sf-text: #16302c; --sf-muted: #4d635f; --sf-line: #7f948f;
  --sf-accent: #0b6b62; --sf-accent-text: #ffffff; --sf-err: #b01818; --sf-ok: #1b6b2f; --sf-warn: #d97706; --sf-warn-text: #b85c00; --sf-info: #1c5f8a;
  color-scheme: light; --sf-radius: 0.375rem; --sf-font: "Source Serif 4", Georgia, serif;`},

	// Styles of 2026-12-25 (ADR 0066 point 6): names from English idioms, the meaning in the colour.
	// Red herring: the silvery scale of a herring and a red accent that draws the eye.
	{name: "red-herring", en: "Red herring", pl: "Fałszywy trop", families: []string{"Figtree"}, vars: `
  --sf-bg: #e6eaee; --sf-surface: #f7f9fa; --sf-text: #1c2730; --sf-muted: #4f5d69; --sf-line: #a3afb9;
  --sf-accent: #b3261e; --sf-accent-text: #ffffff; --sf-err: #9f1d16; --sf-ok: #17663a; --sf-warn: #c96a00; --sf-warn-text: #9a4f00; --sf-info: #2c5a7a;
  color-scheme: light; --sf-radius: 0.5rem; --sf-font: Figtree, "Segoe UI", system-ui, sans-serif;`},
	// White elephant: ivory, plenty of space and soft corners.
	{name: "white-elephant", en: "White elephant", pl: "Biały słoń", families: []string{"Nunito Sans"}, vars: `
  --sf-bg: #f2eee5; --sf-surface: #fffdf8; --sf-text: #2b2924; --sf-muted: #625d53; --sf-line: #cfc6b4;
  --sf-accent: #6a5c47; --sf-accent-text: #ffffff; --sf-err: #a8241c; --sf-ok: #2c6a33; --sf-warn: #c47a12; --sf-warn-text: #8f5600; --sf-info: #4d6680;
  color-scheme: light; --sf-radius: 1rem; --sf-font: "Nunito Sans", "Segoe UI", system-ui, sans-serif;`},
	// Silver lining: graphite clouds and a bright, silver edge.
	{name: "silver-lining", en: "Silver lining", pl: "Srebrna podszewka", dark: true, families: []string{"Inter"}, vars: `
  --sf-bg: #1c2025; --sf-surface: #262b32; --sf-text: #e7eaee; --sf-muted: #a6aeb8; --sf-line: #5b636e;
  --sf-accent: #cfd6de; --sf-accent-text: #1c2025; --sf-err: #ff8f86; --sf-ok: #80d895; --sf-warn: #f5c160; --sf-warn-text: #f5c160; --sf-info: #9cc6ea;
  color-scheme: dark; --sf-radius: 0.375rem; --sf-font: Inter, "Segoe UI", system-ui, sans-serif;`},
	// Blue-sky thinking: a bright sky, plenty of air, a rounded typeface.
	{name: "blue-sky", en: "Blue-sky thinking", pl: "Błękitne myślenie", families: []string{"Rubik"}, vars: `
  --sf-bg: #e6f1fb; --sf-surface: #ffffff; --sf-text: #0d2a40; --sf-muted: #46607a; --sf-line: #a9c8e2;
  --sf-accent: #0a64ab; --sf-accent-text: #ffffff; --sf-err: #b3261e; --sf-ok: #17663a; --sf-warn: #c96a00; --sf-warn-text: #9a4f00; --sf-info: #0a64ab;
  color-scheme: light; --sf-radius: 0.75rem; --sf-font: Rubik, "Segoe UI", system-ui, sans-serif;`},
	// Rose-coloured: powder pink and a gentle contrast that is still readable.
	{name: "rose-coloured", en: "Rose-coloured", pl: "Różowe okulary", families: []string{"Lato"}, vars: `
  --sf-bg: #f7eaee; --sf-surface: #fff8fa; --sf-text: #3a2329; --sf-muted: #74545d; --sf-line: #dcbac4;
  --sf-accent: #a8345a; --sf-accent-text: #ffffff; --sf-err: #a51d24; --sf-ok: #2a6a3c; --sf-warn: #c4700e; --sf-warn-text: #8f5000; --sf-info: #7b4570;
  color-scheme: light; --sf-radius: 0.75rem; --sf-font: Lato, "Segoe UI", system-ui, sans-serif;`},
	// Red tape: official paper, a red accent, square corners and the neutral typeface of government offices.
	{name: "red-tape", en: "Red tape", pl: "Czerwona taśma", families: []string{"Public Sans"}, vars: `
  --sf-bg: #efe8d6; --sf-surface: #fbf7ec; --sf-text: #2a2418; --sf-muted: #5f5642; --sf-line: #b8aa86;
  --sf-accent: #a11d18; --sf-accent-text: #ffffff; --sf-err: #8e1712; --sf-ok: #2b5f2a; --sf-warn: #b86a00; --sf-warn-text: #874c00; --sf-info: #34526f;
  color-scheme: light; --sf-radius: 0; --sf-font: "Public Sans", "Segoe UI", system-ui, sans-serif;`},
	// Smoke and mirrors: smoky violet and a glossy accent.
	{name: "smoke-and-mirrors", en: "Smoke and mirrors", pl: "Dym i lustra", dark: true, families: []string{"Source Sans 3"}, vars: `
  --sf-bg: #17151c; --sf-surface: #221f29; --sf-text: #ece8f3; --sf-muted: #aca5ba; --sf-line: #5a5168;
  --sf-accent: #b9a6ff; --sf-accent-text: #1a1426; --sf-err: #ff8f8f; --sf-ok: #80dca2; --sf-warn: #ffd27a; --sf-warn-text: #ffd27a; --sf-info: #93c9ff;
  color-scheme: dark; --sf-radius: 0.5rem; --sf-font: "Source Sans 3", "Segoe UI", system-ui, sans-serif;`},
}
