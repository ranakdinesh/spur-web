/** @type {import('tailwindcss').Config} */
const { daisyThemes, fontFamily } = require("./themes/generated/tailwind-theme.cjs");

module.exports = {
  content: [
    "./internal/**/*.templ",
    "./modules/**/*.templ",
    "./components/**/*.templ",
  ],
  theme: {
    extend: {
      fontFamily,
      colors: {
        brand: {
          50:  '#f0f7ff',
          100: '#e0efff',
          500: '#3b82f6',
          600: '#2563eb',
          700: '#1d4ed8',
          900: '#1e3a5f',
        },
      },
    },
  },
  plugins: [
    require("daisyui"),
  ],
  daisyui: {
    themes: daisyThemes,
  },
}
