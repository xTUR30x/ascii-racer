# Manual de jugabilidad

Manual definitivo del funcionamiento de **ASCII Racer** (versión 1.0), basado en el código actual del motor (`game/`) y los datos (`data/`). Se centra únicamente en las reglas de juego: flujo de la carrera, fases, posicionamiento, combate, recursos, clima, coches e IA. La ficha completa de los 34 movimientos y de sus campos está en [`MOVEMENTS.md`](MOVEMENTS.md).

---

## 1. Objetivo y conceptos base

Dos coches —el **jugador** y el **rival**— recorren una pista compuesta por secciones. El estado de la carrera se resume en el **`Gap`** (distancia en metros entre ambos coches):

| `Gap` | Significado | Efecto de ganar metros |
|---|---|---|
| `> 0` | Vas **detrás** del rival | `Gap` disminuye (te acercas, adelantas y pasas a líder) |
| `< 0` | Vas **líder** | `Gap` se hace más negativo (aumentas la ventaja) |
| `= 0` | **Lado a lado** | — |

- **Límites**: `MaxGap = 10 m` (el `Gap` siempre se limita a `[-10, +10]`), `CloseGap = 3 m` (umbral de «rival cerca»).
- **Meta (`Finish`)**: al terminar la carrera, `Gap < 0` = **¡VICTORIA!** del jugador, `Gap > 0` = **Derrota**, `Gap = 0` = **Empate fotográfico**. Se registra el `Gap final`.
- **Recursos**: cada coche gestiona **neumáticos (`Tires`)** y **frenos (`Brakes`)**, con valores máximos propios de cada coche. Ambos se gastan o recuperan al resolver cada duelo y afectan al rendimiento por desgaste.
- **Turno de clima**: se consume al terminar **cada fase de combate** y **cada recta**; no lo consumen la arrancada ni el posicionamiento.

### Estructura de una sección

- **Recta (`DirStraight`)**: no hay cards ni duelo; solo se resuelve la ventaja de velocidad (`runStraight`).
- **Curva (`DirLeft` / `DirRight`)**: `RunPositioning` (elección de carril para la próxima curva) y después tres fases de combate en orden: **`Entry` (Entrada)** → **`Apex` (Curva)** → **`Exit` (Salida)**.

---

## 2. Flujo completo de la carrera

`RunRace()` ejecuta esta secuencia:

1. **`Circuit.Validate(cars...)`** (antes de abrir la pantalla): comprueba que la pista tenga **al menos 2 secciones**, que la **primera sea una recta** (salida), que los pesos de clima sumen **más de 0** y que **cada coche tenga exactamente 4 movimientos** (`MaxCards = 4`) en cada una de `Entry`, `Apex` y `Exit`.
2. **`NewRace`**: asigna `Track` y `WeatherRules`, sitúa al jugador en el carril **`Left`** y al rival en **`Right`**, inicializa ambos con sus recursos al máximo (`NewCarState`), sin buffs, bloqueos ni movimientos previos, y fija `Current = 0`, `Gap = 0`.
3. **`StartWeather()`**: tira el clima inicial y su duración.
4. **`RunStart()`**: determina el `Gap` de salida con la recta inicial y muestra el semáforo.
5. **Bucle** `mientras Current < len(Track) - 1`:
   - **`RunPositioning()`**: posicionamiento para `NextSection()` (= `Track[Current+1]`); se omite si esa sección es recta.
   - **`Current++`**.
   - **`RunSection()`**: si la sección actual es recta → `runStraight`; si es curva → `RunPhase(Entry)`, `RunPhase(Apex)`, `RunPhase(Exit)`.
6. **`Finish()`**: anuncia victoria, derrota o empate según el `Gap` final.

En la configuración activa de `main.go` se juega con **`CoastCircuit`** (Circuito Costero), **`Viper`** como jugador, **`Nissan R32`** como rival, perfil de IA **`AIOffensive`** y las reglas de clima **`data.WeatherRules`**.

---

## 3. Pistas y secciones

### Secciones (`data/sections.go`)

