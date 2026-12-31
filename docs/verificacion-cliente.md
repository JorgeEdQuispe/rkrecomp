# Verificación del cliente local v292

Revisión del 29 y 30 de diciembre de 2026 con los paquetes locales de la edición internacional v292. Para jugar, consulta la [guía del cliente](guia-cliente-local.md). Para probar un ataque, entra en la [sala de héroes](sala-de-heroes.jpg), elige un arma y pulsa **Movimientos** o **Z / R3**.

## Qué se comprobó

Se utilizaron perfiles de prueba independientes. Cada prueba de Go cuenta una sola vez aunque se repita en otra plataforma, cambie de clase o tenga varios casos internos. En Linux y en la versión de Windows bajo Wine se aprobaron los **503 casos distintos**, 460 del cliente y 43 de lectura de recursos. Las pruebas y los dos ejecutables se compilaron a partir del mismo código.

El registro de la compilación final reúne **1.006 resultados aprobados**, sin omisiones. En una prueba adicional de Linux con `go test -race -tags nocgo` y sin los paquetes v292 se ejecutaron 270 casos y se omitieron 233 que requieren recursos externos. El detector no informó de accesos en conflicto en los casos ejecutados.

`go vet` terminó sin avisos en ambos destinos. Staticcheck 2025.1.1 mostró las mismas 21 observaciones de estilo sobre el uso de mayúsculas y puntuación en mensajes de error (`ST1005`) que en la copia anterior a esta revisión.

En compilaciones anteriores se observaron dos tipos de incidencia bajo Wine.

