# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Projet

QuadBoard est un portail d'applications sans configuration pour les Podman Quadlets : il scanne les fichiers `.container` / `.pod` et affiche une carte par service. Un seul binaire Go (frontend Svelte embarqué), sans base de données. Il ne gère pas le cycle de vie des conteneurs.

## Commandes

L'outillage (Go, Task, golangci-lint, gofumpt, Node) vient de `nix develop`. Task est le lanceur unique ; le `Makefile` ne fait que déléguer.

```bash
task build           # npm ci (si le lockfile a changé), frontend (Vite) puis binaire ./bin/quadboard, version injectée par ldflags
                     # (VERSION, COMMIT, DATE de l'environnement priment sur Git : c'est ainsi que l'image Docker les reçoit)
task run             # build + serve
task test            # go test ./...  (les tests du catalogue sont à lancer aussi avec -race)
task fmt             # gofmt + gofumpt
task lint            # golangci-lint
task docker-run      # image + environnement compose avec Keycloak (examples/docker-compose) ; docker, sinon podman (CONTAINER_ENGINE pour forcer)

# Un seul test
go test ./internal/providers/quadlet -run '^TestBuild$' -v
```

Développement avec rechargement à chaud : `task dev` (backend sur :8080) et `task dev-frontend` (Vite, qui proxifie `/api` vers :8080) dans deux terminaux. Pour pointer vers des Quadlets d'exemple : `QUADBOARD_QUADLET_PATHS=internal/providers/quadlet/testdata/registry task dev`.

La CI (`.github/workflows/ci.yml`) a trois jobs : `test` (`gofmt -l`, `go vet`, `go test -race`), `lint` (golangci-lint v2.12.2, configuration par défaut, la même version que `nix develop`) et `build` (`npm ci`, `npm audit` bloquant sur les dépendances d'exécution et seulement signalé pour celles de développement, build Vite puis binaire, et vérification que `/` sert bien l'interface). gofumpt n'y est pas vérifié.

## Architecture

Flux : `internal/cli/serve_cmd.go` (assemblage) → `app.ProviderRegistry` (agrège les `domain.Provider`) → `app.Catalog` (cache mémoire) → `internal/http` (API JSON) → SPA Svelte.

- **`internal/domain`** : `Resource` est le concept central, indépendant de son origine et de sa présentation (ADR 002). Un provider produit des `Resource` et jamais de HTML ; l'UI ignore comment elles ont été découvertes.
- **`internal/app.Catalog`** : `Refresh()` est sérialisé, garde le catalogue précédent en cas d'erreur et renvoie un `Diff` (ajouts, modifications, suppressions par `ID`). `Status()` donne la version (incrémentée seulement si le catalogue change) et la date du dernier scan. `Watch` relance un scan toutes les `providers.refresh_interval` secondes (30 par défaut, 0 pour désactiver). `serve` s'arrête proprement sur SIGINT/SIGTERM.
- **`internal/app.Monitor`** : toutes les `health.interval` secondes (30 par défaut, 0 pour désactiver), interroge `Resource.Endpoint` (nom du conteneur ou du **pod** sur le réseau Podman, port du label Traefik) et transmet le résultat à `Catalog.SetHealth`, à part des ressources : la santé n'incrémente pas la version. Un nom introuvable signifie « arrêté » seulement si un autre nom du même réseau est résolu, sinon l'état reste inconnu.
- **`app.ProviderRegistry`** : un provider en échec est journalisé et ignoré ; une erreur n'est renvoyée que si tous échouent.
- **`internal/providers/quadlet`** : pipeline `Load` (parcours des répertoires, ignore drop-ins, templates `@.` et liens cassés) → `Parse` (lecture via `unitfile`) → `Build` (création des `Resource`). Un fichier illisible est journalisé et écarté sans bloquer les autres.
- **`internal/http`** : routeur chi. Public : `/health`, `/version`, `/assets/*`. Protégé si OIDC est actif : `/`, `/api/v1/catalog`, `POST /api/v1/catalog/refresh` (un appel toutes les 10 s, 429 sinon), `/api/v1/me`. Les routes protégées sont déclarées une seule fois, dans un groupe où `AuthMiddleware` n'est monté que si OIDC est configuré : sans OIDC, tout doit rester public (`TestRouterRefreshRoute` le vérifie).
- **`internal/config`** : priorité variables d'environnement > YAML > défauts. Une option nouvelle touche `config.go`, `defaults.go`, `applyEnvVars` dans `loader.go` et `docs/configuration.md`. `Load` applique toujours l'environnement puis appelle `validate()` : fichier illisible, YAML invalide, variable d'environnement mal typée ou OIDC incomplet empêchent `serve` de démarrer (choix délibéré : démarrer sur les défauts rendrait le portail public). OIDC est actif dès qu'il existe un bloc `oidc` (`AuthConfig.OIDCEnabled()`, seule définition à utiliser).

### Construction des ressources Quadlet