`Affinity` multiplica los metros según la categoría; `TypeAffinity` los multiplica según el tipo de movimiento (valor ausente = `1.0`). Los rasgos (`Features`) habilitan o exigen ciertos movimientos, definen el carril interior y permiten ocultar información de Dirección/Rasgos.

| Sección | Dirección | Longitud | Rasgos | Affinity (O / D / T) | TypeAffinity |
|---|---|---:|---|---|---|
| `StartStraight` — Recta de Salida | Recta | 300 m | — | 1.0 / 1.0 / 1.0 | Smooth 1.15, Brute 0.90 |
| `FastCorner` — Curva Rápida | Derecha | 200 m | `Banking` | 1.0 / 0.9 / 1.2 | — |
| `Cobbles` — Adoquines | Derecha | 150 m | `Bumps` | 0.9 / 1.2 / 1.0 | — |
| `LongBanked` — Peraltada Larga | Izquierda | 350 m | `Banking` | 0.9 / 1.1 / 1.3 | — |
| `BlindCorner` — Curva | Derecha | 180 m | `Blind` | 0.8 / 1.1 / 1.1 | — |
| `Hairpin` — Horquilla | Izquierda | 120 m | `Gutter`, `Hairpin` | 0.9 / 1.1 / 1.2 | — |
| `MainStraight` — Recta Principal | Recta | 400 m | — | 1.2 / 0.9 / 0.9 | — |
| `FinishLine` — Meta | Recta | 100 m | — | 1.0 / 1.0 / 1.0 | — |

Rasgos relevantes para las reglas:
- **`Hairpin`**: activa `ScaleIf` de `Handbrake Drift` (×1.5), `BonusIf` de `Lift-Off Oversteer` (+1 m) y `CostIf` de `Catapult Launch` (-5 neumáticos).
- **`Gutter`**: requisito de `Gutter Run`.
- **`Guardrail`**: requisito de `Wall Ride` (ninguna sección de los circuitos actuales lo declara).
- **`Blind`**: oculta el interior de la próxima curva en el posicionamiento y los datos deDirection/Rasgos en el panel de próxima sección.

### Circuitos (`data/circuits.go`)

Los pesos de `WeatherOdds` son **relativos** (no hace falta que sumen 1).

| Circuito | Orden de secciones | Pesos de clima (Sunny / Rainy / Windy / Foggy) |
|---|---|---|
| `Autódromo del Sol` (`SunCircuit`) | StartStraight → FastCorner → MainStraight → BlindCorner → Hairpin → FinishLine | 0.7 / 0.1 / 0.2 / — |
| `Circuito Costero` (`CoastCircuit`) | StartStraight → FastCorner → MainStraight → BlindCorner → Hairpin → FinishLine | 0.4 / 0.3 / 0.2 / 0.1 |
| `Valle de la Niebla` (`MistValley`) | StartStraight → Cobbles → MainStraight → BlindCorner → LongBanked → Hairpin → FinishLine | 0.1 / 0.5 / — / 0.2 |

---

## 4. Arrancada (`RunStart`)

El `Gap` inicial se calcula a partir de la **recta de salida** (`Track[0]`, primera sección de la pista):

- **Velocidad efectiva en recta**: `StraightSpeed(c) = c.Speed × (1200 / c.Weight)^0.5` (si `Speed <= 0` o `Weight <= 0`, devuelve `0`). `RefWeight = 1200 kg`, `WeightExponent = 0.5`.
- **Ganancia del jugador en una recta de longitud `L`**: `StraightGain(p, r, L) = ((sp - sr) / ((sp + sr) / 2)) × L × StraightScale`, con `StraightScale = 0.25`. Positivo = ventaja del jugador; si `sp + sr = 0`, devuelve `0`.
- **`StartGap = clamp(-StraightGain(Player.Car, Rival.Car, Track[0].Length), -10, 10)`**: se invierte el signo porque `Gap > 0` significa ir detrás.

**Ejemplo con la configuración de `main.go`** (Viper 250 km/h, 1250 kg; Nissan R32 253 km/h, 1300 kg; `StartStraight` de 300 m):
`sp = 244.95`, `sr = 243.07`, `diff = 0.007682`, `gain = 0.576 m` → **`StartGap = -0.58 m`** (Viper sale líder por ~0.58 m).

