# PetalStudio — Plan de implementare

**Ce construim:** aplicație e-commerce pentru o florărie, în limba română (proiect universitar).
**Stack:** Go 1.27 + chi · templ + HTMX + Tailwind · GORM + PostgreSQL 16 (Docker) · sesiuni server-side · OAuth GitHub · Stripe Checkout (mod test) · WebSockets.

---

## Milestone 0 — Prerechizite

- [x] Go instalat (`go1.27.4`, `/usr/bin/go`).
- [x] Docker (pentru PostgreSQL).
- [ ] Cont **Stripe** (chei de test) + instalare **Stripe CLI**.
- [ ] **GitHub OAuth App** (client id/secret) pentru fluxul OAuth.

---

## 1. Structura proiectului

```
PetalStudio/
  cmd/server/main.go            # config -> db -> sesiuni -> router -> serve
  cmd/seed/main.go              # categorii/produse demo + utilizator admin
  internal/
    config/                     # încărcare env (.env)
    db/                         # connect, AutoMigrate, helpers seed
    models/                     # modele GORM
    auth/                       # sesiuni, bcrypt, roluri, OAuth GitHub
    middleware/                 # auth, admin-only, CSRF, logger, recover
    handlers/                   # home, catalog, produs, coș, checkout,
                                #   comenzi, auth, admin, webhook Stripe
    payments/                   # client Stripe, checkout session, verificare webhook
    ws/                         # Hub, Client, rutare pe topicuri
    views/                      # *.templ (layout + pagini)
    assets/                     # css (tailwind), htmx.min.js, imagini
  docker-compose.yml            # postgres:16 + volum
  .env.example · go.mod · Makefile · README.md
```

Ținte `Makefile`: `dev` (air + templ watch + tailwind watch), `db-up`, `seed`, `test`.

---

## 2. Model de date

- **User** — email (unic), password_hash, full_name, phone, role(`client`/`admin`), oauth_provider, oauth_id, timestamps.
- **Category** — name, slug, description.
- **Product** — name, slug, description, price_bani(int64), stock, category_id, image_url, is_active.
- **Cart / CartItem** — în DB, cheie pe sesiune (vizitator) și fuzionat cu user la login.
- **Order** — order_number, user_id, status, payment_status, stripe_session_id, câmpuri livrare, delivery_date, card_message, total_bani, timestamps.
- **OrderItem** — order_id, product_id, quantity, unit_price_bani, product_name_snapshot.
- **Notification** — user_id (null = admin), type, message, is_read, created_at.

Statusuri comandă: `in_asteptare -> confirmata -> in_pregatire -> expediata -> livrata` (+ `anulata`).
Statusuri plată: `neplatit` / `platit`.

---

## 3. Rute și pagini (text RO)

**Publice:** `/` · `/catalog` (filtre categorie/ocazie/preț) · `/produs/{slug}` · `/cos` · `/checkout` · `/comanda/{numar}/succes`

**Auth:** `/cont/register` · `/cont/login` · `/cont/logout` · `/auth/github` · `/auth/github/callback`

**Client:** `/cont` · `/cont/comenzi` · `/comanda/{numar}` (tracking live)

**Admin:** `/admin` (dashboard + notificări live) · `/admin/produse` (CRUD) · `/admin/categorii` · `/admin/comenzi` (actualizare status -> push live)

**Sistem:** `/ws` · `/webhooks/stripe` · `/static/*` · `/healthz`

---

## 4. Fluxuri cheie

- **Auth:** register -> bcrypt -> sesiune; login -> sesiune; OAuth GitHub -> find-or-create user -> sesiune. Contul admin este seed-uit, protejează `/admin`.
- **Coș -> Checkout -> Stripe:** serverul recalculează totalurile -> creează Order (`in_asteptare`, `neplatit`) -> creează sesiune Stripe Checkout -> redirect. Webhook `checkout.session.completed` (semnătură verificată) -> `platit` + `confirmata` + push WS. Local: `stripe listen --forward-to localhost:8080/webhooks/stripe`.
- **WebSockets:** pattern Hub, un singur `/ws` autentificat; topicuri `admin` (rol admin) și `order:{id}` (proprietar/admin). Comandă nouă -> push la admin + Notification; schimbare status -> canalul comenzii; webhook -> canalul comenzii. Heartbeat, verificare origin, shutdown graceful.

---

## 5. Securitate

CSRF pe formulare (htmx `hx-headers`), cookie-uri HttpOnly/Secure/SameSite, bcrypt, validare input, verificare semnătură webhook Stripe, autorizare acces la comandă, verificare origin + auth la WS, interogări GORM parametrizate, rate-limit login (opțional).

---

## 6. Faze de implementare

1. **Foundation** — modul, config, docker-compose Postgres, GORM connect + AutoMigrate, healthz, layout templ de bază + Tailwind + HTMX.
2. **Catalog** — modele + seed, listare, detaliu produs.
3. **Auth** — sesiuni, register/login/logout, roluri/middleware, OAuth GitHub.
4. **Coș & Checkout** — coș în DB, htmx cantitate/ștergere, formular checkout, Stripe Checkout + webhook.
5. **Comenzi & WS** — istoric client + tracking live, hub, notificări admin.
6. **Admin** — CRUD produse/categorii, gestionare comenzi cu tranziții live de status.
7. **Polish** — pass de design Impeccable (estetică florărie, responsive, a11y, pagini de eroare).
8. **Test & docs** — teste handler cu `httptest`, README cu pași de rulare, script de demo.

---

## 7. Ipoteze

Monedă unică **RON** (stocată în bani) · doar Stripe Checkout · checkout necesită login · conturi admin seed-uite · doar limba română · AutoMigrate GORM pentru dev (migrări notate pentru producție).
