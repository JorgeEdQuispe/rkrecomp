# Verificación del cliente local v292

Revisión del 29 de diciembre de 2026 con los paquetes locales de la edición internacional v292. Para jugar, consulta la [guía del cliente](guia-cliente-local.md). Para probar un ataque, entra en la [sala de héroes](sala-de-heroes.jpg), elige un arma y pulsa **Movimientos** o **Z / R3**.

## Qué se comprobó

Se utilizaron perfiles de prueba independientes. Cada prueba de Go cuenta una sola vez aunque se repita en otra plataforma, cambie de clase o tenga varios casos internos. En Linux y en la versión de Windows bajo Wine se aprobaron los **425 casos distintos**, 384 del cliente y 41 de lectura de recursos. Las pruebas y los dos ejecutables se compilaron a partir del mismo código.

El registro de la compilación final reúne **850 resultados aprobados**, sin omisiones. En una compilación de desarrollo, Wine informó de un error de memoria al cerrar el proceso de `TestV292ChargeSteps` después de que la prueba terminara con `PASS`. El error no se reprodujo en 48 ejecuciones adicionales ni con la compilación final. No se pudo determinar su causa.

El [registro de las 425 pruebas](pruebas-v292.csv) indica el paquete, el archivo, la prueba y el resultado en cada plataforma. Los tiempos de cada prueba se redondean a centésimas de segundo. Un valor de 0,00 indica que la prueba terminó en menos de media centésima. Algunos casos corrieron en paralelo. Usa la [prueba gráfica](rendimiento-cliente.md) para comparar la fluidez del juego.

