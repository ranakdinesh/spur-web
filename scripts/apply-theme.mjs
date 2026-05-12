import { access, copyFile, mkdir, readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const activeThemePath = path.join(repoRoot, "themes", "active.json");
const client = await resolveClientTheme({
  cliClient: process.argv[2],
  envClient: process.env.CLIENT_THEME,
  activeThemePath,
});
const themeDir = path.join(repoRoot, "themes", client);
const designPath = path.join(themeDir, "DESIGN.md");
const sharedLogoPath = path.join(themeDir, "logo.avif");
const lightLogoPath = path.join(themeDir, "logo-light.avif");
const darkLogoPath = path.join(themeDir, "logo-dark.avif");

const design = await readFile(designPath, "utf8");
const tokens = parseFrontMatter(design);
const colors = tokens.colors || {};
const typography = tokens.typography || {};
const rounded = tokens.rounded || {};

const slug = slugify(client);
const brandName = String(tokens.name || titleCase(slug));
const shortName = brandName.split(/\s+/)[0] || brandName;
const lightTheme = slug;
const darkTheme = `${slug}-dark`;

await mkdir(path.join(repoRoot, "themes", "generated"), { recursive: true });
await mkdir(path.join(repoRoot, "internal", "theme"), { recursive: true });
await mkdir(path.join(repoRoot, "static", "brand"), { recursive: true });

const logos = await resolveLogoPaths({
  sharedLogoPath,
  lightLogoPath,
  darkLogoPath,
});
await copyFile(logos.shared, path.join(repoRoot, "static", "brand", "logo.avif"));
await copyFile(logos.light, path.join(repoRoot, "static", "brand", "logo-light.avif"));
await copyFile(logos.dark, path.join(repoRoot, "static", "brand", "logo-dark.avif"));

await writeFile(
  path.join(repoRoot, "themes", "generated", "tailwind-theme.cjs"),
  renderTailwindTheme({ lightTheme, darkTheme, colors, typography, rounded }),
);

await writeFile(
  path.join(repoRoot, "internal", "theme", "generated.go"),
  renderGoTheme({ client, brandName, shortName, lightTheme, darkTheme }),
);

await writeFile(
  activeThemePath,
  renderActiveTheme({ client, brandName, lightTheme, darkTheme }),
);

console.log(`Applied theme package: ${client}`);

function parseFrontMatter(markdown) {
  const match = markdown.match(/^---\n([\s\S]*?)\n---/);
  if (!match) {
    throw new Error("DESIGN.md must start with YAML front matter");
  }
  return parseYamlSubset(match[1]);
}

function parseYamlSubset(source) {
  const root = {};
  const stack = [{ indent: -1, value: root }];

  for (const line of source.split("\n")) {
    if (!line.trim() || line.trimStart().startsWith("#")) {
      continue;
    }

    const match = line.match(/^(\s*)([^:]+):(?:\s*(.*))?$/);
    if (!match) {
      continue;
    }

    const indent = match[1].length;
    const key = match[2].trim();
    const rawValue = match[3] ?? "";

    while (stack.length > 1 && indent <= stack[stack.length - 1].indent) {
      stack.pop();
    }

    const parent = stack[stack.length - 1].value;
    if (rawValue === "") {
      parent[key] = {};
      stack.push({ indent, value: parent[key] });
    } else {
      parent[key] = parseScalar(rawValue);
    }
  }

  return root;
}

function parseScalar(value) {
  const trimmed = value.trim();
  if (
    (trimmed.startsWith("'") && trimmed.endsWith("'")) ||
    (trimmed.startsWith('"') && trimmed.endsWith('"'))
  ) {
    return trimmed.slice(1, -1);
  }
  return trimmed;
}

function renderTailwindTheme({ lightTheme, darkTheme, colors, typography, rounded }) {
  const light = {
    "color-scheme": "light",
    primary: colors["primary-container"] || colors.primary || "#162531",
    "primary-content": colors["on-primary"] || "#ffffff",
    secondary: colors.secondary || "#3d674e",
    "secondary-content": colors["on-secondary"] || "#ffffff",
    accent: colors["on-tertiary-container"] || colors["tertiary-container"] || "#f05827",
    "accent-content": colors["on-tertiary"] || "#ffffff",
    neutral: colors["inverse-surface"] || "#293040",
    "neutral-content": colors["inverse-on-surface"] || "#edf0ff",
    "base-100": colors["surface-container-lowest"] || "#ffffff",
    "base-200": colors.background || colors.surface || "#f9f9ff",
    "base-300": colors["surface-container"] || colors["surface-variant"] || "#e9edff",
    "base-content": colors["on-background"] || colors["on-surface"] || "#141b2b",
    info: colors["surface-tint"] || "#51606e",
    "info-content": colors["on-primary"] || "#ffffff",
    success: colors.secondary || "#3d674e",
    "success-content": colors["on-secondary"] || "#ffffff",
    warning: colors["on-tertiary-container"] || "#f05827",
    "warning-content": colors["on-tertiary"] || "#ffffff",
    error: colors.error || "#ba1a1a",
    "error-content": colors["on-error"] || "#ffffff",
    "--rounded-box": rounded.lg || "1rem",
    "--rounded-btn": rounded.DEFAULT || "0.5rem",
    "--rounded-badge": rounded.full || "9999px",
    "--animation-btn": "0.18s",
    "--btn-focus-scale": "0.98",
    "--border-btn": "1px",
    "--tab-radius": rounded.DEFAULT || "0.5rem",
  };

  const dark = {
    "color-scheme": "dark",
    primary: colors["primary-container"] || colors.primary || "#162531",
    "primary-content": colors["on-primary"] || "#ffffff",
    secondary: colors["secondary-fixed-dim"] || colors.secondary || "#a3d1b2",
    "secondary-content": colors["on-secondary-fixed"] || "#002111",
    accent: colors["tertiary-fixed-dim"] || colors["on-tertiary-container"] || "#ff8a63",
    "accent-content": colors["on-tertiary-fixed"] || "#230400",
    neutral: colors["inverse-surface"] || "#293040",
    "neutral-content": colors["inverse-on-surface"] || "#edf0ff",
    "base-100": colors["on-surface"] || "#141b2b",
    "base-200": colors.primary || "#010f1b",
    "base-300": colors["primary-container"] || "#162531",
    "base-content": colors["inverse-on-surface"] || "#edf0ff",
    info: colors["inverse-primary"] || "#b9c8d8",
    "info-content": colors["on-primary-fixed"] || "#0e1d29",
    success: colors["secondary-fixed-dim"] || "#a3d1b2",
    "success-content": colors["on-secondary-fixed"] || "#002111",
    warning: colors["tertiary-fixed-dim"] || "#ffb59f",
    "warning-content": colors["on-tertiary-fixed"] || "#3a0a00",
    error: colors["error-container"] || "#ffb4ab",
    "error-content": colors["on-error-container"] || "#690005",
    "--rounded-box": rounded.lg || "1rem",
    "--rounded-btn": rounded.DEFAULT || "0.5rem",
    "--rounded-badge": rounded.full || "9999px",
    "--animation-btn": "0.18s",
    "--btn-focus-scale": "0.98",
    "--border-btn": "1px",
    "--tab-radius": rounded.DEFAULT || "0.5rem",
  };

  const sans = fontStack(typography["body-md"]?.fontFamily, [
    "Inter",
    "ui-sans-serif",
    "system-ui",
    "sans-serif",
  ]);
  const display = fontStack(typography.h1?.fontFamily, [
    "Manrope",
    ...sans,
  ]);

  return `// Code generated by scripts/apply-theme.mjs; DO NOT EDIT.

const daisyThemes = [
  { ${JSON.stringify(lightTheme)}: ${JSON.stringify(light, null, 2)} },
  { ${JSON.stringify(darkTheme)}: ${JSON.stringify(dark, null, 2)} },
];

const fontFamily = {
  sans: ${JSON.stringify(sans)},
  display: ${JSON.stringify(display)},
};

module.exports = {
  daisyThemes,
  fontFamily,
};
`;
}

function renderGoTheme({ client, brandName, shortName, lightTheme, darkTheme }) {
  return `// Code generated by scripts/apply-theme.mjs; DO NOT EDIT.

package theme

const Client = ${JSON.stringify(client)}
const BrandName = ${JSON.stringify(brandName)}
const ShortName = ${JSON.stringify(shortName)}
const LightTheme = ${JSON.stringify(lightTheme)}
const DarkTheme = ${JSON.stringify(darkTheme)}
const LogoPath = "/static/brand/logo.avif"
const LightLogoPath = "/static/brand/logo-light.avif"
const DarkLogoPath = "/static/brand/logo-dark.avif"

func PageTitle(title string) string {
\treturn title + " — " + ShortName
}
`;
}

function renderActiveTheme({ client, brandName, lightTheme, darkTheme }) {
  return `${JSON.stringify(
    {
      client,
      brandName,
      lightTheme,
      darkTheme,
    },
    null,
    2,
  )}\n`;
}

async function resolveLogoPaths({ sharedLogoPath, lightLogoPath, darkLogoPath }) {
  const [hasShared, hasLight, hasDark] = await Promise.all([
    fileExists(sharedLogoPath),
    fileExists(lightLogoPath),
    fileExists(darkLogoPath),
  ]);

  if (!hasShared && (!hasLight || !hasDark)) {
    throw new Error(
      "Theme package must include logo.avif, or both logo-light.avif and logo-dark.avif",
    );
  }

  return {
    shared: hasShared ? sharedLogoPath : lightLogoPath,
    light: hasLight ? lightLogoPath : sharedLogoPath,
    dark: hasDark ? darkLogoPath : sharedLogoPath,
  };
}

async function fileExists(filePath) {
  try {
    await access(filePath);
    return true;
  } catch {
    return false;
  }
}

async function resolveClientTheme({ cliClient, envClient, activeThemePath }) {
  const explicitClient = normalizeClient(cliClient) || normalizeClient(envClient);
  if (explicitClient) {
    return explicitClient;
  }

  try {
    const activeTheme = JSON.parse(await readFile(activeThemePath, "utf8"));
    const activeClient = normalizeClient(activeTheme.client);
    if (activeClient) {
      return activeClient;
    }
  } catch (error) {
    if (error.code !== "ENOENT") {
      throw new Error(`Unable to read ${activeThemePath}: ${error.message}`);
    }
  }

  return "citual";
}

function normalizeClient(value) {
  return String(value || "").trim();
}

function fontStack(font, fallback) {
  const normalized = font ? titleCase(String(font)) : "";
  const stack = normalized ? [normalized, ...fallback] : fallback;
  return [...new Set(stack)];
}

function slugify(value) {
  return String(value)
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

function titleCase(value) {
  return String(value)
    .split(/[\s-]+/)
    .filter(Boolean)
    .map((part) => part.slice(0, 1).toUpperCase() + part.slice(1).toLowerCase())
    .join(" ");
}
