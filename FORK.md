# Mon fork de slk : à lire avant de reprendre

Ce fichier n'existe que sur la branche `local` de `yjean/slk`. Il n'est pas destiné à upstream : ne l'inclus jamais dans une PR.

## Dépôts et branches

| Branche | Rôle |
|---|---|
| `main` | Miroir de `upstream/main` (gammons/slk). Aucun commit perso. |
| `local` | **Branche installée sur la machine** : `upstream/main` + mes correctifs pas encore mergés, + ce fichier. |
| `fix/…`, `feat/…` | Une branche par PR, créée depuis `upstream/main`, poussée sur `origin`, puis PR vers upstream. |

Remotes : `origin` = `yjean/slk` (mon fork), `upstream` = `gammons/slk`.

## Mes contributions

| PR | Branche | État (au 04/12/2026) | Dans `local` |
|---|---|---|---|
| [#476](https://github.com/gammons/slk/pull/476) fix(ui): attach a pasted file path the terminal quoted or escaped | `fix/paste-quoted-file-paths` | Mergée le 24/11. | via upstream |
| [#507](https://github.com/gammons/slk/pull/507) feat(config): per-workspace default_channel (proposal) | `feat/workspace-default-channel` | Mergée le 24/11. | via upstream |
| [#584](https://github.com/gammons/slk/pull/584) feat(ui): B opens the selected message in the browser | `feat/open-message-in-browser` | Ouverte le 04/12. Propose aussi de passer la touche sur `O` (l'aperçu d'image reste sur `v`). | oui, + `O` en local |

#476 fait qu'un fichier collé ou glissé dans le composer est joint même quand le terminal a « protégé » son chemin : `\ ` (Ghostty, iTerm2), `'…'`, `"…"` ou `file://`. Le chemin tel quel est toujours essayé en premier.

#584 ajoute `B` : ouvre le message sélectionné dans le navigateur via son permalink (celui que copie `Y`). Utile pour les menus déroulants et autres éléments Block Kit que `b` (boutons seulement) ne gère pas.

#507 ajoute `default_channel` dans `[workspaces.<slug>]` : la channel ouverte la première fois qu'un workspace s'affiche dans la session (au lancement, ou au premier passage dessus), à la place de la dernière visitée. Née du #general d'ISPD, renommé `#rocketeers` : impossible à quitter et premier de la liste, il se rouvrait à chaque lancement.

## Réglages propres à `local`

Commits qui n'existent que sur `local`, jamais dans une PR :

- **`O` ouvre le message dans le navigateur** (en plus de `B`, la touche proposée upstream). L'aperçu d'image ne garde que `v`. Les tests upstream qui appuyaient sur `O` pour l'aperçu passent par `v` ; `open_in_browser_fork_test.go` vérifie `O`. Au rebase, un conflit dans `keys.go` ou ces tests vient de là.

## Installation locale

Go est fixé par `mise.local.toml`, exclu via `.git/info/exclude` (le dépôt n'en a pas) : Go 1.26 et golangci-lint 2.14.0, la version de la CI.

```sh
V=$(git describe --tags --always)-local
go build -trimpath -ldflags="-s -w -X main.version=$V -X main.commit=$(git rev-parse --short HEAD) -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o ~/.local/bin/slk ./cmd/slk
slk --version   # vX.Y.Z-N-gSHA-local
```

Le binaire n'est pas éditable comme sqlit : après tout changement de branche ou rebase, il faut recompiler.

## Garder `local` à jour

```sh
git fetch upstream
git switch local
git rebase upstream/main      # une fois une PR mergée upstream, son commit disparaît ici de lui-même
# puis recompiler (ci-dessus)
```

Pour ajouter un correctif : le faire sur sa propre branche depuis `upstream/main`, ouvrir la PR, puis `git merge <branche>` dans `local`.

**Attention au push** : ce dépôt a `push.default=upstream`, et une branche créée par `git switch -c <branche> upstream/main` suit `main`. Un simple `git push -u origin <branche>` part alors sur `origin/main`. Toujours pousser avec un refspec explicite :

```sh
git push -u origin <branche>:refs/heads/<branche>
```


## Avant d'ouvrir ou de mettre à jour une PR

Ce que demande `AGENTS.md`, et ce que lance la CI :

```sh
go build ./... && go vet ./... && go test ./... -race && gofmt -l . && golangci-lint run
```

Leurs conventions : tests en `package ui` construits avec `newTestApp(t, with…)`, et tout nouveau helper ajouté au tableau du code partagé de `AGENTS.md`.

## Connexion à Slack

slk lit la session de l'app Slack desktop (`slk --add-workspace`). Sur cette machine, Slack est une web app : il faut donc utiliser `slk --add-workspace --browser` (DevTools → Network → « Copy as cURL » d'une requête `/api/` sur app.slack.com).
