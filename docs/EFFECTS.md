# Guía rápida de efectos

Referencia de todos los **efectos** disponibles para definir movimientos en `data/moves.go`, declarados en `game/effects.go` junto a los mecanismos de `game/types.go`, `game/rules.go`, `game/weather.go` y `game/duel.go`. Para las reglas de resolución ver [`GAMEPLAY.md`](GAMEPLAY.md); para la ficha de cada movimiento, [`MOVEMENTS.md`](MOVEMENTS.md); para las condiciones que disparan efectos, [`CONDITIONS.md`](CONDITIONS.md).

## Cómo se usa un efecto

| Tipo | Campo de `game.Move` | Momento de aplicación |
|---|---|---|
| `MoveEffect` (`Label`, `Apply func(c MovementContext)`) | `OnUse` | Al cerrar la fase en `settle` → `useEffects`, **solo si el movimiento no fue anulado y cumple `OnlyWhen`**. Se ejecutan en orden y se registra `Label`. |
| `MovementModifier` (`Label`, `Apply func(c, meters) float64`) | `Modifiers` | Dentro de `FinalMeters`, tras stats/tipo/desgaste/afinidad de sección y antes de `ChaseBonus`, buffs y clima. |
| `Counter` (`Label`, `Cut func(c, rival) float64`) | `Counters` | En `ResolveDuel`: recorta los metros del **movimiento ganador** si no atraviesa (`Pierces`) la categoría del defensor. |
| `CostRule` (`Label`, `When`, `Delta Resources`) | `CostIf` | En `CostFor`, tras `EffectiveCost` (clima), para cada regla cuyas `When` se cumplan. |

---

## Efectos al usar (`OnUse`) — 8 constructores

| Constructor | Firma | `Label` | Efecto exacto | Movimientos que lo usan |
|---|---|---|---|---|
| `NextMove` | `NextMove(label string, p Phase, match func(*Move) bool, meters float64, cost Resources) MoveEffect` | `label` | Añade un `Buff` a **`c.Me`** para la fase `p` (`match == nil` vale para cualquier movimiento) | `DriftEntry`, `LeftFootBraking`, `EngineBraking`, `PowerOversteer`, `ShortShift` |
| `Hinder` | `Hinder(label string, p Phase, match func(*Move) bool, meters float64, cost Resources) MoveEffect` | `label` | Añade un `Buff` a **`c.Rival`** para la fase `p` | `BrakeCheck` |
| `LockRivalMove` | `LockRivalMove(label string, p Phase, turns int) MoveEffect` | `label` | Añade un `Lock` sobre el movimiento que el rival acaba de usar, durante `turns` turnos de la fase `p` | `BumpTap` |
| `MoveToRivalLane` | `MoveToRivalLane() MoveEffect` | `"se coloca en el carril del rival"` | `c.Me.Lane = c.Rival.Lane` | `MirrorBlock` |
| `MoveToSide` | `MoveToSide(side Side) MoveEffect` | `"toma el interior"` / `"toma el exterior"` | Coloca a `c.Me` en el carril `Inside`/`Outside` de la curva si existe y no está ocupado por el rival cuando vas detrás | `InsideAttack` (`Inside`), `OutsideAttack` (`Outside`) |
| `SwapLanes` | `SwapLanes() MoveEffect` | `"los coches intercambian carril"` | Intercambia `c.Me.Lane` y `c.Rival.Lane` | `Switchback` |
| `FlipLane` | `FlipLane() MoveEffect` | `"cambia de carril"` | Cambia `c.Me` al otro carril si el rival no está ya en él | `LaneSwitch` |
| `Conceal` | `Conceal(label string, turns int) MoveEffect` | `label` | `c.Me.Concealed = turns` (ocultación mientras ese coche vaya detrás) | `BlindAttack` |

### Detalle de los `OnUse`

- **`NextMove` / `Hinder`** llaman a la función interna `buffEffect(label, toRival, b)`: fija `b.Label = label` y añade el `Buff` a `c.Me` (`toRival = false`) o a `c.Rival` (`toRival = true`). El `Buff` (`Phase`, `Match`, `Meters`, `Cost`) aporta `Meters` en `FinalMeters` si el movimiento elegido coincide con `Phase` y `Match` (o `Match == nil`). Como predicados `match` están `OfCategory(cat BattleCategory) func(*Move) bool` (`m.Category == cat`) y `OfType(ts ...MoveType) func(*Move) bool` (`slices.Contains(ts, m.Type)`), ambos en `game/effects.go`.
- **`LockRivalMove`** se salta si `guarded(c)` (el rival es inmune por `Immune` al `Type` del atacante, salvo `Pierces`), si `c.RivalMove == nil` o si `c.RivalMove.BasicMove`. En caso contrario añade `Lock{Move: c.RivalMove, Phase: p, Left: turns}` a `c.Rival.Locks`; mientras `Left > 0`, `BlockReason` bloquea esa card con `"Bloqueado (N)"`.
- **`MoveToSide(side)`** resuelve `l, ok := SideLane(c.Section, side)` y solo mueve el carril si `ok && (c.Gap < 0 || c.Rival.Lane != l)`: si vas líder siempre toma el lado; si vas detrás, solo si el rival no ocupa ese carril.
- **`FlipLane()`** comprueba `c.Rival.Lane != 1 - c.Me.Lane`, es decir cambia de carril solo si el otro carril está libre.
- **`Conceal(label, turns)`** fija `Concealed = turns` y `settle` lo decrementa en 1 cada fase. Mientras `Concealed > 0`:
  - `playerBlinded()` = `r.Rival.Concealed > 0 && r.Gap < 0`: el jugador ve `Gap ???`, «sin visión», carril y coche del rival como `???`, y motivos de bloqueo como `???`; `gapText()` devuelve `"???"`.
  - `rivalBlinded()` = `r.Player.Concealed > 0 && r.Gap > 0`: la IA rival pasa a `AIRandom`.

