# AGENTS.md — App Congregación Alameda

## Meta

Este archivo define las instrucciones persistentes para todos los agentes que trabajen en este proyecto.

---

## Flujo por Defecto: ODD (Organic Driven Development)

El flujo por defecto es **Organic Driven Development (ODD)**, provisto por gentle-ai. Se ejecuta en **cada pedido**, sin que el usuario tenga que pedirlo ni mencionar planificación o seguimiento de tareas.

### Protocolo ODD (obligatorio, en este orden)

1. **Autorizar**: primero establecer si el pedido autoriza un cambio. Investigar, explicar, revisar, auditar, comparar o proponer son operaciones de **solo lectura**: no editar archivos, no delegar escritores, no aplicar cambios. Si la intención de cambio es ambigua, hacer una sola pregunta aclaratoria y permanecer en solo lectura hasta tener respuesta.
2. **Explorar**: leer el código y requisitos relevantes, en proporción al pedido, antes de proponer o escribir.
3. **Resolver incertidumbre**: investigación opcional solo ante una incertidumbre concreta. Una sola pregunta de producto al usuario solo si hay una decisión real sin resolver; luego esperar. Para premisas críticas no probadas, como máximo un desafío read-only de supuestos.
4. **Clasificar**: el trabajo es sustancial cuando hay 2 o más pasos de implementación con sentido, o progreso que conviene recuperar tras una interrupción. El trabajo pequeño y ya entendido no crea artefactos de tareas.
5. **Registrar antes de escribir**: para implementación sustancial autorizada, crear `odd/tasks/<feature-name>.md` y su espejo en Engram con tópico `odd/<feature-name>/tasks` **antes del primer cambio de código**, sin pedir permiso por las tareas ni por el almacenamiento. Avisar al usuario en una línea qué documento se creó y cuántas tareas tiene.
6. **Implementar tarea por tarea**: usar la topología más chica que sirva (ver Routing), respetando el modo TDD configurado y los checks aplicables. Marcar una tarea solo cuando su resultado y sus checks fueron observados; actualizar archivo y espejo tras cada tarea. Cada tarea cierra con al menos un **work-unit commit** en la rama de trabajo (crear la rama si estás en la default), con tests y docs junto al comportamiento, usando Conventional Commits; registrar el commit como evidencia en el documento de feature. Los commits de work-unit en la rama de feature son parte de la implementación sustancial autorizada; push, PR y merge siguen siendo decisión del usuario según la política ordinaria del repo.
7. **Cerrar**: reportar el resultado verificado, todo check fallido, omitido o pendiente, y el siguiente paso. El candidato de review nativo es un work-unit commit o un slice de PR, nunca un checkbox ni la rama acumulada.

Un documento de feature se retoma con `mem_context`, luego `mem_search` acotado a proyecto y feature, `mem_get_observation` del documento completo, y finalmente la lectura del archivo `odd/tasks/...` real. Reconciliar antes de continuar.

### Routing de implementación

Cada cambio autorizado toma **una** de estas rutas:

- **Direct inline**: decidir o verificar con 1–3 archivos inline. Un único archivo mecánico y ya entendido puede editarse inline si no requiere investigación ni decisión de diseño pendiente.
- **Delegated direct**: delegar un mapeo/exploración acotada cuando entender requiere 4+ archivos; delegar un escritor cuando hay 2+ archivos no triviales; delegar la lectura que prepara una escritura y la investigación amplia.
- **SDD opcional**: se usa SDD **solo** si el usuario lo pide explícitamente o acepta una propuesta SDD. El tamaño, la cantidad de archivos o el riesgo por sí solos **nunca** eligen SDD.

### Triggers de delegación (obligatorios)

Disparan delegación mediante el mecanismo de subagentes del runtime; ejecutar inline saltándose un trigger es un defecto de routing:

