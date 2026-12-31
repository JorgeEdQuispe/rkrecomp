# RKRecomp · Manual del cliente local

El cliente de escritorio de este proyecto permite jugar en local con los
archivos de la instalación internacional v292 del jugador. Está escrito en
Go y usa una ventana 3D nativa. Lee la [guía de juego](guia-cliente-local.md)
para empezar, preparar una partida con amigos o revisar una técnica paso a paso.
Consulta las [pruebas de campaña y combate](verificacion-cliente.md)
y las [mediciones de rendimiento](rendimiento-cliente.md).
En el [vídeo de las cinco clases](campana-cinco-clases-v292.mp4) puedes
ver los ataques en movimiento y el final de la etapa 48 en 32,5 segundos.

> ⚠️ Proyecto independiente de uso personal y educativo. Requiere una copia legítima del juego.
> No redistribuir assets ni montar servidores públicos.

| Quiero… | Ir a |
| --- | --- |
| Empezar a jugar | [Instalación](#cliente-nativo-linux-y-windows-x86-64) · [Primera partida](guia-cliente-local.md#tu-primera-partida) · [Multijugador local](#multijugador-local) |
| Ajustar el juego | [Opciones](#opciones-y-personalización) · [Cámara](guia-cliente-local.md#ajustar-la-cámara) · [Mando](guia-cliente-local.md#ajustar-y-comprobar-un-mando) · [Rendimiento](#medir-el-rendimiento) |
| Aprender una técnica | [Controles](#controles-y-combate) · [Clases](#técnicas-de-las-cinco-clases) · [Práctica](#consola-y-práctica) · [Revisar un golpe](revision-movilidad.md#cómo-comprobar-un-golpe-en-el-juego) |
| Ver a la CPU luchar | [Preparar equipos](guia-cliente-local.md#ver-pelear-a-la-cpu) · [Ver un 5 vs 5](cpu-v292.mp4) · [Seguir al espadachín](recorridos-cpu-v292.html#arena-1?t=88.721&p=2&z=1) · [Comparar partidas y clases](resultados-cpu-v292.html) · [Repetir las simulaciones](batallas-cpu-v292.md) |
| Dirigir a mis aliados | [Órdenes de equipo](guia-cliente-local.md#dar-órdenes-a-los-bots) · [Dos peleas en paralelo](cpu-ordenes-v292.mp4) · [Comparar las cuatro órdenes](ordenes-cpu-v292.html#9?t=2.5&p=3&z=1) |
| Superar una etapa | [Campaña y arenas](#campaña-y-arenas) · [Practicar una oleada](guia-cliente-local.md#practicar-una-oleada-con-tu-clase) · [Recorridos por clase](campana-v292.md) |
| Trabajar en el cliente | [Compilar](../README.md#compilar) · [Pruebas](verificacion-cliente.md) · [Formato de las guías](campana-v292.md#leer-y-editar-una-grabación) |

## Cliente nativo (Linux y Windows x86-64)

En Linux ejecuta `./bin/rakion` desde esta carpeta. En Windows abre
`bin/rakion.exe`. Ambos abren una ventana 3D propia, sin navegador ni servidor.
**Base actual: Rakion Internacional v292 (enero de 2008).** Al abrirlo por primera vez sin argumentos, **elige la carpeta de tu copia original**.
Puedes navegar, pegar la ruta completa o arrastrar la carpeta a la ventana. Si se detectó
una instalación, el explorador empieza allí, pero debes confirmarla. Pulsa **Usar esta
carpeta y jugar** cuando el cliente reconozca los paquetes `ModelsSV.xfs`, `LevelsSV.xfs`
y `TexturesSV.xfs`. No selecciones un instalador ni un `.xfs` individual.

Solo se guarda la ruta, no se copian los recursos. El próximo inicio abre la portada;
si mueves la instalación, el cliente vuelve a pedirla. Para cambiarla voluntariamente:
**Opciones → General → Elegir carpeta del juego** (se aplica al próximo inicio normal).
`-game "/ruta/a/v292"` y `RAKION_GAME_DIR` siguen teniendo prioridad y no cambian
la ruta guardada. El cliente también busca candidatos en `rakion-recomp/RIS_v292`
de datos de usuario y en las bibliotecas de Steam; detectar una carpeta no garantiza
que sea la edición compatible.

### Multijugador local

**Para jugar en una sola ventana**, entra en **Jugar → Arena libre** y abre
**Alineación** en una batalla. En **Stages**, pulsa **D** en una de las 33
etapas cooperativas. Puedes usar un teclado compartido o combinarlo con mandos.
En la portada, **P / Y** permite escoger uno de seis perfiles y cambiar su nombre.
El primero conserva las partidas que ya tenías en `etapas`.

**Duelo para dos en ventanas independientes.** Pulsa **Duelo en PC** o **F6**
en la portada para abrir Cage. Desde **Jugar → Duelo en PC** puedes elegir
entre 15 arenas. También puedes ejecutar `./bin/rakion -duelo-pc` en Linux
o `bin\rakion.exe -duelo-pc` en Windows. El proceso de simulación escucha
solo en esta PC. Funciona sin cuenta y sin conexión a Internet.
Cada ventana prepara las cinco clases y sus formas de Caos antes de entrar.
Ambos jugadores usan el equipo base de cada clase, con animaciones independientes
incluso si eligen al mismo personaje.

- Antes del primer movimiento o entre rondas, cambia de clase con **F3** en
  la ventana activa o **P** para J2 desde J1. **F4** alterna la práctica
  con la barra de Caos llena.
- En la ventana activa, usa **WASD**, flechas, **Espacio** o clic izquierdo
  para golpear, **F** o clic derecho para cargar y **Q** para saltar.
  **Tab** captura o suelta el ratón. Para jugar juntos, deja J1 activa y
  usa **IJKL**, **U/O**, **Intro**, **H** y **N** en el segundo puesto.
  [Ver las dos distribuciones de controles](guia-cliente-local.md#duelo-en-pc).
- La vida y la armadura se ven en ambas ventanas. Tras un KO, **R** inicia
  la revancha. **Esc** cierra el mapa táctico si está abierto. Al salir de
  una ventana, el rival conserva su puesto y puede pulsar **F6** para abrir
  el puesto libre. La nueva ronda restaura la vida y la armadura.
  El proceso local termina cuando cierras las dos ventanas.

**Sala persistente:** para mantenerla abierta incluso cuando no hay jugadores,
ejecuta `./bin/rakion -duelo-servidor`. El proceso lee las colisiones de Cage y
los tiempos de espada de tu instalación v292 sin abrir pantalla. Abre cada
jugador con `./bin/rakion -duelo-entrar` o desde **Duelo en PC**. El primer
cliente ocupa J1 y el segundo J2; un tercero no puede desplazar a ninguno.
En Windows se usan las mismas opciones con `bin\rakion.exe`.

Para probar el retraso de red, ejecuta `./bin/rakion -duelo-pc -duelo-latencia 100`
(Windows: `bin\rakion.exe -duelo-pc -duelo-latencia 100`). Son **100 ms de ida y
vuelta**: el servidor recibe los controles de J2 con 50 ms de retraso y J2
ve el estado con otros 50 ms. También se retrasan las teclas de J2 cuando
ambos usan el mismo teclado. J1 se conecta sin retraso añadido. El HUD
indica el retraso añadido y los FPS de cada ventana. Se admiten 0–500 ms;
sin la opción, no se añade retraso. El valor se elige al crear la sala
(también con `-duelo-servidor`) y se conserva al reconectar.

En esta sala, las cinco clases pueden cambiar de arma, correr, saltar,
rodar, bloquear, enlazar golpes, agarrar y transformarse. El proceso local
resuelve los contactos, las trayectorias, las colisiones, los viales y los
portales. Las rondas de duelo no modifican el progreso de campaña.

### Sala de héroes

Pulsa **Intro** o haz clic en **Entrar al juego**. Elige una de las cinco clases
en la fila de retratos con clic, flechas o cruceta. **Vestuario** está en la
barra superior. Pulsa el icono de un arma o usa **Q** en teclado, **RB** en Xbox o **R1** en PS5 para alternar.
La sala muestra el [icono del dispositivo que usas](iconos-de-controles.png). Puedes fijarlo en **Opciones → General → Iconos de controles**.
Los pictogramas son de [Kenney Input Prompts (CC0)](https://kenney.nl/assets/input-prompts).
La sala y el vestuario se muestran en el patio 3D de **Castle** de la v292.
Para girar la cámara alrededor del héroe, mantén el **clic izquierdo** sobre
la vista central y arrastra horizontalmente, o usa **A/D**.
**Jugar** (Intro / A) abre **Stages**, **Arena libre**, **Duelo en PC** y
**Práctica**. Stages reúne las 48 misiones, con guías reproducibles y accesos
a criaturas, pociones y armería. En **Práctica** hay un tutorial para cada clase,
una primera misión, una prueba de mando y un visor con 87 técnicas.
Para probar el arma que lleva tu héroe, pulsa **Movimientos** en la sala
de héroes o usa **Z / R3**. El visor se abre en esa clase y arma.
**Tab / Start** muestra las técnicas y **Esc / B** vuelve a la sala
sin cambiar tu equipo. [Cómo revisar un impacto](revision-movilidad.md#cómo-comprobar-un-golpe-en-el-juego).
Elige con las flechas o la cruceta, confirma con Intro / A y vuelve con Esc / B;
también puedes pulsar las tarjetas con el ratón. En la sala, X abre el vestuario,
R1 cambia el arma y el stick derecho gira al héroe. **Campaña** (F10) lleva
directamente a las etapas. **H / Select** vuelve a la sala desde
una arena fuera de combate. Los argumentos explícitos `-arena`, `-map`,
`-model` y `-smc` conservan el acceso directo a la escena.
La interfaz se ajusta al redimensionar la ventana. El fondo ocupa toda la vista,
los controles quedan en los bordes y **Esc** muestra los atajos en la arena.
Consulta la [portada v292](portada-v292.jpg), la [sala de héroes](sala-de-heroes.jpg)
y el [selector de modos](selector-de-modos.jpg).

En combate, [**Hit ×N**](contador-de-impactos.jpg) indica los impactos confirmados y cuánto daño suman.
Cada criatura viva y visible tiene una barra de vida segmentada (roja para rivales, azul para aliados). El daño confirmado aparece en dorado sobre cada blanco alcanzado, incluso cuando no está seleccionado. [Ver un golpe sobre seis Nak](impacto-seis-nak.jpg).
La cadena desaparece tras dos segundos sin golpear. En el duelo local incluye
el daño absorbido por armadura. Los cinco puntos de **Caos** muestran la carga en las etapas
con puntos de Caos: al alcanzar cinco, **C** (teclado), **Y** (Xbox) o **△** (PS5) activa la transformación.
Cada punto se revela con un borde rasgado y queda como una brasa. Cuando se completan los cinco, una estela de fuego animada recorre el medidor; durante la transformación se apaga, los puntos se vacían y el contador muestra los segundos restantes. [Ver la animación del medidor](caos-llenado-y-fuego.gif).
En el [HUD de la etapa 9](hud-minimal-etapa-09.jpg), la misión y el reloj quedan arriba a la izquierda; el rival seleccionado, a la derecha. Abajo, la vida y la armadura forman dos arcos sin fondo frente a los puntos de Caos. Entre ellos se leen los CP y las tres ranuras de invocación. La mochila conserva nombres, costes y vida de las criaturas activas.
El [bestiario](bestiario-v292.jpg)
muestra sus retratos, atributos y las tres ranuras que te llevarás a la etapa.

### Opciones y personalización

[**Opciones**](opciones-v292.jpg) se abre con **O** en la portada, la sala o la pausa.
Haz clic en la sección o cámbiala con **Tab** y **Mayús + Tab**. Usa **↑/↓** para
elegir una fila y **←/→** para cambiar su valor. En **General** puedes ajustar
la interfaz (80–120 %), los controles y sus iconos, el contador de FPS y la
[cámara](opciones-camara-v292.jpg). El ángulo inicial es de 52° y puedes
elegir entre 45° y 80°. También puedes cambiar el hombro durante el combate con
un clic en la rueda del ratón.

**Gráficos** reúne resolución, pantalla
completa sin bordes e iluminación. En **Calidad 3D** puedes fijar la escala
en 50, 75 o 100 % o elegir **Auto 60** o **Auto 100**. En automático, el
juego ajusta la resolución interna de la escena según el coste de los últimos
cuadros y muestra la escala junto a los FPS. Los textos, la puntería y los
iconos conservan la resolución de la ventana. En [**Entrada**](opciones-entrada.jpg)
puedes arrastrar el ratón dentro de cada círculo para comparar la señal del stick
con su respuesta. En **Sonido** puedes equilibrar efectos, voces, música
y estéreo. Si entras desde la pausa, la vista previa usa la escena de la partida. Los cambios se
aplican al instante y se recuerdan al volver a abrir el cliente, salvo la
**Tarjeta gráfica**, que se cambia al reiniciar. En Linux, **Automática** usa
la GPU habitual del sistema; también puedes elegir un adaptador por nombre.
En Windows, esta opción abre las preferencias gráficas del sistema para
`rakion.exe`. El visor de multitud usa la misma preferencia y modo de pantalla.
En Linux con switcheroo-control, `bin/rakion -gpu integrada -multitud-herreros 10000`
prueba la integrada durante una sesión sin cambiar la preferencia guardada.

[**Opciones → Texturas**](opciones-texturas-personalizadas.jpg) permite personalizar
las texturas que usa el cliente: personajes, armas, escenarios, efectos, fondos
de menú, retratos, iconos, mira y minimapas. Los reemplazos están desactivados
inicialmente y conservan las UV y los tintes. En las cinco clases, los PNG también
actualizan el detalle y el relieve de la pieza.

1. En **Extraer desde el juego**, deja **Todas las texturas** y pulsa **Exportar originales**.
   El cliente busca todos los `.tex` en los paquetes `.xfs` de la instalación
   v292, incluso los que no están en la escena. También puedes limitar la
   extracción a **Escena en uso** o a una clase. Siempre se lee el original.
   La extracción completa también copia las imágenes fuente `.bmp` y `.tga`
   en su propio formato; los reemplazos del cliente se cargan como PNG.
2. **Carpeta de originales → Abrir carpeta** muestra `texturas-exportadas`.
   Edita una copia del PNG a mayor resolución (hasta 8192 píxeles por lado y
   32 megapíxeles en total), conservando la
   distribución del dibujo y su transparencia. Repetir la exportación no
   sobrescribe archivos existentes.
3. En **Carpeta personalizada → Abrir carpeta**, coloca la copia en
   `texturas-personalizadas` con **el mismo nombre y subcarpetas**. Por ejemplo,
   en ambas carpetas la hombrera 06 usa
   `modelssv/players/blacksmith/standard/03_shoulder/shoulder_06/blacksmith_shoulder.png`.
4. Activa **Texturas personalizadas**. Si editas, añades o quitas un PNG con el
   juego abierto, pulsa **Recargar PNG**. Si falta un reemplazo o no es válido se
   usa el original; al desactivar la opción vuelves a los originales al instante.

Las dos carpetas están en `%APPDATA%\rakion-recomp` en Windows o en
`$XDG_CONFIG_HOME/rakion-recomp` (por defecto `~/.config/rakion-recomp`) en
Linux. El cliente no incluye un paquete HD ni modifica los archivos `.xfs`.
Se exporta el cuadro de color a resolución original; el fuego de brazos del
herrero se guarda como tira vertical para conservar su animación. Los efectos
procedimentales exportan su imagen base cuando existe. En la instalación v292
de referencia, `blazer/shield/projectile.tex` apunta a `Lightning03.tex`,
ausente de los cinco paquetes. El informe lo indica en **Sin imagen base**
y omite ese PNG. Los errores al leer o escribir archivos aparecen en
**Fallidas**. Si cambias de pestaña, el resultado te espera en **Texturas**.

### Iluminación y materiales

**Gráficos → Antialiasing** permite alternar entre **FXAA** (inicial) y
**Desactivado**. FXAA suaviza los bordes de la escena en la sala, el
vestuario y las partidas. Funciona con las calidades 3D fijas y automáticas. El texto,
los iconos y el minimapa se dibujan después, a resolución de interfaz.
[Comparar el borde del pelo en la misma pose, ampliado 4×](antialiasing-v292.png).

En **Gráficos → Sombra del héroe**, elige 256, 512, 1024 o 2048 píxeles
por lado, o desactívala. La sombra proyectada requiere iluminación moderna;
1024 es el valor inicial. **Filtro de texturas** ofrece **Puntual** (píxeles
marcados), **Bilineal** (suaviza de cerca), **Trilineal** (suaviza también a
distancia, opción inicial) y **Anisotrópico 4× u 8×** (más detalle en suelos
y paredes vistos en ángulo). Estos filtros afectan solo a las texturas 3D.

**Gráficos → Sombreado de modelos** se inicia en **Suave**. Usa las normales
originales de la v292 para que la luz cambie gradualmente sobre la piel y el
pelo cuando el héroe se mueve. En los escenarios también suaviza las laderas
y los objetos de decorado sin redondear los cantos de muros y escalones.
**Plano** recupera el sombreado por triángulo.
Ambos conservan la misma silueta y funcionan con iluminación moderna o clásica.
[Comparar la cara de la ninja en la misma pose](sombreado-modelos-v292.jpg).

**Gráficos → Materiales mejorados** se activa inicialmente con iluminación moderna.
En el herrero, el metal, la piel y la tela responden de forma distinta a la luz.
[Comparar el herrero con martillo en Cage](materiales-herrero-cage.jpg).

**Gráficos → Relieve de escenarios** permite comparar **Desactivado**, **Suave**
y **Marcado** (inicial) desde la vista previa, con iluminación moderna y materiales
mejorados. Cambia solo el escenario. Las 416 texturas de `TexturesSV/levels` y las
387 de `ModelsSV/objects` tienen un [material asignado](../cmd/rakion/arena_materials.txt):
por ejemplo, piedra tallada, roca, madera, metal, hielo o tela. Los cielos, las
capas de sombra y los efectos conservan su tratamiento específico.

En los suelos y muros repetidos, **Parallax Occlusion Mapping (POM)** da profundidad
a las juntas y permite que un borde haga sombra sobre el siguiente. Los objetos
de decorado reciben su acabado y relieve de luz sin desplazar las UV entre piezas
del atlas. El trazador de las armaduras se reutiliza tanto con el color original
como al pulsar **Recargar PNG**. Las colisiones y las siluetas no cambian.
[Comparar la piedra en Opciones y los suelos de Cage e Icefield](relieve-escenarios-v292.jpg).

Con **Iluminación moderna**, las ocho ventanas de techo de Cage y las seis de
EightArenas siguen el ciclo solar. Entre los barrotes se ven el cielo y las nubes a través del vidrio;
cuando hace sol, la franja de luz se desplaza por el suelo y las cajas según la hora.
Las nubes atenúan el haz y por la noche la luna proyecta una luz azul suave sobre la sala.
En **Snake**, las cuatro ranuras de la pared llevan una sola columna de cristales;
el tragaluz cuadrado está al fondo del pozo de piedra. La luz entra de lado
por las ranuras y desde arriba por el pozo.
Usa `/tiempo 10` para ver el recorrido o `/tiempo 0` para detenerlo.
[Referencia de luz interior: las rejillas de Cage](iluminacion-techo-cage.jpg).
El haz parte del tamaño real del panel y se difumina a lo largo de 16 m.
Incluso si se alinean varias rejillas, la mezcla con el color del aire no supera el 18 %.

En la sala central de **Icefield**, con iluminación moderna, el sol y la luna
entran por el tragaluz. Las tres vigas separan los haces sobre la pasarela. Al
nublarse el cielo se suavizan, y bajo el techo queda luz de rebote para seguir
viendo al personaje. [Comparar la luz del tragaluz en Icefield](tragaluz-icefield.jpg).

En las arenas iluminadas por el sol, los muros, el terreno y el decorado fijo
opaco proyectan sombras con **Iluminación moderna**, incluso sin un personaje
en pantalla. En la [sala abovedada de Tomb](huecos-tomb.jpg) el sol entra
por los huecos del tejado y las manchas de luz se desplazan con la hora. En los
pasos cubiertos baja también la luz del cielo que reciben el suelo y la armadura.
[Ver la sombra de un muro en Castle y de los árboles en Icefield](sombras-escenarios-v292.jpg).
En **Gravity**, la luz del cielo llega por el pozo incluso si el sol no está
alineado con él; las zonas cerradas mantienen un relleno tenue al cambiar la hora.
Las puertas y los puentes móviles de las etapas proyectan sombra desde su posición
actual. [Comparación día/noche y revisión por mapa](revision-luz-v292.md).

En **Icefield** y los mapas cuyo archivo WLD referencia un cielo, el ciclo
empieza de día. Dura **seis minutos de juego**: atardece al minuto y medio,
es medianoche al tercero y amanece a los cuatro y medio. Las nubes volumétricas
se desplazan con el viento y ocultan parcialmente el sol, la luna y las estrellas.
Con iluminación moderna, el terreno y los personajes también cambian de luz.
La pausa conserva la hora de la partida y los interiores como Cage mantienen
sus propias luces. [Ver Icefield de día, al atardecer y de noche](cielo-icefield-v292.jpg).

Abre la consola con **F11**. `/tiempo 10` acelera solo el cielo: un ciclo de
seis minutos pasa a durar 36 segundos. `/tiempo 0` congela la hora y las nubes;
`/tiempo 1` restaura la velocidad normal. `/tiempo dia` salta al mediodía sin
cambiar la velocidad. `/sol` indica cuánto girar desde la
vista actual y a qué altura mirar, o avisa si ya está bajo el horizonte.
El tiempo cambia automáticamente de despejado a parcialmente nublado y cubierto,
y después se vuelve a abrir. El ciclo meteorológico dura **3 min 25 s** a velocidad
normal, independiente de la hora solar. `/tiempo` sin argumentos indica la
velocidad y el estado del cielo. [Comparar los tres cielos a mediodía](clima-icefield-v292.jpg).
[Ver el sol de mediodía entre las nubes de Icefield](sol-icefield-v292.jpg).

**Eventos del cielo exterior.** Cada cinco días de juego, el perihelio coincide
con un amanecer dorado: el diámetro aparente del sol es un 3,4 % mayor que en
su punto más lejano. La Luna se dibuja a una escala artística mayor para que
su disco se distinga desde la cámara de juego. Cada siete días llega la superluna,
un 14 % mayor que en su mínimo, con zonas oscuras visibles en el disco y luz plateada sobre la piedra.
El tamaño cambia gradualmente entre fechas; junto al horizonte se acentúa
el color, sin agrandar de golpe el disco. Un aviso breve anuncia cada evento.
Para verlos sin esperar, usa `/tiempo perihelio` o `/tiempo superluna`;
`/sol` y `/luna` indican hacia dónde mirar. Se conserva la velocidad elegida
y las nubes aún pueden ocultarlos. [Ver ambos eventos en Icefield](eventos-cielo-icefield.jpg).

**Relieve de placas** aplica desplazamiento al cuerpo, las armaduras y las armas de
las **cinco clases**, incluidas sus formas Caos. [Ver la comparativa del mago,
espadachín, ninja y arquera](relieve-cuatro-clases-v292.jpg): las dos
columnas centrales muestran la misma pose con los mismos materiales; solo
cambia el desplazamiento. Los 19 conjuntos normales de cada clase usan las UV
de sus propias piezas. En las cuatro clases añadidas, el cliente estima el
acabado según la pieza, la familia y el color original, y traza los contornos
de la textura local al equiparla. En Caos se conserva el modelo transformado
de v292: el gigante conserva su armadura y el mago que viaja en su espalda
lleva también su túnica y sus piezas equipadas. El espadachín conserva
sus proporciones, y la arquera su cabeza, coleta y alas. Los diseños de las
corazas del espadachín y del gigante se ajustan a sus placas nativas; las hombreras y brazales de las
clases humanoides se anclan por separado. La ninja conserva la cara, las
marcas y la coleta Caos, con el flequillo del traje bajo su máscara.
La ninja y la arquera usan el cuerpo del conjunto equipado desde el cuello
hasta los pies, adaptado al esqueleto Caos. La cintura y los recortes son
los de la propia prenda. Las piezas rígidas muestran grietas como las del
herrero. El brazalete del espadachín cubre los pinchos que quedan bajo él.
[Comparar el Caos original y equipado de cada clase](cinco-formas-caos-v292.jpg).

En los torsos de la ninja y la arquera, las tiras, los cordones y
los dobladillos tienen un borde elevado donde tocan la piel. La piel expuesta
queda a altura cero. [Comparar la cintura de la ninja y el corpiño de la
arquera antes y después](prendas-ninja-arquera-v292.jpg).
[Ver la revisión de las máscaras, el pelo en Caos y los bordes de Rudolf y
Divinity](caos-mascaras-y-prendas-v292.jpg).

La malla se subdivide al cargar:
las islas de textura usadas reciben relieve base y los bordes detectados tienen más detalle.
La coraza `08` del herrero conserva además sus siete láminas trazadas a mano. Los efectos aditivos
mantienen su cobertura original. Desactiva solo **Relieve de placas** en Gráficos para
comparar la geometría con idénticos materiales e iluminación.
[Comparar frente, espalda y laterales en Cage](relieve-herrero-completo.jpg).
Los biseles conservan el detalle de la textura original. La luz del material es
algo más tenue y el desplazamiento se atenúa hasta cero en las costuras para
que las piezas conserven su unión al animarse.
[Comparar la hombrera en primer plano](herrero-superficies-y-juntas.jpg).
La hombrera `06` usa un [SVG generado automáticamente](../cmd/rakion/relief/shoulder_06_auto.svg)
desde su textura y sus superficies UV. [Compararlo con el trazado manual sobre
el modelo](hombrera-06-trazado-automatico.jpg). Los **133 atlas físicos
del herrero** tienen trazados automáticos precalculados de los originales. Si
pones un PNG personalizado, el cliente traza los contornos de esa imagen
dentro de las UV de la pieza al cargarla o al pulsar **Recargar PNG**; no
necesitas generar un SVG. Al desactivar los reemplazos recuperas también el
relieve anterior. Los biseles finos se sombrean con un 5 % menos de intensidad.
[Ver equipo completo y Caos en Cage](herrero-vectorizado-cage.jpg).

### Medir el rendimiento

**Ver FPS y probar una arena llena.** Activa **Opciones → General → Ver FPS**;
el contador aparece junto al nombre del mapa y la preferencia se guarda.
Para abrir **Icefield con 12.000 actores a la vez**, ejecuta
`bin/rakion -carga-arena 12000` (Windows: `bin\rakion.exe -carga-arena 12000`).
La prueba admite hasta **20.000**. Incluye los 19 tipos y variantes de criatura
del catálogo de práctica y las cinco clases en sus formas normal y Caos. Las
criaturas persiguen o atacan al héroe con IA; las clases son modelos animados
en espera. [Ver la panorámica y el acercamiento de la misma población](icefield-12000-actores.jpg).

Con más de 2.048 actores, la población se reparte por el terreno. Usa la
**rueda** para acercarte, **A/D** para girar e **Inicio** para alternar entre
el héroe y la panorámica. En el visor, **H** activa u oculta la silueta ámbar
para localizar al héroe entre los demás cuando acercas la cámara. El contador
«En cámara» cuenta actores dentro
del encuadre, incluidos los que otro actor o una pared puedan tapar.
En grupos densos, los actores que quedan delante en distintas zonas de la
pantalla tienen prioridad para el modelo 3D completo o la pose 3D compartida.
Los demás se ven como siluetas animadas de su propio modelo, incluso cuando
la cámara está cerca. Las criaturas siguen simulándose fuera de cámara.
Fuera de un radio de 9 m del héroe, la persecución se reparte en tramos
cortos comprobados contra la geometría; en combate se decide en cada cuadro.

`bin/rakion -carga-arena 12000 -medir-fotogramas 1200` mide grupos crecientes
en panorámica y repite la población máxima con la cámara junto al héroe
(26 m) y con el zoom al máximo (3 m).
Conserva tus ajustes de gráficos y descarta los primeros 20 cuadros de cada
vista. Muestra los FPS medios, el tiempo de cuadro P95, el peor cuadro y
cuántos cuadros cumplieron los objetivos de 60 y 100 FPS.

**Medir una batalla con una a cuatro cámaras.** Por ejemplo, ejecuta
`./bin/rakion -arena Cage -medir-partida 4 -medir-fotogramas 1200`.
El cliente simula un combate de cinco contra cinco con el radar, las
invocaciones y las cuatro vistas. Puedes cambiar el 4 por 1, 2 o 3 y usar
otra arena que admita diez combatientes por equipos. La prueba no carga ni
modifica los perfiles. Descarta 30 cuadros de calentamiento y termina al
completar la muestra o al acabar la ronda.

**Radeon integrada del Ryzen 7 9800X3D.** En Linux a 1920 × 1080 con luz
moderna, materiales, relieve, sombra de 1024 y FXAA se midieron 1.200 cuadros
por vista de Icefield. La columna «Antes» recoge la primera medición de esta
revisión al 100 %. Las cuatro primeras cifras de cada fila son FPS medios.

| Población y vista | Antes | Alta al 100 % | Auto 60 | Auto 100 | Cuadros ≤ 16,67 ms en Auto 60 |
| --- | ---: | ---: | ---: | ---: | ---: |
| 1 rival | 19,6 | 69,8 | 69,8 | 116,0 | 1.200 / 1.200 |
| 20.000 en panorámica | 47,6 | 69,6 | 70,8 | 114,7 | 1.199 / 1.200 |
| 20.000 a 26 m | 19,0 | 64,1 | 69,3 | 115,2 | 1.200 / 1.200 |
| 20.000 a 3 m | 95,3 | 108,2 | 119,6 | 149,8 | 1.200 / 1.200 |

A 26 m, el modo **Alta** cumplió el tiempo de 60 FPS en 783 cuadros.
**Auto 60** alcanzó los 1.200 con una escala media de 96,8 %.
**Auto 100** bajó la escala al 69,8 % de media y completó 1.196 cuadros
en 10 ms o menos. Los objetivos dependen del mapa y de la carga.
Consulta los [tiempos P95, peores cuadros y comparaciones con la RX 9060 XT](rendimiento-cliente.md)
para ver también los resultados con las cámaras de una partida.

Para [ver Icefield con criaturas y las cinco clases](carga-mixta-icefield.jpg),
ejecuta `bin/rakion -carga-arena 128` (Windows: `bin\rakion.exe -carga-arena 128`).
**← / →** reducen o aumentan la población hasta la cantidad indicada; **Esc** sale.
Las siete especies de criatura usan la IA de las oleadas; los modelos de las
cinco clases reproducen su animación de espera. El héroe se cuenta aparte.

La partida en primer plano permite hasta 120 FPS; en los menús y en segundo
plano el límite sigue siendo de 60 FPS. Para medir sin ese límite, usa
`bin/rakion -carga-arena 256 -medir-fotogramas 180`. Mide desde 8 actores hasta
el máximo indicado con la misma cámara, 20 cuadros de calentamiento por grupo
y los ajustes gráficos guardados. Informa FPS medios y tiempo de cuadro P95:
si este último baja de 16,67 ms, al menos el 95 % de los cuadros entra en el
presupuesto de 60 FPS. Con un Ryzen 7 9800X3D y una Radeon RX 9060 XT en Linux,
a 1920 × 1080 con calidad al 100 %, luz moderna, relieve y sombras de 2048,
128 actores pasaron de 43 a 88 FPS. Con la optimización, 176 dieron 66 FPS
(P95 16,57 ms), 256 dieron 44 FPS y 512 dieron 23 FPS. Son resultados de
esa escena; el encuadre, las animaciones y el equipo cambian la cifra.

**Rendimiento con muchos herreros.** El juego limita la teselación de los
bordes pequeños. Cuando el relieve ocuparía menos de un píxel, dibuja la
malla original con sus materiales; usa también esa malla para las tres
pasadas del aura Caos.

El visor de carga permite ver los **19 conjuntos** normales y transformados a
la vez. Ejecuta `bin/rakion -multitud-herreros 10000` (en Windows,
`bin\rakion.exe -multitud-herreros 10000`). Usa la rueda para acercarte, el
botón derecho para girar y WASD para mover la cámara. **Inicio** alterna entre
el centro del grupo y la panorámica. El porcentaje en
pantalla indica la resolución interna del visor; la interfaz conserva su
resolución. [Ver la panorámica y el primer plano](multitud-herreros-v292.jpg).

El tamaño que ocupa cada personaje en pantalla decide su nivel de detalle,
también si entra por un lateral. **Todos los de primer plano** usan el modelo
equipado y mantienen el desplazamiento y la teselación si está activado
**Relieve de placas**. Después vienen **dos mallas 3D** con cada vez menos
triángulos, sin desplazamiento. Comparten ocho poses del cuerpo y del arma
que se interpolan al dibujar; el fuego sigue los brazos del Caos. Solo el
último nivel usa imágenes: cuatro poses capturadas desde ocho ángulos,
cuando el personaje ya cabe en su celda sin ampliarla. Hay un margen entre
umbrales para que el modelo no parpadee al mover la cámara.

El visor ajusta la resolución con un objetivo de **10 ms por fotograma
(100 FPS)**. Descarta personajes fuera de cámara y recorta el margen
transparente alrededor de cada vista animada. Con materiales mejorados y
sombreado suave, si los modelos cercanos superan el presupuesto, prueba
primero la iluminación por vértice a la misma resolución. Conserva el
desplazamiento y la teselación: los biseles, las grietas y la escarcha se
leen de mapas preparados al cargar, y el aura usa una sola silueta. En ese
modo no se calcula la refracción del hielo por píxel. Si aún hace falta,
reduce la resolución interna. Los Caos de las dos franjas intermedias
dibujan sus llamas en grupo, con una llamada de dibujo por apariencia.

Añade `-medir-fotogramas 240` para medir 240 fotogramas en cada vista:
panorámica, primer plano fijo y cámara girando entre los personajes. El resultado excluye la
preparación inicial del equipo y del atlas. Es una prueba gráfica local, sin
IA, colisiones ni tráfico de red para los 10.000 personajes.

En la **integrada del Ryzen 7 9800X3D**, con pantalla completa y el 3D fijo
a **1920 × 1080**, 600 fotogramas por vista dieron **121 FPS** en primer plano
y **111 FPS** en órbita con iluminación por vértice. Forzando la iluminación
completa en las mismas vistas se midieron **46 y 41 FPS**, respectivamente.

Referencia en Linux con **Radeon RX 9060 XT**, 10.000 herreros y 600
fotogramas por vista: **273 FPS** en primer plano (9 modelos detallados,
23 intermedios y 100 de baja geometría) y **225 FPS** en órbita, con la
escena a **1080 × 660** y relieve activado. El visor interactivo se limita
a 120 FPS; la medición no tiene ese límite. Sin aceleración gráfica, el
mismo primer plano con llvmpipe y dos hilos dio **20 FPS** a 540 × 330.

El [inventario visual del herrero v292](materiales-herrero-v292.html) cruza los
SMC y las texturas de `ModelsSV.xfs`. Cada atlas en uso indica qué acabados se
le han asignado y el porcentaje de las UV ocupadas que cubren. La identidad se
toma de la textura original: repintar una capucha no cambia la tela en metal.

**Identificación de los materiales.** Se contrastaron las fichas de la tienda
(`DataSetup.xfs → datasetup/items.dat`), los modelos y las islas de los atlas.
Las fichas nombran los conjuntos y, en varios casos, sus componentes. Las
divisiones por píxel, la rugosidad y la altura son interpretaciones visuales:

| Conjunto del herrero | Evidencia en v292 y acabado aplicado |
|---|---|
| Frozen (`17`), Frozen Red (`20`), Frozen Beryl (`21`) | La ficha `3017` habla de células y magia; `3021` añade esencia de sangre al equipo Frozen y `3031` especifica mineral de berilo refinado. Las facetas de Frozen y Red tienen acabado de hielo; las verdes, de gema. Las placas lisas, el tejido y los mangos responden por separado. Se conserva la luminosidad característica sin convertirla en reflejo de metal. |
| Santa (`18`), Rudolf (`19`) | Las fichas `3051` y `3052` identifican los disfraces, no sus fibras. El atlas muestra gorro rojo con borde blanco sobre visera y remaches; Rudolf tiene capucha cosida, cordones y astas. Se interpretan como tela, felpa, cuero, metal y asta satinada según la zona. |
| Hound (`10`), Black Hound (`11`), Bone (`12`) | `3016` describe cuero y huesos gruesos de bestias de montaña. `3012` añade capas de cuero y acabado de oro. `3013` identifica Bone como prototipo de Hound hecho con criaturas: los cráneos y costillas tienen acabado óseo, las correas son mates. |
| Equipo ordinario, elemental y Caos | Se conservan las placas de hierro y las guarniciones doradas, reduciendo brillo y volumen en telas, asas, piel y cinturones. Waclock menciona hierro (`3011`); Divinity, hierro y cuero (`3030`). Un tinte por sí solo no identifica la composición de una placa. |
| Armas de objeto | Golden (`3425`, `3525`) especifica oro; Oceanus (`3450`, `3550`) se describe como criatura marina. El hacha Oceanus combina un acabado húmedo con eje metálico. Los martillos Frozen comparten atlas: el tinte de la variante Beryl cambia el acabado de la gema, no el del mango. |

[Ver ocho conjuntos con los materiales corregidos en Cage](materiales-mixtos-herrero.jpg).
[Comparar el hielo de Frozen y Frozen Red, antes y después](hielo-herrero-v292.jpg):
con **Materiales mejorados**, la placa se ve a través de una capa de hielo; las
fracturas interiores aparentan desplazarse al girar la vista y la escarcha
dispersa la luz en la superficie. Frozen Beryl conserva su acabado de gema.
Para repetir la revisión con los archivos locales:

```sh
bin/rakion -game "/ruta/RIS_v292" -revisar-materiales blacksmith \
  -informe-materiales herrero.html > herrero.json
```

La herramienta no abre una ventana ni modifica el paquete. El JSON contiene los atlas
y coordenadas de las crestas candidatas; el HTML las marca sobre miniaturas. Se puede
inspeccionar otra clase con su identificador, sin activar cambios en sus materiales.

Para vectorizar un atlas, instala **Potrace** y ejecuta:

```sh
bin/rakion -game "/ruta/RIS_v292" -vectorizar-material \
  modelssv/players/blacksmith/standard/03_shoulder/shoulder_06/blacksmith_shoulder.tex \
  > hombrera-auto.svg
```

El comando agrupa zonas por tono y busca crestas claras dentro de las UV usadas;
Potrace ajusta curvas a sus contornos. No necesita el SVG manual. Las alturas son
estimaciones: dos piezas del mismo tono pueden quedar unidas. Jugar no requiere
Potrace ni Inkscape. Si se reemplaza `cmd/rakion/relief/shoulder_06_auto.svg`,
`go generate -run inkscape ./cmd/rakion` regenera el PNG que se incorpora al compilar.
Para regenerar por lotes las otras 132 capas desde la instalación v292:
`bin/rakion -game "/ruta/RIS_v292" -vectorizar-herrero > herrero.zip`.
El archivo generado corresponde a `cmd/rakion/relief/blacksmith.zip` y solo
contiene las capas de relieve derivadas.

**Iluminación moderna** es el ajuste inicial: combina una luz cálida con luz
de cielo más fría desde el lado opuesto. Con **Sombra del héroe** activa,
el cuerpo y el arma proyectan sombras tanto en el entorno como entre sí.
El bastón y los hechizos del mago iluminan las superficies cercanas.
[Ver el cambio de luz en el herrero desde la cámara de juego](luz-herrero-cage.jpg).
**Clásica** recupera el sombreado anterior del cliente local.
[Comparar ambas en Cage con el mismo mago](iluminacion-v292.jpg).

**Referencia de diseño para futuras pantallas:** mantener el arte v292 de
borde a borde, el personaje a escala propia y el centro despejado. Usar
controles pequeños y redondeados en los bordes, acentos de bronce y fondos
translúcidos para el texto. Comprobar cada pantalla con la ventana mínima y
panorámica: los clics deben seguir coincidiendo con los controles al escalar.

### Vestuario

En el [Vestuario](vestuario-v292.jpg) el héroe queda a la izquierda.
A la derecha, cada categoría muestra la imagen y el nombre de la pieza equipada. Cambia de categoría con
**L1/R1** en PlayStation, **LB/RB** en Xbox, **Q/E** en teclado o con un clic.
**Conjunto** permite equipar un traje completo. Si mezclas piezas, indica
**Personalizado**. Hay 19 conjuntos por clase, incluido **Inicial**. **Santa** y **Rudolf** visten
las cuatro piezas de armadura y conservan las armas que llevas; los conjuntos
con armas propias equipan también sus apariencias. En el **Caos del herrero**,
las corazas, cascos, hombreras y brazales equipados se ajustan al esqueleto
transformado. Las zonas rígidas presentan grietas y bordes astillados; el
cuero, la tela y la piel conservan su acabado. Los dos disfraces de temporada
mantienen los rasgados en los tirantes y los costados.
[Ver los 19 conjuntos en Caos](herrero-caos-armaduras.jpg) ·
[Ver Santa y Rudolf en Caos](herrero-caos-disfraces.jpg). Elige otra pestaña para
cambiar solo una parte. **Casco, coraza, hombreras, brazales y las apariencias de ambas
armas** se combinan por separado. Recorre la cuadrícula con el stick izquierdo,
la cruceta o las flechas; la rueda desplaza las filas y al final vuelve al inicio.
El marco indica lo que estás mirando y el **✓** lo que llevas. Un clic solo selecciona.
Pulsa **Equipar**, **Intro**, **A** (Xbox) o **×** (PlayStation) para guardar la elección.
**Z** acerca el detalle y **Esc / B / ○** vuelve sin aplicar la selección pendiente.
Las piezas usan modelos, tintes e iconos de v292 y no conceden estadísticas.
La sala y la partida dibujan a los cinco personajes a la escala de sus modelos:
el casco añade altura visible sin encoger el cuerpo para compensarlo.
[Ver el vestuario](vestuario-v292.jpg) ·
[Comparar las cinco clases con la misma cámara](estaturas-v292.jpg).

Por clase hay 130 apariencias de `items.dat` con modelo disponible y tres
piezas **Inicial** de `ModelsSV.xfs` (casco, hombreras y brazales). Son
23 cascos equipables por clase, además de la opción **Sin pieza**.
Las corazas Meteor, Aqua, Hurricane y Damned figuran en `items.dat`, pero
sus modelos `body_13`–`body_16` no están en esta edición. El gorro Santa
conserva la nuca visible del espadachín y la arquera
([comparación de perfil](gorro-santa-v292.jpg)).

### Campaña y arenas

**Campaña local**. Pulsa **F10** para elegir una de las 48 etapas y **Esc**
para pausar. Cada clase tiene una [ruta para las 48 etapas](campana-v292.md).
Hay 240 recorridos individuales y otros 33 para jugar en grupo.
La [pantalla de carga](carga-cooperativa.jpg) indica el objetivo, el tiempo
y el lugar de aparición de J1 en azul. En Luman IV, el radar marca al guardia
que queda bajo el puente en dorado y el portal que debes usar en verde.
En el selector, **G / X** abre la guía de tu clase. Pulsa **F3 / L3** para
cambiar de clase, **↑ / ↓** para buscar una oleada e **Intro / A** para
[practicar desde ahí](guia-cliente-local.md#practicar-una-oleada-con-tu-clase).
En el modo Práctica, **9** abre la
[repetición de los últimos 12 segundos](repeticion-de-practica.jpg).
Puedes avanzar cuadro a cuadro, ir al siguiente golpe o cambiar de cámara.
Consulta la [guía del cliente](guia-cliente-local.md) para ver los controles.

Dos victorias de referencia son la [mina de Caloff, etapa 25](victoria-25.jpg)
y la [defensa de los tres gólems, etapa 29](victoria-29.jpg).

**Para ver una pelea de equipos**, abre **Jugar** y resalta [**Arena libre**](arena-modos.png)
con **← →** o un clic. Con la tarjeta resaltada, usa **Re Pág / Av Pág**
para elegir **Batalla por equipos**, sube a **5 vs 5** con **+** y pulsa
**V / Select**. Si pulsas **Intro** con la actividad **Exploración**, entrarás
a recorrer el mapa.
Puedes editar los diez puestos. En el primero, elige **Veterano** y pulsa
**P**, **I** e **Intro** para ver a dos equipos de veteranos con las mismas
clases y criaturas. El [visor](guia-cliente-local.md#ver-pelear-a-la-cpu)
permite cambiar de luchador, pausar y avanzar un cuadro. La simulación
deja intactos los perfiles y el historial de partidas.

Para jugar tú con cuatro bots de tu lado, abre **K** en vez de **V** y
confirma la alineación. Al acabar, vuelve a resaltar **Arena libre** y
pulsa **G** para revisar las [asistencias de tu perfil](guia-cliente-local.md#consultar-las-asistencias).

Para probar cinco bots de la misma clase en **CPU vs CPU**, configura uno y pulsa **U**.
Cambia al otro color con **↓** y repite el proceso. **B** invierte las bases en
Batalla por equipos y Guerra de líderes. Pulsa **Ctrl + C** en la alineación
para copiar tu formación, incluidas las rondas y las criaturas. Guarda el
código como texto y recupéralo con **Ctrl + V** en Arena libre.

También puedes abrir el [registro de arena](resultados-cpu-v292.html)
en Brave, elegir una pelea y pulsar **Preparar → Copiar código**. En
**Jugar → Arena libre**, pulsa **Ctrl + V** y después **Intro**. Por ejemplo,
`arena-1` abre el cinco contra cinco de Cage. En Linux también puedes ejecutar
`./bin/rakion -ver-cpu arena-1` desde la raíz del proyecto.

La pestaña [Series](resultados-cpu-v292.html#serie-lideres-1) reúne
siete enfrentamientos de cinco contra cinco con varias rondas. Puedes seguir
el marcador acumulado, ver las estadísticas de cada luchador y pulsar
**Editar formación** para repetir la serie completa. En el [marcador final
de Snake](cpu-serie.png), el azul gana 3–1. Pulsa **G / Y** en el juego
para consultar la última ronda, que ganó el rojo.

Para cambiar una pelea de las cuatro pestañas de referencia, pulsa
**Preparar → Editar formación**.
Elige las clases, los niveles, los líderes y las criaturas. Puedes [editar una
formación del juego](batallas-cpu-v292.md#cambiar-los-equipos-en-brave)
con **Ctrl + C** en la alineación y **Ctrl + V** en el registro. Copia el
código resultante y pégalo en Arena libre para ver pelear a los bots.

Para medir el efecto de una composición, abre la [comparación contra cinco
arqueras](batallas-cpu-v292.md#cómo-pelear-contra-cinco-arqueras).
En [Cage, con empate a nueve](contra-arqueras-cpu-v292.html#20?t=76.1&p=8&z=1),
pulsa **Espacio** para seguir a la arquera roja 08 o **B** para ver la misma
formación con las bases opuestas. Puedes [repetir las formaciones de un CSV](batallas-cpu-v292.md#repetir-solo-las-formaciones-que-te-interesan)
y guardar una tabla y un mapa con todos los movimientos del lote.

El registro permite comparar clases en duelos y quintetos, consultar las
estadísticas por puesto y abrir un CSV propio. Para analizar tus rondas,
pulsa **S** al ver el resultado de la CPU y **Ctrl + V** en el registro.
En **Mi CSV** puedes filtrar los combates y descargar la tabla. Para volver
a jugar una serie de CPU, pega su tabla directamente en **Arena libre**
con **Ctrl + V**. La formación recupera también los líderes, las criaturas
y las rondas. En **Equipos → Resumen** puedes comparar Aprendiz, Normal y
Veterano y consultar las partidas que ganó el equipo de menor nivel.

El registro de Brave tiene **1.718 combates** con sus recorridos. Abre
**Recorrido** en una partida o **Seguir al puesto** en la ficha de un bot
para revisar su ruta, su objetivo y el daño que causó o recibió.

- [Una jugada por clase](batallas-cpu-v292.md#una-jugada-por-clase) · Revisa las púas de hielo, el corte del cielo, la lluvia de shurikens, un disparo y el giro de martillo.
- [Seguir a Dragon en Icefield](recorridos-cpu-v292.html#serie-hielo-5?t=27.033&p=1&z=1&u=1) · Pulsa **Espacio** para ver quién lo ataca o elige [otra de las 18 criaturas](batallas-cpu-v292.md#seguir-a-las-18-criaturas).
- [Empate a nueve en Cage](recorridos-cpu-v292.html#arena-1?t=88.721&p=2&z=1) · El espadachín rojo tiene un punto de vida. Sigue al 03 para ver cómo termina el combate.
- [Una caída en Cage, antes y después](cpu-caida-cage-v292.mp4) · El mago 09 cae sobre otro personaje, se desliza junto al muro y vuelve a atacar con hielo.
- [La guardia de los magos](recorridos-cpu-v292.html#quintetos-8?t=7.8&p=5&z=1) · Sigue al 05 cuando dispara la arquera 04 y avanza hasta las púas de hielo.
- [Cuatro contra cuatro en Icefield](recorridos-cpu/Icefield.html#equipos-16?t=60.5&p=7&z=1) · Pulsa **B** para ver a la misma ninja con las bases invertidas. El marcador pasa de 4–4 a 1–5.
- [Comparar las dos salidas](resultados-cpu-v292.html#equipos-16?salidas) · Hay 220 parejas. Pulsa el daño de cualquier bot para seguirlo en esa pelea.

Para guardar tus propios recorridos, pulsa **T / R1** al terminar una ronda
de CPU y pega la ruta en la barra del navegador. Usa **B** para comparar
las dos salidas de una formación, incluso si están separadas en la lista.
En una serie alterna entre las rondas de ida y vuelta. Se conservan el puesto
y el zoom. Si la otra partida ya acabó, verás su último instante.

El registro incluye seis combates grabados en el juego. Puedes ver el
[5 vs 5 de Cage](cpu-v292.mp4), la disputa por la [espada dorada en Altar](cpu-altar-v292.mp4),
la [guerra de líderes en Snake](cpu-snake-v292.mp4), el
[todos contra todos en Gravity](cpu-gravity-v292.mp4),
[el último aprendiz en Castle](cpu-castle-v292.mp4) y
[el relevo entre el espadachín y la arquera en Draco](cpu-draco-v292.mp4).

Para ver en directo cómo un equipo gana aunque pierda 1–4 en bajas, ejecuta
`./bin/rakion -ver-cpu equipos-36` y pulsa **7** para seguir al espadachín azul.
También puedes [saltar a sus últimos dos segundos](recorridos-cpu/Castle.html#equipos-36?t=47.816&p=7&z=1)
en el navegador y elegir **0,25×**.

También puedes [simular más partidas y guardar un CSV y un mapa interactivo](batallas-cpu-v292.md#repetir-las-simulaciones).
Por ejemplo, si ya elegiste tu copia v292 al iniciar el juego, desde la raíz del
proyecto en Linux ejecuta el siguiente comando con nombres de archivo nuevos.

```sh
./bin/rakion -arena Cage -simular-cpu cage.csv -recorrido-cpu cage.html
```

**F1** abre la lista de los **15 mapas de batalla** de la v292: Cage, Icefield,
Castle, Tomb, Draco, Snake, Altar, Covolt, Lava, Lava2, Gravity, Mammoth,
Underground, EightArenas y AnotherTomb. Elige con ↑/↓ e Intro o usa **F2**
para avanzar al siguiente. Cambiar de mapa termina el encuentro y reinicia
sus objetos. También puedes abrir uno con `./bin/rakion -arena Icefield`.
En superficies con coordenadas UV no finitas se usa una proyección plana.
Con `DataSetup.xfs` aparece un radar circular **2×** abajo a la derecha. **Tab** o **pulsar el stick derecho** alterna entre radar, mapa táctico completo y mapa oculto. En el mapa táctico, **Esc** o el botón frontal derecho vuelve directamente al radar. Las cruces verdes son objetos de salud aún disponibles. Sobre el plano original se dibuja un corte de los muros
estáticos a la altura del personaje, precalculado al cargar la arena.
La flecha azul del centro indica hacia dónde mira
tu personaje. Los puntos rojos marcan rivales cercanos y los rombos señalan
objetivos y portales; si quedan fuera de vista, el rombo indica su dirección desde el borde.

**HUD de arena y chat.** Vida y armadura se leen en los arcos inferiores; el arma y los atajos quedan a la izquierda, sin paneles permanentes. En la esquina superior derecha, **F / gatillo izquierdo** inicia o reinicia el duelo con Nak, y **G / botón frontal superior** inicia el desafío o avanza tras una victoria.

- Para [dar órdenes a tus bots](guia-cliente-local.md#dar-órdenes-a-los-bots), abre el chat con **Intro** o con **R** en pantalla dividida. Usa **F1** para reuniros, **F2** para defender, **F3** para atacar o **F4** para que actúen por su cuenta. [Compara F1 y F3 en vídeo](cpu-ordenes-v292.mp4) o [sigue al líder azul en Lava](ordenes-cpu-v292.html#197?t=3.9&p=5&z=1) y pulsa **B** en el visor de Brave para comparar las estrategias. [Resultados de las 310 partidas](batallas-cpu-v292.md#cómo-responden-a-las-órdenes).
- **En solitario:** abre el chat con **Intro** o el botón frontal derecho (**B** en Xbox, **○** en PlayStation). Guarda mensajes y avisos de la arena durante la sesión; no los publica en internet.
- **Duelo en PC:** **T** o el botón central de selección abre el chat de la sala entre J1 y J2. No sustituye a Intro, que sigue siendo el ataque del segundo jugador en teclado compartido. Usa la misma versión del cliente y del servidor.
- **Con el chat abierto:** escribe o elige una frase con **↑/↓** o la cruceta. **Intro / botón frontal inferior** envía; **Esc / botón frontal derecho** cancela. En el duelo entre dos jugadores, escribir no detiene al rival.
- **Mandos:** la detección automática usa iconos por posición en mandos estándar sin familia identificada. Puedes fijar **Genérico** en Opciones → General → Iconos de controles. Para un dispositivo no reconocido por raylib, se pueden añadir sus mapeos SDL en `gamecontrollerdb.txt`, junto a la configuración de pantalla, y reiniciar el juego.

[HUD en combate](hud-arena-cage.jpg) · [Chat](chat-arena-cage.jpg) · [Mapa táctico](mapa-tactico-cage.jpg)

| Arena v292 | Puntos de aparición | Objetos de decorado | Con colisión | Objetos de salud |
| --- | ---: | ---: | ---: | ---: |
| Cage | 40 | 46 | 29 | 11 |
| Icefield | 42 | 140 | 71 | 3 |
| Castle | 42 | 267 | 66 | 1 |

### Controles y combate

Pulsa **F9** para alternar entre **moderno** (predeterminado) y
**clásico** sin salir de la partida. Se recuerda la elección. Para usar uno
solo en ese arranque: `./bin/rakion -controles clasico` o `-controles moderno`.

Pulsa **Esc**, **Menú** (Xbox) u **Options** (PS5) para pausar y liberar el ratón.
En Stages y arenas, elige **Salir de la partida → Sala de héroes** para abandonar la partida.
**Reanudar** vuelve al combate; **Cerrar el juego** cierra el cliente.

| Acción en partida | Clásico | Moderno |
| --- | --- | --- |
| Moverse | WASD: carrera | WASD: trote; Mayús izquierdo + WASD: carrera. [Ver las cinco clases en el mismo tramo de 16 m](velocidad-clases-cage-v292.mp4) |
| Girar la cámara | Mover el ratón | Igual |
| Saltar | Espacio (también J) | Igual |
| Rodar en forma normal (sin invulnerabilidad) | B hacia delante; S + B hacia atrás | Igual |
| Defenderse de frente | Mantener E o Mayús izquierdo | Mantener E |
| Caminar en guardia (solo herrero normal, 3,15 m/s) | E o Mayús izquierdo + WASD | E + WASD |
| Ataque principal | Clic izquierdo / R1 | Igual |
| Golpe en el aire | Clic izquierdo durante el salto | Igual |
| Encadenar golpes con el arma principal | Un clic izquierdo o R1 por golpe, también con el bastón | Igual |
| Agarre con el arma principal | X, ambos clics o R1 + R2 | X o R1 + R2 |
| Golpe especial en guardia | E + clic izquierdo o L1 + R1 | Igual |
| Golpe cargado con el arma principal | Mantener R2 o clic derecho y soltar al ver «Golpe listo» | Igual |
| Alternar las dos armas | Q | Igual |
| Usar una poción en campaña | 1 a 6 según las ranuras elegidas | Igual |
| Elegir equipo de criaturas en una arena fuera de combate | K | Igual |
| Invocar una criatura equipada en campaña por oleadas | Ctrl izquierdo + 1 / 2 / 3 | Igual |

**Fuente del perfil clásico:** `ControlsSV/Controls.ctl`, incluido en el
instalador internacional v292 del 9 de enero de 2008. Allí figuran WASD,
los ejes del ratón, la rueda, `Up/Jump = Space`, `Guard = Left Shift`, ambos
botones de ataque y `Change Weapon = Q`. También figuran **F** para el zoom
del radar, **F4** para cambiar de tipo de control, **1–6** para pociones y
**Ctrl izquierdo + 1–6** para invocaciones. En este cliente **F** y **F4**
siguen abriendo la práctica y la torre. Hay tres ranuras de invocación y seis para pociones.
La [guía de Softnyx](https://rakion.softnyx.com/GameInfo/BeginnersGuide/Control.aspx)
describe ataques cargados y agarres. Para agarrar, mira hacia el rival a
menos de 1,5 m y pulsa **X**. El movimiento cambia según estés delante o
detrás e interrumpe el ataque del rival. Los gólems son demasiado grandes.
Sin blanco válido, **X** reproduce el intento fallido. En cambio, si pulsas
**ambos clics** en clásico o **R1 + R2** en cualquiera de los dos perfiles,
el personaje ejecuta el especial al fallar la selección del agarre.
El clic izquierdo da un básico al pulsarlo. Tras el primer golpe de espada o martillo, dar un toque de **R2** (clic derecho) encadena el remate vertical: **I, D**, dos pulsaciones consecutivas. Desde reposo, un toque derecho no ataca. Mantener el derecho sigue preparando la carga; soltar antes de «Golpe listo» la cancela. El
golpe comprueba distancia, orientación y cobertura al llegar el impacto.
Las cinco clases usan sus animaciones v292 con el arma principal en forma
normal. El alcance y el daño son ajustes locales.

**Ficha de clase:** abre la consola con **F11** y escribe `/stats`. Los diez
atributos base corresponden a `DataSetup.xfs → datasetup/players.dat` (v292).
En el combate local, la potencia del movimiento se escala por su atributo de
ataque y por la bonificación de destrucción de Cell frente a criaturas. La
armadura absorbe la mitad del daño ordinario, redondeada hacia abajo, hasta
agotarse. Los ataques de daño directo la atraviesan. Hay pociones específicas
para recuperar vida y armadura. Chaos conserva la ficha de clase y los recursos que quedaban al
transformarse. El movimiento toma la velocidad anterior de la ninja como
referencia.

**R** vuelve a un punto original de aparición en la arena.
**M** reproduce o detiene el tema de título local. Se cargan las superficies
estáticas de `WorldBase` con sus texturas difusas. Cage también muestra las
46 instancias de decorado `ModelHolder3` del WLD con su posición, rotación
y escala originales. El personaje y la cámara usan las mallas de colisión
de los 29 objetos que las declaran, además del terreno. El decorado se muestra
en pose estática. Al caminar en diagonal contra una pared puedes deslizarte
por ella; si sales de una plataforma, caes al suelo inferior. El salto acepta
una pulsación justo al dejar un borde o justo antes de aterrizar.

**F3** cambia entre mago, espadachín, ninja, arquera y herrero sin mover al
personaje de sitio. Hacerlo termina el duelo o desafío en curso. **Q** alterna
el par de armas de la clase: bastón/maza, espada/daga, katana/shuriken,
puñal/arco y martillo/hacha, respectivamente. El HUD muestra el arma activa.
En la arena y en la sala de héroes, **Q** reproduce la animación de guardar
y sacar el arma de cada clase. La arquera lleva el puñal a la cadera y las
flechas a la espalda; la ninja guarda los shuriken en el muslo. Las fundas
y los estuches usan el modelo correspondiente al aspecto del arma equipada.
En una arena fuera de combate, **L** muestra el siguiente traje de cuerpo
de la clase y **Mayús + L** el anterior. El paquete v292 contiene 18 apariencias
de cuerpo por clase (incluida la inicial); se eligen gratis, conservan el arma equipada y no modifican
la vida, el daño ni la colisión. **L** conserva el resto de la armadura.
Puedes practicar los ataques sin un rival, también entre oleadas. El clic
izquierdo usa el arma equipada. Los golpes cortos comprueban distancia y
cobertura al llegar el impacto; los disparos necesitan línea de visión
para hacer daño. Con el bastón del mago, **R1** o clic izquierdo golpea
cuerpo a cuerpo. Con la **maza** del mago, mantén
el clic izquierdo y suéltalo para lanzar **Magic Bomb**: con un toque
puedes lanzar otra tras 0,35 s, aunque la primera siga en vuelo. La esfera
pequeña tiene 0,96 m de radio de explosión y potencia base 4. Al cargarla
crecen la esfera, el alcance y el estallido; a los 2 s el radio es de 3 m y
la potencia base de 45. La bomba rebota en el suelo y explota al siguiente
impacto. Para **Fire Ball**, apunta con la cámara, mantén **clic derecho** o **R2** durante al menos dos segundos y suelta.
Ambos ataques usan poses, texturas y sonidos de la v292. Los controles y
el rebote proceden del tutorial; la velocidad y el daño de área son locales.
Con la arquera, equipa el arco con
**Q**, mantén el clic izquierdo para apuntar con la cámara y suéltalo
para disparar. El gesto y las animaciones son los del tutorial v292; el
alcance y el daño son locales. La barra bajo la mira muestra la tensión:
con un toque la flecha sale a 9 m/s y cae cerca. Al tensar durante
0,625 segundos alcanza los 75 m/s y su potencia base sube de 30 a 45.
La mira anticipa la caída con la tensión actual; el daño llega al impactar.
La cámara sobre el hombro se mantiene también con el arma principal.
Desde el suelo se ven el personaje entero y el borde de la plataforma
([capturas de las cinco clases en Cage](camara-al-hombro-cage.jpg)).
Al cambiar de ventana se conserva la vista de la partida.
El salto conserva la distancia y la inclinación del encuadre. Un aro marca la superficie
que está justo bajo los pies, de modo que puedes corregir la dirección antes
de aterrizar ([ver un salto entre dos cajas de Cage](salto-entre-cajas-cage.mp4)).
La cámara se acerca al mantener la carga y vuelve al soltar. Los toques
rápidos y los lanzamientos de shuriken conservan el encuadre. Al trotar
se aleja suavemente y al esprintar se abre un poco más. Gira la **rueda del ratón**
hacia delante para acercar la cámara o hacia atrás para alejarla. El **clic de la rueda** cambia de hombro y recuerda el
lado elegido. El campo de visión se mantiene durante esas transiciones.
Con `SoundsSV.xfs` junto a los demás
paquetes se oyen efectos de acción originales; **V** los silencia o reactiva.

Con el arma secundaria y el ratón capturado aparece la **mira blanca de la
v292**. La daga y el shuriken alcanzan hasta 18 m en el combate local.
Flecha, hacha, daga y shuriken dejan una estela luminosa que sigue la
trayectoria del modelo y se desvanece en el punto de impacto. El arma
permanece visible tres segundos sobre el suelo o la pared. Si el disparo
termina en el aire, el modelo cae sin volver a causar daño.
El hacha del herrero describe un arco y cae por gravedad: apunta más alto
para llegar más lejos. La mira anticipa el primer contacto y el golpe
se resuelve cuando el hacha llega. Con la maza, la barra azul bajo la mira muestra la carga: mientras
mantienes el clic, la mira indica dónde estallaría la bomba si la soltaras
en ese momento. Para la bola de fuego, mantén **clic derecho** o **R2**. Las dos bolas se cargan juntas en la punta del bastón.
Dos puntos en la mira indican dónde terminaría cada una si sueltas ahora.
Si sueltas antes de los dos segundos, cada una produce una pequeña
explosión al llegar, sin hacer daño.
Cada lanzamiento, incluso incompleto, inicia una recarga de **3 segundos**
antes de poder cargar otra bola de fuego. La barra naranja indica la espera.
Con la barra llena, si ambas llegan juntas al punto de mira, la explosión
tiene un radio de 3 m y potencia base 45. Si una choca antes con una columna
o una criatura, estalla en ese punto y la otra sigue. En ese caso, cada impacto
tiene un radio de 1,25 m y potencia base 16.

Al apuntar con el arco, el hacha, la daga o la maza, **WASD** permite
avanzar en ocho direcciones. Si giras la cámara en el sitio, el personaje
pivota con pasos cortos. Cuando un pie queda atrás, la rodilla se flexiona
para levantarlo antes de volver a apoyarlo.
[Compara los pasos de las cuatro clases a media velocidad](pasos-al-apuntar-v292.mp4)
o consulta [cómo se midió el deslizamiento](revision-movilidad.md#pasos-al-apuntar).

En Caos, la arquera sujeta el arco con la mano izquierda mientras la derecha
tensa y suelta la cuerda. [Compara el disparo rápido y el múltiple](arco-caos-v292.mp4).

Si sueltas la mira manteniendo **A** o **D**, el personaje gira hacia la
marcha. [Ver los giros y la recarga de la arquera](caminar-apuntando-v292.gif).
Al impactar, el hacha
se clava por el filo, el shuriken por una punta y la flecha y la daga
conservan el ángulo de entrada. [Ver los impactos en Cage](impactos-en-cage-v292.jpg).

### Técnicas de las cinco clases

- El **espadachín** encadena tres golpes de espada. Con la daga, mantén el clic izquierdo para apuntar y suelta para lanzar.
- La **ninja** encadena cuatro golpes de katana. Con el arma secundaria, da hasta cinco toques de clic izquierdo para lanzar abanicos de tres shurikens en carrera, en salto o en reposo. Las marcas de la mira indican cuántos quedan. Puedes lanzar cada 0,22 s y recuperas la serie tras 0,8 s de pausa. Si mantienes el botón, repites cada segundo. Mantén el derecho o R2 al menos 0,7 s y suelta para retroceder y lanzar nueve en tres filas. En Caos salen dos salvas de nueve y R1 + R2 activa Fénix.
- La **arquera** encadena dos golpes con el puñal. Al tensar y soltar el arco se oyen dos sonidos distintos.
- El **herrero** encadena dos martillazos con dos clics izquierdos. Mantén R2 o el clic derecho y suelta al ver «Golpe listo». La onda nace donde el martillo toca el suelo. [Ver y oír los dos golpes](combo-martillo-v292.mp4). Con el hacha, apunta y suelta el clic para lanzarla.
- El **mago** encadena dos golpes de bastón con R1 → R1. Mantén R2 y suelta al completar la carga para colocar una **Bendición**. El mago o un personaje aliado herido puede recoger la luz. Hay cuatro por ronda. Pulsa W dos veces y clic izquierdo para levantar una fila de púas delante de ti. En Caos, la plegaria cura a los aliados cercanos.

Con arma principal, el doble avance también acepta dos inclinaciones adelante del stick, volviendo al centro entre ellas. R1 ejecuta la estocada, patada o proyección según la clase. Espada, katana y martillo tienen una variante con R2. [Ventanas, efectos y límites de la comprobación v292](revision-movilidad.md#técnicas-de-avance-bendición-y-proyectiles).

Pulsa durante la parte final de un golpe para preparar el siguiente. Los
pasos suenan donde apoya cada pie, y la voz del salto sale del personaje.
Al alejar la cámara bajan de volumen; al girarla, los efectos se oyen por
el lado correspondiente. El rastro del golpe sigue el
arma equipada, incluso al golpear en vacío. Un impacto y un bloqueo
tienen respuestas distintas. Las animaciones, los sonidos y las texturas de
impacto proceden de tus paquetes. La composición visual, el alcance, el
daño y el atajo de rodada son propios de esta versión local.

Cage tiene **11 objetos de salud** `Hp_item.SMC` en sus posiciones del mapa.
Acércate con el personaje para recoger uno; pulsa **Espacio** mientras caminas para
saltar a las plataformas. Cada objeto desaparece por separado y el contador
muestra cuántos recogiste. **R** conserva el contador; volver a cargar el mapa
lo reinicia. Durante la exploración y el duelo individual solo cuentan como recogidos.

**Duelo de práctica opcional:** pulsa **F** en una zona despejada
para enfrentarte a un Nak. Con el mago en el suelo, **clic izquierdo** ataca
si el Nak está cerca y a la vista. El mago estándar lleva el bastón básico
de `ModelsSV.xfs` en el anclaje animado `Weapon01_ON`. Pulsa **R1** o clic izquierdo para dar
un golpe corto con `Swing_1`: solo hace daño si el Nak sigue al alcance y
sin cobertura al llegar el golpe.
El Nak te persigue por el suelo, intenta
rodear los obstáculos cercanos y se detiene para lanzar veneno. Al aparecer
«Nak prepara veneno», muévete del punto donde estabas o ponte a cubierto
antes del impacto. Las dos barras muestran la vida y **F** inicia
otro duelo. El modelo y las animaciones son originales; el alcance, el daño
y los tiempos son reglas locales de prueba.

**Desafío local:** pulsa **G** para luchar contra **Nak**, **Panzer** y
**Golem**. El Nak lanza veneno, el Panzer corre para atacar con la lanza y
el Golem prepara un golpe más lento y dañino. Tras vencer a un rival, pulsa
**G** cuando quieras iniciar la siguiente ronda. Conservas la vida de tu héroe.
Cada objeto de salud recupera hasta **25 puntos**, sin superar el máximo de tu clase. Los
objetos usados siguen agotados entre rondas. **G** tras la victoria final o
la derrota reinicia el desafío con la vida y los objetos completos. El desafío
lleva su propia cuenta de recogidas, independiente de la exploración. Los
mapas, criaturas y animaciones proceden de la v292; la secuencia de rivales,
la curación y las reglas de combate son propias de esta práctica local.

### Primera etapa

**Etapa 1 — Sacrifice of Zadro:** con `DataSetup.xfs` junto a `LevelsSV.xfs`,
pulsa **F5** y cruza las tres puertas del pasillo. Al entrar en la sala de
combate se cierra la última puerta y, diez segundos después, aparece el primer
Nak. Las oleadas avanzan automáticamente e incluyen grupos de Nak, Panzer y
Crossbow. Los golpes alcanzan a los rivales delante del arma y los disparos
al primero que cruza la trayectoria. **T** solo cambia la información del HUD. Ataca con
**clic izquierdo** o **R1** para dar un golpe corto con el bastón.

Sobrevive con al menos **40 bajas en 10 minutos**. Al agotarse el tiempo se
otorgan rangos D/C/B/A desde 40/50/60/70 bajas; a las **100 bajas** la etapa
termina con rango S. Perder toda la vida es derrota. **F5** reinicia y **F2**
regresa a la arena anterior. Cada victoria se guarda una vez en
`rakion-recomp/etapas/001`, separada de la torre. El mapa, las puertas, los
enlaces entre oleadas, los rangos y los premios proceden de la v292; la
vida, el daño y la persecución son locales. Los enemigos que dan puntos
Chaos llevan un círculo azul. Con cinco puntos, **C** activa la forma Chaos
de la clase durante veinte segundos. El cuerpo y las animaciones proceden de
la v292; la duración y el aumento de daño son reglas del cliente local.

### Consola y práctica

Para probar la transformación sin puntos en una **arena o etapa**, pulsa
**/**, escribe `caos` y pulsa **Intro** para ejecutar `/caos`. La [consola](consola-v292.jpg) aparece
abajo a la izquierda sobre la escena y pausa la partida mientras escribes.
También se abre con **F11**, con la `/` ya escrita. El texto tenue anticipa
la sugerencia: **Tab** la completa y, si vuelves a pulsarlo, recorre las
coincidencias. **Mayús+Tab** retrocede; también puedes elegir con **↑/↓** o
con un clic. Escribe un espacio tras el comando para ver sus argumentos
(por ejemplo, `/blanco na` → `/blanco nak`). **↑** al abrir recupera el último
comando; **Ctrl+↑/↓** recorre el historial mientras escribes.
**←/→** mueve el cursor; con **Ctrl** avanza por palabras y con **Mayús**
selecciona texto. **Inicio/Fin** van a los extremos. **Ctrl+A/C/X/V** selecciona
todo, copia, corta o pega. Al pegar varias líneas solo se inserta la primera.
Puedes corregir un argumento sin volver a escribir el comando; después de
una respuesta, **/** empieza otro. **Mayús+Intro** ejecuta y mantiene abierto
el panel. **F1** explica el comando que estás escribiendo y `/ayuda noclip`
muestra su uso y un ejemplo. **Esc** o **F11** cierra la consola.

**Noclip:** escribe `/noclip on` en la consola. Sigues caminando y saltando
normalmente hasta que pulsas **salto tres veces seguidas** (**Espacio**, **J**
o el botón de salto del mando). Así entras en vuelo sin colisiones. Otros tres
toques te sacan del vuelo en el lugar al que llegaste; si estás en el aire,
caes desde allí. `/noclip off` termina el vuelo y deshabilita el triple salto.
Usa **WASD** y el ratón para volar, mantén **salto** para subir y usa **Ctrl
izquierdo** (defensa en el mando) para bajar. **Mayús izquierdo** acelera.
El combate queda en pausa durante el vuelo.

**Hitboxes de combate:** `/hitbox` alterna el visor en la arena o la etapa;
también admite `on` y `off`. Muestra los cuerpos articulados del héroe,
aliados y enemigos, el arma, las zonas de ataque y los activadores de
objetos y portales. [Capturas de las cinco clases, normales y Caos](hitboxes-clases-v292.jpg)
· [Controles de la ninja y lectura de los contactos](ninja-controles-v292.md).

**Sala de ataques:** `bin/rakion -practica` abre un escenario gris de 96 × 96 m
con la ninja, un Nak y las hitboxes visibles. No tiene paredes, objetos ni
portales. También puedes escribir `/practica` en una arena. **N** quita o
vuelve a añadir el Nak y **F2** vuelve a la arena. La demostración repite
ataques a media velocidad con cámara lateral.
Para practicar solo el movimiento, `bin/rakion -practica-libre` empieza sin rival
y con control manual. Inclina un poco el stick izquierdo para caminar y llévalo
al borde para alcanzar la velocidad habitual del perfil. La cruceta mantiene el
paso de caminata. En movimiento, pulsa **L3** (clic del stick izquierdo) para
correr más rápido. Otro clic o soltar la dirección cancela la carrera.
Pulsa el **botón frontal inferior** (**A de Xbox / × de PlayStation**) para saltar, en reposo o en movimiento.
Mantén **L1** (**LB en Xbox**) para cubrirte y suéltalo para bajar la guardia.
Al entrar en guardia se oye un breve roce de tela y cuero creado para el cliente. El escudo junto a la vida se ilumina en azul y muestra **EN GUARDIA** mientras te cubres. El sonido de impacto se oye solo al bloquear un golpe.
Pulsa **R1** (**RB en Xbox**) para el ataque principal. Con el arma principal normal, pulsa una vez por golpe: cuatro con katana, tres con espada y dos con puñal, martillo o bastón. Puedes caminar, cambiar de blanco y saltar durante los golpes; con el arco, mantén R1 para tensar y suéltalo para disparar.
Con la katana de la ninja normal, mantén **R2** o **clic derecho** y suelta para el asalto cargado.
En esa sala, `/blanco` lista los rivales para practicar: `/blanco nak` o `/blanco ninja-caos`, por ejemplo. La demostración de katana repite **R1 → R1 → R1 → R1**; en control manual, cada corte requiere su propia pulsación.
Con **`/grupo nak`** aparecen seis rivales fijos: tres delante, dos a los costados y uno detrás. Cada uno lleva su contador de impactos y recupera la vida para repetir la prueba. Usa **F3** para cambiar de clase, `/grupo` para recolocarlos o `/practica` para volver a uno. **`bin/rakion -practica-grupo`** abre directamente esta formación. [Impactos por golpe, clase y posición para los 29 rivales](practica-en-grupo.md).
El stick derecho gira la cámara como el ratón. [Tabla de revisión por personaje](revision-movilidad.md).
En **Pausa** (**Esc** o **Start**), abre **Lista de movimientos** con **M**, **R1** o el ratón. Izquierda y derecha cambian la clase que consultas sin cambiar de héroe. Arriba y abajo recorren **Arma principal**, **Técnicas**, **Arma secundaria** y **Forma Caos**. También puedes seleccionar las pestañas con el ratón. En pantalla dividida, pulsa **Tab / L1** dentro de la lista para alternar entre las combinaciones de J1 y las de invitados. Se muestran las teclas de cada puesto o los botones del mando según el estilo de iconos.
En la demostración, mover el stick izquierdo o la cruceta también toma el control.
Con `/hitbox on`, los círculos a los pies indican la separación de movimiento;
las cajas articuladas siguen decidiendo si el arma golpea.
La cuadrícula usa líneas finas cada **25 cm** cerca del héroe, líneas de **1 m**
y marcas más oscuras cada **5 m**. El eje **X** es rojizo y el **Z**, azul.
**U** fija una marca en los pies: el panel mide el desplazamiento horizontal y
la altura relativa desde ese punto. Con un rival también indica la distancia
horizontal entre centros y el hueco entre sus círculos de movimiento. **4**
oculta o recupera las medidas sin cambiar las hitboxes.
Pulsa **Y** para jugar a velocidad normal: el Nak no contraataca, recupera la
vida tras cada impacto y el marcador muestra el daño. **Y** vuelve a montar
la demostración, **F3** cambia de clase, **Q** de arma y **F** abre un duelo normal.
[Ver un impacto de katana en la sala](sala-ataques.jpg).

### Etapas 2 a 11

**Etapa 2 — Discovery of Temple (F6):** atraviesa cuatro salas y elimina a los
dos Blazers y al Golem del templo antes de **7:12**. En la segunda sala hay
Nak sobre el puente y en el fondo del foso. Salta la baranda para bajar; el
punto verde del minimapa señala el teletransporte que te devuelve al puente.
El rango S exige terminar en **2:24** o menos.

**Etapa 3 — Maze of Thora (F7):** pisa la marca dorada de cada sala para
activar la oleada. Sigue las puertas que abre el guion hasta los dos Blazers
de la última sala. El límite es **4:48** y el rango S llega hasta **1:36**.
En ambas etapas **T** consulta otro rival, la misma tecla de entrada reinicia
la misión y **F2** vuelve a la arena. Cada victoria tiene su propio registro
en `rakion-recomp/etapas/002` o `003`; el rango y las recompensas se leen del
guion original. La IA y los atributos de combate siguen siendo locales.

**Etapa 4 — Cozy Tower:** con `DataSetup.xfs` junto a `LevelsSV.xfs`, **F4**
abre la etapa con la clase y el arma elegidas. Busca las puertas marcadas en
los pisos superiores: corre y salta entre plataformas, cruza los puentes
giratorios y derrota a los cuatro Blazers antes de que se agoten los
**240 segundos**. La pista en pantalla indica distancia, altura y dirección
respecto de la cámara. **F4** reinicia la etapa; **F2** vuelve a la arena.
La aparición del jugador, las puertas vinculadas, las posiciones y el orden
de los enemigos, los rangos y los premios se leen de `stage_004.txt`. Las
hojas de las puertas y los puentes usan los marcadores de movimiento del WLD
para el dibujo y la colisión. Los atributos de combate siguen siendo locales.
Al ganar, se guarda el resultado (clase, tiempo, rango, oro y EXP) en
`rakion-recomp/etapas/004` dentro del directorio de configuración del usuario.
El historial muestra el mejor tiempo y las recompensas acumuladas. **I** en
una arena fuera de combate abre la tienda de pociones. Usa el oro de las
victorias guardadas, también las anteriores a esta versión. `items.dat`
aporta tres lotes de cada una de las ocho pociones. Las teclas **1–6**
empiezan con vida (20 % y 40 %), armadura (20 % y 40 %), CP (30 %) y
Fear. Para usar SteamPack o Scouter, elige una en la tienda y pulsa la tecla
que quieras asignarle. **I / Select** abre la mochila durante una etapa en
solitario para beber o invocar. Las compras, las existencias y las teclas
elegidas se conservan al cerrar.

**Etapa 5 — The Forbidden Area (F8):** derrota a los Golems y sus escoltas
en las tres zonas. Los Panzer aliados llevan un círculo azul. Cruza los
puentes que se abren y regresa a la zona inicial para luchar con el dragón.
Si caes, el portal central te devuelve arriba. El guion da **400 s**;
vencer en **180 s** o menos da rango S, **140 de oro y 96 EXP**. El
resultado se guarda en `rakion-recomp/etapas/005`. La lava combina la
textura base con una animación local de la superficie.

**Etapa 6 — Discovery of Temple II:** pulsa **F10**, elige **06** con las
flechas y confirma con **Intro**. Hay **61 enemigos** en cinco salas. En
la tercera, además del Golem, caen cinco Nak desde lo alto. En la cuarta,
derrota al dragón y luego a los seis Blazers; cruza la puerta y usa el
portal verde para llegar a la sala secreta. Allí te esperan cuatro Panzer
y dos Taurus. El límite es **8:24** y el rango S exige **2:48** o menos.
El resultado se guarda en `rakion-recomp/etapas/006`.

**Etapa 7 — Maze of Thora II:** elige **07** en **F10**. Pisa las marcas
del suelo para activar las oleadas. En la sala de los Blazers hay tres
marcas sobre plataformas: corre y salta entre ellas. Si caes, el portal del
foso te devuelve arriba. Regresa por el pasillo abierto y cruza a la sala
final: primero salen Panzer, luego Crossbow y por último dos Taurus.
El límite es **10:48**; terminar en **3:36** o menos da rango S, **152 de
oro y 128 EXP**. La victoria se guarda en `rakion-recomp/etapas/007`.

**Etapa 8 — Holy Spring:** elige **08** en **F10**. Tras las oleadas de
Nak y Blazer, salta por la escalera y déjate caer por el pozo. Recorre los
dos laberintos con dragones; el punto dorado del minimapa señala la salida
de cada tramo. Baja por la rampa, derrota a los ocho Panzer y al Taurus,
y atraviesa la puerta final para llegar al manantial. El límite es **5:40**;
el rango S exige **3:00** o menos y da **152 de oro y 128 EXP**.
La victoria se guarda en `rakion-recomp/etapas/008`.

**Etapa 9 — Sound of War:** en **F10** elige **09**. En la sala inicial
puedes recoger cuatro cargas de **200 CP** pasando sobre ellas. Cruza las
dos puertas y ayuda a los Panzer aliados a defender el campo de batalla.
Tras los refuerzos Nak y BloodNak llegan cinco Taurus, uno cada 15 segundos.
El límite es **6:40**; el rango S exige **3:20** o menos y da **160 de oro
y 160 EXP**. La victoria se guarda en `rakion-recomp/etapas/009`.
Los BloodNak usan el modelo Nak de la v292 y el círculo azul de aliado.
En la campaña por oleadas empiezas con 0 CP. Además de los cargadores, cada
baja personal suma 20 CP como regla local. Con **Ctrl izquierdo + 1, 2 o 3**
invocas la criatura de esa ranura. El equipo inicial es **Nak (400 CP)**,
**Panzer (600 CP)** y **Crossbow (650 CP)**. Los valores base de nivel 1 y los costes
se leen de `creatures.dat`. Cada ranura admite un aliado vivo. Si cae,
puedes volver a pagar su coste. Los aliados te siguen, cruzan contigo
los portales y luchan contra enemigos cercanos. **K** en una arena fuera
de combate abre el bestiario. Elige entre **18 criaturas** y ajusta el
nivel desbloqueado con **− / +** o **M** para llevarlo al máximo.
El límite de CP del héroe condiciona el nivel que podrás invocar.
Elige la ranura con **1/2/3** y equipa con clic o flechas e **Intro**. Si la
criatura ya estaba en otra ranura, las dos intercambian posiciones. El equipo
se conserva al cerrar; los CP se gastan al invocar durante la etapa.

Los precios en CP no garantizan que dos criaturas rindan igual de bien. Por
ejemplo, en un duelo de prueba sobre suelo de Cage, sin intervención del
jugador y a nivel 1, el Panzer (600 CP) derrotó al Taurus (2600 CP). El
Golem (2000 CP) sí derrotó al Panzer. Ambos resultados se repitieron al
partir a 2 y 7 metros e invertir el orden de actualización. Esto compara
un enfrentamiento concreto; defender un objetivo y pelear en grupo son
pruebas distintas.

**Etapa 10 — Discovery of Temple III:** en **F10** elige **10**. Hay
**75 enemigos** en cinco salas. En el puente, esquiva los ataques de los
Blazers moviéndote a lo largo de la pasarela. Tras el primer dragón y sus
seis Blazers, usa el portal para llegar a la sala secreta: elimina a los
doce Panzer, luego a los cuatro Taurus y por último a los dos dragones.
El límite es **9:00**; el rango S exige **3:30** o menos y da **160 de
oro y 160 EXP**. La victoria se guarda en `rakion-recomp/etapas/010`.

**Etapa 11 — Cozy Tower II:** en **F10** elige **11**. Sube por las
plataformas de la espiral y cruza los puentes móviles. Los cuatro Blazers
que aparecen durante la subida son opcionales. Pisa la marca de la última
planta para abrir las puertas, derrota al Blazer de nivel 20 de la sala
superior y regresa a la marca de la planta baja para ganar. El límite es
**4:00**; terminar en **1:18** o menos da rango S, **172 de oro y 192 EXP**.
La victoria se guarda en `rakion-recomp/etapas/011`.

### Etapas 12 a 48

**F10** abre las **48 misiones** de la v292. Cambia de
página con la rueda o **RePág/AvPág** y haz clic en el nombre. También
puedes usar ↑/↓ e **Intro**. El [selector de etapas](progreso-de-campana.jpg) lee tus victorias locales al abrirse. Muestra cuántas etapas distintas has
superado, el mejor rango de cada una y, al seleccionarla, sus victorias, mejor
tiempo, oro ganado y EXP. **Continuar** (clic, **C** o el botón superior del
mando, **Y / △**) entra en la primera pendiente por número, aunque hayas
jugado otras posteriores. Desde la sala ya aparece seleccionada. Cuando hay
una victoria guardada en cada una, el selector indica **¡Campaña completa!**.
Todas siguen disponibles para repetir. En el resultado, **N / Y / △** abre el selector: tras una
victoria guardada resalta la primera pendiente; tras perder deja marcada la misma
etapa para reintentar. Desde el campo, **F10 + Intro** reinicia la última etapa
elegida; **F1** abre las arenas. Se necesita `DataSetup.xfs` de la misma
versión junto a los paquetes de mapas, texturas y modelos.

Las 37 misiones posteriores a Cozy Tower II se leen de los guiones de
`DataSetup.xfs`, incluidos sus límites, objetivos, rangos, oro y EXP. Se
guarda una victoria por partida en `rakion-recomp/etapas/012` a `048`.
Además de contrarreloj y bajas, hay misiones de protección de aliados y de
supervivencia. Las cargas HP y CP dan la cantidad indicada por el guion.
Longbow y SoulCannon tienen modelos propios. SkyBlazer, IronGolem,
AssultPanzer y BloodNak usan los modelos base y el color de la variante en
`creatures.dat`. En las etapas 12–48, los aliados también usan la energía
del nivel indicado en esa tabla: el Golem de nivel 40 de la etapa 19
tiene **1180 HP** y cada IronGolem de nivel 33 de la 29 tiene **1362 HP**.
La potencia de ataque también procede de la tabla. Para calcular el daño
de los aliados se usa la aproximación descrita en la
[guía de criaturas de mayo de 2008](https://gamefaqs.gamespot.com/pc/928755-rakion/faqs/52705):
un cuarto para Nak y Crossbow y la mitad para los demás. La IA y el cálculo
del daño siguen siendo locales. Los gólems de guardia
inmóviles pueden usar la animación original `ThrowStone` contra rivales a
distancia que estén a la vista.

- **15 · Sacrifice of Zadro II:** cruza los portales para derrotar a los
  magos. Guarda los puntos y pulsa **C** cuando el guion pida Chaos.
- **18 · Cozy Tower III:** elimina a los ocho magos de la escalera para que
  se abra la puerta de la sala del jefe en lo alto de la torre.
- **20 · Holy Spring III:** al llegar al manantial por primera vez, baja
  de la plataforma central y entra en el portal que te devuelve al inicio.
  Recorre el laberinto otra vez y usa el otro portal para llegar a los Taurus.
- **21 · Caloff Iron Mine I:** derrota al guardián para habilitar el
  ascensor de gravedad. El punto verde del minimapa indica dónde subir.
- **26 · Holy Spring IV:** después de asegurar la fuente, regresa por el
  portal y protege al gólem aliado de la última oleada en la sala inicial.
- **29 · The Forbidden Area V:** protege a los tres gólems durante siete
  minutos. Si uno cae, pierdes aunque los otros dos sigan vivos. El puente
  de arriba comunica las salas segunda y tercera; el portal de abajo
  te devuelve a la primera para interceptar la última oleada.
- **32 · Cozy Tower IV:** derrota a los veinte enemigos de la escalera antes
  de enfrentarte a los tres Longbow de la plataforma superior.
- **43 · Sound of War VI:** los cuatro dragones marcados son los objetivos. Al derrotar a
  cada jefe desaparecen sus refuerzos; no hace falta perseguir a todos los Nak.
- **48 · The Tower of Luman IV:** cruza el puente y entra por el portal.
  En la sala interior, al morir ciertos Nak marcados aparecen portales
  que te devuelven al exterior. Con **70 bajas** al agotarse los ocho
  minutos obtienes D; **100** dan A y **110** dan S.

**Verificación de campaña.** El mago, el espadachín, la ninja, la arquera
y el herrero completaron las 48 etapas en orden, cada uno desde un perfil
vacío, con el equipo inicial y sin compras, mejoras ni pociones. Las entradas
grabadas pasan por el movimiento, las colisiones y el combate del cliente.
Al volver a leer cada perfil se comprobaron sus 48 victorias y los premios.

Las cinco clases eliminaron a los 72 enemigos de la mina de Caloff en
la etapa 25. En la 29 protegieron a los tres gólems durante 420 segundos
y derrotaron a 215 atacantes. La vida restante de los gólems decide el rango
en esa defensa. Las cinco terminaron la etapa 48 con 110 bajas y rango S.
Consulta la [comparación por etapa](campana-v292.md#resultados-individuales)
o el [registro de tiempos, vida y premios](recorridos-v292.csv).

### Compatibilidad de instalaciones

**Instalación de Steam:** el cliente lee las
tablas de asignación de `Rakion.xfs` en modo de solo lectura. En la copia de
Steam examinada hay 372 627 páginas de 4096 bytes; 372 039 son de datos y
la página 3 es de directorio. Estos contadores no identifican los archivos
internos. Todavía no se pueden listar ni cargar modelos del paquete. Para jugar necesitas seleccionar la carpeta de la v292. Si solo se
encuentra el paquete de Steam, aparece la pantalla de recursos.

**Prueba del directorio en Steam (Linux):** con los archivos montados en solo
lectura, [`isosolfs` 1.0.0 para Linux x64](https://github.com/isoverse/IsofileExtractor/releases/tag/isosolfs-v1.0.0)
(CBFS Vault 26.0.9671.0) listó 360 archivos de la muestra pública
`Sulfanimide CNS EA test.imexp` de IsofileExtractor. Con la misma operación
`--list` sobre el `Rakion.xfs` instalado, sin contraseña, devolvió
`CBFS Vault open failed: invalid password (vault error -16)` antes de listar
ningún nombre. La herramienta se usó para esta comprobación y no es una
dependencia del cliente.

| Archivo local | Qué se puede hacer |
| --- | --- |
| Personaje `.bm`, firma `MESH` v16 | Ver la geometría estática del primer nivel de detalle. Sin materiales SKA, esqueleto ni animación. |
| `ModelsSV.xfs` Xenesis 2 del cliente internacional de 2005 | Mostrar al mago estándar con sus texturas y reproducir las animaciones esqueléticas originales BA v14. **← / →** cambia de animación y **P** pausa o reanuda. |
| Mundo `.wld` con sectores compatibles | Inspeccionar las aristas de cada sector en sus coordenadas locales. **Tab** cambia de sector. No reconstruye sus posiciones globales, texturas ni colisiones. |
| `LevelsSV.xfs` de la v292, con `TexturesSV.xfs` a su lado | Recorrer los 15 mapas de batalla. Admite `-map` o arrastrar `LevelsSV.xfs`; `ModelsSV.xfs` añade decorado, objetos y rivales. |
| Mapa `.obj` o `.glb` exportado, eje Y hacia arriba, unidades en metros | Recorrer la superficie con **WASD** cuando se encuentra suelo. **R** regresa al punto inicial. |
| Personaje `.obj` o `.glb` exportado | Mostrarlo a escala de personaje en el mapa, o inspeccionarlo por separado. |

Arrastra los archivos a la ventana. Para OBJ y GLB, pulsa **1** antes de
arrastrar un mapa o **2** antes de arrastrar un personaje. En el visor orbital
gira la cámara con el botón derecho. También puedes usar:

```sh
./bin/rakion -map "/ruta/al/mapa.obj" -model "/ruta/al/personaje.bm"
./bin/rakion -model "/ruta/a/ModelsSV.xfs"
```

También puedes arrastrar `ModelsSV.xfs` a la ventana. Para elegir otro
personaje pasa `-smc "ruta/interna/al/personaje.smc"`; se admite el esquema
del mago con materiales difusos y accesorios `PARENTBONE`. El mago inicia
con `Choice_Idle00` de su conjunto de 135 animaciones. Las mallas se deforman
con los pesos de BM v16 y el esqueleto SKEL v6. Las coletas, capas y piezas
de armadura con cadenas `PT_` propias se balancean desde sus anclajes según
el movimiento del personaje. Este lector Xenesis 2 no abre el contenedor SolFS de Steam.

Los lectores BM y WLD se basan en la estructura documentada por el
[importador SKA de other1](https://www.serioussite.ru/load/raznoe/serious_engine_1_ska_import_ehksport_dlja_blender/10-1-0-3144)
y en [BrushIO de Serious Engine](https://github.com/Croteam-official/Serious-Engine/blob/master/Sources/Engine/Brushes/BrushIO.cpp).
Además de las pruebas sintéticas se verificó el mago del paquete original
`ModelsSV.xfs` de `RISFull051206` en la ventana nativa de Linux. Falta la
validación con modelos de la versión Steam.

También se verificó en Linux el paquete del cliente internacional **v292
(enero de 2008)** de la [colección de Internet Archive](https://archive.org/details/rakion-chaos-force_20241220).
Las cinco clases estándar (`mage`, `ninja`, `swordman`, `battlebow` y
`blacksmith`) cargaron en el visor y reprodujeron `Choice_Idle00`. La ruta
SMC para cada una es `modelssv/players/<clase>/standard/01_body/body_00/<clase>.smc`.
Para ver una variante del mago
que no figuraba en el paquete de 2005, abre el paquete de 2008 con:

```sh
./bin/rakion -model "$HOME/.local/share/rakion-recomp/RIS_v292/ModelsSV.xfs" \
  -smc "modelssv/players/mage/standard/01_body/body_08/mage.smc"
```

En la internacional v408 y las latinas v301, v755 y v1150 se extrajo `Rakion.xfs`
del instalador y se probó `isosolfs --list` en solo lectura sin contraseña:
las cuatro devolvieron `invalid password (-16)` antes de listar la raíz. La
compatibilidad de sus modelos internos con el visor sigue sin comprobarse.

Consulta [Compilar](../README.md#compilar) para generar los dos ejecutables y
[Verificación del cliente](verificacion-cliente.md) para repetir los
recorridos y comparar los resultados de las dos plataformas.

El enlace de raylib incluye su biblioteca nativa en los ejecutables. Se
necesita un controlador gráfico con OpenGL 3.3 para ejecutarlos.

## Prototipo web anterior

Desde la raíz del proyecto:

```sh
go run ./cmd/rkclient -game "/ruta/a/steamapps/common/Rakion"
```

Abre <http://127.0.0.1:8765>, crea un personaje y pulsa **Entrar al entrenamiento**.
Usa WASD o las flechas para moverte y mantén espacio para atacar. El entrenamiento
termina por victoria o derrota y se puede repetir. Los personajes y la selección
se guardan en `rakion-recomp/personajes.json` dentro del directorio de configuración
del usuario. `-game` habilita la música de título si está disponible; es opcional.

El prototipo web incluye una pantalla de personaje y un entrenamiento básico. Para usar la campaña y las arenas, abre el [cliente de escritorio](../README.md#primeros-pasos).