| Área | Prueba realizada | Resultado |
| --- | --- | --- |
| [Campaña](campana-v292.md) | Comenzar desde cero con cada clase, completar 48 etapas con el equipo inicial y volver a leer los cinco perfiles. | [240 victorias](recorridos-v292.csv). Las cinco clases lograron S y 110 bajas en la etapa 48. En la 29 sobrevivieron los tres gólems en las cinco rutas. |
| [Guías individuales](guia-cliente-local.md#practicar-una-oleada-con-tu-clase) | Cambiar de clase, retroceder por salas y oleadas, cancelar una búsqueda, abrir el mapa y practicar desde un cuadro. | El cambio de clase mantiene el encuadre en pausa. La práctica deja intactos el historial y los premios de la partida. |
| Cámara de victoria | Revisar el cuerpo, la ropa y las armas de las cinco clases en las 48 etapas, con siete campos de visión y ambos hombros. | 3.360 encuadres por plataforma. También se revisaron las 240 imágenes finales a 52° en Linux. |
| [Pasos y puntería](revision-movilidad.md#pasos-al-apuntar) | Medir giros, arranques, frenadas y desplazamientos a 30, 60 y 120 Hz. | 53.760 cuadros. Al revisar los cambios de pose se conservaron los contactos de combate. |
| [Arco de la arquera](revision-movilidad.md#el-arco-de-la-arquera) | Seguir las dos manos y la flecha en ocho animaciones normales y doce de Caos, con 13 muestras por animación. | El arco siguió la mano izquierda en las 260 muestras. La mano derecha mantuvo la flecha cuando correspondía. |
| IA de arena | Comprobar el lanzamiento del mago con tres niveles de dificultad a 20, 30, 60 y 120 Hz. Probar también interrupciones y contraataques al levantarse. | En cada combinación la bola de fuego alcanzó el blanco con carga completa y al menos una bomba hizo contacto durante la secuencia. |
| Escenario | Comparar la imagen del cielo diurno en StageC con y sin la cúpula decorativa. Comprobar también el ciclo del cielo en Icefield. | La cúpula dejó de tapar el cielo. La comparación de la vista de prueba dio cero píxeles de diferencia. |
| [Cooperativo](campana-v292.md#recorridos-cooperativos) | Repetir las 33 misiones que admiten invitados con todos sus puestos ocupados. | 18 victorias con dos personajes, 10 con tres y 5 con cuatro. Rangos S en 21, A en 9, B en 2 y C en 1. |
| Aprendizaje | Abrir los cinco tutoriales de clase y la primera misión. Probar las instrucciones, las demostraciones y el reinicio. | Las seis rutas se completaron. |
| [Arena](guia-cliente-local.md#arena-libre) | Resolver las combinaciones disponibles de 15 arenas con batalla por equipos, todos contra todos, guerra de líderes y guerra de gólems. | 41 partidas resueltas. Se probaron también la pantalla dividida, las series y los premios por perfil. |
| [Combate](revision-movilidad.md) | Ejecutar 87 técnicas de las cinco clases contra cada uno de los 29 blancos, primero a solas y luego en grupos de seis. | 2.523 casos individuales y 15.138 registros de posición en formación. El [CSV](efectos-por-victima.csv) conserva también los fallos y las técnicas sin daño directo. |
| Agarre | Acercarse de frente y por la espalda a 30, 60 y 120 Hz. | 450 agarres terminaron con un único contacto. La prueba de interrupción cubre la liberación adelantada. |
| [Repetición](guia-cliente-local.md#revisar-tu-propia-jugada) | Revisar los movimientos cuadro a cuadro, con un blanco y con seis. | 174 secuencias y 24.136 cuadros. La prueba de encuadre del visor revisó 97.240 vistas. |
| [Mandos](guia-cliente-local.md#ajustar-y-comprobar-un-mando) | Enviar ejes y botones simulados a raylib en cada puerto. Alternar cinco clases, dos esquemas, dos ajustes de zona muerta y tres frecuencias. | 1.920 comprobaciones. También se probaron cuatro mandos a la vez en Cage y en la etapa 19, con desconexión y reconexión del mando preferido. |
| [Armería](guia-cliente-local.md#preparar-el-equipo) | Probar 82 opciones por clase, incluidos los accesorios comunes, en los 11 niveles de mejora. | 410 combinaciones de clase y artículo, 4.510 previsualizaciones de atributos y 11.760 vistas de piezas. El equipo y el inventario originales se conservaron. |
| [Texturas](manual.md#opciones-y-personalización) | Exportar a una carpeta vacía y volver a la pestaña después de terminar. | 3.590 PNG, 14 BMP y 3 TGA. Sin errores de escritura. Una referencia carece de imagen base en los paquetes. |

### Comparación entre plataformas

Se ejecutó el cliente nativo en Linux x86-64 y la compilación de Windows x86-64 bajo Wine. Se compararon los dos resultados entre sí y con los registros previos a los cambios de movimiento y cámara. Los recorridos individuales coincidieron en rango, tiempo, bajas, vida, oro y experiencia. En cooperativo coincidieron los rangos, tiempos, bajas y la vida de cada puesto. Las 41 partidas de arena terminaron por el mismo motivo y al mismo tiempo. Los 17.661 registros de contacto de ambas plataformas coincidieron fila por fila con el CSV.

Los recorridos de campaña demuestran una estrategia ganadora por clase y misión individual. Se emplean entradas reproducibles y perfiles independientes de la partida habitual. En esta edición, el comportamiento de enemigos, el reparto de premios, el refinamiento y las reglas de juego en grupo se calculan localmente. La comparación histórica se apoya en los archivos v292, la [guía de controles de Softnyx](https://rakion.softnyx.com/GameInfo/BeginnersGuide/Control.aspx) y las [fichas de técnicas de cada clase](revision-movilidad.md). No se ha verificado una coincidencia exacta con el servidor histórico.

Quedan fuera de estas mediciones la ejecución en un equipo con Windows nativo, el mando físico 8BitDo y la latencia de su conexión. Para comprobar un mando real, abre **Jugar → Práctica → Movimiento libre**, pulsa **7** y sigue los ejercicios con la simulación desactivada.

En esta instalación, `blazer/shield/projectile.tex` hace referencia a `Lightning03.tex`, ausente de los cinco paquetes. El exportador informa de la imagen que falta y conserva los demás archivos. El proyectil de fuego del Blazer en combate utiliza su propio modelo.

### Primer inicio

Se inició el juego sin argumentos con perfiles vacíos en Linux y en Windows bajo Wine. Se confirmó la instalación local y se cerró el juego. En ambos casos, el segundo inicio abrió la portada con la ruta guardada. En Linux se simuló también una instalación trasladada. Dos rutas inválidas dejaron intacta la anterior. Al confirmar una nueva ruta con espacios y tilde, se guardó y se recuperó al abrir el juego otra vez.

En dos intentos iniciales en Linux con Xvfb, una compilación anterior cerró la ventana antes de confirmar la carpeta. No se pudo aislar la causa. En 100 inicios con la versión final se comprobó que aparecía el botón de confirmación. Se cancelaron 50 con **Esc** y 50 cerrando la ventana. Los 100 terminaron sin guardar la carpeta.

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

Los binarios de RKRecomp se compilaron con Go 1.23.4 y raylib-go v0.63.0. La opción `-buildvcs=false` evita incorporar datos del repositorio de trabajo anterior. Las [huellas actuales](../SHA256SUMS) corresponden a los dos ejecutables incluidos en `bin`.

Desde la raíz del repositorio, ejecuta `sha256sum -c SHA256SUMS` en Linux. En PowerShell usa `Get-FileHash -Algorithm SHA256 bin/rakion.exe` y compara el resultado con la segunda línea del archivo.

### Referencia histórica del 28 de diciembre

Para esta revisión se usaron Go 1.23.4, raylib-go v0.63.0 y Wine 11.13 Staging. Estas huellas SHA-256 identifican la compilación original del 28 de diciembre de 2026, anterior a la preparación del repositorio RKRecomp.

```text
c294156198d7c660c87cc2ac87d6147daa828708dea3fe549c70029b18bc1b74  bin/rakion
006bd144d863880bdb3e28e073a19daa2869cad89e6f339590615b3576df5ad3  bin/rakion.exe
```

El binario de Linux pasó de 51.304.321 a 37.531.908 bytes y el de Windows de 51.509.248 a 37.829.120 bytes. Ambos incluyen las 283 grabaciones en el [formato compacto](campana-v292.md#leer-y-editar-una-grabación).

## Cómo repetir las pruebas

Desde la raíz del proyecto en Linux, con Go, Xvfb y [Potrace](https://potrace.sourceforge.net/) instalados, sustituye la ruta por la de tu copia v292. El primer comando de pruebas ejecuta los dos paquetes completos. Los siguientes permiten centrarse en las entradas y la cámara, los pasos al apuntar, las reacciones de la IA y las guías. El último comprueba el inicio y la sala de duelo.

```sh
export CGO_ENABLED=0
export RAKION_TEST_V292="/ruta/a/RIS_v292"
xvfb-run -a env -u WAYLAND_DISPLAY XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 \
  go test -count=1 -timeout=90m ./cmd/rakion ./internal/rkassets

xvfb-run -a env -u WAYLAND_DISPLAY XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 \
  go test -count=1 -timeout=15m -v \
  -run '^TestV292(PadSignals|SplitSignals|SoloPadShortcuts|PadTrial|MoveLab|PracticeReplay|OptionsPreview|BowGrip)$' ./cmd/rakion

xvfb-run -a env -u WAYLAND_DISPLAY XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 \
  go test -count=1 -timeout=15m -v \
  -run '^TestV292(AimStepClearance|AimStepContacts)$' ./internal/rkassets

xvfb-run -a env -u WAYLAND_DISPLAY XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 \
  go test -count=1 -timeout=15m -v \
  -run '^Test(ArenaMageCasting|BotInterruptedCast|VeteranRecoveryButtons|GuideCameraTiming|GuideSeekPreview|V292(GuideCameraClearance|SoloGuideClasses|GuideWaveNavigation))$' ./cmd/rakion

go test -count=1 -run '^Test(LinuxWindowBackends|PCDuel(Guest.*|RoomRejoin|InputDelayKeepsClickBetweenFrames))$' ./cmd/rakion
```

Para repetir las pruebas de movimiento, mandos y cámara en PowerShell con Go, cambia la ruta por la de tu instalación. Cada caso abre y cierra su propio proceso. Este fue el método empleado para las pruebas gráficas en Wine porque una ejecución conjunta se cerró al abrir la segunda ventana de prueba.

```powershell
$env:CGO_ENABLED = '0'
$env:RAKION_TEST_V292 = 'C:\Juegos\RIS_v292'
foreach ($caso in 'PadSignals', 'SplitSignals', 'SoloPadShortcuts', 'PadTrial', 'MoveLab', 'PracticeReplay', 'OptionsPreview', 'BowGrip') {
    go test -count=1 -timeout=15m -v -run ('^TestV292' + $caso + '$') ./cmd/rakion
    if ($LASTEXITCODE -ne 0) { throw "Falló $caso" }
}
```

Potrace solo interviene en la prueba de trazado vectorial y en la herramienta de exportación de contornos. Puedes jugar sin instalarlo. Sin `RAKION_TEST_V292` se omiten los casos que necesitan paquetes locales. Para auditar el resultado, usa `-v` y comprueba que cada nombre esperado tenga un resultado `PASS` y que no aparezcan casos `SKIP` ni `FAIL`.

Consulta las [mediciones de rendimiento](rendimiento-cliente.md) para repetir las pruebas a 1080p con una o cuatro cámaras, comparar las dos tarjetas gráficas y elegir la calidad 3D.
