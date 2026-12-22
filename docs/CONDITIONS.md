# Guía rápida de condiciones

Referencia de todas las **condiciones** disponibles para definir movimientos en `data/moves.go`, declaradas en `game/conditions.go` (con los predicados y helpers complementarios de `game/effects.go`). Para el comportamiento completo del combate ver [`GAMEPLAY.md`](GAMEPLAY.md) y para la ficha de cada movimiento, [`MOVEMENTS.md`](MOVEMENTS.md).

## Cómo se usa una condición

```go
type MovementCondition struct {
    Label string                       // texto que se muestra al jugador si la card está bloqueada
    Check func(c MovementContext) bool // recibe la situación y devuelve true/false
}
```

Una lista de condiciones se cumple solo si **todas** devuelven `true` (`allMet`). Los campos de `game.Move` que reciben `[]MovementCondition` son:

| Campo | Cuándo se evalúa | Qué controla |
|---|---|---|
| `Requires` | Al construir las cards (`BlockReason`) | Si falla, **la card queda bloqueada** y se muestra `Label` (o `???` sin visión). |
| `OnlyWhen` | Al resolver el duelo (`FinalMeters`, `hitOn`, `useEffects`) | Si falla, el movimiento avanza `0 m`, no golpea (`Hit`) y no ejecuta `OnUse`; el coste sí se paga. |
| `Nullifies` | Al resolver el duelo (`nullifies`) | Si se cumple, **anula el movimiento del rival** (`0 m`, sin `Hit` ni `OnUse`). |
| `ChaseWhen` | Al calcular metros (`FinalMeters`) | Determina cuándo se cobra `ChaseBonus`. |
| `CostIf[].When` | Al calcular el coste (`CostFor`) | Determina cuándo se aplica el `Delta` de la regla de coste. |

`MovementContext` contiene: `Section`, `Weather`, `Gap`, `Me` (`*CarState`), `Rival` (`*CarState`), `Rule` (`WeatherRule`), `MyMove`, `RivalMove` y `Blinded`. El contexto del jugador usa `Gap`; el del rival usa `-Gap` con `Me`/`Rival` intercambiados.

## Tabla maestra (11 constructores)

| Constructor | Firma | `Label` por defecto | Condición exacta | Uso en `data/moves.go` |
|---|---|---|---|---|
| `SectionHas` | `SectionHas(f SectionFeature)` | `"Sección no apta"` | `c.Section.Has(f)` | `GutterRun` (`Gutter`), `WallRide` (`Guardrail`), `HandbrakeDrift` (`Hairpin`), `LiftOffOversteer` (`Hairpin`), `CatapultLaunch` (`Hairpin`) |
| `IsBehind` | `IsBehind()` | `"Debes ir detrás"` | `c.Gap > 0` | `DiveBomb`, `GutterRun`, `BumpTap`, `BlindAttack`, `Slipstream`, `InsideAttack` y `OutsideAttack` (`ChaseWhen`) |
| `IsLeading` | `IsLeading()` | `"Debes ir líder"` | `c.Gap < 0` | `CloseDoor` y `BreakTheTow` (`Requires`), `MirrorBlock` (`Requires`), `BrakeCheck` (`OnlyWhen`) |
| `IsClose` | `IsClose()` | `"Rival cerca (3 m)"` | `math.Abs(c.Gap) <= CloseGap` (`3.0`) | `DiveBomb`, `BumpTap`, `BlindAttack` (`Requires`) |
| `GapBetween` | `GapBetween(lo, hi float64)` | `"A %.0f-%.0f m detrás"` | `c.Gap >= lo && c.Gap <= hi` | `Slipstream` (`3, 5`) |
| `DriveIn` | `DriveIn(ds ...DriveTrain)` | `"Tracción no válida"` | `c.Me.Car.DriveTrain` está entre `ds` | `LeftFootBraking` (`FWD, AWD`), `PowerOversteer` (`RWD`), `LiftOffOversteer` y `TorquePull` (`FWD`), `FourWheelDrift` y `CatapultLaunch` (`AWD`) |
| `HasSide` | `HasSide(side Side)` | `"Necesitas interior"` / `"Necesitas exterior"` | la sección es curva y `c.Me.Lane == SideLane(c.Section, side)` | `GutterRun` (`Inside`) |
| `RivalNotOn` | `RivalNotOn(side Side)` | `"Rival en ese lado"` | la sección es curva y `c.Rival.Lane != SideLane(c.Section, side)` | `InsideAttack` (`Inside`) y `OutsideAttack` (`Outside`), en `ChaseWhen` |
| `RivalMoveIs` | `RivalMoveIs(label string, pred func(*Move) bool)` | `label` (personalizada) | `c.RivalMove != nil && pred(c.RivalMove)` | Base de `rivalDirty`, `rivalAttacks`, `rivalDefends` y `"Rival usa Slipstream"` |
| `UsedLast` | `UsedLast(p Phase, pred func(*Move) bool)` | `"Sin combo previo"` | `c.Me.Last[p] != nil && pred(c.Me.Last[p])` | `TorquePull` (`Apex`, Defensive o Technical) |
| `OtherLaneFree` | `OtherLaneFree()` | `"Carril ocupado"` | `c.Rival.Lane == c.Me.Lane` | `LaneSwitch` (`Requires`) |

## Detalle por constructor

