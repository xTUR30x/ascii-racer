# TODO

- [] Interfaz Grafica con Engine

## Movements

### ENTRY

1. Late Braking [Entry] [Offensive]: Frenas lo más tarde posible para ganar metros.
    - Tires: 0
    - Brakes: -20
    - Metros que avanza: 4m
    - Brute

2. Secure Braking [Entry] [Defensive]: Frenada segura que deja enfriar los frenos.
    - Tires: 0
    - Brakes: +5 (recupera frenos)
    - Metros que avanza: 1m
    - Smooth

3. Trail Braking [Entry] [Technical]: Sueltas el freno progresivamente al girar.
    - Tires: 0
    - Brakes: -10
    - Metros que avanza: 2m
    - Smooth

4. Dive Bomb [Entry] [Offensive]: Te lanzas al interior en el último instante. Requisito: Solo detrás y a 3 m o menos.
    - Tires: 0
    - Brakes: -40
    - Metros que avanza: 6m
    - Brute

5. Close Door [Entry] [Defensive]: Cierras la trazada. Si el rival cerca usa Dive Bomb, le quitas 1 m. Requisito: Solo yendo delante (IsLeading).
    - Tires: 0
    - Brakes: -5
    - Metros que avanza: 1.5m
    - Sly

6. Drift Entry [Entry] [Technical]: Provocas el sobreviraje desde la entrada de la curva para colocar el coche de lado y preparar el ángulo óptimo. Si el próximo movimiento que ejecutes en la fase de Apex es de tipo Technical, recibe un bono de +1.5m de avance.
    - Tires: 0
    - Brakes: -15
    - Metros que avanza: 2m (y +1.5m extra en el siguiente movimiento si es Technical siempre)
    - Savage

7. Left-Foot Braking [Entry] [Technical] (FWD / AWD): El clásico frenado con el pie izquierdo. Mantienes algo de gas mientras frenas para transferir el peso al morro sin perder revoluciones ni presión de turbo. Permite que el coche rote instantáneamente hacia el ápice.
    - Tires: 0
    - Brakes: -10
    - Metros que avanza: 1m (Efecto: El próximo movimiento en Apex cuesta -10 Tires porque entras con el coche ya colocado)
    - Savage

8. Lift & Coast [Entry] [Defensive]: Levantas el pie del acelerador mucho antes de la zona de frenada y dejas que el coche pierda velocidad por pura inercia aerodinámica y fricción del motor antes de tocar el freno suavemente.
    - Tires: 0
    - Brakes: +10 (recupera frenos)
    - Metros que avanza: 0.5m
    - Smooth

9. Engine Braking (Freno Motor) [Entry] [Technical]: Bajas marchas de golpe de forma escalonada (punta-tacón) para que la retención del motor ayude a detener el coche, descargando trabajo de los discos de freno y dejando las revoluciones altas.
    - Tires: +5
    - Brakes: +10 (recupera frenos)
    - Metros que avanza: 0.1m (Efecto: Al entrar con el motor alto de vueltas, tu próximo movimiento en Apex si es Offensive gana +0.5m).
    - Sly

10. Mirror Block [Entry] [Defensive]: Vigilas constantemente el retrovisor y te mueves de forma preventiva al carril exacto que el rival intenta usar para atacar en la frenada, obligándolo a levantar el pie o cambiar de trazada sobre la marcha. Anula el bono de distancia de movimientos ofensivos de persecución como Fake Dive o Slip-Angle Entry si el rival viene detrás. Requisito: Solo yendo delante (IsLeading). Se mueve al carril del rival
    - Tires: -10
    - Brakes: -10
    - Metros que avanza: 2.0m
    - Sly

### APEX

1. Inertial Drift [Apex] [Defensive]: Derrapas con inercia manteniendo la línea. Gasta pocos recursos.
    - Tires: -5
    - Brakes: 0
    - Metros que avanza: 3m
    - Savage

2. Gutter Run [Apex] [Offensive]: Atacas por la cuneta. Requisito: Solo en sección con Gutter, teniendo el interior y yendo detrás.
    - Tires: -30
    - Brakes: 0
    - Metros que avanza: 5.5m
    - Brute

3. Inside Attack [Apex] [Offensive]: Te cuelas por dentro de la curva. En caso de ser lider el movimiento se aplica normal 3.5m y te pone en el interior de la curva, en caso de ser perseguidor hay que tener en cuenta la condicion de que el rival no este en el interior y aqui si se aplican los 4.5m
    - Tires: -15
    - Brakes: 0
    - Metros que avanza: 4.5m
    - Brute