---

## Modificadores de distancia (`Modifiers`) — 4 constructores

| Constructor | Firma | `Label` | Fórmula | Uso en `data/moves.go` |
|---|---|---|---|---|
| `BonusOnFeature` | `BonusOnFeature(f SectionFeature, factor float64) MovementModifier` | `"Bonus de sección"` | `m * factor` si `c.Section.Has(f)` | Sin uso actual |
| `WeatherBonus` | `WeatherBonus(w Weather, factor float64) MovementModifier` | `"Efecto del clima"` | `m * factor` si `c.Weather == w` | Sin uso actual |
| `BonusIf` | `BonusIf(label string, meters float64, conds ...MovementCondition) MovementModifier` | `label` | `m + meters` si `allMet(conds, c)` | `LiftOffOversteer` (`"horquilla"`, +1), `TorquePull` (`"combo con la Curva"`, +1) |
| `ScaleIf` | `ScaleIf(label string, factor float64, conds ...MovementCondition) MovementModifier` | `label` | `m * factor` si `allMet(conds, c)` | `HandbrakeDrift` (`"x1.5 en horquilla"`, 1.5), `BlindAttack` (`"contra defensivo"`, 0.5) |

Los modificadores se aplican **en el orden declarado** dentro de `FinalMeters`; después se suman `ChaseBonus` y `buffs.Meters`, y al final se aplica `WeatherRule.MetersFor(m)`.

---

## Counters (`Counters`) — 2 constructores

| Constructor | Firma | `Label` | Recorte | Uso en `data/moves.go` |
|---|---|---|---|---|
| `CutAgainst` | `CutAgainst(label string, target *Move, meters float64) Counter` | `label` | Devuelve `meters` si el movimiento del rival es exactamente `target` **y** `math.Abs(c.Gap) <= CloseGap` (`3 m`); si no, `0` | `CloseDoor` (`"Close Door resta"`, `DiveBomb`, 1) |
| `CancelChaseBonus` | `CancelChaseBonus(label string) Counter` | `label` | Devuelve `rival.ChaseBonus` si el defensor va líder (`c.Gap < 0`), `rival.ChaseBonus != 0` y `allMet(rival.ChaseWhen, c.Flip())`; si no, `0` | `MirrorBlock` (`"Mirror Block anula bono"`) |

`counterCut(defender, dc, attacker)` suma todos los recortes `> 0` de los `Counters` del defensor y devuelve el total junto con la `Label` del último recorte aplicado. El resultado se resta a los metros del ganador (mínimo `0 m`) y se anota en el registro. **No se aplica** si el ganador `Pierces` la categoría del defensor.

---

## Efectos de coste (`CostIf`)

```go
type CostRule struct {
    Label string
    When  []MovementCondition
    Delta Resources // negativo = descuento, positivo = recargo
}
```

- **`EffectiveCost(m, rule)`** (`game/weather.go`): multiplica **solo los gastos positivos** por `rule.TiresMult` / `rule.BrakesMult` (un multiplicador `0` se trata como `1`, neutro); las recuperaciones negativas no cambian.
- **`adjust(cost, delta)`** (`game/effects.go`): un recargo (`delta >= 0`) siempre se suma (`cost + delta`); un descuento (`delta < 0`) solo reduce un gasto existente (`math.Max(0, cost + delta)`), nunca lo convierte en recuperación (`cost <= 0` → se deja igual).
- **`CostFor(m, p, c)`**: devuelve `{0, 0}` si `m.BasicMove`; en caso contrario aplica `EffectiveCost` y después todas las reglas de `CostIf` cuyas `When` se cumplan. `Spend` limita cada recurso a `[0, máximo del coche]`.

Ejemplo (`CatapultLaunch`): coste base `Tires: 10`; con `SectionHas(Hairpin)` aplica `Delta: Tires -5` → **5 neumáticos** (o `10 × TiresMult - 5` si llueve, sin bajar de `0`).

---

## Ciclo de vida de `Buff` y `Lock`

