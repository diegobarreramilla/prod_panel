# Ramas y pull requests

- `main`: lo publicado. No se trabaja directamente en ella.
- **Rama de bloque** (`feat/…`, `fix/…`, `docs/…`): un conjunto de cambios que
  tiene sentido junto (una fase del plan, un grupo de mejoras). Es la única que
  se sube y tiene **un solo PR**.
- **Ramas de tema**: una por cambio, como siempre, pero **solo en local**. Se
  fusionan en la rama de bloque y nunca se suben.
- Commits en inglés, con [Conventional Commits](https://www.conventionalcommits.org):
  `feat: …`, `fix: …`, `docs: …`.

## Un bloque

```sh
git switch main && git pull
git switch -c feat/bloque              # la rama que tendrá el PR

git switch -c feat/un-cambio           # tema, solo local
# … trabajo, make test, commit …
git switch feat/bloque
git merge --no-ff feat/un-cambio       # commit de fusión: el tema queda agrupado
git branch -d feat/un-cambio
# … más temas igual …

make test
git push -u origin HEAD                # GitHub responde con el enlace del PR
```

Un cambio pequeño puede ir como commit directo en la rama de bloque, sin rama
de tema.

`git log --first-parent` en la rama de bloque (y en `main` una vez fusionada)
muestra un commit por tema; los detalles siguen dentro.

## Cuándo abrir el PR

Cuando el bloque está terminado y probado: `make test` pasa y, si toca el
teléfono o Windows, se ha probado en el aparato real. Mientras tanto, el bloque
sigue creciendo en local.

## Fusionar

El PR se fusiona con «Create a merge commit», nunca con «squash»: los commits
cambiarían de identidad y lo que se haya construido encima entraría en conflicto.

Si un bloque necesita otro que aún no está en `main`, se empieza desde él y se
fusionan en orden; mejor aún, se espera a que el primero entre.
