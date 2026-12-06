# PetalStudio

Florărie online, în limba română — aplicație universitară construită cu **Go 1.27 + chi**, **templ + HTMX**, **Tailwind-like CSS** propriu, **GORM + PostgreSQL 16**, sesiuni server-side, **GitHub OAuth**, **Stripe Checkout** (mod test) și **WebSockets**.

Design-ul urmează sistemul „Paper & Twine” din `DESIGN.md`: hârtie caldă, etichete kraft, serif editorial și mono pentru date.

## Ce include backend-ul

- Catalog cu filtre (ocazie, căutare, interval de preț, sortare), pagină de produs.
- Coș persistent în DB, pentru vizitatori (cheie de sesiune) și clienți; fuzionare automată la login.
- O etichetă kraft personalizată pentru fiecare buchet (text scurt, max. 60 caractere), editată în coș și salvată în comandă.
- Autentificare cu bcrypt + sesiuni server-side (scs), roluri `client` / `admin`, login cu GitHub OAuth.
- Checkout cu recalcularea prețurilor pe server, rezervare atomică de stoc, comandă + snapshot de produse.
- Stripe Checkout și webhook cu verificare de semnătură (`checkout.session.completed`).
- Istoric comenzi pentru client și tracking live al statusului prin WebSockets.
- Admin: dashboard cu statistici și notificări live, CRUD produse/categorii, gestionare comenzi cu tranziții de status validate.
- Securitate: CSRF pe formulare și cereri HTMX, cookie HttpOnly/SameSite/Secure, autorizare pe comenzi, verificare Origin la WS, interogări parametrizate.

## Cerințe

- Go 1.27+
- Docker + Docker Compose
- `templ` CLI: `go install github.com/a-h/templ/cmd/templ@latest`
  (fișierele `*_templ.go` sunt deja generate, deci `go run ./cmd/server` merge și fără el)