Secuencia: semáforo de 3 luces (700 ms por estado, de 0 a 3 encendidas), animación de salida con «¡GO!» (30 pasos de 60 ms) y anuncio final: **«Puerta con puerta»** (`Gap = 0`), **«<rival> sale líder»** (`Gap > 0`) o **«<jugador> sale líder»** (`Gap < 0`), acompañado de las velocidades de salida en el registro. La arrancada **no consume turno de clima** ni recursos.

---

## 5. Rectas (`runStraight`)

En una sección con `Dir == DirStraight` no se muestran cards ni se resuelve duelo:

1. `gain = StraightGain(Player.Car, Rival.Car, sec.Length)`.
2. `Gap = clamp(Gap - gain, -MaxGap, MaxGap)`.
3. Resultado: `gain > 0.05` → **«Recta: ganas X m»**; `gain < -0.05` → **«Recta: pierdes X m»**; en otro caso → **«Recta: igualdad»**. Se registran ambas velocidades efectivas.
4. **`TickWeather()`**: cuenta como **1 turno de clima**.

Las rectas no modifican recursos, carriles, buffs ni bloqueos.

---

## 6. Posicionamiento (`RunPositioning` / `ApplyPositioning`)

Antes de entrar en una curva (es decir, cuando `NextSection()` no es recta), ambos coches eligen carril (**`Left`** o **`Right`**). El carril interior de la curva lo determina `InsideLane`: `DirRight` → `Right`, `DirLeft` → `Left`.

### Elección de carril

- **Visibilidad**: si la próxima sección tiene el rasgo `Blind` o el clima aplica `HideWith` (niebla), se oculta el interior: las dos cartas muestran `???` en lugar de `INTERIOR +1m` / `exterior`, el indicador es **«curva ciega»** o **«niebla»**, y la IA elige carril con `AIRandom` (50%). Sin ocultación, el indicador muestra `interior: Izq/Der` y la IA usa su `InsideChance`.
- **Orden**: si `Gap <= 0` (jugador lidera o va lado a lado), **elige primero el jugador** y después la IA; si `Gap > 0` (rival lidera), **elige primero la IA** y se anuncia su carril antes de la elección del jugador.
- **IA**: `ai.Lane(inside)` elige el interior con probabilidad `InsideChance` y el exterior con `1 - InsideChance`.

### Aplicación de la regla de carriles (`ApplyPositioning`)

Si `Gap == 0`, se anuncia **«Lado a lado: mantienen carril»** y no se cambian carriles ni `Gap` (caso marcado como pendiente en el motor). En caso contrario se asignan los carriles elegidos y se calcula `f = |Gap|` desde el punto de vista del perseguidor (`fLane` = carril del perseguidor, `lLane` = carril del líder), con **`InsideBonus = 1.0 m`**:

| Condición | Resultado sobre `f` | Mensaje |
|---|---|---|
| `fLane == lLane` (mismo carril) | Sin cambios | «Mismo carril: sin cambios» |
| `f <= 3 m` y perseguidor por **dentro** | `f = -1 m` (el perseguidor adelanta y pasa a líder) | «Paralelo por dentro: adelanta 1 m» |
| `f <= 3 m` (perseguidor por **fuera**) | `f += 1 m` (el líder gana 1 m) | «Paralelo por fuera: el líder gana 1 m» |
| Perseguidor por **dentro**, `f > 3 m` | `f -= 1 m` | «Interior: recorta 1 m» |
| Perseguidor por **fuera**, `f > 3 m` | Sin cambios | «Por fuera y lejos: sin cambios» |

El signo se restaura según quién persiga: si el jugador va detrás (`Gap > 0`) → `Gap = f`; si el jugador lidera (`Gap < 0`) → `Gap = -f`. Finalmente se aplica `clamp(..., -10, 10)`. El posicionamiento **no consume turno de clima** ni recursos; dura 2500 ms antes de iniciar `Entry`.

---

