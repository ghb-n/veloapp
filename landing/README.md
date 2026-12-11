# Velo landing page

Static, dependency-free marketing page for Velo. One HTML file with inline CSS
and a tiny bit of vanilla JS (mobile nav + scroll-spy). No build step, no
framework, no external requests — fonts, icons and images are all local.

## Files

| File | Purpose |
|------|---------|
| `index.html` | The whole page |
| `img/og.png` | Social preview card (1200×630) |
| `img/apple-touch-icon.png` | iOS home-screen icon (180×180) |
| `img/symbol.png` | Brand mark (favicon, nav, footer, about avatar) |
| `img/logo.png` | Wordmark + mark |
| `img/app-auth.png` | App screenshot — sign-in screen |
| `img/app-chat.png` | App screenshot — conversation |

## Preview locally

```bash
cd landing
python3 -m http.server 8080
# open http://localhost:8080
```

Or just open `index.html` directly in a browser — it works from `file://` too.

## Deploy

Any static host works (GitHub Pages, Netlify, Cloudflare Pages, S3, nginx):

```bash
# GitHub Pages, for example: publish the landing/ folder as the site root
git subtree push --prefix landing origin gh-pages
```

## Before you publish

- **Refresh the Open Graph image.** `og.png` is generated from
  `img/symbol.png` + copy. Replace the screenshots with fresh ones from the
  current build; the ones shipped now come from the themed Qt UI.
- **Absolute URLs for `og:image` / `twitter:image`.** Some crawlers need a full
  URL, so once the domain is known change the relative `img/og.png` references
  to `https://<your-domain>/img/og.png`.
- **Analytics/consent** are intentionally not included — add only what you will
  actually use.