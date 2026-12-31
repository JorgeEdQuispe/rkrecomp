# Combates entre bots en el cliente local v292

[Registro interactivo](resultados-cpu-v292.html) · [80 peleas destacadas](recorridos-cpu-v292.html) · [Probar cuatro órdenes en Cage](ordenes-cpu-v292.html#9?t=2.5&p=3&z=1) · [5 vs 5 en Cage](cpu-v292.mp4) · [Guerra de gólems en Altar](cpu-altar-v292.mp4) · [Guerra de líderes en Snake](cpu-snake-v292.mp4) · [Todos contra todos en Gravity](cpu-gravity-v292.mp4) · [Controles del visor](guia-cliente-local.md#ver-pelear-a-la-cpu) · [Verificación del cliente](verificacion-cliente.md)

## Abrir una pelea del registro

En el [registro interactivo](resultados-cpu-v292.html), pulsa **Preparar → Copiar código** en la partida que te interese. En el juego, abre **Jugar**, resalta **Arena libre** con las flechas y pulsa **Ctrl + V**. Revisa la alineación. Con **Intro** empieza la pelea. Si cambias de idea, **Esc** vuelve a Modos. También puedes pegar un código breve como `equipos-72` directamente en el registro para consultar su resultado.

Si ya elegiste tu instalación v292, también puedes abrir una pelea desde la raíz del proyecto.

| Partida | Linux | Windows, desde PowerShell |
| --- | --- | --- |
| [Cinco contra cinco en Cage](resultados-cpu-v292.html#arena-1) | `./bin/rakion -ver-cpu arena-1` | `.\bin\rakion.exe -ver-cpu arena-1` |
| [Espada dorada en Altar](resultados-cpu-v292.html#arena-20) | `./bin/rakion -ver-cpu arena-20` | `.\bin\rakion.exe -ver-cpu arena-20` |
| [Líderes en Snake](resultados-cpu-v292.html#equipos-72) | `./bin/rakion -ver-cpu equipos-72` | `.\bin\rakion.exe -ver-cpu equipos-72` |
| [Todos contra todos en Gravity](resultados-cpu-v292.html#arena-31) | `./bin/rakion -ver-cpu arena-31` | `.\bin\rakion.exe -ver-cpu arena-31` |
| [El último aprendiz en Castle](resultados-cpu-v292.html#equipos-36) | `./bin/rakion -ver-cpu equipos-36` | `.\bin\rakion.exe -ver-cpu equipos-36` |
| [El relevo en Draco](resultados-cpu-v292.html#equipos-275) | `./bin/rakion -ver-cpu equipos-275` | `.\bin\rakion.exe -ver-cpu equipos-275` |
| [Magos contra arqueras, salida invertida](resultados-cpu-v292.html#quintetos-8) | `./bin/rakion -ver-cpu quintetos-8` | `.\bin\rakion.exe -ver-cpu quintetos-8` |

Cada código selecciona la formación de una serie de referencia completa. El cliente calcula los movimientos en directo. Otra versión de las reglas o de la IA puede dar un resultado distinto. En **Mi CSV** los números corresponden al archivo importado.

## Cambiar los equipos en Brave

1. Abre el [registro](resultados-cpu-v292.html#arena-1) y pulsa **Preparar → Editar formación**. Para partir de tu propia formación, copia el código con **Ctrl + C** en la alineación de CPU del juego, cierra los cuadros de diálogo del registro y pégalo con **Ctrl + V**. También puedes pegar una referencia como `equipos-72`.
2. Elige la modalidad, el mapa compatible y el número de bots. Admite de 2 a 10 en Todos contra todos y de 1 vs 1 a 5 vs 5 en las modalidades por equipos. Si cambias una partida individual con un número impar de bots a una modalidad por equipos, se añade un puesto.
3. Elige la clase de cada bot. **Copiar clases del azul al rojo** mantiene el nivel y las criaturas del rojo. Para poner a todo un equipo en el mismo nivel, cambia el de su primer puesto y pulsa **Igualar nivel**. En Guerra de líderes, elige a quién debe proteger cada equipo.
4. Prueba **Sin invocaciones** para comparar solo a los luchadores. También puedes asignar una de las 18 criaturas a cada puesto. Si el coste supera la capacidad de la clase, aparece un aviso debajo del bot. En ese caso el juego acepta la formación, pero ese bot no podrá invocar a la criatura.
5. Elige de 1 a 21 rondas y pulsa **Copiar código**. Pégalo en **Jugar → Arena libre** y pulsa **Intro**. **Abrir desde la terminal** muestra los comandos para ver la pelea o guardar el CSV y el recorrido en archivos nuevos.

El editor funciona sin conexión. El cliente del juego se encarga de simular el combate. Para conservar una formación, guarda su código antes de cerrar el editor. La edición deja intactos los resultados de referencia.

**Mi CSV → Editar formación** recupera también los líderes, las criaturas y el número de rondas a partir de la columna **Formación**. Incluso si eliges la última ronda, el juego abre la serie desde su inicio. Los CSV anteriores, de 23 columnas, conservan el mapa, la modalidad, la salida, las clases y los niveles. En esos archivos, vuelve a elegir las criaturas, los líderes y las rondas.

## Montar un cinco contra cinco

1. En **Jugar**, resalta **Arena libre** con **← →** o un clic. Elige **Cage** con **↑ ↓** y **Batalla por equipos** con **Re Pág / Av Pág**.
2. Sube el tamaño a **5 vs 5** con **+** y abre la alineación de CPU con **V**.
3. Pon el primer puesto en **Veterano** y pulsa **T** para aplicar ese nivel al azul. Pulsa **I** para que el rojo use las mismas clases e invocaciones. Los rojos conservan sus niveles de dificultad.
4. Para ver dos equipos de veteranos, pulsa **P** sobre un veterano. Para ver qué cambia con la dificultad, deja al rojo en Normal o Aprendiz. Elige el número de rondas con la coma y el punto. Pulsa **Intro**.

Para formar un quinteto de una sola clase, configura la clase, el nivel y la criatura de un bot y pulsa **U**. Pasa al equipo rival con **↓** y repite la operación. Si quieres aislar las habilidades de las clases, elige **Sin invocación** en ambos lados. En Batalla por equipos y Guerra de líderes, **B** invierte las bases de la primera ronda. A partir de ahí se alternan. En Guerra de gólems cada equipo comienza junto a su maestro.

![Alineación de cinco contra cinco en Cage](cpu-alineacion.jpg)

En combate, **M** muestra las posiciones y los objetivos de los diez bots. Pulsa una fila o un número del mapa para seguir al luchador. Cuando se juntan varios bots, una línea une cada número con su posición. Con **C** vuelves a la cámara automática. **Espacio** pausa el combate y **F** avanza un cuadro en pausa. Con **Tab** puedes comprobar quién hizo daño, quién remató y quién colaboró en cada equipo.

Con **Tab / Y** verás [el marcador y los roles en dorado](cpu-marcador.png). En Draco, el espadachín 05 lleva la espada y conserva siete puntos de vida y doce de armadura. El tiempo de Caos se indica junto al rol cuando está activo.

Si el bot que sigues cae, la cámara pasa a un compañero vivo cuando lo hay. El aviso bajo el reloj cuenta los segundos hasta que reaparezca. La cámara regresa al bot cuando vuelve al campo y conserva tu selección entre rondas. En Guerra de gólems los caídos esperan hasta la ronda siguiente.

![El visor sigue al espadachín 02 mientras el mago 10 espera dos segundos para reaparecer](cpu-reaparicion.png)

La simulación utiliza las poses, las colisiones y las reglas de las partidas locales. El primer puesto también lo controla la CPU. El visor conserva la formación durante la sesión. Las exhibiciones dejan intactos los perfiles, el inventario, los premios y el historial del jugador. Dentro de una misma serie se conservan los puntos de invocación y las cargas de Caos que correspondan para la ronda siguiente.

## Revisar los movimientos

Abre el [registro de arena](resultados-cpu-v292.html) en Brave. Pulsa **Recorrido** en la pelea que te interese. Si eliges un bot y pulsas **Seguir al puesto**, el plano se abre con el luchador seleccionado.

Puedes consultar los **1.718 combates** sin conexión. El [archivo de 80 peleas destacadas](recorridos-cpu-v292.html) reúne las 41 partidas de Arena, las 37 rondas de Series y las partidas `equipos-72` y `quintetos-8`. En **Equipos**, **Duelos** y **Quintetos**, el navegador abre solo el archivo del mapa elegido.

| Jugada | Qué puedes comprobar |
| --- | --- |
| [Cage, empate a nueve](recorridos-cpu-v292.html#arena-1?t=88.721&p=2&z=1) | Al espadachín rojo 02 le queda un punto de vida cuando elimina a la ninja 05 y alcanza al herrero 09 en el mismo golpe. [Sigue al 03](recorridos-cpu-v292.html#arena-1?t=88.721&p=3&z=1) y avanza hasta el final. Su primera baja decide la partida. |
| [Cage, dos magos en guardia](recorridos-cpu-v292.html#quintetos-8?t=7.8&p=5&z=1) | A los 7,8 s la arquera 04 dispara y los magos 03 y 05 se cubren. Sigue al 05. A los 8,1 s corre con los 125 puntos de armadura intactos. [Vuelve a cubrirse](recorridos-cpu-v292.html#quintetos-8?t=8.5&p=5&z=1) al disparar la 02 y a los [9,3 s prepara las púas de hielo](recorridos-cpu-v292.html#quintetos-8?t=9.3&p=5&z=1). |
| [Altar, espada dorada](recorridos-cpu-v292.html#arena-20?t=12&p=8) | La arquera 08 lleva la espada. Los puestos 02, 04 y 10 la escoltan. A los [22,416 s el herrero 02 derriba a dos rivales](recorridos-cpu-v292.html#arena-20?t=22.416&p=2&z=1) con un ataque cargado. Además, causa 81 de daño al puesto 01. |
| [Snake, caída del líder](recorridos-cpu-v292.html#equipos-72?t=22.5&p=4) | La ninja 04 elimina al mago 01. Retrocede un segundo y sigue al mago para ver los daños que recibió. |
| [Gravity, Panzer](recorridos-cpu-v292.html#arena-31?t=11.45&p=10&z=1) | El Panzer de la ninja 10 elimina al espadachín 08 con 39 de daño mientras ella ataca en el aire. En **Daño de 10** puedes distinguir los golpes de la ninja de los de su invocación. |
| [Icefield, cuatro contra cuatro](recorridos-cpu/Icefield.html#equipos-16?t=60.5&p=7&z=1) | A los 60,5 s la ninja 07 lleva una baja y 360 de daño. Pulsa **B** para ver [la vuelta](recorridos-cpu/Icefield.html#vuelta-16?t=60.5&p=7&z=1). En el mismo instante lleva 73 de daño y se dirige al mago 04. |
| [Lava2, duelo de líderes](recorridos-cpu/Lava2.html#vuelta-138?t=31.15&p=1&z=1) | El herrero 01 da el golpe final de 18 puntos al 02. Los aprendices consiguen la victoria pese a ir por detrás en bajas. |
| [Cage, Dragon](recorridos-cpu-v292.html#serie-dragon-6?t=34.25&p=7) | En la sexta ronda el mago 07 reúne los puntos para invocar a Dragon. A los [41,416 s su criatura acierta al puesto 08](recorridos-cpu-v292.html#serie-dragon-6?t=41.416&p=7&z=1&u=1) y suma 45 de daño en la cuenta del mago. |

Pulsa un número en el plano o usa las teclas **1 a 9** y **0** para seleccionar al bot. **Seguir** acerca la cámara. **Ver todo** recupera la vista general. La línea dorada discontinua señala al luchador, criatura o gólem que tiene como objetivo. Los rombos representan los gólems del escenario. Los números se separan cuando coinciden varios bots. Una línea fina apunta a su posición.

Para [seguir a una criatura](#seguir-a-las-18-criaturas), pulsa su círculo pequeño o el botón **Seguir** junto a su vida. **Ruta completa** dibuja el recorrido de esa invocación. **Volver** centra el plano en el personaje que la invocó. Si la criatura desaparece, el plano vuelve al personaje.

- **Espacio** inicia o pausa la reproducción con el plano activo. Las flechas **← / →** retroceden o avanzan un segundo y **Mayús + ← / →** cambia de muestra. **Inicio / Fin** salta al principio o al final. También puedes usar los botones junto al reloj.
- En los 220 cruces con dos salidas, pulsa **B** o el botón **Ver salida invertida** para alternar entre ida y vuelta. El visor pausa la acción y conserva el tiempo, el zoom y el puesto. Si la otra pelea dura menos, verás su final. Vuelve a pulsar **B** sin mover el reloj para recuperar el instante original.
- En las series de Batalla por equipos y Guerra de líderes que guardes con **T / R1**, puedes usar **B** o **Ver ronda** para comparar rondas con bases opuestas. Se emparejan la primera y la segunda, la tercera y la cuarta, y así sucesivamente. Si falta la vuelta, el botón se oculta. Prueba el [segundo 10 de Dos líderes distintos](recorridos-cpu-v292.html#serie-lideres-1?t=10&p=5&z=1). Los puntos de invocación y las cargas de Caos pueden pasar de una ronda a la siguiente.
- **Momentos** muestra las jugadas destacadas. En el desplegable, **Puesto** incluye las acciones del luchador y de sus criaturas. **Daño de** incluye sus invocaciones y **Daño a** muestra los impactos recibidos por el personaje. Elige **Impactos** para ver todos los golpes que causaron daño. Al pulsar una fila se detiene el reloj en el instante del golpe.
- Pulsa el tiempo a la izquierda de la duración para actualizar la dirección con la partida, el segundo, el puesto, el zoom y la criatura en seguimiento. El enlace local funciona mientras el HTML siga en esa ruta. **Copiar formación** copia el código que puedes pegar en el juego.

El plano se calcula con las superficies de colisión. Superpone los pisos y la ficha indica la altura. El juego toma posiciones cada seis pasos de combate a 60 Hz y añade muestras al registrar un impacto, un cambio de vida o armadura, una invocación, el Caos, un cambio de portador y el final. El objetivo refleja la última decisión del bot. Los impactos registran a quién alcanzó de verdad cada golpe, incluso si un proyectil o una criatura acertó a otro rival.

Para guardar tu partida pulsa **Recorrido** o **T / R1** en el resultado del visor. La serie queda en pausa. Sin cerrar el juego, pulsa **Ctrl + L** en Brave, pega la ruta con **Ctrl + V** y pulsa **Intro**. El HTML incluye las rondas terminadas de esa serie. Si vuelves a pulsar el botón en el mismo resultado, se copia la misma ruta. Para incluir más rondas, vuelve a guardar después de jugarlas.

Los HTML del visor se guardan en `recorridos`, junto a los ajustes del cliente. En Linux se usa `~/.config/rakion-recomp/recorridos` o la carpeta que indique `XDG_CONFIG_HOME` en lugar de `~/.config`. En Windows se usa `%APPDATA%\rakion-recomp\recorridos`. Puedes mover un HTML a otra carpeta y abrirlo directamente.

## Llevar tus resultados al registro

Al terminar una ronda, pulsa **Copiar CSV** o **S / L1**. La cuenta atrás se detendrá. El juego copia todas las rondas terminadas de la serie que estás viendo. Cada fila conserva el puesto original del bot, aunque el marcador lo ordene por bajas. Si había más rondas pendientes, puedes reanudar la serie con **Espacio / Select**.

Mantén el juego abierto y vuelve al [registro de arena](resultados-cpu-v292.html). Cierra cualquier ficha de detalle o vídeo y pulsa **Ctrl + V**. Los resultados aparecerán en **Mi CSV**. Para guardarlos en un archivo, quita los filtros y pulsa **CSV**. Otra serie en el juego empieza desde cero.

También puedes pegar la tabla de una sola formación con **Ctrl + V** en **Arena libre** o en la alineación de CPU. El juego lee el código de la columna **Formación** y prepara una nueva serie. Los resultados anteriores quedan en el CSV. Si el archivo reúne varias formaciones, ábrelo en el registro y elige la partida que quieres repetir.

## Qué observar

- El **espadachín** y el **herrero** alternan golpes encadenados, estocadas, ataques a distancia y agarres. El herrero puede avanzar en guardia.
- La **ninja** lanza shuriken o prepara la lluvia si tiene espacio para retroceder. Frente a la ráfaga, un veterano puede esperar en guardia y acortar la distancia al terminar.
- La **arquera** ajusta la carga a la distancia y calcula el avance del blanco. Tras soltar la flecha busca espacio para el siguiente tiro y comprueba que haya suelo en la retirada.
- El **mago** usa hielo al acercarse y aprovecha la cobertura de un aliado para preparar magia a distancia. Si dos magos veteranos quedan expuestos, pueden mantener el bastón listo para interrumpir a un atacante con hielo o un agarre. Ante una ráfaga de shuriken pueden mantener la guardia más tiempo que ante una daga. Si una arquera los apunta, esperan a que tense el arco antes de cubrirse y calculan cuánto mantener la guardia según la distancia. Solo anticipan disparos de tiradores visibles y dejan un intervalo para avanzar. Si un mago veterano con el bastón recibe daño mientras avanza hacia una arquera y no está cubriendo a otro mago, puede volver a protegerse 0,35 s después de soltar la guardia. También pueden dejar una luz de curación al alcance de un compañero herido.
- Los **equipos** reaccionan cuando atacan a un aliado herido, cubren a su líder y escoltan al portador de la espada. En Guerra de gólems también pueden ganar eliminando al equipo contrario.

![Las filas laterales muestran la acción de cada bot y su objetivo](cpu-mapa.jpg)

### Una jugada por clase

Cada enlace abre el recorrido en el instante del impacto. Para ver cómo hizo el movimiento, retrocede un segundo, elige **0,25×** y pulsa **Reproducir**. En la columna «Uso» se cuenta en cuántas de las 82 participaciones de esa clase apareció el movimiento al menos una vez. Son dos puestos por clase en cada una de las 41 partidas de Arena. Se cuentan las acciones registradas fuera de Caos, incluso cuando no hicieron daño.

| Clase y movimiento | Uso | Qué se ve en el recorrido |
| --- | ---: | --- |
| [Mago 05 · Púas de hielo](recorridos-cpu-v292.html#arena-41?t=14.367&p=5&z=1) | 69/82 | En AnotherTomb se levanta por la izquierda y alcanza a los puestos 02, 04, 08 y 10. Cada rival recibe 45 puntos de daño. El Panzer del 10 recibe 53 más, para un total de 233. |
| [Espadachín 07 · Corte del cielo](recorridos-cpu-v292.html#arena-13?t=11.5&p=7&z=1) | 37/82 | En Snake sale de un agarre, contraataca al levantarse y conecta el corte con tres rivales. Suma 200 de daño en el mismo instante. |
| [Ninja 10 · Lluvia de shurikens](recorridos-cpu-v292.html#arena-35?t=45.883&p=10&z=1) | 32/82 | En Mammoth carga la lluvia a los 44,7 s y alcanza al herrero 03 por 44 de daño. |
| [Arquera 03 · Disparar flecha](recorridos-cpu-v292.html#arena-39?t=12.967&p=3&z=1) | 79/82 | En Underground vuelve a tensar el arco a los 12,2 s y acierta al espadachín 08 por 36 de daño. |
| [Herrero 08 · Giro de martillo](recorridos-cpu-v292.html#arena-8?t=12.167&p=8&z=1) | 43/82 | En Tomb encaja dos golpes y responde con un giro. Los puestos 03, 07 y 09 reciben 81 de daño cada uno. |

Para comparar cómo se protegen, abre el [paso en guardia del herrero 08](recorridos-cpu-v292.html#arena-1?t=27.4&p=8&z=1) y la [segunda guardia del mago 05](recorridos-cpu-v292.html#quintetos-8?t=8.5&p=5&z=1). El primero se mueve mientras bloquea. El segundo aprovecha el intervalo entre dos flechas para correr.

### Seis combates para seguir en el visor

Los tiempos de la tabla corresponden al reloj de la simulación. La pausa y los controles de velocidad cambian la duración del vídeo.

| Mapa y modo | Jugada |
| --- | --- |
| [Cage, equipos](cpu-v292.mp4) | La ninja 05 llega a siete bajas y el azul se adelanta 9–7. El espadachín rojo 02 responde con dos bajas. [Salta al empate](cpu-v292.mp4#t=101). A los 91,81 s el espadachín azul 03 derrota al 02 y consigue el 10–9. Termina con una baja y nueve asistencias. |
| [Altar, gólems](cpu-altar-v292.mp4) | [La séptima flecha de la arquera 08](recorridos-cpu-v292.html#arena-20?t=33.816&p=8&z=1) deja al maestro azul con un punto de vida. El mago 07 la alcanza con [púas de hielo](recorridos-cpu-v292.html#arena-20?t=35.083&p=7&z=1) y tres golpes. [La última flecha](recorridos-cpu-v292.html#arena-20?t=38.733&p=8&z=1) llega a los 38,733 s y gana el rojo. |
| [Snake, líderes](cpu-snake-v292.mp4) | Un equipo de aprendices y uno de veteranos defienden a sus magos. Van 1–1 a los 13,53 s. El herrero 06 derriba a dos rivales y la ninja 04 alcanza al líder azul a los 22,50 s. |
| [Gravity, individual](cpu-gravity-v292.mp4) | [La arquera 07 empata a cuatro bajas](recorridos-cpu-v292.html#arena-31?t=87.671&p=7&z=1). A los [91,555 s, la ninja 10 dispara en Caos](recorridos-cpu-v292.html#arena-31?t=91.555&p=10&z=1). Sus shurikens quitan 14 de vida al herrero 04 y los últimos 10 al 09. Con esa quinta baja gana la partida. |
| [Castle, aprendices contra veteranos](cpu-castle-v292.mp4) | El espadachín 07 se lleva la espada a los 17,5 s. Al final queda solo frente a cuatro rivales. Observa qué hace con su última daga. |
| [Draco, relevo de la espada](cpu-draco-v292.mp4) | El espadachín azul 05 deja al maestro rojo con 86 de vida. [La arquera roja 10 lo derriba](recorridos-cpu/Draco.html#equipos-275?t=39.366&p=10&z=1). [La arquera azul 09 consigue la espada](recorridos-cpu/Draco.html#equipos-275?t=46.216&p=9&z=1), cruza el portal y destruye al maestro con tres flechas. [Ver el final del vídeo](cpu-draco-v292.mp4#t=76). |

## Consultar una partida

Abre el [registro de arena](resultados-cpu-v292.html) desde la carpeta `docs` en Brave u otro navegador moderno. Incluye 1.461 partidas de referencia, 37 rondas de siete series de cinco contra cinco y 220 vueltas. Funciona sin conexión. Conserva `recorridos-cpu-v292.html` y la carpeta `recorridos-cpu` junto al registro. Para ver los combates desde el registro, conserva `cpu-v292.mp4`, `cpu-altar-v292.mp4`, `cpu-snake-v292.mp4`, `cpu-gravity-v292.mp4`, `cpu-castle-v292.mp4` y `cpu-draco-v292.mp4` en la misma carpeta.

- **Arena**, **Equipos**, **Duelos** y **Quintetos** cambian de serie. Filtra por modalidad, mapa, número de participantes o clase. Las flechas del resultado pasan a la partida anterior o siguiente de la selección.
- [**Series**](resultados-cpu-v292.html#serie-lideres-1) muestra las rondas de un mismo enfrentamiento. A la izquierda de cada ronda figura el marcador acumulado de la serie en azul y rojo. A la derecha se indica quién ganó esa ronda y cuánto duró. **Editar formación** recupera las condiciones de la primera ronda, incluidos los líderes, las criaturas y las bases de salida.
- **Preparar** indica cómo montar en el juego la formación de una partida de referencia. **Ver combates** abre seis vídeos sin sonido de las cuatro modalidades. Debajo de cada vídeo, **Ir a** salta a la jugada destacada y **Ver resultado** muestra las estadísticas de esa batalla.
- **Comparar clases** permite alternar entre duelos de uno contra uno y equipos de cinco luchadores de la misma clase. Cada fila indica cuántas veces ganó la clase frente al rival de la columna. Elige una casilla para consultar los combates de ese cruce en ambos sentidos.
- En Guerra de líderes, una corona identifica al líder de cada bando. Pulsa **un luchador** para ver su criatura, invocaciones, criaturas abatidas, bendiciones, vida y armadura al cierre. El daño al objetivo forma parte del daño total. Incluye los golpes al gólem dorado, a los maestros y al portador de la espada.
- **Resumen** calcula las victorias por equipo y la duración media de la selección. Cuando se mantienen el modo, el tamaño, las clases y los niveles en los mismos puestos, puedes alternar entre los datos por puesto y por clase. Cada fila indica victorias sobre participaciones y los promedios de bajas, muertes, asistencias y daño por bot. Si filtras por clase, el resumen incluye también a quienes pelearon a su lado o en su contra.
- En **Equipos → Resumen**, la tabla **Victorias por nivel** cuenta cada equipo una vez por combate. Distingue las victorias como azul y como rojo. Solo compara equipos de distinto nivel cuando todos los bots de cada lado tienen el mismo nivel que sus aliados. Con **Ver solo estos combates** puedes ir directamente a los cruces de cinco contra cinco. Elige una pareja de niveles para ver sus partidas, o **Ganó el nivel inferior** para consultar las sorpresas.
- En **Equipos → Comparar salidas**, cada columna tiene su propio botón **Recorrido**. Pulsa la cifra de daño de un bot para seguirlo desde el inicio. Con **Preparar** puedes abrir la formación exacta de esa columna en el editor. La tabla **Victorias por salida** del resumen respeta los filtros y permite saltar al primer cambio de ganador.
- **CSV** descarga la selección actual. **Abrir CSV** añade la serie que elijas en la pestaña **Mi CSV**. Se lee en el propio navegador y dura hasta que abras otro archivo o recargues la página.

En el marcador, **B** son las bajas personales, **M** las muertes y **A** las asistencias. Cada aliado que hizo daño al rival durante los últimos seis segundos antes del remate puede obtener una asistencia. En Batalla por equipos, una muerte sin atacante acreditado da un punto al rival. Por eso la suma de las bajas personales puede diferir del marcador. En las guerras de líderes y gólems manda el objetivo.

## Simular tu formación

En la alineación de CPU, pulsa **Ctrl + C** o **Copiar código**. Pega el texto en un archivo si quieres conservarlo al cerrar el juego. El código incluye solo la configuración de combate de los puestos activos. El primer puesto queda fijado a la clase que ves en la pantalla. Si dejas las invocaciones en automático, se conserva esa opción.

Puedes recuperar el código con **Ctrl + V** en Arena libre o en la alineación de CPU. También sirve para abrir directamente el visor con `-ver-cpu` o para generar un archivo con `-serie-cpu` y `-simular-cpu`. El código ya indica el mapa. Omite `-arena` cuando lo uses. Por ejemplo, esta serie de Snake comienza con las bases invertidas, con la ninja 03 y el mago 02 como líderes.

```sh
codigo=cpu1-Snake-boss-2r-1ax-1vx-3axL-3vx-5ax-5vx-2ax-2vx-4ax-4vx
./bin/rakion -ver-cpu "$codigo"
./bin/rakion -serie-cpu "$codigo" -simular-cpu mis-rondas.csv -recorrido-cpu mis-rondas.html
```

En PowerShell se usan los mismos argumentos.

```powershell
$codigo = "cpu1-Snake-boss-2r-1ax-1vx-3axL-3vx-5ax-5vx-2ax-2vx-4ax-4vx"
.\bin\rakion.exe -ver-cpu $codigo
.\bin\rakion.exe -serie-cpu $codigo -simular-cpu mis-rondas.csv -recorrido-cpu mis-rondas.html
```

Puedes omitir `-simular-cpu mis-rondas.csv` si solo quieres el mapa, u omitir `-recorrido-cpu mis-rondas.html` para obtener solo la tabla. Elige nombres nuevos. Un CSV por sí solo conserva las estadísticas y la formación, pero carece de las posiciones y los impactos.

Sustituye el código por el que hayas copiado. También se admiten referencias como `equipos-72`. El CSV guarda las estadísticas de cada ronda y el código completo en la columna **Formación**. Para volver a jugarla, copia el valor de esa columna o pega la tabla de esa serie en **Arena libre**.

## Repetir las simulaciones

Ejecuta los comandos desde la raíz del proyecto después de elegir la instalación v292 en el juego. También puedes indicar la carpeta con `-game "/ruta/a/RIS_v292"`. Se necesita una sesión gráfica para cargar el terreno y los modelos en una ventana oculta. El cliente avanza en pasos de 1/60 s sin dibujar ni esperar en tiempo real.

En Linux, prueba primero los tres modos de Cage o ejecuta las series completas.

```sh
./bin/rakion -arena Cage -simular-cpu cage.csv
./bin/rakion -arena todas -serie-cpu arena -simular-cpu arena.csv
./bin/rakion -arena todas -serie-cpu equipos -simular-cpu equipos.csv
./bin/rakion -arena todas -serie-cpu duelos -simular-cpu duelos.csv
./bin/rakion -arena todas -serie-cpu quintetos -simular-cpu quintetos.csv
```

En PowerShell, usa el ejecutable de Windows con los mismos argumentos. Por ejemplo, estos comandos simulan las cuatro series en los mapas compatibles.

```powershell
foreach ($serie in 'arena', 'equipos', 'duelos', 'quintetos') {
    .\bin\rakion.exe -arena todas -serie-cpu $serie -simular-cpu "$serie.csv"
    if ($LASTEXITCODE -ne 0) { throw "Falló la serie $serie" }
}
```

Usa un nombre nuevo en cada ejecución. Si el destino existe, el cliente lo conserva. Puedes cambiar `todas` por un mapa concreto. Si omites la serie, se usa `arena`. Cada partida empieza desde cero. En el archivo se guarda una fila por puesto en UTF-8, con punto y coma entre columnas y coma decimal en los segundos. El número de partida identifica un encuentro **dentro de su serie**. Los números de los códigos del visor corresponden a `-arena todas`. Al simular un solo mapa la numeración vuelve a empezar en 1. Si interrumpes la ejecución, revisa el último número de partida antes de analizar el archivo.

### Comprobar el registro después de cambiar la IA

Con Python 3 puedes contrastar las tablas con los recorridos sin instalar bibliotecas ni abrir el juego. La herramienta [registro_cpu.py](../tools/registro_cpu.py) suma los impactos desde cero. Comprueba el daño, las bajas, las muertes y las posiciones de cada muestra. Al terminar compara las estadísticas de cada puesto y el marcador con la tabla de la partida.

```sh
python3 tools/registro_cpu.py
```

El programa informa por separado de los 1.718 combates del registro, los 240 contra arqueras y las 310 partidas con órdenes. En el segundo lote revisa que cada formación tenga una vuelta con las mismas clases y las bases invertidas. En el tercero compara el rendimiento de los cuatro aliados con el CSV y comprueba el orden y los tiempos de las instrucciones de J1.

Si recompilas el cliente y quieres medir los cambios, ejecuta la siguiente orden con una carpeta de destino nueva. El programa usa las formaciones y los títulos del registro actual, juega las 1.718 partidas y comprueba el resultado. Necesita los paquetes v292 y una sesión gráfica. Puedes indicar la carpeta de instalación con `--juego` y elegir el ejecutable con `--cliente`.

```sh
python3 tools/registro_cpu.py --recrear revision-cpu
```

Abre `revision-cpu/resultados-cpu-v292.html` en Brave. Las tablas y los recorridos corresponden a la simulación nueva. Se oculta el botón de vídeos porque las grabaciones de la revisión anterior pueden mostrar otras jugadas. En Windows sustituye `python3` por `py -3`.

### Repetir solo las formaciones que te interesan

Filtra las partidas en el registro y descarga el CSV. Puedes elegir también el [CSV de los 240 combates contra arqueras](contra-arqueras-cpu-v292.csv). Con Python 3.9 o posterior y el cliente compilado, ejecuta desde la raíz del proyecto lo siguiente.

```sh
python3 tools/registro_cpu.py --formaciones docs/contra-arqueras-cpu-v292.csv --recrear prueba-arqueras
```

Elige una carpeta de destino nueva. El programa simula cada código distinto de la columna **Formación** en el orden en que aparece. Si el filtro solo dejó una ronda, vuelve a calcular la serie desde la primera ronda hasta la última. También puedes usar un archivo de texto UTF-8 con un código por línea, por ejemplo `arena-1` y `equipos-36` en líneas separadas.

Abre `prueba-arqueras/recorridos.html` en Brave para seguir a los luchadores o carga `prueba-arqueras/partidas.csv` en **Mi CSV** para comparar los resultados. Los números de partida de ambos archivos coinciden y empiezan en 1. Cada ronda mantiene su número dentro de la serie.

Cuando tu selección incluya las dos salidas de una misma formación de una ronda, pulsa **B** para cambiar de base. Funciona en Batalla por equipos y Guerra de líderes aunque haya otras peleas entre las dos. El visor conserva el puesto, el zoom y el instante. Si una partida terminó antes, puedes volver a la más larga sin perder el momento que estabas revisando.

## Resultados de la revisión

El [registro interactivo](resultados-cpu-v292.html) contiene **1.718 combates** con **12.100 participaciones**. En una serie de varias rondas, cada puesto cuenta una vez por ronda. Las cuatro series de referencia arrancan cada partida desde cero. Las siete series adicionales mantienen el estado entre rondas dentro de una misma serie.

| Conjunto | Qué se enfrentó | Partidas | Participaciones |
| --- | --- | ---: | ---: |
| [Arena](batallas-cpu-v292.csv) | Diez veteranos, clases automáticas a partir del primer puesto, invocaciones automáticas y las cuatro modalidades disponibles en el conjunto de mapas | 41 | 410 |
| [Equipos](equipos-cpu-v292.csv) | Equipos de 1 a 5 luchadores en Batalla por equipos, Guerra de líderes y Guerra de gólems | 320 | 2.560 |
| [Duelos](duelos-cpu-v292.csv) | Un veterano contra otro en Guerra de líderes, sin invocaciones | 500 | 1.000 |
| [Quintetos](quintetos-cpu-v292.csv) | Dos equipos de cinco veteranos de una sola clase por lado, sin invocaciones | 600 | 6.000 |
| [Series](resultados-cpu-v292.html#serie-pesados-1) | Siete formaciones de cinco contra cinco con tres a nueve rondas cada una | 37 | 370 |
| [Vueltas de Equipos](equipos-invertidos-cpu-v292.csv) | Misma formación y mismas reglas, con las bases intercambiadas | 220 | 1.760 |
| **Total** | | **1.718** | **12.100** |

### Qué pasó en los 15 mapas

Las 41 combinaciones disponibles de mapa y modo se resolvieron antes del límite de tiempo. Los luchadores sumaron **484 bajas, 564 asistencias, 560 invocaciones y 13 bendiciones**. Cada combate duró de media 52,06 segundos de simulación.

| Modalidad | Partidas | Resultado |
| --- | ---: | --- |
| Batalla por equipos | 12 | Seis victorias por equipo. Los 120 bots hicieron daño. |
| Todos contra todos | 9 | En cada mapa hubo un ganador que consiguió cinco bajas. |
| Guerra de líderes | 10 | Ocho victorias azules y dos rojas. Los diez combates terminaron con la caída de un líder. |
| Guerra de gólems | 10 | Seis victorias azules y cuatro rojas. En [Draco](resultados-cpu-v292.html#arena-12) y [Altar](resultados-cpu-v292.html#arena-20) cayó el maestro. En los otros ocho se eliminó al equipo contrario. |

Cinco de las 410 participaciones terminaron sin daño. Las cinco corresponden a guerras de líderes en [Tomb](resultados-cpu-v292.html#arena-10), [Covolt](resultados-cpu-v292.html#arena-22), [Lava2](resultados-cpu-v292.html#arena-29) y [Gravity](resultados-cpu-v292.html#arena-32). Los cinco bots invocaron una criatura antes del cierre de su partida.

### Qué hicieron los dos equipos

Las 320 partidas de [Equipos](resultados-cpu-v292.html#equipos-16) incluyen 120 batallas a diez bajas, 100 guerras de líderes y 100 guerras de gólems. En las batallas a diez bajas, **los 960 puestos causaron daño**. El resto de las modalidades puede terminar antes de que todos alcancen a un rival. En Guerra de líderes acabaron sin daño 66 de 800 participaciones y en Guerra de gólems, 8 de 800. Los 74 se desplazaron y 16 de ellos cayeron antes de puntuar. En las 66 participaciones sin daño de Guerra de líderes, la mediana de duración fue de 11,35 s.

En [Castle](resultados-cpu-v292.html#equipos-36), los veteranos rojos ganaban 4–1 en bajas. Quedaba un único aprendiz, el espadachín azul 07. [A los 47,816 s](recorridos-cpu/Castle.html#equipos-36?t=47.816&p=7&z=1) perdió a su último aliado. A los 49,833 s, con 14 puntos de vida, su última daga destruyó el maestro rojo y dio la victoria a los aprendices. Sus 339 puntos de daño fueron contra los gólems, 79 al dorado y 260 al maestro.

### Cómo responden a las órdenes

Si juegas con compañeros de la CPU, [abre el chat y elige una orden](guia-cliente-local.md#dar-órdenes-a-los-bots). Para comparar cómo reaccionan, se usaron entradas simuladas en el puesto de J1. Los otros nueve puestos siguieron las reglas de una partida local. Los diez luchadores eran veteranos y no podían invocar. En **CPU vs CPU** los dos equipos toman sus propias decisiones.

**Prueba en Brave.** Abre la [primera reunión en Cage](ordenes-cpu-v292.html#9?t=2.5&p=3&z=1) y pulsa **Espacio**. A los tres segundos cambia la orden a defensa. A los seis pasa a ataque. Abre **Momentos → Órdenes** para saltar al siguiente cambio de objetivo.

Elige otro botón de orden o pulsa **B** para comparar el mismo instante con los mismos luchadores. Si la otra pelea terminó antes, verás su final. Al volver recuperarás la posición anterior mientras no muevas el reloj. El selector de rivales permite cambiar las clases rojas. En gólems cambia la clase de J1 y las posiciones de sus compañeros. **Solo F2** indica que esa rotación se probó únicamente en defensa.

El puesto 01 es J1. Los cuatro bots azules de los puestos 03, 05, 07 y 09 corresponden a las columnas **IA 2, 4, 6 y 8**. El botón para copiar la formación lleva las clases a una partida de CPU contra CPU. Para dar las órdenes en directo hay que jugar como J1.

Para comparar un mapa en el [informe de 310 partidas con órdenes](ordenes-cpu-v292.csv), filtra por **Rival = Mismas clases** y **Rotación = 0**. Quedan **160 partidas**, cinco por cada combinación de mapa y modo por equipos. El azul y el rojo tenían la misma clase en los puestos enfrentados. En Guerra de líderes se eligió al tercer luchador de cada bando.

| Orden de J1 | Victorias azules a diez bajas | En líderes | En gólems | Bajas de los cuatro aliados | Asistencias de los cuatro aliados |
| --- | ---: | ---: | ---: | ---: | ---: |
| F1 · Reunirse | 1/12 | 2/10 | 3/10 | 90 | 204 |
| F2 · Defender | 1/12 | 2/10 | 5/10 | 89 | 200 |
| F3 · Atacar | 3/12 | 7/10 | 4/10 | 99 | 207 |
| F4 · Libre | 7/12 | 8/10 | 6/10 | 134 | 257 |
| Alternar las cuatro | 0/12 | 2/10 | 4/10 | 85 | 149 |

Cada orden fija se envió al comenzar y se mantuvo hasta el final. En **Alternar**, J1 pasó de F1 a F4 en ciclos, con tres segundos por orden. En Batalla por equipos también pulsó **T** un segundo y medio después de F3 para cambiar de blanco. J1 figura aparte en el CSV. Las columnas de aliados suman solo a los cuatro bots azules.

En estas formaciones, dejar a los bots en **Libre** dio el mejor resultado en los tres modos. Cambiar de orden continuamente les costó bajas y asistencias. Para atacar al líder puedes pedir **F3** cuando lo tengas a tiro y volver a **F4** si tu equipo se separa.

Al repetir las 160 partidas después de los ajustes de escolta y defensa, los cuatro aliados pasaron de 446 a 497 bajas y de 932 a 1.017 asistencias. De sus 640 participaciones, las que acabaron sin daño bajaron de 66 a 36. Antes hubo ocho partidas con los cuatro aliados a cero. Ahora, en cada partida al menos uno hizo daño. Las 160 terminaron antes del límite.

**[Defensa del maestro en Icefield](ordenes-cpu-v292.html#23?t=36.583&p=3&z=1).** El enlace sigue a la ninja azul 03 cuando intercepta al portador de la espada. Su abanico de shurikens le quita 12 puntos de vida y 11 de armadura. Antes del ajuste de F2, los cuatro defensores se quedaban junto al gólem mientras un espadachín le lanzaba dagas desde fuera del radio de escolta. El rojo ganaba a los 48,40 s. Al interceptar al portador en cuanto tiene línea de tiro, los cuatro causaron 1.004 puntos de daño y el azul ganó 5–1 a los 194,31 s. Se rotaron las cinco clases por las posiciones iniciales en cada uno de los diez mapas de gólems. Estas 50 defensas incluyen diez de la tabla y 40 adicionales. Antes hicieron daño 44 de los 200 defensores. Después lo hicieron 197, y las victorias azules pasaron de 1 a 27.

**[Cinco arqueras en Lava, dos órdenes lado a lado](cpu-ordenes-v292.mp4).** El vídeo sigue al mago azul 05 a media velocidad. Los números sobre los personajes distinguen a los dos líderes. Las barras anchas miden la vida (PV) y las finas la armadura (AR).

[Con F1](ordenes-cpu-v292.html#197?t=3.9&p=5&z=1), el mago que lideraba al azul corrió hacia J1 y cayó a los 7,52 s tras recibir siete flechas. Los cuatro bots azules terminaron sin causar daño. [Con F3](ordenes-cpu-v292.html#201?t=3.9&p=5&z=1), la misma formación derrotó a la líder rival a los 6,87 s. El mago le quitó 45 puntos con sus púas de hielo. Un paso de simulación después, la ninja 09 acertó con el último shuriken. Este caso pertenece a las otras 110 partidas del informe, con cinco arqueras rojas frente a un equipo mixto. Se pueden filtrar con **Rival = Cinco arqueras**.

Contra las cinco arqueras, el azul ganó 40 de 110 partidas. La orden cambió mucho el resultado en Guerra de líderes. **F3** y **F4** ganaron ocho de diez cada una. **F2** ganó una. En estas formaciones, quedarse cerca del líder deja a las arqueras más tiempo para disparar. En las 44 partidas con **F1** o **F2**, los aliados sumaron 140 bajas y 286 asistencias. El azul ganó ocho de las 22 partidas con **F1** y dos de las 22 con **F2**.

En el conjunto de las 310 partidas se enviaron 1.136 órdenes y se pulsó **T** 135 veces. Los cuatro aliados de J1 sumaron 1.006 bajas y 2.063 asistencias. Las 310 se resolvieron antes del límite.

**Por qué a veces un bot espera.** En [Castle, con F2](ordenes-cpu-v292.html#46?t=261.28&p=7&z=1), la ninja 07 protege al maestro azul. Lleva 111,872 s en el mismo sitio. Pulsa **Mayús + →** para ver cómo sale al paso del mago 04, que trae la espada. Su abanico de shurikens eleva su daño de 458 a 550. El espadachín 05 remata al portador y gana el azul.

En [Altar, también con F2](ordenes-cpu-v292.html#128?t=57.399&p=9&z=1), el mago 09 sale tras la arquera 06. A los 62,799 s está lanzando púas de hielo cuando ella destruye al maestro. El mago termina sin causar daño. En esta formación la defensa llegó tarde.

Para repetir las 310 partidas con Go y los archivos v292, elige rutas de salida nuevas. Si solo quieres la tabla, omite `RAKION_ORDERS_HTML`. La prueba se ejecuta a 60 Hz y necesita una sesión gráfica. Si omites `RAKION_ORDERS_CSV`, la prueba se limita a tres partidas de control en Cage, Icefield y Lava.

```sh
RAKION_TEST_V292="/ruta/a/RIS_v292" RAKION_ORDERS_CSV="$PWD/ordenes.csv" \
  RAKION_ORDERS_HTML="$PWD/ordenes.html" \
  CGO_ENABLED=0 go test -count=1 -timeout=100m -v -run '^TestV292BattleOrderSeries$' ./cmd/rakion
```

### Persecuciones y cambios de arma

Durante una persecución el mago podía detenerse a cambiar de arma en cada cambio de objetivo. Ahora conserva el arma que lleva si su objetivo está a más de 12 m y fuera de vista en Guerra de gólems. En Normal y Veterano, si ya está cerca con el bastón de hielo, puede seguir atacando con él.

En [Draco](resultados-cpu-v292.html#equipos-275), el mago rojo 04 antes cambiaba seis veces de arma y terminaba sin hacer daño. En la misma formación ahora [cambia una sola vez](recorridos-cpu/Draco.html#equipos-275?t=18.4&p=4&z=1) y persigue al portador azul 05 por el portal. [A los 37,216 s](recorridos-cpu/Draco.html#equipos-275?t=37.216&p=4&z=1) le quita 28 puntos entre vida y armadura. La arquera 10 lo remata y el mago suma una asistencia. La victoria se decide más tarde, cuando la [arquera rival 09](recorridos-cpu/Draco.html#equipos-275?t=60.183&p=9&z=1) consigue derribar al maestro.

| Las mismas 100 guerras de gólems de Equipos | Antes del ajuste | Ahora |
| --- | ---: | ---: |
| Cambios de arma en 171 participaciones de magos | 459 | 184 |
| Magos sin daño | 6 | 3 |
| Puestos que dañaron a un gólem o a quien llevaba la espada, de 800 | 315 | 346 |
| Puestos que terminaron sin daño, de 800 | 14 | 8 |

El daño al objetivo forma parte del daño total. En la versión actual, 240 puestos dañaron a un gólem y 149 alcanzaron al portador rival. Los 43 que hicieron ambas cosas cuentan una sola vez en los 346.

Se contó cada entrada en la acción **Cambio de arma** mientras el personaje estaba vivo. La comparación usa las mismas clases, niveles, bases y criaturas. La versión actual incluye también ajustes al rodear esquinas, salvar desniveles y disparar durante una escolta. Cambió el ganador en 16 de las 100 guerras de gólems y en tres de las otras 220 partidas de Equipos.

### Comparar la dificultad

En 128 partidas de **Equipos**, los dos bandos usaron el nivel Normal y las invocaciones automáticas. Se probó cada una de las 32 combinaciones de mapa y modo por equipos con uno, dos, tres y cuatro luchadores por lado.

En las otras 192 partidas se enfrentaron los tres pares de niveles posibles en equipos de cinco. Cada pareja de rivales usó la misma clase y se desactivaron las invocaciones. Los dos bandos intercambiaron el nivel en cada combinación de mapa y modalidad.

| Nivel que se evalúa | Rival | Victorias como azul | Victorias como rojo | Total |
| --- | --- | ---: | ---: | ---: |
| Veterano | Aprendiz | 32/32 | 31/32 | 63/64 |
| Normal | Aprendiz | 32/32 | 29/32 | 61/64 |
| Veterano | Normal | 27/32 | 21/32 | 48/64 |

La única victoria de los aprendices frente a los veteranos fue la [destrucción del maestro en Castle](resultados-cpu-v292.html#equipos-36). Contra Normal ganaron una guerra de gólems en [Icefield](resultados-cpu-v292.html#equipos-200) y dos batallas a diez bajas, en [Castle](resultados-cpu-v292.html#equipos-202) y [Mammoth](resultados-cpu-v292.html#equipos-246).

Para comparar una pareja con el mismo mapa, abre [Lava2 con Normal en rojo](resultados-cpu-v292.html#equipos-299) y [Lava2 con Normal en azul](resultados-cpu-v292.html#equipos-300). En las dos partidas ganó Normal por 10–9. Son resultados de formaciones y posiciones concretas. Repetir la misma simulación con esta versión reproduce las mismas decisiones.

### Cambiar de base

Se repitieron desde cero 220 partidas de **Equipos**, con los mismos puestos, colores, clases, niveles, líderes y criaturas. Se intercambiaron las bases. En las otras 100 partidas, de Guerra de gólems, los maestros permanecen en sus bases. Los números del [CSV de vueltas](equipos-invertidos-cpu-v292.csv) coinciden con los de la [tabla de ida](equipos-cpu-v292.csv).

| Modalidad | Ida, azul–rojo | Vuelta, azul–rojo | Cambió el ganador |
| --- | ---: | ---: | ---: |
| Batalla por equipos | 65–55 | 57–63 | 30 de 120 |
| Guerra de líderes | 57–43 | 44–56 | 35 de 100 |
| **Total** | **122–98** | **101–119** | **65 de 220** |

En conjunto, el azul ganó 223 veces y el rojo 217. El resultado cambió en 40 de las 88 parejas con ambos equipos en Normal y en 25 de las 132 con niveles distintos. El tamaño de los equipos y las invocaciones también difieren entre esos grupos.

- En [Icefield](resultados-cpu-v292.html#equipos-16?salidas) el azul ganó la ida 10–7. La ninja 07 consiguió seis bajas y cerró la ronda contra el espadachín 08. En la vuelta hizo tres bajas y ganó el rojo 10–6.
- Los aprendices ganaron dos de las 44 vueltas contra veteranos. En [Lava2](resultados-cpu-v292.html#equipos-138?salidas) el azul derribó al líder rival a los 31,15 s con tres bajas frente a cuatro. En [Mammoth](resultados-cpu-v292.html#equipos-161?salidas) la ninja 10 logró cuatro bajas, incluida la que dio el 10–7 al rojo.

### Duelos y quintetos

En los duelos se decidió la victoria al caer el líder. En los quintetos ganó el primer equipo en alcanzar diez bajas. Todos usaron el nivel Veterano sin invocaciones. Para comparar clases distintas, la tabla deja fuera los combates con la misma clase en ambos lados.

| Clase | Duelos ganados | Quintetos ganados |
| --- | ---: | ---: |
| Mago | 93/160 | 31/192 |
| Espadachín | 77/160 | 111/192 |
| Ninja | 80/160 | 141/192 |
| Arquera | 70/160 | 117/192 |
| Herrero | 80/160 | 80/192 |

En los duelos entre clases distintas, el mago ganó un 58,1 % y la arquera un 43,8 %. En el cruce directo ganaron 19 y 21 veces, respectivamente. En los cinco contra cinco destacó la ninja. En sus 48 partidas contra magos, los equipos de ninjas ganaron 39 veces. Los espadachines ganaron 43 de 48 partidas contra magos y las arqueras ganaron 42 de 48 contra esa misma clase.

**Cómo se defiende el mago de las flechas.** Antes de ajustar la guardia del mago, este ganó 8 de 40 duelos y 3 de 48 combates de quintetos contra la arquera. Al repetir las mismas formaciones llegó a 19 y 6 victorias. Ajustamos cuándo se cubre y cuándo vuelve a avanzar. La vida, la armadura y el daño de las armas se mantuvieron. La ventaja de las arqueras sigue siendo grande cuando disparan en grupo.

Abre **Comparar clases** en el [registro de quintetos](resultados-cpu-v292.html#quintetos-8) para consultar cada cruce. La matriz completa también incluye los combates entre rivales de la misma clase. En ellos se registra un ganador y un perdedor de esa clase por partida. Los resultados describen equipos de una sola clase en estas condiciones. Conviene revisar las formaciones mixtas por separado.

### Cómo pelear contra cinco arqueras

Comparamos seis equipos contra las mismas cinco arqueras. En cada mapa de Batalla por equipos se jugaron cuatro partidas por formación. El equipo retador jugó en ambos colores y salió desde las dos bases. Todos fueron veteranos, sin invocaciones, a diez bajas. Los enlaces de la primera columna abren la formación en Cage. Las dos columnas de bajas suman las bajas personales de cada equipo. Si la lava acaba con un luchador sin que se acredite una baja a otro, el rival recibe un punto en el marcador de la partida.

| Equipo retador | Victorias en 48 partidas | Bajas a favor | Bajas en contra | Asistencias |
| --- | ---: | ---: | ---: | ---: |
| [Cinco magos](resultados-cpu-v292.html#quintetos-7) | 6 | 281 | 465 | 441 |
| [Tres magos y dos espadachines](resultados-cpu-v292.html#cpu1-Cage-teamdeath-1-2vx-4vx-1vx-4vx-2vx-4vx-1vx-4vx-1vx-4vx) | 8 | 320 | 464 | 468 |
| [Tres magos y dos ninjas](resultados-cpu-v292.html#cpu1-Cage-teamdeath-1-3vx-4vx-1vx-4vx-3vx-4vx-1vx-4vx-1vx-4vx) | 10 | 355 | 453 | 534 |
| [Tres magos y dos arqueras](resultados-cpu-v292.html#cpu1-Cage-teamdeath-1-4vx-4vx-1vx-4vx-4vx-4vx-1vx-4vx-1vx-4vx) | 5 | 316 | 469 | 452 |
| [Tres magos y dos herreros](resultados-cpu-v292.html#cpu1-Cage-teamdeath-1-5vx-4vx-1vx-4vx-5vx-4vx-1vx-4vx-1vx-4vx) | 3 | 303 | 474 | 414 |
| [Una clase de cada tipo](resultados-cpu-v292.html#cpu1-Cage-teamdeath-1-1vx-4vx-2vx-4vx-3vx-4vx-4vx-4vx-5vx-4vx) | 13 | 380 | 448 | 620 |

En Cage, el equipo con las cinco clases ganó tres de cuatro. Abre [la partida 20 con el marcador 9–9](contra-arqueras-cpu-v292.html#20?t=76.1&p=8&z=1) y pulsa **Espacio**. La arquera roja 08 se levanta, elimina a la arquera azul 01 y decide la partida por 10–9. Termina con cuatro bajas y cuatro asistencias. Pulsa **B** para ver la [partida 18](contra-arqueras-cpu-v292.html#18?t=63.5&p=4&z=1) con las bases normales. Allí el espadachín 04 consiguió la décima baja y el rojo ganó 10–7.

Para cambiar el equipo, abre [la formación de la partida 20](resultados-cpu-v292.html#cpu1-Cage-teamdeath-1r-4vx-1vx-4vx-2vx-4vx-3vx-4vx-4vx-4vx-5vx). En los doce mapas, esta formación fue la que más veces venció de las seis que probamos. Aun así, perdió 35 partidas. En los quintetos de una sola clase, las cinco ninjas ganaron 32 de 48 contra arqueras. La ventaja depende de la composición y el escenario.

La fila de cinco magos procede de **Quintetos**. Las otras cinco forman un [lote de 240 combates](contra-arqueras-cpu-v292.html) con 2.400 participaciones, aparte de las 1.718 del registro. Puedes abrir su [CSV](contra-arqueras-cpu-v292.csv) en **Mi CSV** para consultar puesto por puesto, editar los equipos o [repetir las formaciones](#repetir-solo-las-formaciones-que-te-interesan).

### Caídas junto a la pared de Cage

Abre el [vídeo de la caída antes y después del ajuste](cpu-caida-cage-v292.mp4) o [sigue al mago azul 09](contra-arqueras-cpu-v292.html#13?t=18&p=9&z=1) en la partida 13. Un impacto lo derriba sobre otro combatiente junto a la pared inclinada. Antes se quedaba encima durante 4,88 segundos. Al intentar bajar, un paso anulaba el anterior.

Ahora busca una salida por los lados si lleva 0,4 s apoyado en otro cuerpo. En esta pelea se libera en 0,65 s. A los 20,1 s se está levantando en el suelo, a los 20,5 s vuelve a saltar y a los 21,5 s lanza púas de hielo. Pasó de 250 a 425 puntos de daño. También cambió el desenlace de la pelea. Antes ganaba el azul 10–8 en 85,69 s. Ahora gana el rojo 10–6 en 67,83 s.

### Siete series que puedes repetir

En [Dos líderes distintos](cpu-serie.png), el azul gana la serie **3–1** tras **1 min 19,8 s** de combate. Pulsa **G / Y** en el marcador final para consultar la [cuarta ronda](resultados-cpu-v292.html#serie-lideres-4). El rojo derribó al líder azul en **18,5 s**. Vuelve a pulsar el mismo botón para comparar las bajas, las asistencias y el daño con los totales de la serie.

En [Series](resultados-cpu-v292.html#serie-pesados-1), el código de **Editar formación → Copiar código** abre en el juego la serie desde la primera ronda. Los enlaces de la primera columna llevan al resultado en el registro. Los de la segunda abren el editor con las condiciones de partida.

| Serie | Abrir la formación | Ganador | Qué ocurrió |
| --- | --- | --- | --- |
| [Frente de acero](resultados-cpu-v292.html#serie-pesados-3) | [Cage · 4 rondas](resultados-cpu-v292.html#cpu1-Cage-teamdeath-4-1vx-5vx-2vx-2vx-3vx-3vx-4vx-5vx-5vx-2vx) | Rojo 3–1 | Dos herreros, dos espadachines y una ninja derrotaron al equipo con las cinco clases. La tercera ronda terminó 9–10. |
| [A larga distancia](resultados-cpu-v292.html#serie-distancia-4) | [Cage · 4 rondas](resultados-cpu-v292.html#cpu1-Cage-teamdeath-4-1vx-1vx-2vx-1vx-3vx-4vx-4vx-4vx-5vx-5vx) | Azul 3–1 | El rojo ganó la segunda ronda 10–8. El azul respondió con otro 10–8. En la cuarta, con un 9–9, el [espadachín azul 03](recorridos-cpu-v292.html#serie-distancia-4?t=87.004&p=3&z=1) remató a la arquera 06 con una daga y cerró la serie. |
| [Dos líderes distintos](resultados-cpu-v292.html#serie-lideres-3) | [Snake · 4 rondas](resultados-cpu-v292.html#cpu1-Snake-boss-4-1v0-1v0-2v0-2v0-3v0L-3v0-4v0-4v0-5v0-5v0L) | Azul 3–1 | En la tercera ronda el azul derribó al líder rival con el marcador 2–2. En la cuarta el rojo ganó 2–1. |
| [Escolta en Altar](resultados-cpu-v292.html#serie-invocaciones-3) | [Altar · 3 rondas](resultados-cpu-v292.html#cpu1-Altar-golem-3-1n0-2n0-1n0-3n0-5n0-4n0-2n0-2n0-4n0-5n0) | Rojo 2–1 | En la segunda ronda [el mago azul 01 queda solo contra cuatro](recorridos-cpu-v292.html#serie-invocaciones-2?t=25.35&p=1&z=1) con un 1–4. [Empata con un abanico de púas](recorridos-cpu-v292.html#serie-invocaciones-2?t=45.399&p=1&z=1) y gana 5–4. En la tercera, [el herrero rojo 10 cierra la serie](recorridos-cpu-v292.html#serie-invocaciones-3?t=36.283&p=10&z=1) con un 5–0. |
| [Refuerzos en Cage](resultados-cpu-v292.html#serie-refuerzos-6) | [Cage · 7 rondas](resultados-cpu-v292.html#cpu1-Cage-teamdeath-7-1v1-2v2-2v3-3v4-3v9-4v10-4v11-5v12-5v13-1v15) | Rojo 4–3 | Los diez puestos invocaron criaturas. Hubo 75 invocaciones en total. El rojo aseguró la serie al ganar la sexta ronda 10–4. |
| [Bestias en Icefield](resultados-cpu-v292.html#serie-hielo-9) | [Icefield · 9 rondas](resultados-cpu-v292.html#cpu1-Icefield-teamdeath-9-1v7-5v6-5v14-1v8-4v5-4v18-3v16-3v17-2v2-2v3) | Rojo 5–4 | En la quinta ronda el mago 01 reunió los puntos para invocar a Dragon. El rojo aseguró la serie en la octava, aunque el azul ganó la última 10–8. |
| [La llegada de Dragon](resultados-cpu-v292.html#serie-dragon-6) | [Cage · 6 rondas](resultados-cpu-v292.html#cpu1-Cage-teamdeath-6-1v7-2ax-1v7-3ax-4vx-5ax-1v7-4ax-5v7-1ax) | Azul 5–1 | En la sexta ronda, el mago 07 invocó a Dragon, hizo dos bajas y dio tres asistencias. Sus 597 puntos de daño no bastaron para impedir la victoria roja por 10–9. |

Las dos series con criaturas elegidas para cada puesto, **Refuerzos en Cage** y **Bestias en Icefield**, cubren las 18 criaturas disponibles. En Cage hubo 75 invocaciones y en Icefield 65, para un total de 140. Cada invocación consume puntos. Si un bot todavía no tiene los suficientes, puede reunirlos en las rondas siguientes de la misma serie.

**Prueba de 21 rondas.** Para jugar una serie larga, abre [Refuerzos en Cage](resultados-cpu-v292.html#cpu1-Cage-teamdeath-21-1v1-2v2-2v3-3v4-3v9-4v10-4v11-5v12-5v13-1v15) o [Bestias en Icefield](resultados-cpu-v292.html#cpu1-Icefield-teamdeath-21-1v7-5v6-5v14-1v8-4v5-4v18-3v16-3v17-2v2-2v3) y copia el código. Al ampliar estas dos series hasta el máximo, las primeras siete y nueve rondas conservaron sus resultados. En Cage ganó el rojo 12–9 con 238 invocaciones entre los dos bandos. En Icefield ganó el azul 11–10 con 153. Las 42 rondas de esta prueba se cuentan aparte del registro.

### Seguir a las 18 criaturas

Los enlaces abren el momento de la invocación en Brave. Pulsa **Espacio** para verla en movimiento. La ficha muestra al dueño y, debajo, el nombre y la vida de su criatura. En **Momentos → Criatura de 01** puedes saltar a las invocaciones de ese puesto y a los golpes que sus criaturas dieron o recibieron. El número cambia con el puesto que selecciones.

Cada personaje empieza la serie con 800 CP. Gana puntos al hacer daño y conseguir bajas. El límite es de 1.600 CP para la ninja, 2.000 para la arquera, 2.500 para el espadachín, 3.000 para el herrero y 3.500 para el mago. Para invocar a Dragon, por ejemplo, elige un mago o un herrero y dale varias rondas para reunir los 3.000 CP.

La columna **Veces** suma las invocaciones de ambos equipos en las 16 rondas de **Refuerzos en Cage** y **Bestias en Icefield**. Cada fila muestra un ejemplo.

| Criatura | CP por invocación | Veces | Quién la invocó | Ver el momento |
| --- | ---: | ---: | --- | --- |
| Nak | 400 | 11 | Mago 01 | [Cage · ronda 1 · 2,483 s](recorridos-cpu-v292.html#serie-refuerzos-1?t=2.483&p=1&z=1&u=1) |
| Panzer | 600 | 25 | Espadachín 02 | [Cage · ronda 1 · 1,717 s](recorridos-cpu-v292.html#serie-refuerzos-1?t=1.717&p=2&z=1&u=1) |
| Crossbow | 650 | 21 | Espadachín 03 | [Cage · ronda 1 · 1,917 s](recorridos-cpu-v292.html#serie-refuerzos-1?t=1.917&p=3&z=1&u=1) |
| Blazer | 1.100 | 5 | Ninja 04 | [Cage · ronda 1 · 87,488 s](recorridos-cpu-v292.html#serie-refuerzos-1?t=87.488&p=4&z=1&u=1) |
| Golem | 2.000 | 3 | Arquera 05 | [Icefield · ronda 3 · 2,317 s](recorridos-cpu-v292.html#serie-hielo-3?t=2.317&p=5&z=1&u=1) |
| Taurus | 2.600 | 2 | Herrero 02 | [Icefield · ronda 6 · 1,717 s](recorridos-cpu-v292.html#serie-hielo-6?t=1.717&p=2&z=1&u=1) |
| Dragon | 3.000 | 1 | Mago 01 | [Icefield · ronda 5 · 27,033 s](recorridos-cpu-v292.html#serie-hielo-5?t=27.033&p=1&z=1&u=1) |
| SoulCannon | 2.000 | 2 | Mago 04 | [Icefield · ronda 3 · 77,869 s](recorridos-cpu-v292.html#serie-hielo-3?t=77.869&p=4&z=1&u=1) |
| Longbow | 1.200 | 5 | Ninja 05 | [Cage · ronda 2 · 2,317 s](recorridos-cpu-v292.html#serie-refuerzos-2?t=2.317&p=5&z=1&u=1) |
| IceWind | 1.500 | 3 | Arquera 06 | [Cage · ronda 2 · 2,517 s](recorridos-cpu-v292.html#serie-refuerzos-2?t=2.517&p=6&z=1&u=1) |
| BloodNak | 440 | 12 | Arquera 07 | [Cage · ronda 1 · 2,717 s](recorridos-cpu-v292.html#serie-refuerzos-1?t=2.717&p=7&z=1&u=1) |
| AssaultPanzer | 660 | 8 | Herrero 08 | [Cage · ronda 1 · 3,233 s](recorridos-cpu-v292.html#serie-refuerzos-1?t=3.233&p=8&z=1&u=1) |
| SkyBlazer | 1.200 | 6 | Herrero 09 | [Cage · ronda 2 · 40,616 s](recorridos-cpu-v292.html#serie-refuerzos-2?t=40.616&p=9&z=1&u=1) |
| IronGolem | 2.200 | 3 | Herrero 03 | [Icefield · ronda 3 · 35,333 s](recorridos-cpu-v292.html#serie-hielo-3?t=35.333&p=3&z=1&u=1) |
| BlackPanzer | 660 | 6 | Mago 10 | [Cage · ronda 1 · 3,383 s](recorridos-cpu-v292.html#serie-refuerzos-1?t=3.383&p=10&z=1&u=1) |
| BlackCrossbow | 400 | 18 | Ninja 07 | [Icefield · ronda 1 · 2,717 s](recorridos-cpu-v292.html#serie-hielo-1?t=2.717&p=7&z=1&u=1) |
| BlackBlazer | 1.200 | 6 | Ninja 08 | [Icefield · ronda 2 · 2,917 s](recorridos-cpu-v292.html#serie-hielo-2?t=2.917&p=8&z=1&u=1) |
| BlackTaurus | 2.000 | 3 | Arquera 06 | [Icefield · ronda 2 · 41,366 s](recorridos-cpu-v292.html#serie-hielo-2?t=41.366&p=6&z=1&u=1) |

**Dos BlackPanzer seguidos.** En [Cage a los 16,9 s](recorridos-cpu-v292.html#serie-refuerzos-6?t=16.9&p=10&z=1&u=1), al BlackPanzer del mago 10 le quedan 13 de vida. Pulsa **Mayús + →**. El herrero 09 lo elimina y a los [17 s](recorridos-cpu-v292.html#serie-refuerzos-6?t=17&p=10&z=1&u=1) aparece otro BlackPanzer con 150 de vida. El visor dibuja una ruta independiente para cada uno.

### Cómo salen del pozo de Gravity

El espadachín 09 caía sobre un Panzer aliado en una esquina y quedaba sin espacio para bajar. En la misma Guerra de gólems a 120 Hz, pasó de cero ataques a 14 y causó 398 de daño. Cuando las paredes cortan las dos salidas laterales, ahora puede deslizarse sobre la criatura hacia el lado libre. Tanto el jugador como la CPU conservan las colisiones.

Si un empujón tira al bot de una pasarela, vuelve a buscar una salida desde el suelo que pisó. En una Batalla por equipos a 30 Hz, la pausa horizontal más larga del mago 07 pasó de 18,07 a 4,17 s. En las galerías, los bots rodean a sus compañeros y bajan el escalón de un metro a pie. En 350 bajadas, la media pasó de 6,55 a 2,32 s. Las 350 subidas conservaron el salto. La prueba cubre 14 puntos, cinco clases y cinco frecuencias entre 20 y 240 Hz.

Comparamos **120 partidas de Gravity** antes y después de los ajustes, con 960 participaciones por versión. En cada modo se cambió la primera clase entre las cinco disponibles. Se probó con diez veteranos y con seis bots de nivel Normal a 30, 60 y 120 Hz. Las pausas horizontales de al menos diez segundos bajaron de 25 a 4. En los cuatro casos restantes el personaje subía o caía en el pozo.

Después de un derribo en el aire, el personaje recupera el control al terminar la animación si aún falta más de un segundo de caída y el suelo está a más de un metro. A diez muestras por segundo, el tiempo acumulado en la postura final de derribo tras agotarse la espera pasó de 125,9 a 0,7 s entre las 960 participaciones. La prueba compara dos versiones de desarrollo y se cuenta aparte del registro.

### Movimiento en equipo

Se compararon dos versiones con las mismas 283 configuraciones, 2.154 participaciones por versión. Para obtener la referencia se habilitó el puesto 01 como bot en la IA anterior, incluidas las invocaciones y el Caos. Se mantuvo la formación de cada prueba al repetirla con la IA de esta revisión. Esta comparación es independiente del registro.

| Prueba | Partidas | Puestos sin daño antes | Puestos sin daño ahora | Pausas largas antes | Pausas largas ahora |
| --- | ---: | ---: | ---: | ---: | ---: |
| Diez veteranos a 60 Hz | 82 | 48 | 11 | 16 | 4 |
| Seis bots de nivel Normal a 30 Hz | 41 | 12 | 6 | 9 | 2 |
| Equipos de varios tamaños a 30 Hz | 160 | 75 | 39 | 30 | 3 |
| **Total** | **283** | **135** | **56** | **55** | **9** |

Las 160 partidas de la tercera fila cubren 32 combinaciones de mapa y modo. En cada una se probó 1 vs 1 y 4 vs 4 en Normal, 2 vs 2 en Aprendiz y dos partidas 5 vs 5 con Veterano y Aprendiz intercambiando el color de equipo. Los 30 Hz corresponden a esta prueba de movimiento. El visor y las simulaciones del registro avanzan a 60 Hz.

**Cómo se contó una pausa larga.** Cada puesto vivo cuenta una vez si pasa al menos diez segundos sin causar daño, perder vida o armadura ni alejarse más de 0,6 m en horizontal de su posición de referencia. El contador se reinicia al cumplir cualquiera de esas acciones. En seis de los nueve casos de la segunda versión el mago preparaba o lanzaba ataques y cambiaba de arma. En los otros tres, un mago, un herrero y una arquera recorrían entre 25 y 32,2 m en vertical en Gravity. Todas las partidas se resolvieron antes del límite de tiempo.

**Paso hacia el portal de Draco.** Un Nak aliado en el camino hacía que el personaje repitiera el mismo paso lateral. Si cuatro intentos de rodearlo fallan, el bot vuelve a calcular la ruta. En la prueba con un Nak fijo, 23 de 65 recorridos superaban los seis segundos de plazo. Ahora las cinco clases pasan a las 13 frecuencias probadas, de 24 a 240 Hz.

En otra prueba se cambiaron la posición del obstáculo en 49 puntos, su radio entre cuatro valores y la frecuencia entre 30, 60 y 120 Hz. Con las cinco clases fueron 2.940 recorridos. Antes 285 se quedaban sin llegar en ocho segundos. Ahora los 2.940 llegan en 7,07 segundos o menos. En 14 recorridos se midió una superposición de los radios de menos de 0,007 mm al rozarse. Esta medida corresponde a los cuerpos de colisión.
