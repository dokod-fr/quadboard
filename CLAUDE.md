# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Projet

QuadBoard est un portail d'applications sans configuration pour les Podman Quadlets : il scanne les fichiers `.container` / `.pod` et affiche une carte par service. Un seul binaire Go (frontend Svelte embarqué), sans base de données. Il ne gère pas le cycle de vie des conteneurs.

## Commandes

L'outillage (Go, Task, golangci-lint, gofumpt, Node) vient de `nix develop`. Task est le lanceur unique ; le `Makefile` ne fait que déléguer.

```bash
(cd web && npm ci)   # prérequis de task build : il n'installe pas les dépendances npm
task build           # frontend (Vite) puis binaire ./bin/quadboard, version injectée par ldflags
task run             # build + serve
task test            # go test ./...
task fmt             # gofmt + gofumpt
task lint            # golangci-lint
task docker-run      # image + environnement compose avec Keycloak (examples/docker-compose)

# Un seul test
go test ./internal/providers/quadlet -run '^TestBuild$' -v
```

Développement avec rechargement à chaud : `task dev` (backend sur :8080) et `task dev-frontend` (Vite, qui proxifie `/api` vers :8080) dans deux terminaux. Pour pointer vers des Quadlets d'exemple : `QUADBOARD_QUADLET_PATHS=internal/providers/quadlet/testdata/registry task dev`.

La CI exécute `gofmt -l`, `go vet`, `go test` et `go build` ; elle ne construit pas le frontend et ne lance pas golangci-lint.

## Architecture

Flux : `internal/cli/serve_cmd.go` (assemblage) → `app.ProviderRegistry` (agrège les `domain.Provider`) → `app.Catalog` (cache mémoire) → `internal/http` (API JSON) → SPA Svelte.

- **`internal/domain`** : `Resource` est le concept central, indépendant de son origine et de sa présentation (ADR 002). Un provider produit des `Resource` et jamais de HTML ; l'UI ignore comment elles ont été découvertes.
- **`internal/app.Catalog`** : `Refresh()` n'est appelé qu'une fois, au démarrage. Un Quadlet ajouté ensuite n'apparaît qu'après redémarrage.
- **`internal/providers/quadlet`** : pipeline `Load` (parcours des répertoires, ignore drop-ins, templates `@.` et liens cassés) → `Parse` (lecture via `unitfile`) → `Build` (création des `Resource`).
- **`internal/http`** : routeur chi. Public : `/health`, `/version`, `/assets/*`. Protégé si OIDC est actif : `/`, `/api/v1/catalog`, `/api/v1/me`. Les routes protégées sont déclarées deux fois dans `router.go` (avec et sans OIDC) : toute nouvelle route doit être ajoutée aux deux branches.
- **`internal/config`** : priorité variables d'environnement > YAML > défauts. Une option nouvelle touche `config.go`, `defaults.go`, `applyEnvVars` dans `loader.go` et `docs/configuration.md`. En cas d'erreur de fichier ou de YAML, `serve` avertit et continue, mais les variables d'environnement ne sont alors pas appliquées.

### Construction des ressources Quadlet

- Un pod donne une ressource ; un conteneur sans pod aussi. Un conteneur rattaché à un pod enrichit la ressource du pod.
- Les ressources sont indexées par `PodName=` / `ContainerName=`, pas par nom de fichier. La directive `Pod=` (moins `.pod`) doit donc égaler le `PodName=`, sinon le conteneur est ignoré. Sans `ContainerName=`, le nom est vide et les entrées s'écrasent.
- Métadonnées : labels `quadboard.*` en priorité, puis repli : la description d'`[Unit]` passe avant les labels OCI/Podman, et l'URL vient de la règle Traefik `Host(...)`. Voir `docs/labels.md`.
- Sans icône ni logo, `guessLogoFromImage` fait une requête HEAD vers `cdn.simpleicons.org` (résultat mis en cache) : `Build` et ses tests peuvent donc accéder au réseau.

### Authentification

`middleware.AuthMiddleware` accepte d'abord les en-têtes `Remote-User` / `Remote-Groups` (reverse proxy Authelia), sans vérifier leur provenance, puis une session OIDC (cookie signé HMAC, sans état serveur). Ce middleware n'est monté que si OIDC est configuré : contrairement à `docs/authentification.md`, les en-têtes seuls ne suffisent pas.

L'autorisation se fait dans `handlers/catalog.go` : `quadboard.group` doit figurer parmi les groupes de l'utilisateur. Une ressource non autorisée est renvoyée avec `Authorized: false` (grisée par l'UI), sauf si `hide_unauthorized_groups` est actif. Le conteneur QuadBoard lui-même est masqué, sauf option YAML `show_self` (le README indique `show_itself` à tort).

### Frontend

- Les sources actives sont dans `web/` (Svelte 5 avec runes, Vite, icônes Lucide).
- Vite écrit dans `internal/http/view`, embarqué par `go:embed`. `index.html` y est versionné mais généré : modifier `web/index.html`. Le JS et le CSS produits sont ignorés par Git, donc un `go build` sur un clone frais compile mais sert une page vide.
- Les noms des fichiers produits sont fixes (`app.min.js`, `style.min.css`) alors que `/assets/*` est servi avec un cache `immutable` d'un an.
- `internal/web/src` est l'ancien frontend pré-Svelte, qui n'est plus compilé.
- L'API sérialise `domain.Resource` sans tags JSON : le frontend lit des champs en PascalCase (`app.Name`, `app.Group`). Renommer un champ Go casse l'UI.

## Documentation

`ARCHITECTURE.md` est un brouillon antérieur au code (interface `Discover`, type `Application`) : se fier au code et aux ADR dans `docs/adr/`.

## Conventions

- Conventional Commits obligatoires : release-please en déduit la version et le `CHANGELOG.md` sur `main`. Ne pas modifier ce dernier à la main.
- Journalisation avec `log/slog`, CLI avec Cobra ; limiter les dépendances et documenter les décisions d'architecture.