## 7. Fases de combate (`Entry`, `Apex`, `Exit`)

`RunPhase(p)` ejecuta estos pasos para cada fase de una curva:

1. **Cartas del jugador (`CardsFor`)**: se muestran hasta 4 movimientos del `Moveset[p]` del coche, con su coste efectivo calculado para el contexto del jugador (`CostFor`).
2. **Bloqueos (`BlockReason`)**, en este orden:
   - Si el movimiento está bloqueado por un `Lock` de esta fase → **`Bloqueado (N)`**, donde `N` son los turnos restantes.
   - Si los recursos no cubren el coste (`Tires >= cost.Tires && Brakes >= cost.Brakes`) → **`Sin recursos`**.
   - Si alguna condición de `Requires` falla → se muestra la `Label` de esa condición, o **`???`** si el jugador está sin visión (`Blinded`).
   - `OnlyWhen` **no bloquea la card**: permite elegir el movimiento, pero si no se cumple al resolverse, este avanza `0 m`, no golpea y no dispara `OnUse`.
3. **Selección**: con las flechas Izquierda/Arriba y Derecha/Abajo se recorren las 4 cards de forma circular; Enter confirma. La selección inicial apunta a la primera card disponible. Si **ninguna** está disponible, se usa el movimiento de respaldo de la fase (`fallback`), todos `BasicMove = true`, `Defensive`, `1 m`, sin coste y sin combate:
   - `Entry` → **`Normal Entry`** (`Gap = -1 m`, sin combate en `resolveDirect`)
   - `Apex` → **`Basic Line`** (`game.SteadyLine`)
   - `Exit` → **`Normal Exit`**
   Se anuncia «Sin recursos: <movimiento>» (1800 ms) y se registra «Sin opciones: se usa el movimiento por defecto».
4. **Movimiento de la IA (`aiMove`)**: toma hasta 4 movimientos de su `Moveset[p]`, filtra los bloqueados con `BlockReason` y elige uno con `AIProfile.Pick` (pesos por categoría). Si no queda ninguno, usa `fallback(p)`. Si el jugador está oculto y va detrás (`rivalBlinded()`), pasa a `AIRandom`. El rival se muestra durante 1200 ms.
5. **Resolución** (`ResolveDuel`), animación del `Gap` (12 pasos de 50 ms), registro `[Fase] Tú: X vs <rival>: Y`, anuncio de ganador («¡Ganas X m!», «Pierdes X m» o «Empate: nadie gana metros») y de las notas del duelo.
6. **Cierre de fase (`settle`)** y **`TickWeather()`** (1 turno de clima), pausa de 1800 ms.

---

## 8. Resolución del duelo (`ResolveDuel`)

### Contextos

Se construye un `MovementContext` para cada coche: sección actual, clima, `Rule` del clima, `Gap`, `Me`, `Rival`, `Blinded`, `MyMove` y `RivalMove`. El contexto del jugador usa `Gap`; el del rival usa **`-Gap`** con `Me`/`Rival` intercambiados.

### Orden exacto de resolución

