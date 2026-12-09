# Ramas y pull requests

- `main`: lo publicado. No se trabaja directamente en ella.
- `feat/…`, `fix/…`, `docs/…`: una rama por cambio.
- Commits en inglés, con [Conventional Commits](https://www.conventionalcommits.org):
  `feat: …`, `fix: …`, `docs: …`.

## Un cambio

```sh
git switch main && git pull
git switch -c feat/mi-cambio
# … trabajo, make test, commit …
git push -u origin HEAD        # GitHub responde con el enlace para abrir el PR
```

Si la rama tiene un solo commit, GitHub rellena con él el título y la descripción.

## Cambios que dependen unos de otros

Cada rama sale de la anterior y su PR apunta a ella, para que solo muestre lo suyo:

```
main ← mvp ← feat/uno ← feat/dos
```

Se fusionan **en orden**, con «Create a merge commit». Al borrar la rama ya
fusionada, GitHub cambia solo el destino del siguiente PR. Con «squash» los commits
cambian de identidad y la rama siguiente entra en conflicto.

Para corregir una rama de en medio: `git switch feat/dos`, `git rebase feat/uno`.
