# Revisión de movilidad con mando

**✅ = revisado · ☐ = pendiente de revisión.** Cada casilla corresponde solo a la comprobación de su fila. Las pruebas de animación usan los modelos v292; las filas «En sala» se marcan después de probar el personaje con el mando.

- [x] Se midieron **87 técnicas de las cinco clases**. El archivo por víctima contiene 9.744 filas con arma principal, 4.263 con secundaria y 3.654 en Caos. Incluye los fallos, las técnicas de apoyo, los tiempos sin control y los lanzamientos simultáneos.
- [ ] La comprobación con el mando físico queda en la tabla «En sala». Los ensayos de entrada, cámara y combate usan controles simulados.

### Cómo comprobar un golpe en el juego

Pulsa **Movimientos** o **Z / R3** en la sala de héroes para ver la clase y el arma elegidas. En la sala de práctica, **Z** conserva el blanco y la formación. También puedes entrar desde **Práctica → Visor de movimientos**. Abre la lista con **Tab / Start**. Elige la técnica con las flechas e Intro. **F3** cambia de clase, **Q** recorre las dos armas y Caos, **Re Pág / Av Pág** cambia de rival y **6** alterna entre duelo y formación. Gira con A/D o arrastra con el botón derecho. La rueda cambia el zoom. **5** muestra las áreas de contacto. **H** oculta los paneles.

Abre **Detalle** con **I** o inclina el stick izquierdo hacia abajo. El informe corresponde a la ejecución completa, incluso si la pausaste antes del primer golpe. Elige el puesto con ↑/↓ y un suceso con ←/→. **Intro / A** lleva al cuadro que lo produjo. El rótulo marca al rival elegido. En la secuencia, **Espacio / Y** pausa, coma y punto retroceden o avanzan un cuadro. **Intro / A** te deja practicar y **Esc / B** vuelve al mismo instante.

**La posición depende de dónde empieza el héroe.** Con la katana, el puesto 6 está a la espalda. Para lanzar el [abanico de shurikens](abanico-shurikens.jpg), la ninja empieza 4 m detrás del centro de la formación. El puesto 6 queda delante, a 3,30 m. Los puestos 4 y 5 están a 4,06 m. Cada uno de esos tres Nak recibe 23 de daño. La lluvia de shurikens empieza en el centro del grupo.

En el informe, **Inicio** indica la distancia inicial entre el héroe y el rival. **Despl.** es el desplazamiento horizontal del rival entre el primer y el último cuadro. Los números de puesto corresponden siempre a los del CSV.

El CSV empieza por el cuadro **0** de la orden. El visor muestra cuántos cuadros **ya se simularon**. Por eso, para ver el cuarto golpe de katana registrado en 122, elige el cuadro **123**. Si seis estrellas alcanzan un mismo cuerpo al mismo tiempo, el detalle indica **Golpe ×6** y el combo suma un golpe. La columna de distancia mide el desplazamiento horizontal neto.

### Revisar una secuencia propia