4. Outside Attack [Apex] [Offensive]: Te cuelas por el exterior de la curva. En caso de ser lider el movimiento se aplica normal 2.5m y te pone en el exterior de la curva, en caso de ser perseguidor hay que tener en cuenta la condicion de que el rival no este en el exterior y aqui si se aplican los 3.5m
    - Tires: -15
    - Brakes: 0
    - Metros que avanza: 3.5m
    - Brute

5. Wall Ride [Apex] [Offensive]: Usas la pared o guardarail como apoyo. Requisito: Solo en sección con GuardRail.
    - Tires: -20
    - Brakes: 0
    - Metros que avanza: 4m
    - Brute

6. Handbrake Drift [Apex] [Technical]: Freno de mano para girar. Multiplica la distancia x1.5 en horquillas (Hairpin).
    - Tires: -20
    - Brakes: 0
    - Metros que avanza: 3m (4.5m en horquillas)
    - Savage

7. BumpTap [Apex] [Offensive]: El piloto busca el contacto lateral en el punto más cerrado de la curva, dando un golpe seco al chasis del rival para desestabilizarlo y sacarlo de la trazada ideal. El objetivo sufre un desequilibrio que le hace perder 1m de avance en este turno. Como condiciones tiene que estar cerca el coche rival y solamente puede hacerse estando detras del lider. Tiene la particularidad que bloquea el movimiento seleccionado por el rival en los proximos 3 turnos de apex. Este movimiento se aplica si o si no importa el movimiento del rival a no ser que el rival utilice un movimiento de proteccion. En este caso el movimiento del rival tmb se ejecuta pero avanza -1m menos.
    - Tires: -35
    - Brakes: -25
    - Metros que avanza: 2m
    - Dirty

8. Switchback [Apex] [Technical]: Anticipando el ataque agresivo del rival en el interior, el piloto frena ligeramente antes de tiempo para dejar que el atacante se pase de largo en la frenada o falle el golpe. Acto seguido, cruza la trazada por dentro buscando tracción temprana hacia la salida. Anula cualquier movimiento ofensivo dirigido al jugador en este turno y permite aprovechar el desequilibrio del rival para salir con mejor ángulo. Hace counter a los movimientos del arquetico Dirty y hace que los coches intercambien carriles.
    - Tires: -15
    - Brakes: -20
    - Metros que avanza: 2m solo si aplicas correctamente el counter si no avanza 0m
    - Smooth

9. ChassisBrace [Apex] [Defensive]: Al notar el impacto lateral inminente en pleno ápice, el piloto apoya el coche contra el piano, guardarailes o gutter interior para absorber la energía del golpe sin perder la compostura. Funciona como un escudo físico: anula por completo la desestabilización y la penalización de metros de movimientos Dirty.
    - Tires: -10
    - Brakes: -15
    - Metros que avanza: 1.5m solo si aplicas correctamente el counter si no avanza 0m
    - Brute

10. BrakeCheck [Apex] [Offensive]: El piloto frena de forma brusca e inesperada en plena zona de entrada a curva para romper el ritmo y el timing del coche que viene detrás. Obliga al rival a reaccionar de golpe para evitar el choque por alcance, haciéndole perder el ángulo de ataque y desestabilizando su trazada. El rival afectado pierde 1m de avance y sufre un coste extra de Brakes(10+) en el proximo movimiento.
    - Tires: -10
    - Brakes: -25
    - Metros que avanza: 3m solo si aplicas correctamente el counter si no avanza 0m
    - Brute

11. Blind Attack [Apex] [Offensive]: Te pegas al ángulo muerto del rival (o apagas los faros) en pleno paso por curva para desaparecer de sus espejos y atacarlo por sorpresa desde un ángulo inesperado. Anula el efecto de cualquier movimiento Defensive o de contraataque que intente bloquear este ataque. Requisito: Solo yendo detrás y a 3m o menos. El rival no sabe tu posicion, durante los proximos 3 turnos mientras estes detras. Este movimiento tiene la particularidad de pasar por encima de los movimientos defensive.
    - Tires: -35
    - Brakes: 0
    - Metros que avanza: 5m si es technical y si es defensive 2.5m
    - Smooth

12. Power Oversteer [Apex] [Offensive] (Esencia RWD): Abres gas con violencia en mitad de la curva para romper la adherencia de las ruedas traseras y usar ese deslizamiento controlado para apuntar el morro directo a la salida mientras ganas terreno.
    - Tires: -20
    - Brakes: 0
    - Metros que avanza: 4m (Efecto: Destruye goma trasera, pero si lo encadenas con un Offensive en Exit, ganas +1m extra por llevar el motor en su punto óptimo).
    - Savage