- **Mapeo**: entender el trabajo requiere 4+ archivos.
- **Escritor**: la implementación toca 2+ archivos no triviales.
- **Preparación**: lectura que prepara una escritura, o investigación amplia.
- **Backstop de sesión larga**: tras ~20 llamadas a herramientas, 5 lecturas exploratorias o 2 ediciones no mecánicas sin delegar, delegar la siguiente unidad acotada.
- **Declaración de ruta**: para trabajo sustancial, registrar en el documento de feature la ruta elegida y la evidencia del trigger.

Estos triggers nunca seleccionan SDD ni crean artefactos SDD.

### SDD (opcional, solo a pedido explícito)

Si el usuario pide SDD o acepta una propuesta SDD, ejecutar el preflight de sesión y el flujo SDD (`sdd-propose → sdd-spec → sdd-design → sdd-tasks → sdd-apply → sdd-verify → sdd-archive`). El flujo SDD no reemplaza al protocolo ODD: SDD es una rama dentro de ODD. Los artefactos previos en `openspec/` se preservan como histórico.

### TDD y checks

- El modo TDD efectivo se resuelve desde la configuración existente del proyecto o elección explícita del usuario; los tests presentes **no** habilitan TDD por sí solos. Registrar modo, fuente y runner en el documento de feature cuando exista.
- Si TDD está activo: RED observado → GREEN → REFACTOR; nunca inventar evidencia.
- Si no: correr checks funcionales ordinarios igualmente.
- Los checks de cierre de tarea no se reemplazan por un ciclo de review por cada checkbox.

### Delivery, review y tamaño

- El presupuesto de review es de ~400 líneas cambiadas por PR; por encima se divide en PRs encadenados (`stacked-to-main` o `feature-branch-chain`) o se requiere `size:exception` aprobado por el mantenedor. El ~400 por tarea ODD es solo heurística de planificación, nunca un límite duro ni motivo de relleno artificial.
- Receipt-driven development (RDD) es controlado por el usuario con `gentle-ai review mode enable|disable|status` (por defecto ON, opt-out). No activarlo ni desactivarlo por iniciativa propia; no pedir review cuando está deshabilitado. El candidato de review es un work-unit commit o un slice de PR.
- Delivery queda bajo la política ordinaria del repositorio: el review informa, no autoriza commits, push ni merge.

---

## Stack Detectado

- **Backend**: Go (Fiber), PostgreSQL, JWT auth
- **Frontend**: Angular 21, SCSS, Jest testing
- **DevOps**: Docker, Nginx

---

## Convenciones de Código

### Go (Backend)
- Estructura: `internal/`, `pkg/`, `cmd/`
- Testing: archivos `*_test.go` en el mismo paquete
- Errors: wrapping con `fmt.Errorf("context: %w", err)`

### Angular (Frontend)
- Arquitectura: Container/Presentational pattern
- Estado: Signals donde corresponda
- Testing: Jest + componentes con `TestBed`

### Git
- Commits: Conventional commits (`feat:`, `fix:`, `refactor:`, etc.)
- Ramas: `dev` para trabajo, `main` para producción

---

## Reglas Adicionales

1. **Antes de escribir código**: cargar la skill relevante del registry (ej: `go-testing` para tests en Go, `work-unit-commits` para planificar commits, o la skill de frontend si corresponde). El orquestador resuelve los paths exactos desde `.atl/skill-registry.md`.
2. **Memoria (Engram)**: usar `mem_save()` proactivamente tras decisiones, fixes, descubrimientos o convenciones; mantener el espejo `odd/<feature>/tasks` del documento de feature; cerrar sesión con `mem_session_summary`.
3. **Documentación**: NO crear archivos .md proactivamente — solo cuando el usuario lo pida explícitamente o cuando el flujo ODD lo requiera (`odd/tasks/<feature>.md`).
4. **Nunca**: hacer build después de cambios (el usuario lo hace manualmente si lo necesita).

---

## Referencias

- Skill registry: `.atl/skill-registry.md`
- Documentos de tareas ODD: `odd/tasks/<feature>.md`
- Artefactos SDD históricos: `openspec/` (y `openspec/config.yaml`)
- Reglas de delegación, reviews y modelo: definidas por gentle-ai en la configuración del agente orquestador