En la sala de práctica, pulsa **9** tras un ataque. **Re Pág** y **Av Pág** buscan el contacto anterior y el siguiente. **I** presenta el desglose por rival, **C** permite cambiar el ángulo y **5** alterna las colisiones. El visor conserva los últimos 12 segundos y reproduce las articulaciones y los proyectiles de tu partida. [Ver los controles y un ejemplo con seis blancos](guia-cliente-local.md#revisar-tu-propia-jugada).

`TestV292PracticeReplay` recorre las 87 secuencias con uno y con seis blancos. Comprueba los impactos y el daño frente a la ejecución original y compara los vértices al recuperar un cuadro y al regresar. `TestV292RecordedPoses` compara posiciones y normales para los 95 vestuarios normales y las cinco formas de Caos, incluidas las piezas flexibles.

### Quién cae y en qué momento (cliente local, 60 Hz)

El [registro por víctima](efectos-por-victima.csv) permite filtrar por atacante, arma/forma, orden, blanco y puesto. **Puesto 0** es un duelo; **1–6** son seis cuerpos presentes en una misma ejecución, con el 2 enfrente y el 6 detrás. Se empezó por Nak en cada clase. Los tiempos de esta sección parten del primer cuadro de la **orden del personaje**, incluido el tiempo de carga o caída. Más abajo, la tabla de criaturas atacantes usa otro origen: el inicio de la preparación de la IA.

| Atacante normal contra un Nak de frente | Combo `I` básico | Doble avance + `I` | Alternativa útil |
|---|---|---|---|
| Espadachín | Cae en el 3.º, cuadro 86 | Cae en el 15; libre en el 79 | Doble avance + `D`: 40 de daño, aturdido de pie del 23 al 68. |
| Ninja | Cae en el 4.º, cuadro 122 | Patada: cae en el 17; libre en el 81 | Doble avance + `D`: Prevención protege a la ninja; no daña ni tumba al Nak. |
| Arquera | Los dos cortes hacen daño sin derribar | Cae en el 17; libre en el 81 | La carga del puñal derriba en el tercer corte. |
| Herrero | Cae en el 2.º, cuadro 56 | Impactos en 19, 31 y 48; solo cae en el 48; libre en el 112 | Doble avance + `D`: derriba en un impacto, cuadro 31. La onda cargada causa daño sin derribo. |
| Mago | Los dos golpes hacen daño sin derribar | Proyección: cae en el 49; libre en el 113 | Tornado: cae en el 51 y se desplaza 3,68 m, **sin perder vida**. |

**De los 29 tipos de víctima, ¿cuántos llegaron al suelo en duelo?** Son 2.523 ejecuciones individuales y otras 2.523 con seis adversarios. Suman **17.661 registros por víctima**, incluidos los fallos. En esta tabla cada cifra cuenta tipos de blanco, no impactos. De los 2.523 duelos, hubo daño en **2.347**. Los otros 176 corresponden a las cuatro técnicas sin daño directo probadas sobre 29 rivales y a 60 intentos de agarre contra seis criaturas de más de 2,5 metros.

| Clase atacante | Combo `I` | Avance × 2 + `I` | Carga principal | Levante principal / secundario | `I` Caos | `D` Caos cargado | `I+D` Caos |
|---|---:|---:|---:|---:|---:|---:|---:|
| Mago | 0 | 29 | 0 | 29 / 0 | 29 | 29 | 0 |
| Espadachín | 17 | 29 | 29 | 0 / 0 | 29 | 0 | 29 |
| Ninja | 17 | 29 | 29 | 29 / 29 | 29 | 29 | 29 |
| Arquera | 0 | 29 | 29 | 0 / 0 | 0 | 26 | 0 |
| Herrero | 17 | 29 | 0 | 0 / 0 | 28 | 29 | 29 |

- **Básicos normales:** los remates de espada, katana y martillo dañaron también a los 12 que no cayeron: Blazer, SkyBlazer, BlackBlazer, Golem, IronGolem, Golem de evento, Dragon y los cinco maniquíes Caos. En esos remates la reconstrucción busca la caída del lado del impacto; otras técnicas admiten clips alternativos. No es inmunidad general: los cinco avances con `I` derribaron a esos mismos blancos. En los cargados de las tres hojas fue el **tercer corte**, no cualquiera de los tres.
- **Aturdimiento:** con espada, tanto el remate `I,I,D` como el avance con `D` aturdieron de pie a los 29. Los levantes de espada, martillo, puñal, arco, hacha y maza también aturdieron; el levante de daga de espadachín hizo daño sin aturdir. En la llave posterior de espada y de arquera se midió el agarre antes del derribo: contra Nak la vida bajó en el cuadro 3, y la caída empezó en el **159** y el **125** respectivamente, al soltarlo.
- **Caos.** La onda terrestre del tercer martillazo dejó en pie al dragón. Al apuntar a los pies, el abanico de hielo del mago tumbó a los 29 rivales. Contra el gólem de evento hizo 150 de daño en el cuadro 11 y el rival quedó libre en el 51. Las cinco flechas dañaron a los 29 tipos y dejaron de pie a Taurus, BlackTaurus y SoulCannon. Con la [carga del herrero](https://rakion.softnyx.com/Character/BlackSmith.aspx) de 0,75 s hubo caída en los 29 duelos. Contra Nak fue en el cuadro 70, con 2,40 m de desplazamiento. La ninja acertó cuatro veces con Fénix durante una sola caída del Nak, en los cuadros 25, 39, 52 y 65.
- **Daño contra personajes:** sin el bono de criatura, la carga de espada contra el maniquí de mago fue **24 + 24 + 24**, frente a **27 + 27 + 28** sobre Nak. La flecha simple Caos hizo **48** en cada uno de los diez maniquíes y **50** en cada una de las 19 criaturas, tanto en duelo como en formación con una sola línea de tiro libre. Los ceros de la tabla de derribos no implican cero daño.

**La víctima importa.** La misma Proyección conectó con Nak, Golem, el maniquí de mago y el de mago Caos en el cuadro 49. Quitó **53, 53, 45 y 45** de vida respectivamente; quedaron libres en los cuadros **113, 89, 143 y 87**. En seis Naks, la Proyección derribó a los puestos 1–5 y no alcanzó al 6. Un maniquí Caos puede reproducir una caída al recibir un golpe de personaje; el **jugador** transformado tiene otra ruta de recuperación y no cae por la cornada de Taurus. Estos ensayos no simulan PvP entre dos jugadores con mando.

**Cómo leer los resultados.** Cada evento tiene la forma `cuadro:vida_perdida:estado`. `golpe` es daño sin caída, retención ni aturdimiento medidos en ese cuadro. `suelo` es el estado de derribo y puede repetirse si otro golpe conecta mientras sigue en el suelo. `derribos` cuenta entradas distintas en ese estado. `interrupcion` es el primer cuadro en que el impacto o la llave cancela una preparación sembrada en la víctima pasiva. `libre` es el primer cuadro sin impedimento tras la última caída, retención o aturdimiento; `-1` indica que no ocurrió esa transición. El desplazamiento es horizontal, en metros. Un campo de eventos vacío significa que no se observó daño ni inmovilización en **esa** disposición. No demuestra inmunidad ni que la técnica carezca de efecto sobre el atacante o sus aliados.

![Informe del visor por rival en una formación de seis](informe-de-movimiento.jpg)

La vida del blanco de práctica se repone después de registrar cada cuadro; los daños simultáneos sobre un mismo cuerpo se suman en ese cuadro y la pérdida registrada no supera la vida disponible. Los blancos no tienen una reserva de armadura independiente como la del jugador. Los ensayos de abanico, aliados y oclusión se describen más abajo; por ejemplo, varios proyectiles del mismo lanzamiento no equivalen a varios derribos.

**Salto y puntería.** Las 377 pruebas de salto en duelo acertaron al menos una vez. En el visor, pulsa `I` en el cuadro 43 del salto con la mayoría de las armas. Con el Mago se usa el cuadro 40. La maza baja a la derecha, así que la demostración gira al mago 24° hacia la izquierda. Contra los gólems, ataca en el 25 para alcanzar el torso. Frente a Blazer, SkyBlazer y BlackBlazer, entra por el costado. Con los shurikens de la Ninja, la demostración retrocede cuatro metros antes del salto y ataca en el cuadro 57 con la mira puesta en el cuerpo. Puedes comparar los cuadros 0–57 con −/+ o con el eje horizontal del stick izquierdo. La pulsación temprana del cuadro 10 pasa por encima del Nak con el bastón. Cambiar altura, orientación, distancia o momento de soltar puede cambiar a quién alcanza.

**Para reproducirlo:** con `RAKION_TEST_V292` apuntando al directorio que contiene `ModelsSV.xfs` y `LevelsSV.xfs`, y una pantalla disponible, ejecutar `go test -timeout 40m -count=1 -v -run '^TestV292(EffectsByVictim|EffectsInFormation|IncomingAttacks|ChaosDamageByVictim)$' ./cmd/rakion`. Las líneas `MEDIDA;` contienen los datos del registro. Son entradas simuladas y mediciones de esta reconstrucción, no capturas del servidor original ni una prueba física del 8BitDo.

### Mina de CaloFF (etapa 40): golpe normal y separación de enemigos

Se cargó la etapa de campaña con sus oleadas e IA. Se dejó seleccionado un **Blazer de 100 HP** y se situó al jugador frente a un **Panzer de 35 HP**. Se pulsó una vez `I` con el arma principal; los cuadros se cuentan desde la pulsación (`0`) a 60 Hz. Son mediciones del cliente local con entrada simulada.

| Atacante | Cuadro de contacto | Vida restante del Panzer |
|---|---:|---:|
| Mago | 9 | 10 |
| Espadachín | 11 | 0 |
| Ninja | 5 | 10 |
| Arquera | 17 | 13 |
| Herrero | 13 | 2 |

Los cuatro impactos no letales reprodujeron `Struck_Left` de pie; el de espada agotó la vida y reprodujo `Die`. El Blazer permaneció en 100 HP en los cinco casos. La cifra superior corresponde a la selección; la barra y la pérdida de vida sobre el cuerpo identifican al alcanzado. [Ver el golpe de bastón en la mina, a cámara lenta](golpe-normal-mina-40-v292.mp4).

`TestV292MineBasicHit` comprueba también que los cuerpos vivos de la oleada no se superponen durante sus primeros siete segundos. `TestV292EnemySpacing` fuerza dos refuerzos en el mismo punto y una persecución en fila: el segundo Panzer rodea al primero; un cadáver o una criatura en otro piso no le cierran el paso.

### Técnicas de avance, Bendición y proyectiles

`I` = pulsar R1 / clic izquierdo; `D` = pulsar R2 / clic derecho. **Avance × 2** son dos toques de `W` o dos inclinaciones de stick/cruceta hacia delante. La ventana de 0,32 s entre entradas es local. `X` sigue siendo llave. Los recorridos indicados son de los clips en espacio libre; la colisión puede acortarlos.

| Arma principal | Avance × 2 + `I` | Avance × 2 + `D` |
|---|---|---|
| Bastón | Proyección: daño en la franja de hielo, derriba al alcanzado si tiene animación de caída. | Sin variante `Stab_R`. |
| Espada | Estocada con avance de 4,79 m; un contacto por víctima, derriba. | Corte de 2,96 m, aturde sin tirar al suelo. |
| Katana | Patada de 5,81 m; una ventana de contacto de los pies (0,250–0,483 s), derriba. | Prevención: hasta 4 m en 0,467 s. Sin daño; la protección abarca todo `Stab_R`. |
| Puñal de arquera | Estocada de 3,55 m. Una ventana de 0,250–0,483 s, derriba. | Sin variante `Stab_R`. |
| Martillo | Avance de 3,80 m. Tres ventanas (0,283; 0,483; 0,750 s); el derribo local corresponde a la última si conecta. | Un impacto a partir de 0,483 s, hasta 3,57 m de avance, derriba. |

**Medido contra el Nak.** Se reinició el blanco entre `I` y `D`. En solitario, Proyección, estocada, patada y puñal hicieron un contacto y derribaron. El martillo hizo tres y el Nak solo cayó en el tercero. Con `D`, la espada hizo un contacto y aturdió sin derribar; el martillo hizo uno y derribó. Prevención no hizo daño y un ataque entrante del Nak no descontó vida ni armadura hasta acabar el avance. En la formación de seis, con el primer puesto aliado, el martillo con `I` registró **0, 3, 3, 3, 3, 0** contactos por puesto; con `D`, **0, 1, 1, 1, 1, 1**. Son resultados de esa colocación.

**Bola de fuego del mago.** La [ficha de Softnyx](https://rakion.softnyx.com/Character/Mage.aspx) indica dos segundos de puntería. En el cliente local, equipa la maza con **Q**, mantén el botón derecho hasta completar la carga y suéltalo. Si sueltas antes, las llamas se separan sin dañar al blanco. Durante los tres segundos de recarga puedes usar el botón izquierdo para lanzar una bomba. [La guía de la etapa 12](guia-cliente-local.md#practicar-una-oleada-con-tu-clase) muestra el porcentaje de carga.

El mago de la IA usa las mismas entradas. Las [pruebas de arena](../cmd/rakion/battle_cast_test.go) comprueban el contacto de ambos proyectiles a diez metros, con las tres dificultades a 20, 30, 60 y 120 Hz. También verifican que una interrupción obligue a iniciar otra carga y que el rival veterano responda una sola vez al levantarse.

**Bendición.** La [ficha de Softnyx](https://rakion.softnyx.com/Character/Mage.aspx) indica luz para compañeros, destrucción por ataque enemigo y cuatro por ronda. La [guía de Todd Nguyen](https://gamefaqs.gamespot.com/pc/928755-rakion/faqs/40342), apartados *Moves* y *Attributes Points*, incluye al propio mago y relaciona la cantidad curada con Especial; `language.txt` v292 también agrupa Bendición con este atributo. Mantener `D` con bastón y soltar al completar la carga crea una luz. En el cliente base cura hasta **25 de vida**, sin reparar armadura; es una potencia local. Un aliado de tipo personaje o el propio mago herido la consume una vez. No la consumen enemigos, Cells ni personajes a vida completa. El impacto de un enemigo que alcanza la luz la destruye aunque no alcance al jugador. Recogerla o romperla no devuelve la carga.

**Ninja.** En forma normal, un toque del botón principal arroja tres estrellas en distintas direcciones. El tutorial `tutorial_ninja.txt` de la v292 permite disparar en movimiento. Mantener el botón repite la salva cada segundo. Los toques rápidos permiten cinco lanzamientos antes de recargar. Al cargar y soltar el botón secundario, la ninja salta 3,80 m hacia atrás en terreno libre. En la señal `HIT_Flag` de 0,550 s salen nueve proyectiles en tres filas. La guardia frontal detiene el abanico normal y reduce a la mitad el daño del cargado. [Ver la mira, los impactos y las fuentes](ninja-controles-v292.md#cómo-revisar-los-shurikens).

**Daño directo en Caos.** Contra un personaje con armadura, la triple Proyección, Fénix y las dos salvas de nueve shurikens dañan la vida directamente. Si al mismo tiempo llega un ataque ordinario, se aplica la protección a esa parte. La guardia frontal bloquea la doble salva. Fénix la atraviesa. La protección de la ninja termina al desactivarse `NoDamage_Switch`. Su giro avanza 2,72 m en 2,30 s. Los contactos ocupan el intervalo 0,417–1,117 s y se muestrean cada 0,22 s en esta versión.

**Botón secundario a corta distancia.** Con daga, hacha y arco, un toque ejecuta un golpe corto. Con shuriken se distingue el toque de la carga al soltar. La maza del mago conserva el disparo de fuego. Un corte corto respeta la guardia frontal, las paredes, la posición del cuerpo y la ventana de contacto. Admite un ajuste de dirección de 8° y un desplazamiento adicional máximo de 10 cm. En Duelo en PC se ensayaron 126 combinaciones de puesto, arma, ataque y frecuencia.

**Flechas.** En forma normal mantener `I` tensa y soltar dispara. Como indica `tutorial_archer.txt`, la flecha tarda en llegar: puede fallar contra una víctima que se mueve y se detiene en el primer cuerpo o pared. La guardia frontal bloquea la flecha; en un impacto normal se usa `Struck_Range` si existe, sin asignarle automáticamente una incapacidad para actuar. En Caos, mantener `I` repite el tiro rápido y mantener `D` y soltar produce las cinco flechas de Juicio separadas 5°. Las fichas española e inglesa discrepan sobre la reacción del tiro rápido; no se deduce un derribo de la animación.

En una segunda formación se colocaron tres Naks a 8 m, cada uno en una trayectoria distinta. Los tres recibieron la primera salva; el Nak detrás del centro y el aliado no recibieron daño. Se verificó con el abanico normal, las salvas Caos y Juicio. Para el arco normal se comprobó además que **apuntar** a un herrero en guardia no activa la reacción ni el sonido de bloqueo: se activan al llegar la flecha.

**Impactos entrantes.** `TestV292IncomingAttacks` enfrenta las cinco clases, normales y Caos, a las 18 criaturas con IA de etapa. La tabla cuenta fotogramas a 60 Hz **desde que la IA empieza a preparar el ataque hasta el contacto**. Vida y armadura son pérdidas reales del jugador con armadura inicial; la guardia frontal anula ambas. Dar la espalda manteniendo guardia deja pasar el golpe. Salir 4 m lateralmente de la zona fijada durante la preparación hace que falle; no es una medición de la velocidad mínima para esquivarlo.

| Atacante | Ataque ensayado | Fotograma | Vida / armadura | Efecto al conectar |
|---|---|---:|---:|---|
| Taurus, BlackTaurus | `Attack_01` | 52 (0,87 s) | 8 / 8 | Lanza y derriba a las cinco clases normales. Las cinco Caos reciben daño sin entrar en caída. |
| Blazer, SkyBlazer, BlackBlazer | `Attack_01` | 55 | 6 / 6 | Empujan sin derribar. |
| Nak, BloodNak | `Shoot_Poison` | 49 | 1 / 1 | Daño sin derribo. |
| Panzer, AssultPanzer, BlackPanzer | `Attack_01` | 33 | 2 / 1 | Daño sin derribo. |
| Crossbow, Longbow, BlackCrossbow | `Attack_01` | 55 | 2 / 1 | Daño sin derribo. |
| Golem, IronGolem | `Attack_01` cerca; `ThrowStone` lejos | 70 ambos | 14 / 14 | Ni el puño ni la piedra derribaron. |
| Dragon | `ShootFlame_Sky` | 85 | 6 / 6 | Daño sin derribo. |
| IceWind | `Attack_01` | 76 | 5 / 5 | Daño sin derribo. |
| SoulCannon | `Attack_01` | 55 | 5 / 4 | Daño sin derribo. |

**Clic durante la reacción.** En el cliente local, cuando un golpe recibido en tierra inicia `Struck_Left`, se puede caminar para salir del alcance. El ataque básico en preparación se interrumpe. Ni pulsar repetidamente, ni mantener y soltar el botón, ni intentar cambiar de arma acortan el clip o reservan un ataque para después. Un segundo impacto sí reinicia la reacción. Con arma principal se midieron **0,767 s en las cinco clases normales y 0,367 s en Caos**; el reloj usa el clip del arma equipada. Es una regla del cliente, no una medición del servidor histórico.

En la mina 40, el Panzer alcanzó a la ninja justo después de que iniciase `Swing_1`: **130 → 128 de vida y −1 de armadura**. Alternar pulsación y liberación cada cuadro durante la retirada no hizo daño al Panzer; una nueva pulsación al acabar sí inició otro ataque. El cuerno de Taurus tiene otra regla: en forma normal, pulsar el botón de contraataque durante la caída reserva el levante ofensivo, sin adelantarlo. Ni un bloqueo frontal válido ni un golpe esquivado inician la reacción.

Son **800 ensayos de ataque** (20 ataques × 10 formas de jugador × 4 defensas). El gólem de evento y los diez maniquíes se observaron tres segundos en su modo pasivo por forma. La opción **Duelo con criatura** activa por separado las 19 entradas de la galería, con sus propios valores de arena.

**Revisión de efectos:** los básicos, salto y remates están desglosados más abajo por clase. La guardia especial usa su ventana propia; Tornado expulsa sin quitar vida. `X` sujeta a un blanco válido e interrumpe su ataque; no sujeta a quien esté fuera del volumen de agarre. Las rodadas de levante protegen sin infligir daño; el levante ofensivo tiene su propia fila por arma. Las pruebas nuevas miden carga, liberación, contactos del Nak y filtrado de aliados; se recorren los 29 tipos de blanco tanto solos como en formaciones. Los tiempos del servidor original, los coeficientes no documentados y la sensación con el mando físico siguen sin certificarse.

### Derribo y levante: investigación de las cinco clases

`I` = clic izquierdo / R1; `D` = clic derecho / R2. En forma normal, las fichas describen **un ataque de levante por arma**, no dos intensidades seleccionables con los botones. La tabla distingue quién provoca la caída de qué hace la víctima al levantarse:

| Clase | Ejemplos de técnicas que derriban al rival según Softnyx | Levante con arma principal | Levante con secundaria |
|---|---|---|---|
| [Espadachín](https://rakion.softnyx.com/Character/Swordsman.aspx) | Tercer corte de `I+I+I`, salto con espada, Corte del cielo. `I+I+D` aturde de pie. | Espada: giro que aturde. La ficha española dibuja `D`; la [inglesa reproducida en Rakion Wiki](https://rakion.fandom.com/wiki/Swordsman) indica `I`. Sin confirmar la entrada exacta del ejecutable v292. | Daga: `I`, giro; la ficha española no especifica la reacción. |
| [Ninja](https://rakion.softnyx.com/Character/Ninja.aspx) | Cuarto corte normal, explosión de `I+I+I+D`, patada aérea y Poder de explosión. El salto con katana no lleva etiqueta de derribo. | `I`: desaparece y reaparece con una explosión que derriba. | Shuriken: `I`, misma descripción y derribo. |
| [Arquera](https://rakion.softnyx.com/Character/Archer.aspx) | Salto con puñal, estocada frontal, carga de tres cortes y giro aéreo. | Puñal: `I`, giro que aturde. | Arco: `I`, golpe cercano que aturde; no es un disparo. |
| [Herrero](https://rakion.softnyx.com/Character/BlackSmith.aspx) | Segundo golpe de `I+I` o `I+D`, salto con martillo, avances y giro de martillo. | Martillo: `I`, giro que aturde. | Hacha: `I`, giro que aturde. |
| [Mago](https://rakion.softnyx.com/Character/Mage.aspx) | Proyección lanza por el aire; Tornado expulsa y derriba. El salto con bastón no lleva etiqueta de derribo. | Bastón: `I`, giro que derriba. | Maza: `I`, giro que aturde. |

**Opciones al estar en el suelo.** Medidas del primer al último cuadro en los cinco esqueletos normales de `ModelsSV.xfs`, a velocidad de clip. La caída frontal ordinaria (`Struck_FrontDown`) mide 1,233 s y la posterior (`Struck_BackDown`) 1,067 s; hay reacciones específicas contra pared y por tipo de golpe. Eso no determina en qué cuadro el servidor aceptaba una orden.

| Salida | Desplazamiento y contacto v292 | Daño recibido: qué indica el modelo |
|---|---|---|
| Levantarse sin dirección (`Rise`) | 0,333 s, sin ventana de golpe. 0 m salvo la arquera con puñal (`Dirk_Rise`), que avanza 0,25 m. | `NoDamage_Switch` abarca el clip en ninja, arquera, herrero y mago. En el `Rise` del espadachín no se detectó esa ventana. |
| Rodar hacia delante / atrás (`RollFront` / `RollBack`) | 0,567 s, +3 / −3 m de recorrido longitudinal del clip en las cinco clases, sin ventana de golpe | `NoDamage_Switch` abarca ambas volteretas en las cinco clases. |
| Atacar al levantarse (`Swing_Rising`) | 0,633 s. El mago avanza 1,60 m de clip; los otros cuatro tienen 0 m netos. En espada, puñal, martillo y bastón, `HIT_Flag` está activo entre 0,050 y 0,317 s. En ninja no hay `HIT_Flag`: que exista `Dummy01_Switch` no fecha por sí solo el impacto de la explosión. | La protección marcada empieza en 0 y termina a 0,317 s para el herrero y a 0,383 s para los demás. La recuperación final queda fuera de la marca. |

La [guía de combate de BHJowy (2006)](https://gamefaqs.gamespot.com/pc/928755-rakion/faqs/45029) distingue salir rodando hacia el rival o alejándose y atacar al levantarse, con un intervalo en el que el rival puede responder si el golpe falla. Los `tutorial_*.txt` v292 enseñan `W`/`S` para desplazarse, pero no precisan si al caer había que tocar, mantener o pulsar dos veces, ni la prioridad de dirección + ataque. No se identificó un clip de voltereta lateral en esos cinco esqueletos. La orden local `B` / `S+B` estando de pie no demuestra cuál era la orden original desde el suelo. Los esqueletos Caos examinados no contienen esos mismos clips de levante; no confundir técnicas parecidas en Caos o de clase avanzada con la salida normal.

**Daño causado.** En `DataSetup.xfs → datasetup/language.txt`, las entradas 476–477 agrupan «Basic consecutive blows / (rising attack)»; 480–481 describen por separado los especiales y 484–485 el porcentaje adicional contra criaturas. La [guía de ninja de 2006](https://gamefaqs.gamespot.com/pc/928755-rakion/faqs/41346) también clasifica su explosión de levante como básica. Que el control sea `D` no convierte el movimiento en una carga. «Retraso 1» indica qué respuesta tiene el contrario, no un punto de daño ni un segundo de aturdimiento. No se ha establecido el coeficiente de vida/armadura por víctima de la v292, ni un multiplicador por dirección. Las ventanas de animación tampoco miden por sí solas la invulnerabilidad efectiva del servidor.

**Criaturas como atacantes.** Inventario de las 19 entradas de criatura de la sala; varias comparten modelo. Una reacción `Struck_*` describe lo que le pasa a **esa criatura al recibir** un ataque. Para saber si su ataque tira **al jugador** hace falta evidencia de ese impacto. La [guía de criaturas de 2007](https://www.supercheats.com/pc/walkthroughs/rakion-walkthrough04.txt) y la [descripción de Taurus y Golem](https://strategywiki.org/wiki/Rakion:_Chaos_Force/Gameplay) permiten distinguir estos casos:

| Criaturas de práctica | Ataque o efecto identificado; límite de lo comprobado |
|---|---|
| Nak, BloodNak | `Shoot_Poison`: veneno. No se documenta que cada impacto derribe. El Nak sí tiene caída y `Rise_Front` como víctima. |
| Panzer, AssultPanzer, BlackPanzer | Lanza; modelos con `Attack_01` y `Attack_02`. Sin asociación confirmada entre cada estocada y la caída del jugador. |
| Crossbow, BlackCrossbow, Longbow | Modelos con dos ataques y levantes frontal/posterior como víctimas. Un proyectil que interrumpe no demuestra por sí solo un derribo. |
| Blazer, SkyBlazer, BlackBlazer | La bola del Blazer base empuja según la guía, que exceptúa al Golem. No precisa si el jugador acaba en el suelo ni si cada variante conserva ese efecto. |
| Golem, IronGolem, Golem de evento | Puño a corta distancia y piedra a larga; `ThrowStone` es un clip distinto. La resistencia al empuje descrita para el Golem como víctima no establece si el puño o la roca derriban al jugador. |
| Taurus, BlackTaurus | Embestida y cornada del Taurus base; la cornada lanza al rival. En el cliente local, `Attack_01` de ambas variantes derriba a héroes normales. |
| IceWind | Modelo propio con dos ataques. Su ataque local tiene un alcance de 6 m, prepara durante 1,25 s y no lanza al jugador. |
| Dragon | Llama aérea/terrestre en el modelo; la guía también describe la garra. No hay confirmación de caída por cada contacto de fuego. |
| SoulCannon | La guía distingue impacto directo del proyectil y explosión tras el rebote. No establece que ambos derriben. |

**Contraste adicional.** La [tabla de Rakion SEA de PlayPark (2024)](https://rakionsea.playpark.com/pre-registration-my) distingue explícitamente botón derecho con espada y botón izquierdo con daga, igual que los iconos de Softnyx en español. Ambas describen el giro con daga sin prometer aturdimiento. Es una corroboración del control elegido, no una prueba directa del ejecutable de 2008. La [ficha comunitaria de Taurus](https://rakion.fandom.com/wiki/Taurus_(Original)) marca tanto `Charge` como `Launch` con derribo y distingue el lanzamiento de la cornada. La [guía de Xtowers de 2006, §5.2.d](https://trcrakion.proboards.com/thread/179/xtowers-archer-guide) aconseja incluso salir detrás del espadachín tras una caída; no detalla la secuencia de teclas. No apareció un coeficiente histórico verificable de daño.

**Implementación y comprobación en forma normal.** Tras el golpe hostil de Taurus el jugador pierde vida/armadura, sale del suelo y cae según el lado del atacante. La guardia frontal o una ventana de protección impiden ese impacto. El Nak hace daño sin derribo y la bola del Blazer empuja. No se asignó derribo a la piedra del Golem por analogía con la cornada. En la sala, `/derribo` y `/derribo atras` simulan las dos caídas sin daño, contra el blanco actual o en `/grupo`. Esto permite repetir la recuperación sin convertir los blancos de prueba en atacantes.

- Sin dirección: levante en el lugar. Mantener `W`/`S` (adelante/atrás), `A`/`D` (izquierda/derecha) o el stick hasta el fin de la caída elige la voltereta; no requiere `B`. Los laterales reutilizan `RollFront` girado 90°, con hasta 3 m de recorrido relativo al personaje y sin golpe. En diagonal se elige el eje dominante; en empate, adelante/atrás. Un toque del ataque correcto reserva el contraataque y tiene prioridad sobre la dirección. La adaptación lateral y estas prioridades son locales.
- El golpe usa la ventana del clip, las partes del blanco, la visibilidad y un solo contacto por víctima. La explosión de ninja, sin `HIT_Flag`, se sincroniza localmente con la reaparición al terminar `Dummy01_Switch`. La invulnerabilidad termina según `NoDamage_Switch`, incluso cuando aún no se ha recuperado el control. El alcance radial de 1,6 m y la fuerza de 35 a 100 de Básico son valores del cliente.
- `TestV292Recovery`: cinco clases × dos armas × 29 blancos, primero el Nak, individualmente y en grupos de seis. Daño por víctima alcanzada, en orden **Nak / blanco de personaje**: mago **25 / 21**, espadachín **36 / 32**, ninja **25 / 25**, arquera **22 / 21**, herrero **33 / 28**. Los dos slots hacen el mismo daño en esta implementación; sí puede cambiar la reacción. El ensayo con enemigos comprueba el impacto del Nak, la guardia ante Taurus, el lanzamiento y la diferencia entre recibir un impacto al comenzar el contraataque y otro durante su recuperación vulnerable. Pendiente la comprobación física con el 8BitDo.

### Revisión de movilidad por clase

En Movimiento libre, la [simulación de las cinco clases](mando-simulado-v292.png) terminó con ocho ejercicios superados por clase. Se repitió en los perfiles moderno y clásico, con 80 ejercicios en total. Al volver a la entrada física, el contador de cada clase seguía en cero.

**Prueba de mando** se abre con **7** en Movimiento libre. `TestV292PadTrial` pasó 480 comprobaciones simuladas de los dos perfiles de control, las cinco clases, dos ajustes de zona muerta y 30, 60 y 120 Hz. En otra prueba, `TestV292PadSignals` envió los ejes y botones a raylib en los cuatro puertos virtuales y completó 1.920 comprobaciones con la demostración desactivada. `TestV292SplitSignals` comprobó guardia, salto, giro con avance y ataque simultáneos en Cage y en la etapa 19. También verificó la reasignación de mandos tras una desconexión. La prueba de hardware con un 8BitDo sigue pendiente en las filas «En sala». [Cómo comprobar el mando](guia-cliente-local.md#ajustar-y-comprobar-un-mando).

| Qué se revisa | Ninja | Espadachín | Arquera | Herrero | Mago |
|---|:---:|:---:|:---:|:---:|:---:|
| Animación: los pies se apoyan por turnos al caminar, forma normal | ✅ | ✅ | ✅ | ✅ | ✅ |
| Animación: los pies se apoyan por turnos al caminar, forma Caos | ✅ | ✅ | ✅ | ✅ | ✅ |
| Animación: la carrera normal alarga la zancada sin desplazar la punta del pie apoyado | ✅ | ✅ | ✅ | ✅ | ✅ |
| En sala: al soltar el stick izquierdo, se detiene sin deriva | ☐ | ☐ | ☐ | ☐ | ☐ |
| En sala: camina al inclinar un poco el stick y alcanza la velocidad habitual del perfil al llevarlo al máximo | ☐ | ☐ | ☐ | ☐ | ☐ |
| En sala: L3 en movimiento activa la carrera extra; otro clic devuelve el control de velocidad a la inclinación | ☐ | ☐ | ☐ | ☐ | ☐ |
| En sala: al parar de correr y volver a mover el stick, arranca caminando | ☐ | ☐ | ☐ | ☐ | ☐ |
| En sala: el botón frontal inferior (A de Xbox / × de PlayStation) salta en reposo y en movimiento | ☐ | ☐ | ☐ | ☐ | ☐ |
| En sala: mantener L1 (LB) activa la guardia y soltarlo la desactiva | ☐ | ☐ | ☐ | ☐ | ☐ |
| En sala: R1 (RB) ejecuta el ataque principal del arma equipada | ☐ | ☐ | ☐ | ☐ | ☐ |
| Animación: R1 → R1 enlaza los dos primeros golpes del arma principal sin pasar por reposo (forma normal) | ✅ | ✅ | ✅ | ✅ | ✅ |
| En sala: responde bien al girar y cambiar de dirección con la cámara en movimiento | ☐ | ☐ | ☐ | ☐ | ☐ |

**Cómo repetir la revisión:** abre `bin/rakion -practica-libre`, usa **F3** para cambiar de clase y compara los pasos sobre la cuadrícula de 25 cm. **L3** es el clic del stick izquierdo. Para revisar la deriva, deja ambos sticks en reposo después de soltar el izquierdo y comprueba que las coordenadas no cambien.

La ninja normal usa el avance original del arma a cualquier inclinación del stick: `Katana_MoveForward` o `Shuriken_MoveForward`. La velocidad del mando regula el ritmo de reproducción.

El archivo original `ModelsSV.xfs → modelssv/players/ninja/standard/01_body/body_00/ninja.ba` contiene avances de 16 fotogramas con katana y shuriken. No se encontró un ciclo separado de caminata normal en los archivos BA de la ninja. `Range_Shoot_Run` es un lanzamiento en movimiento.

### Pasos al apuntar

[Ver la comparación a media velocidad](pasos-al-apuntar-v292.mp4) en Cage. Cada capítulo muestra el mismo movimiento antes y después del ajuste. Las líneas de abajo indican cuánto se eleva cada tobillo con respecto a la animación de puntería en reposo.

Al completar una zancada larga, el personaje mantenía el pie rezagado a ras del suelo. Ahora desplaza el peso y flexiona esa rodilla. La elevación se limita al 8 % de la longitud de la pierna y disminuye en los pasos cortos. La ninja conserva el lanzamiento en carrera de su propia animación.

Para medir el deslizamiento se sumó el recorrido horizontal de ambos tobillos y se calculó qué parte correspondía a una elevación inferior a 1 cm respecto de la pose de referencia. En 16 segundos de marcha en ocho direcciones a 60 Hz se obtuvo lo siguiente.

| Clase | Antes | Con el ajuste |
| --- | ---: | ---: |
| Mago | 89,4 % | 6,4 % |
| Espadachín | 25,5 % | 3,9 % |
| Arquera | 22,8 % | 5,6 % |
| Herrero | 16,0 % | 5,8 % |

`TestV292AimStepClearance` incluye también giros en el sitio, giros en marcha, paradas y arranques a 30, 60 y 120 Hz. En los 53.760 cuadros, la proporción total de recorrido cerca del suelo pasó del 57,9 % al 9,3 %. Se conservan los dos apoyos alternos y siempre queda un pie cerca del suelo.

La elevación adicional es visual. Los impactos se calculan con la pierna en su postura de apoyo, también durante un cambio de animación. `TestV292AimStepContacts` comprueba la transición y la restauración al revisar una jugada. En la etapa 7 de la arquera se compararon los 3.821 cuadros con la partida anterior. Coincidieron las entradas, la puntería, los enemigos, los impactos y el resultado de 45 bajas, 45 de vida y 480 CP.

### El arco de la arquera

En Caos, el arco seguía a la mano que tensa la cuerda y retrocedía junto con ella. Ahora la arquera lo sujeta con la izquierda (`L_Weapon`) en ambas formas. En la forma normal, `Weapon02_ON` sitúa la flecha en la mano derecha hasta el disparo. El equipo de Caos de la v292 no incluye un modelo separado de esa flecha.

[Compara el disparo rápido y el múltiple a cámara lenta](arco-caos-v292.mp4). Fíjate en la empuñadura mientras la mano derecha retrocede y vuelve a abrirse.

`TestV292BowGrip` comprueba 260 posturas, con 13 muestras en cada una de las 8 animaciones normales y las 12 de Caos. Cubre los pasos, el giro, el salto y las fases de tensar, esperar y disparar (`Range_Draw`, `Range_Standby` y `Range_Shoot`), incluidas las variantes `_R` de Caos.

## Clic izquierdo / R1: arma principal, forma normal

Las fichas de Softnyx dan el número de clics y el efecto del remate. Los tiempos son segundos desde el inicio de **cada clip** de `ModelsSV.xfs`, antes de aplicar la velocidad de ataque. En los 13 clips terrestres hay una sola ventana `HIT_Flag` por pulsación. Un rival puede recibir daño una sola vez durante esa ventana. El daño de la tabla es **del cliente local**, contra un blanco de práctica.

| Clase y guía | Pulsaciones | Ventanas de impacto en orden (s) | Enlace `KEY_Flag` (s) | Daño por golpe | ¿Derriba el último R1 en tierra? |
|---|---:|---|---|---:|---|
| [Espadachín · espada](https://rakion.softnyx.com/Character/Swordsman.aspx) | 3 | 0,183–0,283 / 0,150–0,250 / 0,417–0,550 | 0,683 / 0,317 | 36 | Sí |
| [Arquera · puñal](https://rakion.softnyx.com/Character/Archer.aspx) | 2 | 0,283–0,417 / 0,050–0,183 | 0,517 | 22 | No |
| [Herrero · martillo](https://rakion.softnyx.com/Character/BlackSmith.aspx) | 2 | 0,217–0,350 / 0,150–0,283 | 0,783 | 33 | Sí |
| [Mago · bastón](https://rakion.softnyx.com/Character/Mage.aspx) | 2 | 0,150–0,283 / 0,117–0,250 | 0,450 | 25 | No |
| [Ninja · katana](https://rakion.softnyx.com/Character/Ninja.aspx) | 4 | 0,083–0,183 / 0,150–0,283 / 0,283–0,417 / 0,317–0,483 | 0,483 / 0,517 / 0,717 | 25 | Sí |

**I, D: remate alternativo de espada y martillo en tierra.** Tras el primer clic izquierdo (R1), pulsa el derecho (R2) dentro de la ventana del combo. Al soltarlo se confirma el remate, incluso si la ventana acaba de cerrarse. Si mantienes R2 hasta que empieza la animación de carga, la carga toma prioridad. La ficha española de Softnyx repite el icono izquierdo en estas variantes; la [ficha inglesa de espada](https://rakion.fandom.com/wiki/Swordsman) y las guías del herrero de [Raij (2005)](https://gamefaqs.gamespot.com/pc/928755-rakion/faqs/38458) y [BHJowy (2006)](https://gamefaqs.gamespot.com/pc/928755-rakion/faqs/45029) distinguen izquierdo → derecho. El cliente reproduce `Swing_1` y `Swing_2_R`: un contacto por clip y víctima. Con la espada, el corte vertical tiene contacto entre 0,150 y 0,283 s; con el martillo, el golpe descendente entre 0,483 y 0,650 s. Solo el remate de martillo derriba. `TestV292RightFinishers` comprueba el daño individual y en formación de seis con cada modelo de práctica, además del fallo a distancia y la diferencia entre toque y carga.

**Movimiento y control.** Con el stick suelto se aplica el tramo activo de `TRANS_Root`, limitado por terreno y cuerpos. Un fotograma con `TransLock_Switch` apagado no empuja al personaje: en el primer R1 de la arquera eso elimina un retroceso espurio de 0,66 m al sacar el puñal. El segundo corte avanza unos 1,42 m en espacio libre. La espada, el martillo y el bastón conservan el avance de sus clips; la ninja mantiene la retirada del cuarto corte. Una pulsación temprana puede acortar el recorrido del corte anterior. Si tras una retirada la demo necesita acercarse al blanco, vuelve caminando.

**I, I, D: remate alternativo de espada y katana.** Dos R1 y un toque de R2 (o izquierdo, izquierdo, derecho) seleccionan `Swing_1 → Swing_2 → Swing_3_R`. Cada clip tiene una sola ventana de daño por víctima. En el remate de espada va de 0,650 a 0,817 s; atraviesa la guardia frontal e interrumpe al rival sin derribarlo. En el de katana va de 0,783 a 1,217 s; respeta la guardia y la ninja conserva la dirección del ataque al recuperar la postura. Contra un Nak en la sala: espada **36 + 36 + 36**; katana **25 + 25 + 25**. En la formación de seis Naks, ambas clases alcanzaron las posiciones `12345/123456/123456` en estos tres golpes. `TestV292ThirdRightFinishers` comprueba las 29 clases de blanco individualmente y en grupo, además de una secuencia rápida, la carga mantenida, la guardia frontal y el fallo a distancia.

En las cinco clases, el stick izquierdo o WASD elige la dirección al empezar cada corte; con el stick suelto se apunta con la cámara. Durante ese corte solo se puede corregir hasta 8° a cada lado del rumbo inicial, a 45°/s. El siguiente golpe admite una dirección nueva. Se conserva el avance o la retirada de la animación; el deslizamiento adicional se limita a 10 cm por golpe completo. Saltar cancela el corte y la entrada pendiente; un nuevo R1 inicia `Swing_Jumping`. La guía distingue los ataques de salto: derriban los de espada, puñal y martillo; no marca derribo para katana ni bastón.

**Recuperación del R1 aéreo.** En suelo llano, `Swing_Jumping` ya incluye la recuperación: el personaje vuelve a la postura del arma sin reproducir un segundo aterrizaje. Si el golpe acaba durante una caída larga, pasa a la pose de descenso hasta tocar suelo. Se comprobaron ambos recorridos en las cinco clases, además del apoyo de ambos pies en reposo con las dos armas. En la arquera, `Choice_Idle00` eleva la punta izquierda unos 15 cm; esa pose corresponde al visor. En partida se usan `Dirk_Stand` y `Bow_Stand`.

**Contacto y efectos.** `BLADE_Flag` regula la estela. Al conectar se activan `hiteffect/hit00` y `action/hit02`. Al bloquear cambia el destello y suena `action/hit_guard01`. El arma muestra las señales de fuego, chispas, rayo y energía del BA. En el tercer golpe de espada el rayo ya está activo al empezar. En el cuarto de katana aparece después del contacto. Estos efectos siguen al arma incluso cuando falla. `TestV292WeaponSignals` recorre 122 pulsos en 61 clips. Las señales visuales y las ventanas de daño se evalúan por separado.

**Verificación.** `TestV292NinjaTargets` y `TestV292OtherPrimaryTargets` prueban cada prefijo del combo contra los 29 blancos, el enlace temprano y tardío, el daño, sonido y reacción por impacto, un combo fuera de alcance y la guardia por delante y detrás. La demo contra el Nak comprueba dos cadenas, incluyendo caída y levante cuando corresponde. Las pruebas de control redirigen cada golpe a un rival distinto, cambian de orientación con la cámara y saltan desde cada eslabón. La valoración física con el 8BitDo sigue en las filas «En sala».

**Ninja normal · katana:** el enlace **R1 → R1** queda aprobado como referencia. Si la segunda pulsación llega pronto, se guarda y `Swing_2` empieza en el marcador `KEY_Flag` de `Swing_1` (0,48 s), sin esperar al final del corte (0,83 s). Si llega después del marcador, durante la recuperación, el segundo corte arranca en esa pulsación.

**Al revisar otra clase:** usar los tiempos y las poses de su propia arma. En `bin/rakion -practica`, probar una doble pulsación rápida y otra tardía: la segunda debe registrarse una sola vez, sin una pose de reposo ni un salto del arma entre golpes. Comprobar también que un solo R1 no encadena otro ataque, y que el daño coincide con el contacto. Anotar el arma y el resultado antes de marcar la clase.

### Ninja con katana contra cada blanco (v292)

`TestV292NinjaTargets` coloca a la ninja frente al blanco, con 3 cm entre sus volúmenes de movimiento. Prueba por separado una, dos, tres y cuatro pulsaciones de R1. Comprueba qué clips se reproducen (`Swing_1` a `Swing_4`), qué corte descontó vida, el daño individual y que el esqueleto del rival se movió durante su animación `Struck_…`. A cuatro pulsaciones corresponden cuatro impactos de 25 (100 en total); fuera de alcance se reproduce la misma cadena sin impactos. Son pruebas automáticas en la sala, independientes de la valoración con el mando.

| Blancos de práctica | R1: 25 | R1 × 2: 50 | R1 × 3: 75 | R1 × 4: 100 | Reacción por impacto |
|---|:---:|:---:|:---:|:---:|:---:|
| Nak, BloodNak | ✅ | ✅ | ✅ | ✅ | ✅ |
| Panzer, AssultPanzer, BlackPanzer | ✅ | ✅ | ✅ | ✅ | ✅ |
| Blazer, SkyBlazer, BlackBlazer | ✅ | ✅ | ✅ | ✅ | ✅ |
| Golem, IronGolem, Golem de evento | ✅ | ✅ | ✅ | ✅ | ✅ |
| Taurus, BlackTaurus, IceWind, Dragon | ✅ | ✅ | ✅ | ✅ | ✅ |
| Crossbow, BlackCrossbow, Longbow, SoulCannon | ✅ | ✅ | ✅ | ✅ | ✅ |
| Ninja, Espadachín, Arquera, Herrero y Mago (cada uno normal y Caos) | ✅ | ✅ | ✅ | ✅ | ✅ |

En la sala de pruebas, `/blanco` lista los nombres; por ejemplo, `/blanco nak`, `/blanco ninja` y `/blanco ninja-caos`. Con la katana, la demostración repite los cuatro R1; **Y** devuelve el control. El contador muestra el último daño y luego el blanco recupera vida para repetir la prueba.

## Clic derecho / R2: revisión del cargado del arma principal normal

**Pasos de la carga en suelo libre (v292).** La arquera avanza 0,38 m durante `Swing_Draw`. Al soltar, el avance neto de `Swing_Shoot` es de 2,14 m con espada, 3,01 m con katana, 2,09 m con puñal y 2,24 m con martillo. Se aplican también los pequeños retrocesos en su fotograma. El bastón no tiene desplazamiento propio y mantener la postura lista no repite el paso. Los recorridos pueden acortarse al chocar con paredes o rivales.

Los números de esta primera revisión son **históricos**, anteriores a los radios actuales, al cargado de tres cortes y a Bendición. Hoy el bastón cargado hace **cero daño** desde cualquier dirección. La [comparación con los radios ajustados](practica-en-grupo.md) añade seis rivales simultáneos.

`TestV292ChargedTargets` mantiene y suelta R2 en la sala con los modelos v292. Para cada clase y blanco se mide el daño de frente a distancia de contacto, dando media vuelta sin mover el blanco, a 16 m adicionales, con un toque corto y con media carga. Se prueba además la guardia frontal del herrero y una oleada con dos hostiles cercanos, un aliado y un hostil distante seleccionado. Son 730 ensayos individuales y 5 de grupo a 60 Hz. No es una prueba física del mando. Un fallo de frente describe esa postura y separación; no demuestra inmunidad del blanco.

| Clase | De frente (de 29) | De espaldas (de 29) | Daño por contacto local | Blancos sin daño de frente |
|---|---:|---:|---:|---|
| Herrero | 29 | 29 | 96 | Ninguno |
| Ninja | 26 | 12 | 65 | Golem, IronGolem, Golem de evento |
| Espadachín | 24 | 11 | 82 | Nak, BloodNak, Crossbow, BlackCrossbow, mago normal |
| Arquera | 23 | 7 | 81 | Nak, BloodNak, Golem, IronGolem, Golem de evento, mago normal |
| Mago | 0 | 5 | 76 solo al conectar | Todos |

**Cómo se obtuvo la tabla histórica.** La versión medida solo abría la primera de las tres ventanas `HIT_Flag` de las hojas; por eso registraba un impacto como máximo. Con bastón usaba la geometría del arma pese a no existir ventana de golpe. De ahí los cinco contactos por la espalda. Esos resultados no describen Bendición ni el cargado actual. El martillo mantiene una onda única de 3,5 m (la ficha indica 2,5 m).

**Controles.** Ningún toque corto, carga incompleta o blanco distante recibió daño. En guardia frontal, el herrero recibió las cuatro cargas ofensivas. En la oleada esas cuatro dañaron a los dos hostiles próximos con una sola liberación, sin tocar al aliado ni al blanco distante seleccionado. El mago no dañó a ninguno en esa disposición.

### ¿Qué golpe del cargado derriba?

**Regla actual del cliente local:** se evalúan los tres cortes de espada, puñal y katana; el tercero derriba cuando conecta. Frente a un solo Nak y a cada uno de los diez héroes de práctica, una carga completa dio tres impactos. Contra Nak: espada 27 + 27 + 28; katana 21 + 22 + 22; puñal 27 + 27 + 27. Contra un personaje: espada 24 + 24 + 24; katana 21 + 22 + 22; puñal 26 + 26 + 26. Cada corte se deduplica por víctima; no se triplica el daño total de la carga. En modelos sin caída direccional se usa su reacción `FallDown` o `Struck_DownSlide`. Los conteos de un único impacto que figuran en esta revisión son históricos, anteriores a esta corrección. [Resultados actuales contra uno y seis](practica-en-grupo.md).

Con arma principal y forma normal, mantener R2 y soltarlo es **una sola orden**. Los cortes sucesivos que se ven al soltar no son pulsaciones R1. Los tutoriales v292 de espada, puñal, katana y martillo (`DataSetup.xfs`, `leveldata/tutorial_*.txt`) dan por acertado `Swing_Shoot` contra el muñeco; esa condición no identifica el corte que lo tumba.

| R2 normal | Contactos posibles en la animación v292 (segundos desde que empieza `Swing_Shoot`, antes del ajuste de velocidad) | Qué documenta Softnyx |
|---|---|---|
| [Espada](https://rakion.softnyx.com/Character/Swordsman.aspx) | 0,117–0,250; 0,517–0,650; 1,083–1,283 | Tres cortes, ignora defensa y derriba. No identifica el corte del derribo. |
| [Puñal](https://rakion.softnyx.com/Character/Archer.aspx) | 0,017–0,117; 0,317–0,450; 1,017–1,183 | Tres ataques, ignora defensa y derriba. No identifica el corte del derribo. |
| [Katana](https://rakion.softnyx.com/Character/Ninja.aspx) | 0,017–0,150; 0,517–0,650; 0,883–1,083 | Asalto ignora defensa y derriba. No identifica el corte del derribo. |
| [Martillo](https://rakion.softnyx.com/Character/BlackSmith.aspx) | 0,083–0,317 | Un golpe al suelo con daño alrededor, sin marca de derribo. El segundo **R1** y el giro de **ambos botones** sí llevan esa marca. |
| [Bastón](https://rakion.softnyx.com/Character/Mage.aspx) | Ninguna ventana de daño | Bendición recupera vida de compañeros. El hielo que derriba es **Proyección**, otro comando. |

`HIT_Flag` señala contacto del arma, no la reacción de la víctima. La [guía de ninja de 2006](https://gamefaqs.gamespot.com/pc/928755-rakion/faqs/41346) también describe el especial triple; ni eso ni los tres intervalos demuestran que un rival alcanzado **solo** por el primer, segundo o último corte caiga. Falta una observación de esos impactos aislados en el original para atribuir el derribo a un corte concreto.

**Medición histórica con el primer indicador de impactos.** En esa versión, que aún evaluaba solo la primera ventana, 185 de 730 ensayos registraron daño y reacción, 545 no registraron impacto y ninguno registró derribo por R2. El martillo cargado frente al Nak quitó 96 y el Nak siguió de pie. En práctica, el indicador sobre cada rival alcanzado muestra durante un segundo el daño de ese golpe y la vida que dejó antes de que el muñeco se rellenara.