1. **Anulaciones (`Nullifies`)**: `res.PAnnulled = nullifies(rm, rc)` (el rival anula al jugador) y `res.RAnnulled = nullifies(pm, pc)` (el jugador anula al rival). Un movimiento anulado pasa a **`0 m`**, no aplica `Hit` ni `OnUse`, y genera la nota «`<nombre>` anula `<nombre>`».
2. **Metros base**: `pMeters = FinalMeters(pm, p, pc)` y `rMeters = FinalMeters(rm, p, rc)`. Los movimientos `BasicMove` usan directamente su `Distance`.
3. **Golpes (`Hit`)**: si el movimiento no fue anulado, `hitOn` resta `Hit` metros al rival (`máx(0, metros - Hit)`) siempre que se cumpla `OnlyWhen` y el rival **no esté protegido** por `Immune` contra el `Type` del atacante (salvo que el atacante `Pierces` la categoría del defensor). Genera la nota «`<nombre>`: rival -X m» o «`<nombre>`: tú -X m».
4. **Costes**: ambos coches pagan `Spend(CostFor(m, p, c))`, incluso si su movimiento fue anulado o no cumplió `OnlyWhen`.
5. **Sin combate (`resolveDirect`)**: si **cualquiera** de los dos movimientos es `BasicMove` o `Unblockable`, o si hubo una anulación, **no se comparan categorías**: `Gap = clamp(Gap - pMeters + rMeters, -10, 10)`, nota «Sin combate: tú +X m, rival +Y m». El ganador se decide por `net = pMeters - rMeters` (`> 0` jugador, `< 0` rival, `= 0` empate).
6. **Combate de categorías**:
   - Triángulo (`beats`): **`Offensive > Defensive`**, **`Technical > Offensive`**, **`Defensive > Technical`**.
   - `wins(a, b) = beats(a.Category, b.Category) || pierces(a, b)`; `pierces(a, b)` es `b.Category ∈ a.Pierces`. `Pierces` da victoria automática e **ignora los `Counters` e `Immune`** de esa categoría.
   - Si gana el jugador: `meters = pMeters`; si `pm` no atraviesa la categoría de `rm`, se aplican los `Counters` de `rm` (`counterCut`), restando cada recorte `> 0` con mínimo `0 m` y añadiendo la nota «`<Label>` X m». Se hace `Gap -= meters`, `Winner = 1`.
   - Si gana el rival: simétrico con los `Counters` de `pm`, `Gap += meters`, `Winner = 2`.
   - Misma categoría sin `Pierces`: **empate**, `Winner = 0`, `Gap` no cambia («Empate: misma categoría, nadie gana metros»).
   - `Gap = clamp(Gap, -MaxGap, MaxGap)`.
7. **Cierre (`settle`)**: para ambos coches se guarda `Last[p] = m`, se descartan los buffs de la fase (`dropBuffs`), se decrementa en 1 cada `Lock` de esa fase y se eliminan los agotados (`tickLocks`), se decrementa `Concealed` en 1 si era `> 0`, y finalmente se ejecutan los `OnUse` de cada movimiento **no anulado** que cumpla `OnlyWhen` (logueando la etiqueta de cada efecto).

### Cálculo de metros (`FinalMeters`)

Si `!allMet(OnlyWhen, c)` → **`0 m`**. En caso contrario, en este orden:

1. `m = Distance`
2. `× Me.Car.Stats.For(Category)` (`Offensive`, `Defensive` o `Technical` del coche)
3. `× factor(Me.Car.TypeBonus, Type)`
4. `× factor(Section.TypeAffinity, Type)`
5. `× wearFactor(p, Me)`
6. `× Section.Affinity[Category]` (solo si la sección define esa entrada)
7. `Modifiers` en orden (`BonusIf` suma metros; `ScaleIf` multiplica)
8. `+ ChaseBonus` si `ChaseBonus > 0` y se cumplen todas las condiciones de `ChaseWhen`
9. `+ buffs.Meters` de todos los `Buff` del coche que aplican a esta fase y a este movimiento (`Match == nil` vale para cualquiera)
10. `× WeatherRule.MetersFor(m)` = `ByCategory[Category] × ByMove[m] × factor(ByType, Type)` (cada factor ausente = `1.0`)

`factor(map, clave)` devuelve `1` si la clave no está en el mapa.

### Desgaste (`wearFactor` y `MinWear`)

- En **`Entry`** el desgaste se mide con los **frenos**; en **`Apex`** y **`Exit`** con los **neumáticos**.
- `wearFactor = MinWear + (1 - MinWear) × (recursoActual / recursoMáximo)`, con **`MinWear = 0.6`**: con el recurso a `0` el coche rinde al **60 %** de sus metros; al máximo rinde al **100 %**. Si `recursoMáximo <= 0`, el factor es `1.0`.

### Coste efectivo (`CostFor`, `EffectiveCost`, `adjust`, `Spend`)