13. Lift-Off Oversteer [Apex] [Technical] (FWD):En un tracción delantera, cuando te abres demasiado, sueltas el acelerador de golpe un instante. Eso descarga peso del eje trasero y el coche mete el culo hacia dentro automáticamente, cerrando la curva sin tocar el freno de mano.
    - Tires: -10
    - Brakes: 0
    - Metros que avanza: 3.5m (Efecto: En horquillas o curvas muy cerradas (Hairpin), gana +1m extra).
    - Smooth

14. Four-Wheel Drift [Apex] [Defensive] (AWD): El derrape equilibrado a las cuatro ruedas (el sello de los Evo, WRX o GT-R). No derrapas de culo ni te vas de morro: deslizas el coche entero de forma neutra y ultra estable, absorbiendo irregularidades o posibles ataques.
    - Tires: -15
    - Brakes: 0
    - Metros que avanza: 2.5m (Efecto: Anula el -m de desestabilización si el rival usa un movimiento Dirty).
    - Savage

15. Steady Line (Trazada Limpia) [Apex] [Defensive]: Tomas la curva siguiendo la línea geométrica estándar a velocidad constante, sin forzar el chasis ni hacer derrapar los neumáticos. Es el movimiento seguro por defecto para ahorrar recursos o pasar el ápice sin complicaciones.
    - Tires: -5
    - Brakes: 0
    - Metros que avanza: 1.5m
    - Smooth

### EXIT
1. Clean Exit [Exit] [Defensive]: Salida limpia que cuida los neumáticos.
    - Tires: +5 (recupera neumáticos)
    - Brakes: 0
    - Metros que avanza: 1m
    - Smooth

2. Lane Switch [Exit] [Technical]: Cambias de carril al salir. (Nota: aún no implementa el cambio de carril).
    - Tires: -10
    - Brakes: 0
    - Metros que avanza: 2m
    - Smooth

3. Strong Exit [Exit] [Offensive]: Aceleras a fondo desde el vértice.
    - Tires: -25
    - Brakes: 0
    - Metros que avanza: 3m
    - Brute

4. Progresive Acel. [Exit] [Technical]: Aceleras con suavidad y recuperas neumáticos.
    - Tires: 0 
    - Brakes: +5 (recupera frenos)
    - Metros que avanza: 1m
    - Smooth

5. Slipstream [Exit] [Offensive]: Te metes en la estela del rival. Requisito: Solo detrás, a una distancia de 3m a 5m.
    - Tires: -5
    - Brakes: 0
    - Metros que avanza: 1.5m
    - Smooth

6. Short Shift [Exit] [Technical]: Cambias de marcha un poco antes de llegar al corte de revoluciones para estabilizar el coche y evitar que las ruedas patinen en la salida. Te da un respiro mecánico y te deja entrar más fino a la siguiente curva: tu próximo movimiento en Entry cuesta -10 Brakes.
    - Tires: +5 (recupera neumáticos)
    - Brakes: 0
    - Metros que avanza: 0.5m
    - Savage

7. Torque Pull (Tracción de Salida) [Exit] [Technical] (FWD): Al salir de la curva, las ruedas delanteras tiran literalmente del coche hacia la trazada interior. Permite empezar a acelerar mucho antes que un tracción trasera sin miedo a hacer un trompo, manteniendo el desgaste controlado.
    - Tires: -10
    - Brakes: 0
    - Metros que avanza: 1.5m (Efecto: Si el turno anterior usaste un movimiento Defensive o Technical en Apex, ganas +1m adicional).
    - Savage

8. Catapult Launch [Exit] [Offensive] (AWD): La brutalidad de la tracción total saliendo de una curva lenta. Clavas el pie a fondo sin perder ni una décima de segundo patinando: las cuatro ruedas muerden el asfalto y sales disparado como una bala.
    - Tires: -10
    - Brakes: 0
    - Metros que avanza: 1.5m (Efecto: En salidas tras una horquilla (Hairpin), reduce su coste de Tires a 5).
    - Savage

9. Break the Tow [Exit] [Defensive]: Al salir a la recta, trazas una ligera diagonal o te mueves limpiamente hacia el lado opuesto de la estela aerodinámica para "quitarle el aire limpio" al coche que te persigue y enfriar un poco el ritmo de ataque. Anula por completo el uso y el bono de Rebufo (Slipstream) del rival en esta fase. Requisito: Solo yendo delante (IsLeading).
    - Tires: -5
    - Brakes: 0
    - Metros que avanza: 1.5m
    - Sly