# Ninja: controles y contactos de combate

En el tutorial de 2008 se ataca **hacia donde mira el personaje**, sin hacer clic sobre un enemigo para seleccionarlo. Un corte doble son **dos pulsaciones consecutivas**: cada clic pide el siguiente golpe. Eso es distinto de mantener un botón para cargar, pulsar los dos a la vez o tocar dos veces la tecla de avance.

| Gesto clásico | Ninja original | Cliente local |
| --- | --- | --- |
| WASD, ratón, rueda, Espacio | Desplazarse, orientar la cámara, acercar/alejar y saltar. Mayús de frente defiende; Q cambia entre hoja y shuriken. | Mantén E o L1 para defender. En clásico también defiende Mayús; en moderno Mayús corre. F9 cambia de perfil. |
| Izquierdo 1, 2, 3 o 4 veces con la hoja | Corte horizontal; segundo horizontal; tercero vertical; cuarto con retroceso. | Cuatro clips (`Swing_1` a `Swing_4`). En normal, un clic en los últimos 0,4 s de recuperación puede quedar preparado para el siguiente golpe. |
| Izq., izq., der. / izq., izq., izq., der. | Remate alternativo con giro de 180° / remate explosivo desde las manos. | `I+I+D` selecciona `Swing_3_R`: un contacto del remate y conserva el rumbo. `I+I+I+D` selecciona `Swing_4_R`: una explosión que ignora la guardia y derriba. |
| Adelante, adelante, izq. / adelante, adelante, der. | Patada aérea / avance en guardia (*Prevención*). | Katana: dos toques de `W` o dos inclinaciones adelante, luego `I` para la patada; `D` para avanzar hasta 4 m con protección y sin golpe. |
| Salto + izq. / izq. estando derribada | Ataque aéreo / explosión de levante. | En el aire, `I` ataca; durante la caída de derribo, un toque de `I` reserva la explosión al reaparecer, con cualquiera de las dos armas. |
| Mantener der. y soltar, con la hoja | **Asalto**. El tutorial v292 pide mantener **2 s** para enseñarlo; la ficha de Softnyx indica **0,7–1,2 s**. Son indicaciones distintas, no una medición del mínimo del servidor de 2008. | Se mantiene **R2** o **clic derecho** y se suelta tras completar `Swing_Draw` (0,300 s de clip). |
| Izq. + der. simultáneos | Muy cerca: llave frontal o posterior según el lado del rival. La guía también describe la explosión invencible al fallar la llave. | **E + I** (L1 + R1): Poder de explosión con katana, incluso a corta distancia. Mantén la guardia y pulsa ataque una vez. **X** sigue siendo la llave: mira a un rival válido a ≤1,5 m; alcanzarlo por detrás cambia la llave. |
| Q, luego izq. con shuriken | El tutorial v292 describe **tres direcciones por lanzamiento** y permite lanzar en movimiento. | `I`: abanico de tres, en reposo, carrera o salto. Cinco lanzamientos rápidos antes de recargar. Mantener el botón repite el tiro una vez por segundo. Cada estrella se detiene en la primera víctima o pared. Mantener `D` al menos 0,7 s y soltar: `Range_Shoot_R`, salto atrás y nueve estrellas en tres filas. La mira anticipa la trayectoria de cada una. |
| **Caos:** izq., izq., izq. | Primer avance y corte; segundo avance; tercero con desaparición y explosión que derriba. | Cadena de tres con avance en tierra y tercer impacto radial. Cuando el clip tiene `KEY_Flag`, se puede adelantar el clic del siguiente golpe. |
| **Caos:** mantener der. | Salto y **dos salvas de nueve** shurikens de acero. | Mantener `D` (umbral local: 0,7 s) y soltar. Los abanicos salen a los 0,050 y 0,450 s de `Swing_Shoot`. Dañan la vida directamente y pueden derribar. La guardia frontal los bloquea. |
| **Caos:** izq. + der. / mantener Mayús | **Fénix**: giro con impactos consecutivos / defensa. | Pulsar `I` y `D` juntos inicia el avance giratorio. Los golpes sucesivos alcanzan alrededor de la ninja, atraviesan la guardia, dañan la vida directamente y pueden derribar. `NoDamage_Switch` protege los primeros 1,117 s, no toda la recuperación. |

## Cómo revisar los shurikens

Abre **Práctica → Visor de movimientos**, elige la ninja y usa **Tab → Lluvia de shurikens**. El ataque reúne los nueve lanzamientos en el mismo instante. En el ensayo con un Nak alcanzó una estrella. Con seis Naks, el de atrás frenó la retirada. Al inclinar la vista hacia abajo acertaron seis estrellas en el del centro. En ambos casos el combo registró un golpe. **I → Detalle** muestra el daño acumulado en cada puesto y permite volver al instante del impacto.

![La ninja ejecuta el salto hacia atrás con el ataque cargado](lluvia-shurikens.jpg)