- (opțional) [Stripe CLI](https://docs.stripe.com/stripe-cli) pentru webhook-uri locale
- (opțional) cont GitHub + OAuth App

## Pornire rapidă

```bash
cp .env.example .env
make db-up          # PostgreSQL 16 pe localhost:5433
make seed           # admin + categorii + produse demo
make run            # server pe http://localhost:8080
```

Cont admin implicit (din `.env`): `admin@petalstudio.ro` / `admin12345`.

Health check: `curl http://localhost:8080/healthz`.

### Comenzi utile

```bash
make generate   # regenerează fișierele templ (*_templ.go)
make test       # teste unitare
make db-down    # oprește baza de date
```

Testele de integrare rulează doar dacă le indici o bază disposable:

```bash
PETALSTUDIO_TEST_DATABASE_URL="postgres://petal:petal@localhost:5433/petalstudio?sslmode=disable" \
  go test ./internal/handlers -run TestIntegrationRoutes -v
```

## Stripe (mod test)

1. Pune `STRIPE_SECRET_KEY` (cheia `sk_test_...`) în `.env`.
2. Pornește forward-ul de webhook-uri:

   ```bash
   stripe listen --forward-to localhost:8080/webhooks/stripe
   ```

3. Copiază secretul `whsec_...` afișat în `STRIPE_WEBHOOK_SECRET` și repornește serverul.

Fără chei Stripe, checkout-ul înregistrează comanda și redirecționează la pagina de succes, dar o lasă `neplatit` — util pentru demo local.

## GitHub OAuth

1. Creează un OAuth App cu callback `http://localhost:8080/auth/github/callback`.
2. Completează `GITHUB_CLIENT_ID` și `GITHUB_CLIENT_SECRET` în `.env` și repornește serverul.

Butonul „Continuă cu GitHub” apare automat când credentialele sunt prezente.

## Deployment pe Coolify

Fișiere pregătite: `Dockerfile`, `docker-compose.prod.yml`, `env.prod.example` și `.dockerignore`.

Imaginea finală este Alpine, rulează ca utilizator non-root și include două binare: `server` și `seed`. La pornire, `docker/entrypoint.sh` rulează seed-ul idempotent (admin + catalog demo), apoi serverul. PostgreSQL 16 rulează în același stack, fără port public, cu volumul persistent `petalstudio_pgdata`.

### Test local al stack-ului de producție

```bash
cp env.prod.example env.prod
# editează env.prod: BASE_URL, DATABASE_URL, parole, SESSION_SECRET
# pentru http local: BASE_URL=http://localhost:8080 și COOKIE_SECURE=false
docker compose --env-file env.prod -f docker-compose.prod.yml -f docker-compose.local.yml up -d --build
```

`docker-compose.local.yml` publică portul doar pentru testul local (`http://localhost:8080` sau `APP_PORT`). Pe Coolify folosești **doar** `docker-compose.prod.yml`; acolo nu se publică niciun port de host, iar proxy-ul Coolify ajunge la container pe `8080` prin rețeaua compose. Oprire locală: `make prod-down`.

### Coolify

1. Fă push la repository și creează în Coolify un resource **Docker Compose** din repo.
2. Alege `docker-compose.prod.yml` ca fișier compose.
3. Setează variabilele de mediu în Coolify:
   - `BASE_URL=https://domeniul-tau` și `COOKIE_SECURE=true`
   - `SESSION_SECRET` (ex. `openssl rand -hex 32`)
   - `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`
   - `DATABASE_URL=postgres://USER:PAROLA@db:5432/petalstudio?sslmode=disable` (aceeași parolă, URL-encoded dacă are caractere speciale)
   - `SEED_ADMIN_EMAIL`, `SEED_ADMIN_PASSWORD`, `SEED_ADMIN_NAME`
   - opțional: `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`
4. Setează domeniul pe serviciul `app`, portul **8080**, cu HTTPS. Nu adăuga mapare publică de port; Coolify proxează către container prin rețeaua compose.
5. Primul deploy creează adminul și catalogul demo. După primul boot poți seta `SEED_ON_START=false` ca să nu mai ruleze seed-ul.
6. Actualizează callback-urile externe:
   - GitHub OAuth: `https://domeniul-tau/auth/github/callback`
   - Stripe webhook: `https://domeniul-tau/webhooks/stripe`

Backup rapid al bazei:

```bash
docker compose --env-file env.prod -f docker-compose.prod.yml exec db \
  pg_dump -U petal petalstudio > backup.sql
```

Note: sesiunile folosesc `memstore`, deci rulează o singură replică a aplicației. Pentru scalare orizontală e nevoie de un store partajat (Redis/Postgres) și de migrări versionate în locul `AutoMigrate`.

## Rute

| Metodă | Rută | Acces |
| --- | --- | --- |
| GET | `/` | public |
| GET | `/catalog` | public (filtre `cat`, `q`, `min`, `max`, `sort`) |
| GET | `/produs/{slug}` | public |
| GET/POST | `/cos`, `/cos/adauga`, `/cos/cantitate`, `/cos/sterge`, `/cos/eticheta` | public |
| GET/POST | `/cont/login`, `/cont/register` | public |
| GET/POST | `/cont/logout`, `/auth/github`, `/auth/github/callback` | public |
| GET/POST | `/checkout` | client autentificat |
| GET | `/comanda/{numar}`, `/comanda/{numar}/succes` | proprietar/admin |
| GET | `/cont`, `/cont/comenzi` | client autentificat |
| GET | `/ws` | autentificat (topicuri `user:{id}`, `order:{id}`, `admin`) |
| GET | `/admin`, `/admin/produse`, `/admin/categorii`, `/admin/comenzi` | admin |
| POST | `/admin/comenzi/{numar}/status` | admin |
| POST | `/webhooks/stripe` | Stripe (semnătură verificată) |
| GET | `/healthz` | public |

## Structură

```
cmd/server      boot: config → DB → sesiuni → router → serve
cmd/seed        admin + categorie/produse demo (idempotent)
internal/
  config        încărcare .env/env
  db            conexiune GORM + AutoMigrate
  models        User, Category, Product, Cart, Order, Notification
  auth          bcrypt, sesiuni scs, OAuth GitHub
  middleware    user loader, auth/admin, CSRF
  handlers      rute publice, coș, checkout, comenzi, auth, admin, webhook, WS
  payments      client Stripe + verificare webhook
  ws            Hub + Client (topicuri, heartbeat, shutdown)
  views         template-uri templ (layout + pagini)
  assets        CSS, htmx, JS (embed în binar)
docker-compose.yml       # PostgreSQL 16 pentru dezvoltare
docker-compose.prod.yml  # stack de producție (app + Postgres) pentru Coolify
Dockerfile               # imagine multi-stage, non-root, cu server + seed
env.prod.example         # variabile de deploy (copiază în env.prod)
```

## Note de producție

- `AutoMigrate` este folosit pentru dezvoltare și pentru stack-ul de uni; în producție reală se recomandă migrări versionate.
- Sesiunile folosesc `memstore` (server-side, dar per-proces). Pentru mai multe instanțe, schimbă store-ul cu unul partajat (Redis/Postgres).
- Setează `APP_ENV=production`, `COOKIE_SECURE=true` și un `SESSION_SECRET` puternic.
- Webhook-ul Stripe și OAuth-ul necesită `BASE_URL` corect pentru URL-urile absolute.
- Pentru deploy folosește `docker-compose.prod.yml` și `env.prod.example` (vezi secțiunea Coolify).