- **`SectionHas(f)`**: comprueba `c.Section.Has(f)`, que busca `f` en `Section.Features`. Rasgos existentes: `Gutter`, `Banking`, `Bumps`, `Hairpin`, `Blind`, `Guardrail`.
- **`IsBehind()` / `IsLeading()`**: se basan en el signo de `c.Gap`. En `Gap = 0` (lado a lado) **ambas son falsas**.
- **`IsClose()`**: `|Gap| <= 3 m` (`CloseGap = 3.0`), válida tanto yendo detrás como liderando.
- **`GapBetween(lo, hi)`**: intervalo cerrado `[lo, hi]` sobre `c.Gap`, es decir **por detrás** (ej. `GapBetween(3, 5)` = de 3 a 5 m detrás).
- **`DriveIn(ds...)`**: admite una o varias tracciones (`AWD`, `RWD`, `FWD`) y comprueba `c.Me.Car.DriveTrain`.
- **`HasSide(side)`**: usa `SideLane(c.Section, side)` → `(Lane, bool)`. El `bool` es `false` en rectas (`DirStraight`), así que la condición **siempre falla en rectas**. El interior es `Right` en `DirRight` y `Left` en `DirLeft`; el exterior es el otro carril (`1 - interior`).
- **`RivalNotOn(side)`**: misma resolución de carril; también falla en rectas. En curva es `true` si el carril del rival es distinto del de ese lado.
- **`RivalMoveIs(label, pred)`**: **solo funciona al resolver el duelo**, porque `Requires`/`BlockReason` se evalúan antes de conocer el movimiento rival (`c.RivalMove == nil` → `false`). Útil en `OnlyWhen` y `Nullifies`.
- **`UsedLast(p, pred)`**: lee `c.Me.Last[p]`, que `settle` rellena al cerrar cada fase con el movimiento usado en ella. Devuelve `false` si aún no se ha jugado esa fase.
- **`OtherLaneFree()`**: devuelve `true` cuando `c.Rival.Lane == c.Me.Lane` (el rival ocupa mi carril, por tanto el otro carril está libre para cambiar).

## Predicados de movimiento y helpers

| Función | Firma | Qué hace |
|---|---|---|
| `OfCategory` | `OfCategory(cat BattleCategory) func(*Move) bool` | `m.Category == cat` (`Offensive`, `Defensive`, `Technical`). Se pasa como `match` a `NextMove`/`Hinder`. |
| `OfType` | `OfType(ts ...MoveType) func(*Move) bool` | `slices.Contains(ts, m.Type)` (`Dirty`, `Savage`, `Smooth`, `Sly`, `Brute`). |
| `SideLane` | `SideLane(s *Section, side Side) (Lane, bool)` | Devuelve el carril `Inside`/`Outside` de una curva; `ok = false` en recta. |
| `allMet` | `allMet(conds []MovementCondition, c MovementContext) bool` | `true` si todas las condiciones se cumplen (o si la lista está vacía). |
| `Flip` | `(c MovementContext) Flip() MovementContext` | Intercambia `Me`/`Rival`, `MyMove`/`RivalMove`, invierte `Gap` y pone `Blinded: false`. La usa `CancelChaseBonus` para evaluar `ChaseWhen` desde el punto de vista del rival. |

También interviene en la evaluación de protecciones `guarded(c)` (`game/effects.go`): devuelve `true` si el movimiento defensor tiene `Immune` contra el `Type` del atacante, salvo que el atacante `Pierces` la categoría del defensor (ver [`EFFECTS.md`](EFFECTS.md)).

## Condiciones personalizadas en `data/moves.go`

Se construyen con `RivalMoveIs` / `UsedLast` y se reutilizan entre movimientos:

```go
// Condiciones sobre el movimiento del rival (se evalúan al resolver el duelo)
var (
    rivalDirty    = game.RivalMoveIs("Rival Dirty",
        func(m *game.Move) bool { return m.Type == game.Dirty })
    rivalAttacks  = game.RivalMoveIs("Rival ofensivo",
        func(m *game.Move) bool { return m.Category == game.Offensive || m.Type == game.Dirty })
    rivalDefends  = game.RivalMoveIs("Rival defensivo",
        func(m *game.Move) bool { return m.Category == game.Defensive })
)
```

| Condición | Movimientos que la usan | Campo |
|---|---|---|
| `rivalDirty` | `ChassisBrace` | `OnlyWhen` |
| `rivalAttacks` (`Category == Offensive` o `Type == Dirty`) | `Switchback` | `OnlyWhen` y `Nullifies` |
| `rivalDefends` | `BlindAttack` (`ScaleIf("contra defensivo", 0.5, rivalDefends)`) | `Modifiers` |
| `RivalMoveIs("Rival usa Slipstream", func(m *game.Move) bool { return m == Slipstream })` | `BreakTheTow` | `Nullifies` |
| `UsedLast(game.Apex, ...)` (`Category == Defensive` o `Category == Technical`) | `TorquePull` (`BonusIf("combo con la Curva", 1, ...)`) | `Modifiers` |

## Ejemplos rápidos

```go
// Elegible solo detrás y a 3 m o menos (blockReason = "Debes ir detrás" / "Rival cerca (3 m)")
Requires: []game.MovementCondition{game.IsBehind(), game.IsClose()},

// Solo produce efecto si vas líder
OnlyWhen: []game.MovementCondition{game.IsLeading()},

// Anula el movimiento del rival si es Ofensivo o Dirty
Nullifies: []game.MovementCondition{rivalAttacks},

// +1 m de persecución cuando vas detrás y el rival no ocupa el interior
ChaseBonus: 1,
ChaseWhen:  []game.MovementCondition{game.IsBehind(), game.RivalNotOn(game.Inside)},

// Descuento condicional de neumáticos en horquilla
CostIf: []game.CostRule{{
    Label: "horquilla: -5 neumáticos",
    When:  []game.MovementCondition{game.SectionHas(game.Hairpin)},
    Delta: game.Resources{Tires: -5},
}},
```