**Intro / A** permite practicar desde la posición inicial. Conserva el botón derecho o R2 hasta que la barra y los puntos cambien a dorado. Suelta para ejecutar el salto. La predicción incluye la retirada hasta la señal de lanzamiento, la altura del suelo, paredes y cuerpos. El blanco puede moverse antes del disparo. Se contrastaron los nueve destinos en 72 situaciones, con seis frecuencias entre 20 y 240 Hz.

La [ficha de Softnyx](https://rakion.softnyx.com/Character/Ninja.aspx) describe el salto hacia atrás. La [guía de Alura](https://es.scribd.com/document/19001560/Guia-de-Juego-Rakion-Alura) detalla tres filas, repetición al mantener y daño directo a la vida con Fénix y las dos salvas de Caos. Para disparar en movimiento se siguió el tutorial suministrado con v292. La inclinación mínima de 18°, la separación de 14° y el umbral de 0,7 s son ajustes locales. Los intervalos de protección proceden del esqueleto.

## Qué estás viendo con `/hitbox on`

El visor actual muestra **las cajas que usa el combate**. Verde: cuerpo del héroe y aliados. Azul: cuerpo del rival. Amarillo: arma en su pose actual. Naranja: posiciones del arma comprobadas durante el golpe, recorrido del proyectil o área de explosión. Si una hoja conecta, la caja alcanzada queda **blanca** un cuarto de segundo. Rojo: ataque enemigo preparado. Violeta: recogidas, portales y objetivos de proximidad.

![Las cinco clases normales y transformadas en Cage, con las cajas de combate](hitboxes-clases-v292.jpg)

En `ModelsSV.xfs` los SMC de los cinco héroes tienen el mismo `ALLFRAMESBBOX` (1 × 2 × 1 m), aunque sus poses y siluetas son distintas. Para esta reconstrucción se agrupan los vértices del BM por el hueso que más los mueve. Cada caja gira con su articulación; los dedos se agrupan con la mano. Los NPC usan sus propios esqueletos: una pata del Nak y el cuerpo central pueden interceptar rayos distintos. La lanza adjunta del Panzer es un arma, no una parte vulnerable. Son aproximaciones por articulación, no colisión por triángulo ni datos recuperados del servidor original. Como referencia técnica, el [SDK de Source (`mstudiobbox_t`)](https://github.com/ValveSoftware/source-sdk-2013/blob/master/src/public/studio.h) también separa el hueso y los límites locales de cada caja.

La katana está dividida en cuatro tramos para seguir la curvatura. El primer `Swing_1` normal abre `HIT_Flag` a **0,083 s** y lo cierra a **0,183 s**. Se toman varias poses durante ese intervalo y cada rival puede recibir el golpe una sola vez. El primer corte Caos usa **0,117–0,250 s**. Para shuriken, flechas, hachas y magia se comprueban los cuerpos que cruza la trayectoria antes del escenario. El tercer golpe radial Caos conserva su esfera de 2,8 m: un estallido y un espadazo tienen formas distintas.

**Cuatro R1 de la ninja normal:** la ficha de Softnyx describe cuatro cortes acumulados: horizontal, horizontal, vertical y un último corte mientras la ninja salta hacia atrás. Al recorrer toda la pista `HIT_Flag` del BA v292 aparece una sola ventana por clip: **0,083–0,183 s**, **0,150–0,283 s**, **0,283–0,417 s** y **0,317–0,483 s**, respectivamente, desde el inicio de cada clip. En el cuarto, la pista de efecto `THUNDER_Flag` se activa después, a **0,583 s**, sin que vuelva a abrirse `HIT_Flag`. El remate puede parecer doble, pero la secuencia básica marca **1 + 1 + 1 + 1** impactos sobre un mismo blanco.

**Desplazamiento:** los cuatro cortes aplican a la posición de la ninja el avance de `TRANS_Root`, con colisión contra cuerpos y escenario. En `Swing_4` (30 Hz, primer cuadro = 0) la coordenada Z va de −3,762 en el cuadro 0 a −7,973 en el 16; se mantiene hasta el 22 y vuelve a −4,000 en el 37. La hoja conecta durante el avance. Si el Nak lo frena, la retirada posterior igualmente aleja a la ninja del blanco.

**Apuntar cada R1:** en el cliente local puedes caminar y girar durante los cuatro cortes. Con el stick izquierdo o WASD, el paso y el filo siguen la dirección que indiques. Sin dirección de marcha, cada corte apunta hacia la cámara; también puedes girarlo durante la animación con el stick derecho o el ratón. El siguiente R1, aunque ya esté en cola, toma la orientación al empezar el corte. Al soltar la marcha se conserva el desplazamiento propio de la animación, incluida la retirada del cuarto corte. Es un ajuste de control respecto al BA v292: los clips conservan `TransLock_Switch`, pero ya no se usa para frenar la marcha. Con shuriken también se puede caminar durante el lanzamiento en marcha.

**Derribo y efectos:** Softnyx marca el cuarto corte básico como derribo, pero no como «ignora defensa». El remate alternativo que acaba con el botón derecho sí tiene ambas marcas. La guía no especifica inmunidades por criatura ni exige expresamente que los tres primeros cortes hayan hecho daño. «Retraso 2» es una categoría de recuperación, no dos segundos ni dos impactos. En el cliente, el cuarto corte que alcanza de frente al Nak reproduce `Struck_FrontDown` y luego `Rise_Front`; durante ambas animaciones no persigue ni ataca. La defensa frontal de un blanco en guardia detiene el corte. El contacto conserva `hiteffect/hit00` y `action/hit02`. La señal `THUNDER_Flag` activa un arco eléctrico que sigue el arma durante el intervalo de 0,583 a 0,983 s. La ventana de contacto se calcula por separado. Puedes verlo a cámara lenta en la [repetición de práctica](guia-cliente-local.md#revisar-tu-propia-jugada).

**Saltar durante R1:** el botón de salto interrumpe cualquiera de los cuatro cortes terrestres al despegar. Se descarta el siguiente corte si estaba en cola; una nueva pulsación de R1 en el aire inicia el ataque de salto.

**I+I+I+D (katana normal):** tres cortes y una explosión al tocar y soltar R2. En `Swing_4_R`, al inicio de `THUNDER_Flag` (0,583 s) la mano derecha todavía está levantada. El impacto se aplica una sola vez en el cuadro 26 (0,867 s de animación), cuando la ninja baja la mano y planta la postura. Daño, destello y sonido comparten el punto del suelo bajo esa mano. El radio local es 2,8 m, como el del estallido de la ninja Caos; no es una medida del servidor original. `TestV292FourthRightFinisher` verifica pérdida de vida por golpe y víctima con 29 blancos individuales y 29 formaciones de seis. Frente al Nak: **25 + 25 + 25 + 25**. En seis Naks la explosión alcanzó a los seis una vez cada uno. Contra la guardia frontal del herrero solo conecta el remate; fuera de alcance no conecta ninguno. Mantener R2 hasta cargar sigue dando `Swing_Shoot`.

## Comparación: el visor anterior

Las capturas, distancias y tiempos de esta sección corresponden **a la versión anterior al cambio por huesos**.

![Ninja en Cage: katana, shuriken, avance Caos y abanico](ninja-hitboxes-cage-v292.jpg)

* **Amarillo**: arma de la ninja, o rayo de puntería con shuriken. El círculo azul a los pies del enemigo marca la separación física: en el Nak tiene **0,35 m de radio**. No mide el alcance del ataque. Durante los fotogramas de contacto se comprueba la intersección del golpe con las partes del cuerpo del rival.
* **Naranja**: comprobación de impacto, también cuando falla. La muestra de melee queda un cuarto de segundo en la posición y orientación del golpe para poder verla; no hace daño durante todo ese tiempo. En Caos el avance básico comprueba **2,2 m hasta el centro**, sin sumar el radio del enemigo; el tercer golpe comprueba **2,8 m en todas direcciones**. Las líneas del abanico terminan en el contacto real o al agotarse el alcance, hasta 32 m.
* **Azul**: esfera contra la que se prueban los disparos. Su centro está 1 m por encima de los pies del enemigo y su radio es el mayor entre 0,42 m y el radio del rival. El shuriken normal comprueba hasta 18 m; la estrella visible sale de la mano, pero el rayo de daño sale de la posición del héroe + 1 m.
* **Verde**: punto de la ninja que usa el rival para comprobar si sigue donde apuntó. **Rojo**: zona fijada al preparar el ataque enemigo. Salir de ella antes del impacto permite esquivarlo; también se comprueban el alcance del atacante y la cobertura.

### Qué tan fiel es

Los radios anteriores eran **reglas locales**. La forma del filo, la postura y las extremidades no intervenían en aquel cálculo.

Primer cruce ascendente de `HIT_Flag` en los clips originales, comparado con la evaluación de daño **anterior** a velocidad base de ninja:

| Golpe | Marca en la animación v292 | Consulta de daño local desde que empieza |
| --- | ---: | ---: |
| Normal `Swing_1` | 0,083 s | 0,300 s |
| Normal `Swing_2` | 0,150 s | 0,300 s |
| Normal `Swing_3` | 0,283 s | 0,370 s |
| Normal `Swing_4` | 0,317 s | 0,500 s |
| Caos `Swing_1` / `Swing_2` | 0,117 s en ambos | Inmediata, tras el avance |

En el primer corte, el cliente anterior comprobaba la posición del rival **unos 217 ms después de la marca**. En Caos lo hacía antes. La marca es evidencia de la animación, no una captura del código de daño del servidor original.

**Fuentes:** tutorial original `DataSetup.xfs → datasetup/leveldata/tutorial_ninja.txt`; clips y pistas `HIT_Flag` / `KEY_Flag` de los esqueletos normal y Caos de `ModelsSV.xfs`; [ficha de la ninja de Softnyx](https://rakion.softnyx.com/Character/Ninja.aspx) (arma normal, largo alcance y Caos, no clase avanzada); [guía de controles de Softnyx](https://rakion.softnyx.com/GameInfo/BeginnersGuide/Control.aspx). La comparación local corresponde a `cmd/rakion/controls.go`, `combat_moves.go`, `techniques.go`, `encounter.go` y `chaos_combat.go`.