- Un pod donne une ressource ; un conteneur sans pod aussi. Un conteneur rattaché à un pod enrichit la ressource du pod.
- Les ressources sont identifiées par le nom de fichier sans extension (`Filename`, qui devient `Resource.ID`), comme le fait Quadlet : `Pod=` désigne le fichier `.pod`. `PodName=` / `ContainerName=` ne servent qu'à l'affichage (`Name`), avec repli sur le nom de fichier. Un pod introuvable ou un nom de fichier en double est journalisé.
- `Resource.Kind` (ADR 003) : `app` (a une URL), `service` (sans URL, avec `WantedBy=`/`RequiredBy=`), `task` (`Type=oneshot`, ou sans URL ni `[Install]`). Un `oneshot` n'est jamais une application et n'enrichit pas son pod, mais figure dans ses `Containers`. `quadboard.hide=true` retire un conteneur ou un pod entier qui serait affiché.
- Métadonnées : labels `quadboard.*` en priorité, puis repli : la description d'`[Unit]` passe avant les labels OCI/Podman, et l'URL vient de la règle Traefik `Host(...)`. Voir `docs/labels.md`.
- Sans icône ni logo, le logo est deviné à partir de l'image par un `LogoResolver` injecté (`SimpleIconsResolver` : requêtes HEAD vers `cdn.simpleicons.org`, 8 en parallèle, après le scan ; seules les réponses 200/4xx sont mises en cache). `Build(model, nil)` désactive la devinette : les tests passent `nil` ou un faux résolveur et n'accèdent pas au réseau. Option `providers.quadlet.guess_logos`.

### Authentification

`middleware.AuthMiddleware` accepte d'abord les en-têtes `Remote-User` / `Remote-Groups` (reverse proxy Authelia), seulement si la connexion vient d'une adresse de `auth.trusted_proxies` (vide par défaut ; `X-Forwarded-For` est ignoré), puis une session OIDC. La session est un cookie signé HMAC, sans état serveur, avec une expiration signée de 24 h ; `auth.secret_key` doit faire au moins 32 caractères, sinon `serve` refuse de démarrer. Sans session, `/api/*` reçoit 401 (l'UI renvoie alors vers `/login`) et les pages sont redirigées vers `/login`. Ce middleware n'est monté que si OIDC est configuré : contrairement à `docs/authentification.md`, les en-têtes seuls ne suffisent pas.

L'autorisation se fait dans `handlers/catalog.go` : `quadboard.group` doit figurer parmi les groupes de l'utilisateur. Une ressource non autorisée est renvoyée avec `Authorized: false` et réduite à `ID`, `Name` et `Group` (grisée par l'UI), sauf si `hide_unauthorized_groups` la masque. Les services, les tâches et les détails (`Source`, `Containers`) ne sont envoyés qu'aux membres de `ui.admin_group` (à tous sans OIDC, à personne si OIDC est actif sans groupe défini). La règle est dans `CatalogHandler.view`, réutilisée par la route de rafraîchissement pour ne compter que ce que l'utilisateur peut voir. Le conteneur QuadBoard lui-même est masqué, sauf option YAML `show_self` (le README indique `show_itself` à tort).

### Frontend

- Les sources actives sont dans `web/` (Svelte 5 avec runes, Vite, icônes Lucide). Les appels à l'API passent par `web/src/lib/api.ts`, qui gère le 401. L'interface interroge le catalogue toutes les 30 s quand l'onglet est visible. Les types de l'API sont dans `lib/types.ts` ; les favoris sont dans le `localStorage` du navigateur (`lib/favorites.svelte.ts`).
- Vite écrit dans `internal/http/view/dist` (vidé à chaque build), embarqué par `go:embed all:dist`. Seul `dist/.gitkeep` est versionné (recopié depuis `web/public/.gitkeep`) : un `go build` sur un clone frais compile, mais `/` répond 500 tant que le frontend n'est pas construit. Modifier `web/index.html`, jamais le fichier généré.
- Le JS et le CSS ont une empreinte dans leur nom et sont servis en cache `immutable` ; `index.html` et les images (noms fixes, `web/public/assets/img`) sont en `no-cache`.
- `quadboard.icon` accepte toute icône Lucide : `web/src/lib/icons.ts` charge à la demande la table `icon-registry.ts` (un fichier par icône, environ 56 Ko compressés pour la table), puis seulement les icônes utilisées.
- L'API sérialise `domain.Resource` sans tags JSON : le frontend lit des champs en PascalCase (`app.Name`, `app.Group`). Renommer un champ Go casse l'UI.

## Documentation

`ARCHITECTURE.md` est un brouillon antérieur au code (interface `Discover`, type `Application`) : se fier au code et aux ADR dans `docs/adr/`.

## Conventions

- Conventional Commits obligatoires : release-please en déduit la version et le `CHANGELOG.md` sur `main`. Ne pas modifier ce dernier à la main.
- Journalisation avec `log/slog`, CLI avec Cobra ; limiter les dépendances et documenter les décisions d'architecture.