```go
type Buff struct {
    Label  string
    Phase  Phase              // fase en la que se consume
    Match  func(m *Move) bool // nil = vale cualquier movimiento
    Meters float64            // metros extra (solo si ese movimiento gana)
    Cost   Resources
}

type Lock struct {
    Move  *Move
    Phase Phase
    Left  int
}
```

| Función | Firma | Qué hace |
|---|---|---|
| `buffsFor` | `(s *CarState) buffsFor(p Phase, m *Move) []Buff` | Devuelve los buffs del coche para la fase `p` que hacen `match(m)`; los consume `FinalMeters` sumando `b.Meters`. |
| `dropBuffs` | `(s *CarState) dropBuffs(p Phase)` | Descarta al cerrar la fase todos los buffs de esa fase. |
| `lockOn` | `(s *CarState) lockOn(p Phase, m *Move) (int, bool)` | Devuelve los turnos restantes si ese movimiento está bloqueado en esa fase; `BlockReason` lo muestra como `"Bloqueado (N)"`. |
| `tickLocks` | `(s *CarState) tickLocks(p Phase)` | Reduce en 1 `Left` de los bloqueos de esa fase y elimina los que llegan a `0` o menos. |
| `guarded` | `guarded(c MovementContext) bool` | `true` si el movimiento defensor incluye el `Type` del atacante en `Immune`, salvo que el atacante `Pierces` la categoría del defensor. Bloquea `Hit` y `LockRivalMove`. |

`settle` ejecuta este orden al terminar cada fase: guarda `Last[p]` para ambos coches → `dropBuffs(p)` → `tickLocks(p)` → decrementa `Concealed` → `useEffects` de jugador y rival.

---

## Apéndice: otros efectos declarados en `Move`

Además de `OnUse`, `Modifiers`, `Counters` y `CostIf`, el struct `game.Move` declara estos mecanismos de efecto directo:

| Campo | Tipo | Efecto | Movimientos que lo declaran |
|---|---|---|---|
| `Hit` | `float64` | Metros que pierde el rival en este turno si se cumple `OnlyWhen`, el movimiento no fue anulado y el rival no está `guarded` (`Immune` sin `Pierces`); mínimo `0 m` | `BrakeCheck` (1), `BumpTap` (1) |
| `Nullifies` | `[]MovementCondition` | Si se cumple, anula por completo el movimiento del rival (`0 m`, sin `Hit` ni `OnUse`) y fuerza `resolveDirect` | `Switchback` (`rivalAttacks`), `BreakTheTow` («Rival usa Slipstream») |
| `Immune` | `[]MoveType` | El movimiento no recibe `Hit` ni bloqueos (`LockRivalMove`) de movimientos de esos tipos, salvo `Pierces` | `ChassisBrace` (`Dirty`), `FourWheelDrift` (`Dirty`) |
| `Pierces` | `[]BattleCategory` | Vence siempre a esas categorías e ignora sus `Counters` e `Immune` | `BlindAttack` (`Defensive`, `Technical`) |
| `Unblockable` | `bool` | Se resuelve sin comparar categorías: ambos movimientos aplican sus metros completos (`resolveDirect`) | `BumpTap` |
| `ChaseBonus` / `ChaseWhen` | `float64` / `[]MovementCondition` | Suma `ChaseBonus` metros al final de `FinalMeters` si se cumplen `ChaseWhen`; `CancelChaseBonus` puede anularlo | `InsideAttack` (+1), `OutsideAttack` (+1) |
| `BasicMove` | `bool` | Sin coste, sin combate, metros = `Distance`; fuerza `resolveDirect` (solo los 3 movimientos de respaldo del motor, ninguno de `data/moves.go`) | — |

---

## Ejemplos rápidos de composición

```go
// Buff propio para el próximo movimiento de la fase Apex que sea Technical
OnUse: []game.MoveEffect{
    game.NextMove("próximo Technical en Curva +1.5 m", game.Apex,
        game.OfCategory(game.Technical), 1.5, game.Resources{}),
},

// Debuff al rival: +10 frenos en su próximo movimiento de Apex (cualquiera)
OnUse: []game.MoveEffect{
    game.Hinder("rival: +10 frenos en su próximo movimiento", game.Apex, nil, 0,
        game.Resources{Brakes: 10}),
},

// Bloquear el movimiento que el rival acaba de usar durante 3 turnos de Apex
Unblockable: true,
Hit: 1,
OnUse: []game.MoveEffect{
    game.LockRivalMove("bloquea su movimiento 3 Curvas", game.Apex, 3),
},

// Counter que resta 1 m si el rival usa DiveBomb estando cerca (<= 3 m)
Counters: []game.Counter{
    game.CutAgainst("Close Door resta", DiveBomb, 1),
},

// Modificador condicional de distancia
Modifiers: []game.MovementModifier{
    game.ScaleIf("x1.5 en horquilla", 1.5, game.SectionHas(game.Hairpin)),
},
```