- `BasicMove` → coste `{0, 0}`.
- **`EffectiveCost`**: multiplica **solo los gastos positivos** por `TiresMult` / `BrakesMult` del clima (un multiplicador `0` es neutro = `1`); las recuperaciones (valores negativos) no se alteran.
- **`CostIf`**: para cada regla cuyas `When` se cumplan, `adjust` aplica el `Delta`: un **recargo** (`delta >= 0`) siempre se suma; un **descuento** (`delta < 0`) solo reduce un gasto existente hasta `0`, nunca lo convierte en recuperación. Se aplica después del clima.
- **`Spend`**: `recurso - coste`, limitado a `[0, máximo del coche]`; por eso las recuperaciones nunca superan el máximo ni los gastos bajan de `0`.

---

## 9. Clima (`game/weather.go`, `data/weather.go`)

### Ciclo del clima

- Climas posibles: **`Sunny`** (Soleado), **`Rainy`** (Lluvioso), **`Windy`** (Ventoso), **`Foggy`** (Niebla).
- `RollWeather` elige un clima según los pesos `Circuit.WeatherOdds` del circuito (si la suma de pesos es `<= 0`, cae a `Sunny`) y una duración aleatoria de **1 a 5 turnos** (`MaxWeatherTurns = 5`).
- `StartWeather()` tira el clima inicial al comenzar la carrera y anuncia «Clima inicial: <nombre> (<N> turnos)» junto a su descripción.
- `TickWeather()` se llama **al final de cada fase de combate y de cada recta**: reduce `WeatherLeft` en 1 y, si llega a `0`, vuelve a tirar clima y duración, anunciando «El clima continúa» si repite el mismo o «Cambia el clima» si cambia.

### Reglas de cada clima (`data/weather.go`)

| Clima | Descripción | Metros por categoría | Metros por tipo | Metros por movimiento | Coste | Información |
|---|---|---|---|---|---|---|
| **Sunny** | «Pista seca: sin efectos» | — | — | — | — | — |
| **Rainy** | «Lluvia: neumáticos +25%, Ofensivos -15%» | Offensive ×0.85, Defensive ×1.10 | Savage ×1.10, Smooth ×1.10 | `LateBraking` ×0.80, `HandbrakeDrift` ×1.20 | `TiresMult = 1.25` (gastos de neumáticos ×1.25) | — |
| **Windy** | «Viento: Técnicos -10%, el Rebufo casi no funciona» | Technical ×0.90 | — | `Slipstream` ×0.60 | — | — |
| **Foggy** | «Niebla: no ves la próxima sección, Ofensivos -10%» | Offensive ×0.90, Technical ×1.05 | — | `DiveBomb` ×0.80 | — | `HideWith = BlindCorner` |

Los multiplicadores por categoría, tipo y movimiento se **multiplican entre sí** al final de `FinalMeters` (`WeatherRule.MetersFor`). Los multiplicadores de coste solo encarecen gastos positivos (`EffectiveCost`).

### Ocultación por clima y sección (`HideWith` / `Blind`)

- Con **`Foggy`** (`HideWith = BlindCorner`): el panel de próxima sección muestra la información de `BlindCorner` en lugar de la sección real, con `Dir: ???`, `Largo: ???` y `Rasgos: ???`; además, el posicionamiento se trata como ciego (`hint = "niebla"`, cartas `???`, IA `AIRandom`).
- Con una sección **`Blind`** sin niebla: `Dir: ???` y `Rasgos: ???` en el panel de próxima sección (la longitud sigue visible), y el posicionamiento se trata como ciego (`hint = "curva ciega"`, cartas `???`, IA `AIRandom`).

---

## 10. Coches, sets de movimientos e IA

### Coches (`data/cars.go`)

`Stats` multiplica los metros según la categoría del movimiento; `TypeBonus` según su tipo; `Style` es la categoría de estilo del coche (informativa en pantalla); `Speed` y `Weight` intervienen solo en arrancada y rectas.

| Coche | Tracción | `Style` | Velocidad | Peso | Stats (O / D / T) | TypeBonus | Máx. Tires / Brakes | Moveset |
|---|---|---|---:|---:|---|---|---|---|
| **Viper** | RWD | Offensive | 250 | 1250 kg | 1.2 / 1.0 / 0.9 | Brute ×1.10, Dirty ×1.10 | 100 / 100 | `BalancedSet` |
| **Nissan R32** | AWD | Technical | 253 | 1300 kg | 0.9 / 1.1 / 1.2 | Savage ×1.10, Brute ×1.10 | 110 / 90 | `AggressiveSet` |

