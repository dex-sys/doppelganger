# Retrospectiva — Sprint "Detección y vectores avanzados"

## Métricas del sprint
- **Compromiso:** 4 ítems / 24 puntos (HU-1: 8, HU-2: 8, HU-3: 5, prerrequisito #17: 3).
- **Completados:** 4/4 — velocidad 24 pts, 100% del compromiso.
- **PRs:** #19, #20, #21, #22, todos mergeados en `v1.0.0`, uno por ítem.
- **Calidad:** cobertura 70% → 77.8%; `build`/`vet`/`gofmt`/`go test -race` en verde en cada PR y en el merge final.
- **Milestone:** "Sprint: Detección y vectores avanzados", sus 4 issues cerradas.

## Qué fue bien
- Entrega incremental limpia: una rama/PR por issue, mergeando antes de empezar el siguiente. Evitó PRs apilados y conflictos en `analysis.go`, que tres ítems tocaban.
- Orden por dependencias acertado: sacar #17 (timing) como prerrequisito propio desbloqueó HU-3 sin sorpresas.
- Verificación en aislamiento (`git archive` + build/test) antes de cada PR: aseguró que el árbol commiteado fuera autónomo, no solo el working tree.
- Decisión de producto sobre HU-3 respetada: se entregó como señal auxiliar honesta (heurística débil), no como detector "de microsegundos" poco fiable.
- TDD ligero: cada feature llegó con tests (incluida captura de stdout para `Analyze`/`SmartDiff`), subiendo la cobertura.

## Qué no fue tan bien / impedimentos
- Mezcla de rama (sprint anterior): un commit cayó sobre la rama equivocada (#6/#7 sobre #4/#5). Se detectó y corrigió, pero fue retrabajo evitable.
- Timing de `gh pr merge`: varios merges fallaron al primer intento porque GitHub aún no había calculado la mergeabilidad; hubo que reintentar.
- Deuda heredada sin commitear: se arrastró WIP en el working tree (`logger.go`, varios tests) que nunca se integró, enturbiando el estado de git.
- Semántica de latencia no 100% homogénea: flood mide round-trip completo, h2 hasta la primera cabecera, lastbyte hasta el primer read. Documentada, pero no idéntica.

## Aprendizajes
- Cuando varias historias tocan el mismo fichero, serializar merges sale más barato que apilar PRs.
- Un prerrequisito técnico (como el fix de timing) merece su propio issue, no esconderse dentro de la HU que lo necesita.
- Esperar a `mergeable=CLEAN` antes de mergear ahorra reintentos.

## Acciones para el próximo sprint
1. Cerrar la deuda del working tree: revisar y commitear (o descartar) el WIP pendiente antes de abrir nuevo trabajo.
2. Helper de merge que haga poll de `mergeable` antes de `gh pr merge`.
3. Unificar del todo la medición de latencia entre modos si HU-3 pasa de auxiliar a señal principal.
4. Refinar Smart Diffing: normalización de nonce/CSRF antes de hashear para reducir falsos positivos.
5. Convención de ramas explícita (`feat/<n>-slug`) y checklist de "rama correcta" antes de commitear.