- `TestV292GravitySkylight` mostró `PASS` y notificó un error de memoria al cerrarse (`corrupted size vs. prev_size`). Se repitió la prueba en 20 procesos independientes. Los 20 devolvieron código cero. Otras cinco pruebas tuvieron errores de memoria al cerrar después de mostrar `PASS`. Las repeticiones aisladas de `TestV292ChargeSteps`, `TestV292SoloPadShortcuts`, `TestV292CombatArt`, `TestV292IcefieldSkylight` y `TestV292TutorialRetry` terminaron bien, entre ellas 24 de Icefield y 25 del reinicio del tutorial.
- Dos procesos terminaron por señal 9 después de mostrar `PASS` en `TestV292ExhibitionIsolation` y `TestV292RainSight`. Otros dos devolvieron 137 tras imprimir el resultado de [una guerra de líderes de ocho puestos en Cage](recorridos-cpu/Cage.html#vuelta-10) y de [un combate contra cinco arqueras en Altar](contra-arqueras-cpu-v292.html#115). Se repitió cada caso 20 veces en procesos separados, sin errores. En las 20 partidas de cada formación coincidieron los puestos, las trayectorias y los impactos con los de Linux. Ganó el rojo a los 22,22 s en Cage y a los 71,22 s en Altar.

Al generar las tablas de la versión final, un proceso de Wine devolvió 137 tras anunciar el resultado del [combate 135 en Covolt](contra-arqueras-cpu-v292.html#135). Se repitió la formación desde esa misma compilación diez veces con `wine` y diez desde `cmd` bajo Wine. Las 20 terminaron correctamente y reprodujeron la victoria roja en 67,80 s, con el mismo marcador y recorrido que en Linux. Se volvió a generar desde cero el conjunto de 240 peleas contra arqueras desde `cmd` bajo Wine. Los 240 combates terminaron correctamente. El CSV y los recorridos del lote completo fueron idénticos a los de Linux.

No se ha identificado la causa de esos cierres. El CSV de pruebas recoge las ejecuciones de la compilación final.

El [registro de las 503 pruebas](pruebas-v292.csv) indica el paquete, el archivo, la prueba y el resultado en cada plataforma. Los tiempos de cada prueba se redondean a centésimas de segundo. Un valor de 0,00 indica que la prueba terminó en menos de media centésima. Algunos casos corrieron en paralelo. Usa la [prueba gráfica](rendimiento-cliente.md) para comparar la fluidez del juego.

| Área | Prueba realizada | Resultado |
| --- | --- | --- |
| [Campaña](campana-v292.md) | Comenzar desde cero con cada clase, completar 48 etapas con el equipo inicial y volver a leer los cinco perfiles. | [240 victorias](recorridos-v292.csv). Las cinco clases lograron S y 110 bajas en la etapa 48. En la 29 sobrevivieron los tres gólems en las cinco rutas. |
| [Guías individuales](guia-cliente-local.md#practicar-una-oleada-con-tu-clase) | Cambiar de clase, retroceder por salas y oleadas, cancelar una búsqueda, abrir el mapa y practicar desde un cuadro. | El cambio de clase mantiene el encuadre en pausa. La práctica deja intactos el historial y los premios de la partida. |
| Cámara de victoria | Revisar el cuerpo, la ropa y las armas de las cinco clases en las 48 etapas, con siete campos de visión y ambos hombros. | 3.360 encuadres por plataforma. Antes de añadir el visor de CPU se revisaron también las 240 imágenes finales a 52° en Linux. |
| [Pasos y puntería](revision-movilidad.md#pasos-al-apuntar) | Medir giros, arranques, frenadas y desplazamientos a 30, 60 y 120 Hz. | 53.760 cuadros. Al revisar los cambios de pose se conservaron los contactos de combate. |
| [Arco de la arquera](revision-movilidad.md#el-arco-de-la-arquera) | Seguir las dos manos y la flecha en ocho animaciones normales y doce de Caos, con 13 muestras por animación. | El arco siguió la mano izquierda en las 260 muestras. La mano derecha mantuvo la flecha cuando correspondía. |
| IA de arena | Comprobar el lanzamiento del mago con tres niveles de dificultad a 20, 30, 60 y 120 Hz. Probar también interrupciones y contraataques al levantarse. | En cada combinación la bola de fuego alcanzó el blanco con carga completa y al menos una bomba hizo contacto durante la secuencia. |
| Escenario | Comparar la imagen del cielo diurno en StageC con y sin la cúpula decorativa. Comprobar también el ciclo del cielo en Icefield. | La cúpula dejó de tapar el cielo. La comparación de la vista de prueba dio cero píxeles de diferencia. |
| [Cooperativo](campana-v292.md#recorridos-cooperativos) | Repetir las 33 misiones que admiten invitados con todos sus puestos ocupados. | 18 victorias con dos personajes, 10 con tres y 5 con cuatro. Rangos S en 21, A en 9, B en 2 y C en 1. |
| Aprendizaje | Abrir los cinco tutoriales de clase y la primera misión. Probar las instrucciones, las demostraciones y el reinicio. | Las seis rutas se completaron. |
| [Arena](guia-cliente-local.md#arena-libre) | Resolver las combinaciones disponibles de 15 arenas con batalla por equipos, todos contra todos, guerra de líderes y guerra de gólems. | 41 partidas resueltas. Se probaron también la pantalla dividida, las series y los premios por perfil. |
| [Luchas entre bots](batallas-cpu-v292.md) | Dar los diez puestos a la CPU y comprobar las 41 combinaciones de mapa y modalidad. Verificar por separado el seguimiento, la cámara, las asistencias, la pausa, la revancha y la protección de perfiles. | 41 resultados coincidentes por plataforma. El [registro de 1.718 combates](resultados-cpu-v292.html) se generó de forma independiente con los dos ejecutables. |
| [Órdenes de equipo](batallas-cpu-v292.md#cómo-responden-a-las-órdenes) | Dar órdenes desde J1 y comprobar la respuesta de los cuatro aliados contra cinco rivales. | En Linux se compararon [310 partidas](ordenes-cpu-v292.html) con y sin la grabación de posiciones. En Windows bajo Wine se repitieron las 310 con grabación. |
| [Combate](revision-movilidad.md) | Ejecutar 87 técnicas de las cinco clases contra cada uno de los 29 blancos, primero a solas y luego en grupos de seis. | 2.523 casos individuales y 15.138 registros de posición en formación. El [CSV](efectos-por-victima.csv) conserva también los fallos y las técnicas sin daño directo. |
| Agarre | Acercarse de frente y por la espalda a 30, 60 y 120 Hz. | 450 agarres terminaron con un único contacto. La prueba de interrupción cubre la liberación adelantada. |
| [Repetición](guia-cliente-local.md#revisar-tu-propia-jugada) | Revisar los movimientos cuadro a cuadro, con un blanco y con seis. | 174 secuencias y 24.136 cuadros. La prueba de encuadre del visor revisó 97.240 vistas. |
| [Mandos](guia-cliente-local.md#ajustar-y-comprobar-un-mando) | Enviar ejes y botones simulados a raylib en cada puerto. Alternar cinco clases, dos esquemas, dos ajustes de zona muerta y tres frecuencias. | 1.920 comprobaciones. También se probaron cuatro mandos a la vez en Cage y en la etapa 19, con desconexión y reconexión del mando preferido. |
| [Armería](guia-cliente-local.md#preparar-el-equipo) | Probar 82 opciones por clase, incluidos los accesorios comunes, en los 11 niveles de mejora. | 410 combinaciones de clase y artículo, 4.510 previsualizaciones de atributos y 11.760 vistas de piezas. El equipo y el inventario originales se conservaron. |
| [Texturas](manual.md#opciones-y-personalización) | Exportar a una carpeta vacía y volver a la pestaña después de terminar. | 3.590 PNG, 14 BMP y 3 TGA. Sin errores de escritura. Una referencia carece de imagen base en los paquetes. |

### Comparación entre plataformas

Se ejecutó el cliente nativo en Linux x86-64 y la compilación de Windows x86-64 bajo Wine. Se compararon los dos resultados entre sí en esta compilación. Los recorridos individuales coincidieron en rango, tiempo, bajas, vida, oro y experiencia. En cooperativo coincidieron los rangos, tiempos, bajas y la vida de cada puesto. En cada plataforma se resolvieron 41 partidas con un puesto local y otras 41 entre bots. Para cada una se comprobó que el motivo de cierre y el tiempo coincidieran entre plataformas. En las 41 de CPU se compararon también el ganador, los marcadores, las bajas, las asistencias, el daño y las invocaciones con el [CSV generado por el cliente](batallas-cpu-v292.csv). Los 17.661 registros de contacto de ambas plataformas coincidieron fila por fila con el CSV.

Los recorridos de campaña demuestran una estrategia ganadora por clase y misión individual. Se emplean entradas reproducibles y perfiles independientes de la partida habitual. En esta edición, el comportamiento de enemigos, el reparto de premios, el refinamiento y las reglas de juego en grupo se calculan localmente. La comparación histórica se apoya en los archivos v292, la [guía de controles de Softnyx](https://rakion.softnyx.com/GameInfo/BeginnersGuide/Control.aspx) y las [fichas de técnicas de cada clase](revision-movilidad.md). No se ha verificado una coincidencia exacta con el servidor histórico.

Quedan fuera de estas mediciones la ejecución en un equipo con Windows nativo, el mando físico 8BitDo y la latencia de su conexión. Para comprobar un mando real, abre **Jugar → Práctica → Movimiento libre**, pulsa **7** y sigue los ejercicios con la simulación desactivada.

En esta instalación, `blazer/shield/projectile.tex` hace referencia a `Lightning03.tex`, ausente de los cinco paquetes. El exportador informa de la imagen que falta y conserva los demás archivos. El proyectil de fuego del Blazer en combate utiliza su propio modelo.

### Partidas de CPU con los ejecutables

Además del registro, se simularon 41 partidas de diez puestos con **cuatro jugadores locales y seis bots** en Linux. Se enviaron entradas al jugador principal y a los tres invitados mediante los controles del modo a pantalla dividida. Los cuatro puestos usaron perfiles temporales independientes. En cada partida se pidió guardar el resultado dos veces y se volvió a leer el historial de cada perfil. Las 164 entradas coincidieron con los datos de su puesto, incluidas las asistencias. No se repitió ningún premio. Las pruebas usaron entradas simuladas, sin conectar mandos físicos.

**Velocidad y cámara.** En Linux se reprodujeron las 41 partidas de Arena a 0,25×, 0,5×, 1×, 2× y 4×. Las 205 simulaciones dieron las mismas trayectorias y estadísticas que sus respectivas partidas de referencia. En 992.537 cuadros calculados se trazaron dos líneas desde la cámara al personaje seguido, una al torso y otra a la altura de la cabeza. El terreno no cortó ninguna de las líneas. Esta prueba geométrica no mide cuánto puede tapar un efecto de combate o un luchador cercano.

**Cámara al hombro en Castle.** Al rozar la jamba de una puerta, la distancia hasta el personaje podía caer a 0,19 m. Ahora la cámara se acerca al centro mientras falta espacio lateral. En esa posición conserva 7,1 m de distancia. Se comprobaron 9.000 posiciones de las partidas, 24 orientaciones, tres inclinaciones y los dos hombros. De las 1.296.000 vistas, 4.101 recuperaron la distancia completa, incluidas 896 en las que antes se desvanecía el personaje. Se comprobó por separado que al apuntar se conservara el encuadre.

**[Caídas en Cage](batallas-cpu-v292.md#caídas-junto-a-la-pared-de-cage).** En Linux se ensayaron 5.967 caídas de la arquera y 5.746 del mago junto a una pared y otros dos cuerpos. Se probó cada frecuencia entera de 20 a 240 Hz, con y sin entrada de movimiento. En las 11.713 pruebas llegaron al suelo sin atravesar la pared ni los cuerpos. La caída más larga duró 1,30 s. `TestV292CageBodyLanding` conserva 64 casos de Arena y dos controles fuera de Arena. Al limitar el cambio a Arena se recuperó también el resultado de la arquera en la etapa 27 de campaña.

**Fin de ronda.** En una comparación previa al ajuste de las caídas en Cage se revisaron las 1.019.322 muestras de las 1.718 peleas de CPU antes y después de corregir el aviso de reaparición. En 1.605 partidas se retiraron 2.344 avisos de reaparición al final del combate, incluidos 714 de líderes. Los derrotados figuran como «Fuera de combate». No cambiaron las posiciones, los impactos, las acciones durante el combate ni los resultados.

**Desde la portada.** En un perfil temporal de Linux se abrió **Jugar**, se resaltó **Arena libre** y se entró en el editor con **V**. Se preparó [un cinco contra cinco en Cage](resultados-cpu-v292.html#cpu1-Cage-teamdeath-1r-3v1-3v1-4v2-4v2-5v3-5v3-1v1-1v1-2v2-2v2) con bases invertidas, una clase de cada tipo por bando e invocaciones iguales. Se copió el código, se restableció la alineación y se pegó el código. Durante el combate se siguió al mago 07, se avanzó un cuadro en pausa y se usó la cámara automática a 4×. El rojo ganó 10–7 en 88,34 s. El CSV de los diez puestos, las 20 invocaciones y las 1.103 muestras del recorrido coincidieron con la simulación independiente del código. Al volver con **F2** se comprobó el historial en dos perfiles de prueba. El primero seguía vacío. En el segundo, la pantalla con las cinco rondas guardadas fue idéntica antes y después de la exhibición.

**[Asistencias en el historial](guia-cliente-local.md#consultar-las-asistencias).** En Cage se manejó a la ninja junto a cuatro bots y se probaron las órdenes **F1–F4**. Al cambiar de blanco con **T** se pudo distinguir a la [criatura de la arquera](arena-objetivo.png) de la propia arquera. Al enfrentar a cuatro aliados veteranos con cinco aprendices, el azul ganó [10–3](arena-resultado.png). Se comprobaron una baja, una asistencia, 43 de daño, 50 de oro y 13 de experiencia en la ronda. El [historial](arena-historial.png) conservó las cinco rondas del perfil de prueba. La pestaña **Rondas** distinguió la primera, sin datos de asistencia, de tres rondas con cero y una con una asistencia. Los totales en **Clases**, **Modalidades** y **Mapas** indicaron que el recuento era parcial.

**Marcador.** En la [serie de Snake](cpu-serie.png), la pantalla final mostró la victoria azul por 3–1 y un tiempo de combate total de 1 min 19,8 s. Con **G** se recuperó la victoria roja de la cuarta ronda, de 18,5 s. Al iniciar otra serie se reiniciaron tanto el reloj como los marcadores. Se guardó un recorrido tras la segunda ronda y otro al terminar. Ambos coincidieron con la simulación por línea de comandos, al igual que las dos exportaciones de resultados, una parcial de 20 filas y la completa de 40.

**Órdenes y objetivos.** En una primera revisión de las 310 partidas de órdenes se añadieron 158 muestras en 37 partidas para que cada cambio de blanco coincidiera con el cuadro en que se produjo. Se conservaron todas las muestras existentes. Tras los ajustes de movimiento se revisaron las 310 en Brave. Las 1.136 órdenes y los 1.222 cambios de texto de objetivo tuvieron una muestra en el instante exacto. Al cierre, los 841 puestos derrotados figuraban fuera de combate.

**Altar desde la carpeta instalada.** Se inició `bin/rakion -ver-cpu arena-20` en Linux con la configuración vacía y se confirmó la carpeta v292. En el mapa táctico se siguió a la ninja 04. Con la simulación en pausa a 4×, **F** avanzó de 34,266 a 34,283 s. Se pulsó **8** para seguir a la arquera roja, que llevaba la espada. [Su último disparo](recorridos-cpu-v292.html#arena-20?t=38.733&p=8&z=1) quitó el punto de vida que le quedaba al maestro azul. El rojo ganó en 38,733 s. Las diez filas del marcador, las 473 muestras y los 100 impactos coincidieron con la simulación de Windows bajo Wine. Al pulsar dos veces **T** se obtuvo la misma ruta y un solo archivo. De vuelta en [Arena libre](arena-modos.png), el historial seguía vacío.

**Cage en Windows bajo Wine.** Se abrió `rakion.exe -ver-cpu arena-1`, se pausó el combate, se consultó el mapa y se siguió a la arquera 07 a 4×. En una segunda pasada se seleccionó a la ninja 05 con un clic en el mapa. Con la velocidad en 4× y la partida en pausa, **F** hizo avanzar el reloj de 9,917 a 9,933 s. Se giró la cámara y se reanudó el combate. El azul ganó 10–9 en 91,81 s. La ninja 05 sumó siete bajas y el espadachín 03, nueve asistencias. El marcador copiado con **S** coincidió en sus diez filas con el CSV de Linux. El recorrido guardado con **T** conservó las 1.138 muestras de la simulación por lotes y la ruta que se copió al portapapeles apuntó al archivo correspondiente. En Brave se abrió la repetición guardada, se siguió a Crossbow del puesto 05 a los 2,317 s y se recuperó la misma posición al recargar el enlace.

**Seguimiento de criaturas en Brave.** El visor reconoció las 1.829 invocaciones de 214 partidas. En 28 ocasiones el puesto volvía a invocar a la misma especie antes de la siguiente muestra. Ahora se distingue cada invocación por el contador de ese puesto. En [Cage](recorridos-cpu-v292.html#serie-refuerzos-6?t=17&p=10&z=1&u=1), por ejemplo, aparecen la caída del primer BlackPanzer y la invocación del segundo en el mismo instante.

Se seleccionaron las 1.829 invocaciones desde **Momentos**. Se comprobaron el nombre, la vida, la posición del centro del mapa y el enlace. Al avanzar un segundo o hasta el final de la ronda, 1.807 seguían en el plano y en los otros 22 casos la cámara había vuelto al dueño. Se probaron también los [18 enlaces por especie](batallas-cpu-v292.md#seguir-a-las-18-criaturas) con anchos de 320, 390, 780, 1.024 y 1.330 píxeles. El verificador de recorridos detectó los seis casos con datos alterados, incluidas dos criaturas activas del mismo bot y un cambio de especie sin una nueva invocación.

**Movimiento de los bots.** Se analizaron **2.268 partidas**. A las [1.718 del registro](resultados-cpu-v292.html) se sumaron [240 contra arqueras](contra-arqueras-cpu-v292.html) y [310 con órdenes](ordenes-cpu-v292.html). Los recorridos contienen 1.423.178 muestras y 256.234 impactos. Se contaron 17.600 participaciones, una por puesto y ronda. En 310 se simularon las entradas de J1. En las **17.290 de CPU** se comprobó que el personaje se alejara más de 60 cm del punto de salida en tres dimensiones. Hubo 269 participaciones sin daño infligido.

En 176 participaciones un bot vivo pasó al menos diez segundos seguidos sin cambios en su posición ni en los demás datos registrados. Los 176 estaban de pie y en escolta. En 172 casos defendían al maestro azul y en cuatro acompañaban a otro luchador. La espera más larga duró 111,872 s. [En Castle, la ninja 07](ordenes-cpu-v292.html#46?t=261.28&p=7&z=1) salió a interceptar al portador rival y le hizo 92 de daño.

También se buscaron intervalos de diez segundos dentro de un radio de 60 cm sin cambios de vida, armadura, daño, invocaciones ni bendiciones. Se encontraron en 210 participaciones, tres de ellas sin daño en toda la partida. Las tres correspondían a **F2 · Defender**. Se pueden revisar en las partidas [104](ordenes-cpu-v292.html#104?t=25.8&p=3&z=1), [128](ordenes-cpu-v292.html#128?t=57.399&p=9&z=1) y [149](ordenes-cpu-v292.html#149?t=15.1&p=7&z=1).

**Rutas y archivos ya existentes.** Desde los dos ejecutables de `bin` se guardaron las partidas `arena-1`, `arena-20`, `equipos-36`, `duelos-42` y `quintetos-8` en carpetas y archivos con espacios, tildes y ñ. En los cinco casos coincidieron los CSV y los HTML. Se intentó guardar otra partida con el CSV ocupado, con el HTML ocupado y con la misma ruta para ambos. En las dos plataformas se conservaron los archivos anteriores y no quedaron archivos nuevos de esos intentos.

**Series de 21 rondas.** En Linux se ampliaron a 21 rondas las series de [refuerzos en Cage](resultados-cpu-v292.html#serie-refuerzos-1) y [hielo en Icefield](resultados-cpu-v292.html#serie-hielo-1). El rojo ganó 12–9 en Cage y el azul 11–10 en Icefield. Todas las participaciones causaron daño. En Brave se revisaron las 42 rondas, 20 parejas con las bases intercambiadas y 391 invocaciones. En la décima ronda de Cage cayó un Nak a los 37,600 s. A los 37,616 s apareció otro y cayó de un solo golpe de 50. **Momentos** muestra la aparición antes de esa segunda baja.

En otra serie de 21 rondas en Snake se enfrentaron cinco aprendices azules y cinco veteranos rojos en Guerra de líderes. El rojo ganó las 21, once con bases invertidas. El CSV y el recorrido coincidieron byte por byte en Linux y en Windows bajo Wine. El registro en Brave importó el CSV de Windows, mostró las 21 victorias del nivel Veterano y exportó las 210 filas sin cambios. Estas pruebas de duración máxima se cuentan por separado de las 2.268 partidas.

**Registro en Brave.** Se abrieron los archivos locales en perfiles temporales, en ventanas de 320 a 1.440 píxeles de ancho. Se comprobaron las siete series, los recorridos de los 15 mapas, el cambio de base en las 220 parejas de partidas, la importación de CSV y la edición de alineaciones. Se contrastaron los 80 [combates destacados](recorridos-cpu-v292.html) con los recorridos completos. Los seis vídeos del registro muestran el juego a 1280 × 720. Las comparaciones de [dos órdenes en Lava](cpu-ordenes-v292.mp4) y de [la caída en Cage](cpu-caida-cage-v292.mp4) muestran dos partidas en paralelo a media velocidad en 1920 × 1080. Los ocho vídeos van a 30 cuadros por segundo y no tienen audio. Al grabar se compararon los movimientos y los resultados con sus partidas en el registro.

## Comprobaciones de versiones anteriores

Las siguientes pruebas manuales de inicio, controles y duelo corresponden a la revisión previa al visor de CPU. Se incluyen como antecedentes. El registro del principio de esta página detalla las pruebas de Go que sí se repitieron con los ejecutables de prueba de esta revisión.

### Mantener la sesión de Xvfb

En una pasada larga de una versión anterior, tres aperturas de ventana fallaron al encadenar pruebas. X11 indicó que no se podía abrir la pantalla virtual. Se ejecutaron `TestV292ChargeSteps`, `TestV292ChargeAgainstPracticeBody` y `TestV292GearLooks` nueve veces cada una con `-noreset`. Las 27 ejecuciones terminaron bien. Las órdenes de Linux mantienen el servidor gráfico activo entre ventanas.

### Primer inicio

Se inició el juego sin argumentos con perfiles vacíos en Linux y en Windows bajo Wine. Se confirmó la instalación local y se cerró el juego. En ambos casos, el segundo inicio abrió la portada con la ruta guardada. En Linux se simuló también una instalación trasladada. Dos rutas inválidas dejaron intacta la anterior. Al confirmar una nueva ruta con espacios y tilde, se guardó y se recuperó al abrir el juego otra vez.

En dos intentos iniciales en Linux con Xvfb, una compilación anterior cerró la ventana antes de confirmar la carpeta. No se pudo aislar la causa. En 100 inicios con aquella versión se comprobó que aparecía el botón de confirmación. Se cancelaron 50 con **Esc** y 50 cerrando la ventana. Los 100 terminaron sin guardar la carpeta.

En Linux se comprobó la apertura con X11 y con Wayland, así como el paso a X11 cuando fallaba Wayland. En siete pruebas sin pantalla válida, el cliente avisó del problema antes de intentar dibujar y conservó las preferencias. Se incluyeron el juego, el visor de multitudes y la medición de arena.

### Pruebas con los ejecutables

- **Linux con Radeon RX 9060 XT, 960 × 600 al 120 % de interfaz**. En Movimiento libre, **7** abrió la prueba de mando. Con **8** se activó la simulación. [Las cinco clases completaron sus ocho ejercicios](mando-simulado-v292.png). Con **F9** se cambió al perfil clásico y se repitieron las 40 comprobaciones. La puntuación de la simulación y la del mando se mostraron por separado.
- **Linux, 760 × 520 al 120 % de interfaz**. En la vista de entrada se arrastró el stick izquierdo con el ratón hasta fuera del círculo y se soltó. Al reabrir el juego se conservaron el hombro izquierdo y los 65° de campo de visión. En la etapa 12 se pasó del mago al espadachín, se consultó el mapa y se tomó el control a los 7,1 segundos, en la segunda oleada. Tras moverse y atacar, se volvió con **Esc**. Las imágenes anterior y posterior a la práctica coincidieron píxel por píxel. La guía terminó con rango S y la misión seguía pendiente.
- **Windows bajo Wine, 1080 × 660**. En la etapa 7 se cambiaron las clases con **F3** hasta llegar a la arquera. Se retrocedió con **Re Pág** de la victoria a los 191,1 segundos al disparo de los 181,1 segundos. Al pulsar **Fin** se recuperó la misma imagen de victoria, con rango S, 45 de vida y 480 CP. El perfil seguía con cero victorias, oro y experiencia.
- **Linux con Radeon RX 9060 XT, 1280 × 720**. Se probaron los cambios de clase en la etapa 48, incluidas la [victoria de la ninja](guia-final-ninja-v292.png) y la [victoria de la arquera](guia-victoria-v292.jpg). Al retroceder con la arquera se recuperó el disparo rápido de la oleada 15. Al volver al final se vio la oleada 16 y el rango S.

### Duelo en dos ventanas

Se utilizaron salas locales aisladas con 100 ms de latencia simulada de ida y vuelta. Las ventanas se dibujaron por software en Xvfb. Los FPS visibles en la captura corresponden a esa prueba.

- **Cage, dos ventanas de Linux.** Se detuvo la pantalla virtual durante 14 segundos mientras la sala seguía en marcha. Las ventanas registraron intervalos de 14,04 y 14,29 segundos. Las dos conservaron su plaza. Tras volver a jugar, la ninja y la arquera terminaron el intercambio con 119 y 117 de vida. Se abrieron los dos mapas y se cerró J2. J1 recuperó la plaza libre con **F6** y se probó el movimiento en Caos. Después se cerró J1 y J2 volvió a abrir la plaza libre.
- **Icefield, Linux y Windows bajo Wine.** Se usaron dos espadachines y se cambió el foco para atacar desde cada ventana. Los dos golpes de espada y los doce impactos de daga coincidieron en los registros de ambos clientes y de la sala. [El mismo final de ronda visto desde las dos ventanas](duelo-icefield-v292.png) muestra la victoria de J1 y la derrota de J2. J2 pidió la revancha con **R**. Ambos recuperaron 150 de vida y de armadura con el marcador en 1–0.

`TestPCDuelGuestPausedWindow` comprueba que los controles de ambos puestos vuelvan a reposo durante una pausa de dibujo. También verifica que no se repitan los mensajes de chat, que la cola conserve el estado reciente y que la siguiente entrada se reciba sin arrastrar un golpe anterior.

### Búsqueda en las guías

Estas mediciones de búsqueda corresponden a la revisión del 27 de diciembre de 2026.

En una comprobación adicional de Linux se reprodujeron las 240 guías individuales, con la cámara sobre el hombro izquierdo en las etapas pares y sobre el derecho en las impares. Se tomó el control al 10 % de cada ruta, se movió al personaje y se volvió a la guía. Al recuperar el cuadro se compararon posición, arma, vida y cámara. Los rangos, tiempos, bajas o salas y vida final coincidieron con los del [registro de campaña](recorridos-v292.csv). La partida que quedó abierta mantuvo su progreso.

Para medir la espera al saltar hasta el final, se pausó cada guía en el primer cuadro con los recursos cargados y se midió desde la orden de salto hasta presentar la victoria en 3D. En los saltos largos la versión con mapa dibujaba el mapa y seguía simulando todos los movimientos. La versión anterior dibujaba también las escenas 3D intermedias.

| Guía | Duración de la ruta | Espera anterior | Espera con mapa | Reducción |
| --- | ---: | ---: | ---: | ---: |
| 04 · Mago | 78,00 s | 1,17 s | 0,32 s | 72,7 % |
| 19 · Cuatro arqueras | 139,45 s | 10,08 s | 1,43 s | 85,8 % |
| 48 · Ninja | 218,00 s | 9,52 s | 1,88 s | 80,2 % |

Cada valor de espera es la mediana de tres pasadas en Linux a 1280 × 720, con Xvfb y renderizado por software en dos hilos. Los porcentajes se calcularon antes del redondeo. La duración corresponde a las entradas grabadas a 20 Hz. El reloj de misión se muestra por separado en la [tabla de resultados](campana-v292.md). Las 18 reproducciones terminaron en el mismo cuadro de su ruta y con rango S. Los tiempos de espera dependen del equipo.

## Identificar los ejecutables

Los ejecutables de `main` se generaron con Go 1.23.4 y raylib-go v0.63.0 mediante los [comandos de compilación](../README.md#compilar). La opción `-buildvcs=false` evita incorporar los datos del repositorio local. Por eso las [huellas SHA-256](../SHA256SUMS) difieren de las de la compilación local usada para las pruebas del 30 de diciembre.

El binario de Linux ocupa 37.896.452 bytes y el de Windows, 38.197.248 bytes. Ambos incluyen las 283 grabaciones en el [formato compacto](campana-v292.md#leer-y-editar-una-grabación).

Desde la raíz del repositorio, ejecuta `sha256sum -c SHA256SUMS` en Linux. En PowerShell usa `Get-FileHash -Algorithm SHA256 bin/rakion.exe` y compara el resultado con la segunda línea del archivo.

## Cómo repetir las pruebas

Desde la raíz del proyecto en Linux, con Go, Xvfb y [Potrace](https://potrace.sourceforge.net/) instalados, sustituye la ruta por la de tu copia v292. El primer comando de pruebas ejecuta los dos paquetes completos. Los siguientes permiten centrarse en las entradas y la cámara, los pasos al apuntar, las reacciones de la IA, las guías y las exhibiciones de CPU. El último comprueba el inicio y la sala de duelo.

```sh
export CGO_ENABLED=0
export RAKION_TEST_V292="/ruta/a/RIS_v292"
xvfb-run -a -s "-screen 0 1920x1080x24 -noreset" env -u WAYLAND_DISPLAY XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 \
  go test -count=1 -timeout=90m ./cmd/rakion ./internal/rkassets

xvfb-run -a -s "-screen 0 1920x1080x24 -noreset" env -u WAYLAND_DISPLAY XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 \
  go test -count=1 -timeout=15m -v \
  -run '^TestV292(PadSignals|SplitSignals|SoloPadShortcuts|PadTrial|MoveLab|PracticeReplay|OptionsPreview|BowGrip)$' ./cmd/rakion

xvfb-run -a -s "-screen 0 1920x1080x24 -noreset" env -u WAYLAND_DISPLAY XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 \
  go test -count=1 -timeout=15m -v \
  -run '^TestV292(AimStepClearance|AimStepContacts)$' ./internal/rkassets

xvfb-run -a -s "-screen 0 1920x1080x24 -noreset" env -u WAYLAND_DISPLAY XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 \
  go test -count=1 -timeout=15m -v \
  -run '^Test(ArenaMageCasting|BotInterruptedCast|VeteranRecoveryButtons|GuideCameraTiming|GuideSeekPreview|V292(GuideCameraClearance|SoloGuideClasses|GuideWaveNavigation))$' ./cmd/rakion

xvfb-run -a -s "-screen 0 1920x1080x24 -noreset" env -u WAYLAND_DISPLAY XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 \
  go test -count=1 -timeout=30m -v \
  -run '^Test(CPU.*|Exhibition.*|BattleOrder.*|BattleResultViews|BattleReceipts|BattleHistoryAssists|ScoreboardRoles|Arena(Bot|Mage|Bow|Spell|Escort).*|ArenaAssists|V292(Bot.*|CPU.*|BattleOrderSeries|BattleEscortRelease|CageBodyLanding|CastleShoulderCorner|Exhibition.*|Gravity.*))$' ./cmd/rakion

go test -count=1 -run '^Test(LinuxWindowBackends|PCDuel(Guest.*|RoomRejoin|InputDelayKeepsClickBetweenFrames))$' ./cmd/rakion
```

Para repetir las pruebas de movimiento, mandos y cámara en PowerShell con Go, cambia la ruta por la de tu instalación. Cada caso abre y cierra su propio proceso. Este fue el método empleado para las pruebas gráficas en Wine porque una ejecución conjunta se cerró al abrir la segunda ventana de prueba.

```powershell
$env:CGO_ENABLED = '0'
$env:RAKION_TEST_V292 = 'C:\Juegos\RIS_v292'
foreach ($caso in 'PadSignals', 'SplitSignals', 'SoloPadShortcuts', 'PadTrial', 'MoveLab', 'PracticeReplay', 'OptionsPreview', 'BowGrip', 'CPUExhibitions', 'ExhibitionIsolation', 'BotTechniques', 'BotRelease', 'BattleOrderSeries', 'BattleEscortRelease', 'CageBodyLanding', 'CastleShoulderCorner') {
    go test -count=1 -timeout=30m -v -run ('^TestV292' + $caso + '$') ./cmd/rakion
    if ($LASTEXITCODE -ne 0) { throw "Falló $caso" }
}
```

Potrace solo interviene en la prueba de trazado vectorial y en la herramienta de exportación de contornos. Puedes jugar sin instalarlo. Sin `RAKION_TEST_V292` se omiten los casos que necesitan paquetes locales. Para auditar el resultado, usa `-v` y comprueba que cada nombre esperado tenga un resultado `PASS` y que no aparezcan casos `SKIP` ni `FAIL`.

Consulta las [mediciones de rendimiento](rendimiento-cliente.md) para repetir las pruebas a 1080p con una o cuatro cámaras, comparar las dos tarjetas gráficas y elegir la calidad 3D.
