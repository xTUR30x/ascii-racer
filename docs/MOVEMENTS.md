# Movimientos

Documentación completa de los movimientos de combate por turno definidos en `data/moves.go` (versión 1.0). El significado de cada campo corresponde al motor en `game/` (`types.go`, `rules.go`, `duel.go`, `effects.go`, `conditions.go`, `resources.go`, `weather.go`, `menu.go`, `race.go`).

Total: **34 movimientos** — 10 de Entrada, 15 de Curva (Apex) y 9 de Salida (Exit).

## Convenciones

| Concepto | Convención |
|---|---|
| Costes (`Tires`, `Brakes`) | Valor literal de `Move.Cost`: `+N` = gasta `N` recursos; `-N` = recupera `N` recursos; `0` = no gasta ni recupera. El coste efectivo puede variar por clima (`EffectiveCost`, `data/weather.go`) y por `CostIf` (`CostFor`, `adjust`). |
| Distancia | Valor literal de `Move.Distance` en metros, **antes** de multiplicadores de coche, sección, desgaste, clima, `Modifiers`, `ChaseBonus` y buffs (`FinalMeters`). |
| `Gap` | `Gap > 0` = vas detrás del rival; `Gap < 0` = vas líder; `Gap = 0` = lado a lado. `CloseGap = 3 m` (condición «cerca»), `MaxGap = 10 m` (tope del `Gap`). |
| Fases | `Entry` (Entrada) → `Apex` (Curva) → `Exit` (Salida), repetidas por cada sección de curva. Los buffs y bloqueos se consumen al terminar su fase. |
| `Unblockable` / `BasicMove` | `Unblockable` se resuelve como `Sí` o `No`. Los 34 movimientos de `data/moves.go` tienen `BasicMove = false` (los únicos `BasicMove = true` son los movimientos de respaldo del motor, fuera de este catálogo). |
| Celdas vacías | `—` indica que el campo no está declarado en el movimiento (valor neutro: `0`, `nil` o lista vacía). |
| Notación | Los identificadores entre comillas invertidas (`IsBehind()`, `CutAgainst(...)`, `rivalAttacks`, etc.) se definen con su etiqueta y lógica exacta en el [Glosario](#glosario). |

## Cómo leer las columnas

| Columna | Campo de `game.Move` | Significado |
|---|---|---|
| `Nº` | — | Índice dentro de su fase. |
| `Movimiento` | `Name` + variable en `data/moves.go` | Nombre en juego y nombre de la variable Go que lo declara. |
| `Categoría` | `Category` | `Offensive` (Ofensivo), `Defensive` (Defensivo) o `Technical` (Técnico). Determina el triángulo de victoria y el multiplicador de `Car.Stats`. |
| `Tipo` | `Type` | `Dirty`, `Savage`, `Smooth`, `Sly` o `Brute`. Afecta a `TypeBonus` del coche, `TypeAffinity` de la sección, clima, `Immune` y `rivalDirty`/`rivalAttacks`. |
| `Distancia` | `Distance` | Metros base que avanza el movimiento si se cumple `OnlyWhen`. |
| `Tires` / `Brakes` | `Cost` | Gasto (`+`) o recuperación (`-`) de neumáticos y frenos al resolver el duelo; se limita a `[0, max]` del coche. |
| `CostIf` | `CostIf` | Reglas de cambio de coste condicionales (`Label`, `When`, `Delta`). Un recargo siempre se suma; un descuento solo reduce un gasto, nunca lo convierte en recuperación (`adjust`). Se aplica tras el clima. |
| `Requires` | `Requires` | Condiciones para **poder elegir la card**. Si alguna falla, el movimiento queda bloqueado (o se muestra `???` si el jugador está oculto). |
| `OnlyWhen` | `OnlyWhen` | Condiciones para **que tenga efecto**: si no se cumplen, el movimiento avanza `0 m`, no golpea (`Hit`) y no dispara `OnUse`, aunque sí puede pagar su coste. |
| `Modifiers` | `Modifiers` | Transformaciones de los metros (`Apply(c, meters)`), aplicadas tras stats/tipo/desgaste/afinidad de sección y antes de `ChaseBonus`, buffs y clima. |
| `ChaseBonus / ChaseWhen` | `ChaseBonus`, `ChaseWhen` | Metros extra que se suman al final si se cumplen todas las condiciones de `ChaseWhen`. |
| `Hit` | `Hit` | Metros que pierde el rival **este turno** si se cumple `OnlyWhen` y el rival no está protegido por `Immune`. Se resta antes de comparar categorías y nunca baja de `0 m`. |
| `Nullifies` | `Nullifies` | Si se cumplen estas condiciones sobre el movimiento del rival, **anulan por completo** su movimiento (`0 m`, sin `Hit` ni `OnUse`). |
| `Counters` | `Counters` | Recortes de metros al movimiento del rival cuando este gana el duelo y no atraviesa (`Pierces`) la categoría del defensor. |
| `Immune` | `Immune` | Tipos de movimiento (`MoveType`) cuyos efectos (`Hit` y bloqueos de `OnUse`) no afectan a quien usa este movimiento. |
| `Pierces` | `Pierces` | Categorías (`BattleCategory`) a las que este movimiento vence siempre, ignorando además sus `Counters` e `Immune`. |
| `OnUse` | `OnUse` | Efectos que se aplican al cerrar la fase si el movimiento no fue anulado y cumple `OnlyWhen` (buffs, bloqueos, carriles, ocultación). |
| `Unblockable` | `Unblockable` | Si `Sí`, se aplica sin comparar categorías: ambos movimientos se resuelven completos (`resolveDirect`). |
| `Descripción` | `Description` | Texto literal de la descripción del movimiento en `data/moves.go`. |

## Reglas de resolución

- **Triángulo de categorías** (`beats` / `wins`): `Offensive > Defensive`, `Technical > Offensive`, `Defensive > Technical`. Misma categoría = empate (nadie gana metros). `Pierces` añade victoria automática contra las categorías listadas.
- **Counters** (`counterCut`): se evalúan sobre el movimiento **ganador** usando el contexto del defensor; cada counter con recorte `> 0` resta metros al ganador (mínimo `0 m`). No se aplican si el ganador `Pierces` la categoría del defensor.
- **Anulación y golpes** (`ResolveDuel`): `Nullifies` pone a `0 m` el movimiento anulado; un movimiento anulado no aplica su `Hit`. Los `Hit` se aplican a continuación, antes de resolver el combate de categorías.
- **Sin combate** (`resolveDirect`): si algún movimiento es `BasicMove`, `Unblockable`, o hubo una anulación, ambos movimientos aplican sus metros completos (`Gap -= metrosPropios - metrosRival`).
- **Metros finales** (`FinalMeters`): `Distance × Stats.Category × Car.TypeBonus × Section.TypeAffinity × wearFactor × Section.Affinity`, luego `Modifiers`, luego `+ ChaseBonus`, luego `+ buffs.Meters`, y finalmente `× WeatherRule.MetersFor`. `wearFactor = 0.6 + 0.4 × (recursoActual / recursoMáximo)`, usando frenos en `Entry` y neumáticos en `Apex`/`Exit` (`MinWear = 0.6`).
- **Coste final** (`CostFor`): `EffectiveCost` multiplica **solo los gastos positivos** por los multiplicadores de clima (las recuperaciones negativas no cambian), a continuación se aplican las reglas de `CostIf` y se descuentan los recursos disponibles.
- **Efectos al usar** (`settle` / `useEffects`): se registran `Last[phase]`, se descartan los buffs de la fase, se reduce en 1 cada `Lock` de esa fase y cada turno de `Concealed`, y solo después se ejecutan los `OnUse` de movimientos no anulados que cumplan `OnlyWhen`.

---

## Entrada (`Entry`) — 10 movimientos

| Nº | Movimiento | Categoría | Tipo | Distancia | Tires | Brakes | CostIf | Requires | OnlyWhen | Modifiers | ChaseBonus / ChaseWhen | Hit | Nullifies | Counters | Immune | Pierces | OnUse | Unblockable | Descripción |
|---:|---|---|---|---:|---:|---:|---|---|---|---|---|---:|---|---|---|---|---|---|---|
| 1 | `Late Braking` (`LateBraking`) | Offensive | Brute | 4 m | 0 | +20 | — | — | — | — | — | — | — | — | — | — | — | No | Frenas lo más tarde posible para ganar metros. |
| 2 | `Secure Braking` (`SecureBraking`) | Defensive | Smooth | 1 m | 0 | -5 | — | — | — | — | — | — | — | — | — | — | — | No | Frenada segura que deja enfriar los frenos. |
| 3 | `Trail Braking` (`TrailBraking`) | Technical | Smooth | 2 m | 0 | +10 | — | — | — | — | — | — | — | — | — | — | — | No | Sueltas el freno progresivamente al girar. |
| 4 | `Dive Bomb` (`DiveBomb`) | Offensive | Brute | 6 m | 0 | +40 | — | `IsBehind()`; `IsClose()` | — | — | — | — | — | — | — | — | — | No | Te lanzas al interior en el último instante. Solo detrás y a 3 m o menos. |
| 5 | `Close Door` (`CloseDoor`) | Defensive | Sly | 1.5 m | 0 | +5 | — | `IsLeading()` | — | — | — | — | — | `CutAgainst("Close Door resta", DiveBomb, 1)` | — | — | — | No | Cierras la trazada. Si el rival cerca usa Dive Bomb, le quitas 1 m. |
| 6 | `Drift Entry` (`DriftEntry`) | Technical | Savage | 2 m | 0 | +15 | — | — | — | — | — | — | — | — | — | — | `NextMove("próximo Technical en Curva +1.5 m", Apex, OfCategory(Technical), 1.5, Resources{})` | No | Colocas el coche de lado. Tu próximo Technical en Curva avanza +1.5 m. |
| 7 | `Left-Foot Braking` (`LeftFootBraking`) | Technical | Savage | 1 m | 0 | +10 | — | `DriveIn(FWD, AWD)` | — | — | — | — | — | — | — | — | `NextMove("próximo movimiento en Curva: -10 neumáticos", Apex, nil, 0, Resources{Tires: -10})` | No | Frenas con el pie izquierdo. Solo FWD/AWD. Tu próximo movimiento en Curva gasta 10 neumáticos menos. |
| 8 | `Lift & Coast` (`LiftAndCoast`) | Defensive | Smooth | 0.5 m | 0 | -10 | — | — | — | — | — | — | — | — | — | — | — | No | Levantas pronto el pie y dejas que la inercia frene el coche. |
| 9 | `Engine Braking` (`EngineBraking`) | Technical | Sly | 0.1 m | -5 | -10 | — | — | — | — | — | — | — | — | — | — | `NextMove("próximo Offensive en Curva +0.5 m", Apex, OfCategory(Offensive), 0.5, Resources{})` | No | Punta-tacón: el motor ayuda a frenar. Tu próximo Offensive en Curva gana +0.5 m. |
| 10 | `Mirror Block` (`MirrorBlock`) | Defensive | Sly | 2 m | +10 | +10 | — | `IsLeading()` | — | — | — | — | — | `CancelChaseBonus("Mirror Block anula bono")` | — | — | `MoveToRivalLane()` | No | Te mueves al carril del rival. Anula el bono de persecución de sus ataques. Solo líder. |

## Curva (`Apex`) — 15 movimientos

Condiciones propias de la fase, declaradas en `data/moves.go`: `rivalDirty` (`RivalMoveIs("Rival Dirty", ...)`), `rivalAttacks` (`RivalMoveIs("Rival ofensivo", ...)`) y `rivalDefends` (`RivalMoveIs("Rival defensivo", ...)`); definidas en el [Glosario](#glosario).

| Nº | Movimiento | Categoría | Tipo | Distancia | Tires | Brakes | CostIf | Requires | OnlyWhen | Modifiers | ChaseBonus / ChaseWhen | Hit | Nullifies | Counters | Immune | Pierces | OnUse | Unblockable | Descripción |
|---:|---|---|---|---:|---:|---:|---|---|---|---|---|---:|---|---|---|---|---|---|---|
| 1 | `Brake Check` (`BrakeCheck`) | Offensive | Brute | 3 m | +10 | +25 | — | — | `IsLeading()` | — | — | 1 m | — | — | — | — | `Hinder("rival: +10 frenos en su próximo movimiento", Apex, nil, 0, Resources{Brakes: 10})` | No | Frenazo brusco al que viene detrás. Solo si vas líder: rival -1 m y +10 frenos en su próximo movimiento. |
| 2 | `Inertial Drift` (`InertialDrift`) | Defensive | Savage | 3 m | +5 | 0 | — | — | — | — | — | — | — | — | — | — | — | No | Derrapas con inercia manteniendo la línea. Gasta pocos recursos. |
| 3 | `Gutter Run` (`GutterRun`) | Offensive | Brute | 5.5 m | +30 | 0 | — | `SectionHas(Gutter)`; `IsBehind()`; `HasSide(Inside)` | — | — | — | — | — | — | — | — | — | No | Atacas por la cuneta. Solo con gutter, yendo detrás y con el interior. |
| 4 | `Wall Ride` (`WallRide`) | Offensive | Brute | 4 m | +20 | 0 | — | `SectionHas(Guardrail)` | — | — | — | — | — | — | — | — | — | No | Usas la pared o el guardarraíl como apoyo. Solo con guardarraíl. |
| 5 | `Handbrake Drift` (`HandbrakeDrift`) | Technical | Savage | 3 m | +20 | 0 | — | — | — | `ScaleIf("x1.5 en horquilla", 1.5, SectionHas(Hairpin))` | — | — | — | — | — | — | — | No | Freno de mano para girar. x1.5 en horquillas. |
| 6 | `BumpTap` (`BumpTap`) | Offensive | Dirty | 2 m | +35 | +25 | — | `IsBehind()`; `IsClose()` | — | — | — | 1 m | — | — | — | — | `LockRivalMove("bloquea su movimiento 3 Curvas", Apex, 3)` | **Sí** | Golpe lateral: el rival pierde 1 m y no podrá repetir su movimiento en 3 Curvas. Detrás y cerca. |
| 7 | `Switchback` (`Switchback`) | Technical | Smooth | 2 m | +15 | +20 | — | — | `rivalAttacks` | — | — | — | `rivalAttacks` | — | — | — | `SwapLanes()` | No | Si el rival ataca (Ofensivo o Dirty) lo anulas, avanzas 2 m e intercambiáis carril. Si no, 0 m. |
| 8 | `ChassisBrace` (`ChassisBrace`) | Defensive | Brute | 1.5 m | +10 | +15 | — | — | `rivalDirty` | — | — | — | — | — | `Dirty` | — | — | No | Absorbes un golpe Dirty: inmune a sus efectos. Avanza 1.5 m solo contra un Dirty. |
| 9 | `Blind Attack` (`BlindAttack`) | Offensive | Smooth | 5 m | +35 | 0 | — | `IsBehind()`; `IsClose()` | — | `ScaleIf("contra defensivo", 0.5, rivalDefends)` | — | — | — | — | — | `Defensive`, `Technical` | `Conceal("el rival no te ve 3 turnos (mientras vayas detrás)", 3)` | No | Atacas desde el ángulo muerto. Vence a Técnicos, ignora defensas (x0.5 contra ellas). Detrás y cerca. |
| 10 | `Power Oversteer` (`PowerOversteer`) | Offensive | Savage | 4 m | +20 | 0 | — | `DriveIn(RWD)` | — | — | — | — | — | — | — | — | `NextMove("próximo Offensive en Salida +1 m", Exit, OfCategory(Offensive), 1, Resources{})` | No | Solo RWD. Si encadenas un Offensive en Salida, ese avanza +1 m. |
| 11 | `Lift-Off Oversteer` (`LiftOffOversteer`) | Technical | Smooth | 3.5 m | +10 | 0 | — | `DriveIn(FWD)` | — | `BonusIf("horquilla", 1, SectionHas(Hairpin))` | — | — | — | — | — | — | — | No | Solo FWD. En horquillas, +1 m. |
| 12 | `Four-Wheel Drift` (`FourWheelDrift`) | Defensive | Savage | 2.5 m | +15 | 0 | — | `DriveIn(AWD)` | — | — | — | — | — | — | `Dirty` | — | — | No | Solo AWD. Inmune a los efectos de los movimientos Dirty. |
| 13 | `Steady Line` (`SteadyLine`) | Defensive | Smooth | 1.5 m | +5 | 0 | — | — | — | — | — | — | — | — | — | — | — | No | Trazada limpia y segura para ahorrar recursos. |
| 14 | `Inside Attack` (`InsideAttack`) | Offensive | Brute | 3.5 m | +15 | 0 | — | — | — | — | +1 m si `IsBehind()` y `RivalNotOn(Inside)` | — | — | — | — | — | `MoveToSide(Inside)` | No | Te cuelas por dentro y tomas el interior. Detrás y con el interior libre: +1 m. |
| 15 | `Outside Attack` (`OutsideAttack`) | Offensive | Brute | 2.5 m | +15 | 0 | — | — | — | — | +1 m si `IsBehind()` y `RivalNotOn(Outside)` | — | — | — | — | — | `MoveToSide(Outside)` | No | Te cuelas por fuera y tomas el exterior. Detrás y con el exterior libre: +1 m. |

## Salida (`Exit`) — 9 movimientos

| Nº | Movimiento | Categoría | Tipo | Distancia | Tires | Brakes | CostIf | Requires | OnlyWhen | Modifiers | ChaseBonus / ChaseWhen | Hit | Nullifies | Counters | Immune | Pierces | OnUse | Unblockable | Descripción |
|---:|---|---|---|---:|---:|---:|---|---|---|---|---|---:|---|---|---|---|---|---|---|
| 1 | `Clean Exit` (`CleanExit`) | Defensive | Smooth | 1 m | -5 | 0 | — | — | — | — | — | — | — | — | — | — | — | No | Salida limpia que cuida los neumáticos. |
| 2 | `Lane Switch` (`LaneSwitch`) | Technical | Smooth | 2 m | +10 | 0 | — | `OtherLaneFree()` | — | — | — | — | — | — | — | — | `FlipLane()` | No | Cambias de carril al salir. Solo si el otro carril está libre. |
| 3 | `Strong Exit` (`StrongExit`) | Offensive | Brute | 3 m | +25 | 0 | — | — | — | — | — | — | — | — | — | — | — | No | Aceleras a fondo desde el vértice. |
| 4 | `Progressive Accel` (`ProgressiveAccel`) | Technical | Smooth | 1 m | 0 | -5 | — | — | — | — | — | — | — | — | — | — | — | No | Aceleras con suavidad y recuperas frenos. |
| 5 | `Slipstream` (`Slipstream`) | Offensive | Smooth | 1.5 m | +5 | 0 | — | `IsBehind()`; `GapBetween(3, 5)` | — | — | — | — | — | — | — | — | — | No | Te metes en la estela del rival. Solo detrás, a 3-5 m. |
| 6 | `Short Shift` (`ShortShift`) | Technical | Savage | 0.5 m | -5 | 0 | — | — | — | — | — | — | — | — | — | — | `NextMove("próxima Entrada: -10 frenos", Entry, nil, 0, Resources{Brakes: -10})` | No | Cambias pronto de marcha y estabilizas el coche. Tu próxima Entrada cuesta 10 frenos menos. |
| 7 | `Torque Pull` (`TorquePull`) | Technical | Savage | 1.5 m | +10 | 0 | — | `DriveIn(FWD)` | — | `BonusIf("combo con la Curva", 1, UsedLast(Apex, ...))` | — | — | — | — | — | — | — | No | Solo FWD. Si en Curva usaste un Defensive o Technical, +1 m. |
| 8 | `Catapult Launch` (`CatapultLaunch`) | Offensive | Savage | 1.5 m | +10 | 0 | `"horquilla: -5 neumáticos"`; `When: SectionHas(Hairpin)`; `Delta: Tires -5` | `DriveIn(AWD)` | — | — | — | — | — | — | — | — | — | No | Solo AWD. Tras una horquilla, cuesta solo 5 neumáticos. |
| 9 | `Break the Tow` (`BreakTheTow`) | Defensive | Sly | 1.5 m | +5 | 0 | — | `IsLeading()` | — | — | — | — | `RivalMoveIs("Rival usa Slipstream", m == Slipstream)` | — | — | — | — | No | Le quitas el aire limpio al rival: anula su Slipstream. Solo líder. |

---

## Glosario

Todas las funciones se evalúan sobre un `MovementContext` (`Section`, `Weather`, `Gap`, `Me`, `Rival`, `Rule`, `MyMove`, `RivalMove`, `Blinded`). Salvo indicación contraria, una lista de condiciones se cumple solo si **todas** son verdaderas (`allMet`).

### Valores del sistema

- **Categorías (`BattleCategory`)**: `Offensive` (Ofensivo), `Defensive` (Defensivo), `Technical` (Técnico).
- **Tipos (`MoveType`)**: `Dirty`, `Savage`, `Smooth`, `Sly`, `Brute`.
- **Fases (`Phase`)**: `Entry`, `Apex`, `Exit` (además de `Positioning`, sin movimientos de combate).
- **Tracciones (`DriveTrain`)**: `AWD`, `RWD`, `FWD`.
- **Rasgos de sección (`SectionFeature`)**: `Gutter` (cuneta), `Banking` (peraltada), `Bumps` (baches), `Hairpin` (horquilla), `Blind` (ciega), `Guardrail` (guardarraíl).
- **Lados (`Side`)**: `Inside` (interior), `Outside` (exterior). El carril interior de una curva se calcula con `InsideLane`: `DirRight` → `Right`, `DirLeft` → `Left`; en una recta no hay interior ni exterior.
- **Recursos (`Resources`)**: `Tires` (neumáticos) y `Brakes` (frenos).

### Condiciones (`game/conditions.go`)

- `SectionHas(f)`: etiqueta `"Sección no apta"`. `c.Section.Has(f)` (la sección actual tiene el rasgo `f`).
- `IsBehind()`: etiqueta `"Debes ir detrás"`. `c.Gap > 0`.
- `IsLeading()`: etiqueta `"Debes ir líder"`. `c.Gap < 0`.
- `IsClose()`: etiqueta `"Rival cerca (3 m)"`. `math.Abs(c.Gap) <= CloseGap` (`CloseGap = 3.0`).
- `GapBetween(lo, hi)`: etiqueta `"A %.0f-%.0f m detrás"`. `c.Gap >= lo && c.Gap <= hi`.
- `DriveIn(ds...)`: etiqueta `"Tracción no válida"`. `c.Me.Car.DriveTrain` está entre las tracciones `ds`.
- `HasSide(side)`: etiqueta `"Necesitas interior"` / `"Necesitas exterior"`. La sección es curva (`SideLane` devuelve `ok`) y `c.Me.Lane` es el carril de ese lado.
- `RivalNotOn(side)`: etiqueta `"Rival en ese lado"`. La sección es curva y `c.Rival.Lane !=` el carril de ese lado.
- `OtherLaneFree()`: etiqueta `"Carril ocupado"`. `c.Rival.Lane == c.Me.Lane` (el rival está en mi carril, por tanto el otro carril está libre).
- `UsedLast(p, pred)`: etiqueta `"Sin combo previo"`. `c.Me.Last[p] != nil && pred(c.Me.Last[p])` (el último movimiento usado por mí en la fase `p` cumple `pred`).
- `RivalMoveIs(label, pred)`: etiqueta `label`. `c.RivalMove != nil && pred(c.RivalMove)`; se evalúa al resolver el duelo, no al elegir card.

Condiciones propias declaradas en `data/moves.go` mediante `RivalMoveIs`:
- `rivalDirty` — `"Rival Dirty"`: `m.Type == Dirty`.
- `rivalAttacks` — `"Rival ofensivo"`: `m.Category == Offensive || m.Type == Dirty`.
- `rivalDefends` — `"Rival defensivo"`: `m.Category == Defensive`.
- En `BreakTheTow`: `"Rival usa Slipstream"`: `m == Slipstream`.
- En `TorquePull`: `"Sin combo previo"` con `UsedLast(Apex, ...)` donde `pred` es `m.Category == Defensive || m.Category == Technical`.

### Modificadores (`game/effects.go`)

- `BonusIf(label, meters, conds...)`: si se cumplen todas las `conds`, suma `meters` a los metros (`m + meters`).
- `ScaleIf(label, factor, conds...)`: si se cumplen todas las `conds`, multiplica los metros por `factor` (`m * factor`).

### Counters (`game/effects.go`)

- `CutAgainst(label, target, meters)`: devuelve `meters` si el movimiento del rival es exactamente `target` y `math.Abs(c.Gap) <= CloseGap` (`3 m`); en caso contrario `0`.
- `CancelChaseBonus(label)`: devuelve `rival.ChaseBonus` si el defensor va líder (`c.Gap < 0`), el rival tiene `ChaseBonus > 0` y se cumplen las condiciones `rival.ChaseWhen` evaluadas desde el contexto invertido (`c.Flip()`); en caso contrario `0`.

### Efectos al usar / `OnUse` (`game/effects.go`)

- `NextMove(label, phase, match, meters, cost)`: añade un `Buff` propio para la fase `phase`; `match == nil` vale para cualquier movimiento de esa fase; `meters` se suma a los metros finales si el movimiento gana; `cost` es el cambio de coste declarado en el buff.
- `Hinder(label, phase, match, meters, cost)`: igual que `NextMove`, pero el `Buff` se añade al **rival** para su próximo movimiento de la fase `phase`.
- `LockRivalMove(label, phase, turns)`: bloquea el movimiento que el rival acaba de usar durante `turns` turnos de la fase `phase` (`Lock{Move, Phase, Left}`). No se aplica si el rival está protegido (`guarded`: `Immune` del tipo atacante, salvo `Pierces`) o si el movimiento rival es `BasicMove`.
- `MoveToRivalLane()`: `c.Me.Lane = c.Rival.Lane`.
- `MoveToSide(side)`: coloca a `c.Me` en el carril `Inside`/`Outside` de la curva si existe y, yendo detrás, el rival no ocupa ese carril (`c.Gap < 0 || c.Rival.Lane != l`).
- `SwapLanes()`: intercambia los carriles de ambos coches.
- `FlipLane()`: cambia `c.Me` al otro carril solo si el rival no está ya en él (`c.Rival.Lane != 1 - c.Me.Lane`).
- `Conceal(label, turns)`: fija `c.Me.Concealed = turns`. Mientras `Concealed > 0` y ese coche vaya detrás, el rival no ve el `Gap` (`???`), el carril ni el dibujo del coche, y la IA rival pasa a elegir al azar (`AIRandom`). `settle` decrementa `Concealed` en 1 cada fase.