### Sets predefinidos (`data/movesets.go`)

`NewMoveset` recibe `[4]*game.Move` por fase, así que **cada fase tiene exactamente 4 movimientos**.

| Set | `Entry` | `Apex` | `Exit` |
|---|---|---|---|
| `BalancedSet` | Late Braking, Secure Braking, Trail Braking, Close Door | Inside Attack, Inertial Drift, Outside Attack, Handbrake Drift | Strong Exit, Clean Exit, Progressive Accel, Slipstream |
| `AggressiveSet` | Late Braking, Dive Bomb, Secure Braking, Trail Braking | Inside Attack, Gutter Run, Inertial Drift, Outside Attack | Strong Exit, Slipstream, Clean Exit, Progressive Accel |
| `DefensiveSet` | Secure Braking, Close Door, Trail Braking, Late Braking | Inertial Drift, Inside Attack, Outside Attack, Wall Ride | Clean Exit, Strong Exit, Progressive Accel, Lane Switch |
| `TechnicalSet` | Trail Braking, Secure Braking, Late Braking, Close Door | Wall Ride, Handbrake Drift, Inside Attack, Inertial Drift | Progressive Accel, Lane Switch, Strong Exit, Clean Exit |

### Perfiles de IA (`game/ai.go`)

`AIProfile.Pick` elige entre los movimientos disponibles con probabilidad proporcional al peso de su categoría (si la suma de pesos es `<= 0`, elección uniforme). `AIProfile.Lane` elige el interior con probabilidad `InsideChance`.

| Perfil | Pesos (Offensive / Defensive / Technical) | `InsideChance` |
|---|---|---|
| `AIRandom` | 1 / 1 / 1 | 0.5 |
| `AIOffensive` | 6 / 1 / 2 | 1.0 (siempre interior) |
| `AIDefensive` | 1 / 6 / 2 | 0.0 (siempre exterior) |
| `AITechnical` | 1 / 2 / 6 | 0.5 |

Si `Race.RivalAI == nil`, la IA usa `AIRandom`. En posicionamiento ciego o con niebla, y en duelo cuando el jugador está oculto y va detrás (`rivalBlinded()`), la IA usa `AIRandom` temporalmente.

---

## 11. Información oculta

El efecto `Conceal` de **Blind Attack** fija `Concealed = 3` en quien lo ejecuta; `settle` reduce ese contador en 1 al terminar cada fase (mientras siga vigente, solo cuenta si ese coche va **detrás**):

- **`playerBlinded()` = `Rival.Concealed > 0 && Gap < 0`**: el rival está oculto y va por detrás del jugador. El jugador ve `Gap ???`, estado «sin visión», el carril y el dibujo del rival como `???`, y las cards bloqueadas muestran `???` en lugar del motivo (`ContextFor(true).Blinded = true`).
- **`rivalBlinded()` = `Player.Concealed > 0 && Gap > 0`**: el jugador está oculto y va por detrás del rival. La IA rival pasa a `AIRandom` (`ContextFor(false).Blinded = true`).

Además, el rasgo **`Blind`** de una sección y el **`HideWith`** de la niebla ocultan la información de la próxima sección y del posicionamiento, según se detalla en las secciones 6 y 9.

---

## 12. Controles

- **Flechas Izquierda / Arriba y Derecha / Abajo**: mover la selección entre las 4 cards de movimiento o entre las 2 opciones de carril («Izquierda `<---`» / «Derecha `--->`»), con salto circular.
- **Enter**: confirmar la card o el carril seleccionado (las cards bloqueadas no se pueden confirmar); también se usa para salir al terminar la carrera («Pulsa Enter para salir...»).
- **Ctrl+C**: salir limpiamente de la partida.

La terminal se pone en modo raw únicamente mientras espera una tecla; el resto del tiempo se comporta con normalidad.
