# Rendimiento del cliente local

La Radeon integrada del Ryzen 7 9800X3D permite jugar a 1080p. Para priorizar la fluidez con varias cámaras, elige **Opciones → Gráficos → Calidad 3D → Auto · 60 FPS**. Para mantener la escala del escenario en todos los cuadros, elige **Alta**. Con **Ver FPS** puedes comprobar qué escala usa el modo automático.

## Carga de guías y menús

Mediciones del 28 de diciembre de 2026 en Linux x86-64, con Go 1.23.4 y `GOMAXPROCS=2`. Todas las grabaciones se leen desde el ejecutable. La primera fila mide el lote entero. En una partida normal solo se carga la ruta elegida.

| Operación | Antes | Ahora | Reducción |
| --- | ---: | ---: | ---: |
| Decodificar las 283 grabaciones | 2,143 s | 0,158 s | 92,6 % |
| Memoria asignada durante la lectura del lote | 369,43 MB | 183,64 MB | 50,3 % |
| Abrir la armería | 11,22 ms | 6,30 ms | 43,8 % |
| Preparar la lista de criaturas | 17,04 ms | 7,07 ms | 58,5 % |

Las dos primeras filas usan la mediana de 15 pasadas. El [formato de las guías](campana-v292.md#leer-y-editar-una-grabación) conserva los 1.568.600 registros de entrada. Al descomprimir ambos formatos y comparar los botones, el desplazamiento y la orientación de cada puesto se obtuvo el mismo resultado, bit por bit. Las grabaciones pasaron de 29.184.622 a 19.890.166 bytes.

Las últimas dos filas usan la mediana de 27 aperturas de un perfil de prueba con 960 victorias, 240 rondas de arena y 200 operaciones de inventario. Se midió la preparación de los datos antes de dibujar los menús. La armería y el catálogo comparten la lectura del historial dentro de cada operación. Al volver a entrar se leen los cambios guardados.

## Vista previa de la cámara

Al dejar **Opciones → General → Cámara al hombro** abierta, el juego conserva el último dibujo de la escena y lo actualiza al cambiar la vista, la calidad o el tamaño. En una prueba a 1080 × 660, con el hombro izquierdo y 65°, el consumo del proceso pasó del 190,9 % al 33,9 % de un núcleo. Es la mediana de tres intervalos de cinco segundos por versión con Xvfb y renderizado por software en dos hilos. El primer dibujo queda fuera de la medición y puede tardar varios segundos con ese controlador.

## Repetir las mediciones gráficas

El cliente usa la instalación v292 seleccionada y las preferencias de gráficos guardadas. Estos ejemplos para Linux miden sin límite de FPS. El selector `-gpu` solo afecta a esa ejecución. Para probar una tarjeta dedicada, cambia `integrada` por `dedicada`.

~~~sh
./bin/rakion -gpu integrada -arena Cage -medir-partida 1 -medir-fotogramas 1200
./bin/rakion -gpu integrada -arena Icefield -medir-partida 4 -medir-fotogramas 1200
./bin/rakion -gpu integrada -arena Icefield -carga-arena 1 -medir-fotogramas 1200
./bin/rakion -gpu integrada -arena Icefield -carga-arena 20000 -medir-fotogramas 1200
~~~

**Partida** admite entre una y cuatro cámaras. Elige una arena que permita cinco contra cinco, por ejemplo Cage o Icefield. Los diez combatientes usan la IA del juego. Los puestos locales reciben controles simulados y pasan por la misma cámara y el mismo movimiento que un jugador. Se dibujan el radar, los efectos y los indicadores de combate. Cada paso avanza 1/60 s aunque el dibujo tarde más o menos. La prueba descarta 30 cuadros de preparación y termina al completar la muestra o al acabar la ronda. No carga perfiles, consume objetos ni guarda recompensas.

**Carga de arena** mide población, animación y dibujo. El héroe se cuenta aparte. Las criaturas persiguen o atacan y los modelos de las clases mantienen sus animaciones de espera. Los 20.000 actores combinan mallas individuales, poses compartidas y siluetas animadas. En la vista a 26 m de la prueba al 100 %, la cámara abarcaba 8.008 actores al final. Se dibujaron 21 mallas individuales, 55 con pose compartida y 6.909 siluetas. Otros 1.023 quedaban tapados o fuera del recorte. Cada vista descarta sus primeros 20 cuadros.

## Leer las tablas

Se usó Linux con Gamescope sin salida a un monitor, sincronización vertical desactivada y ventana de 1920 × 1080. Se activaron luz moderna, filtro trilineal, sombras de 1024, materiales mejorados, relieve y FXAA. Todas las filas tienen 1.200 cuadros medidos. Las pruebas miden el cliente y la GPU. El monitor, un mando conectado y las demoras de una red externa quedan fuera de la medición.

- **Escala** es el porcentaje medio de ancho y alto usado para el 3D. El texto y el radar conservan la resolución de la ventana.
- **FPS** es la media, incluido el tiempo de terminar el trabajo pendiente de la GPU. El juego interactivo mantiene su propio límite.
- **P95** indica cuánto tardó como máximo el 95 % de los cuadros. **Peor** es el cuadro más lento. Ambos tiempos están en milisegundos.
- Las dos últimas columnas cuentan los cuadros que duraron como máximo 1/60 y 1/100 de segundo. Una media superior al objetivo puede coincidir con caídas puntuales.

## Icefield con una cámara

En el combate de cinco contra cinco del 29 de diciembre de 2026, la integrada en **Auto 60** completó 2.371 de 2.400 cuadros en 16,67 ms o menos (98,8 %). La RX 9060 XT en **Alta** completó los 2.400 dentro de ese tiempo. Las cifras se obtuvieron con la medición sin límite de FPS y una partida de calentamiento de 140 cuadros por tarjeta.

| GPU y calidad | Serie | Escala | FPS | P95 | Peor | ≤ 16,67 ms | ≤ 10 ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Integrada · Auto 60 | 1 | 75,7 % | 80,3 | 15,29 | 19,41 | 1190 | 149 |
| Integrada · Auto 60 | 2 | 75,9 % | 79,9 | 15,31 | 19,30 | 1181 | 150 |
| RX 9060 XT · Alta | 1 | 100,0 % | 307,9 | 5,52 | 10,08 | 1200 | 1199 |
| RX 9060 XT · Alta | 2 | 100,0 % | 310,0 | 5,52 | 10,40 | 1200 | 1199 |

## Icefield con cuatro cámaras

El 29 de diciembre de 2026 se repitió el combate de cinco contra cinco con el [ejecutable de Linux](verificacion-cliente.md#identificar-los-ejecutables). Antes de medir cada tarjeta se ejecutó una partida corta de 140 cuadros para preparar la caché.

| GPU y calidad | Serie | Escala | FPS | P95 | Peor | ≤ 16,67 ms | ≤ 10 ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Integrada · Auto 60 | 1 | 59,9 % | 81,3 | 15,32 | 31,46 | 1178 | 120 |
| Integrada · Auto 60 | 2 | 54,3 % | 66,2 | 34,66 | 66,58 | 964 | 99 |
| Integrada · Auto 60 | 3 | 59,9 % | 81,6 | 15,23 | 21,31 | 1183 | 26 |
| Integrada · Auto 60 | 4 | 53,8 % | 78,6 | 18,70 | 40,27 | 1101 | 76 |
| RX 9060 XT · Alta | 1 | 100,0 % | 126,3 | 13,58 | 20,58 | 1191 | 991 |
| RX 9060 XT · Alta | 2 | 100,0 % | 132,2 | 13,48 | 21,16 | 1193 | 1006 |

Con cuatro jugadores, la **RX 9060 XT en Alta** mantuvo la escala completa y completó 2.384 de 2.400 cuadros en 16,67 ms o menos (99,3 %). La integrada en **Auto 60** ajustó la escala entre el 50 % y el 75 % y cumplió ese tiempo en 4.426 de 4.800 cuadros (92,2 %). En la segunda serie hubo tirones de hasta 66,58 ms.

Para contrastar esa variación, se repitió la prueba de la integrada entre las series 3 y 4 con dos versiones previas. La compilación anterior al ajuste del duelo alcanzó 80,7 FPS y 1.167 cuadros dentro del objetivo. El ejecutable previo a la revisión alcanzó 77,7 FPS y 1.137 cuadros dentro del objetivo. Las dos primeras muestras de la compilación anterior al ajuste del duelo habían dado 80,5 y 78,5 FPS. Estas mediciones muestran variación entre partidas y no permiten identificar la causa de la caída puntual.

## Combate de cinco contra cinco

Las siguientes tablas de combate y carga de arena corresponden a las mediciones del 27 de diciembre de 2026.

### Radeon integrada

Se repitió Auto 60 en otra sesión con el ejecutable instalado. Con cuatro cámaras se midieron 77,8 y 78,0 FPS en Cage, y 78,1 y 79,5 FPS en Icefield. En esas cuatro muestras, 4.790 de 4.800 cuadros cumplieron el tiempo de 60 FPS. El modo automático redujo el tamaño del escenario al 62,8–76,3 % de media, según la muestra.

| Calidad | Vista | Escala | FPS | P95 | Peor | ≤ 16,67 ms | ≤ 10 ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Alta | Cage · 1P | 100,0 % | 54,3 | 20,43 | 22,66 | 161 | 1 |
| Alta | Cage · 4P | 100,0 % | 50,8 | 21,96 | 24,42 | 22 | 1 |
| Alta | Icefield · 1P | 100,0 % | 47,2 | 27,18 | 32,09 | 132 | 1 |
| Alta | Icefield · 4P | 100,0 % | 42,6 | 25,98 | 27,22 | 1 | 1 |
| Auto 60 · 1 | Cage · 1P | 83,3 % | 76,0 | 14,91 | 17,46 | 1199 | 1 |
| Auto 60 · 1 | Cage · 4P | 76,3 % | 77,8 | 15,03 | 17,35 | 1198 | 1 |
| Auto 60 · 1 | Icefield · 1P | 75,1 % | 80,2 | 15,29 | 19,37 | 1194 | 159 |
| Auto 60 · 1 | Icefield · 4P | 64,3 % | 78,1 | 14,90 | 17,00 | 1197 | 43 |
| Auto 60 · 2 | Cage · 1P | 83,3 % | 76,1 | 14,77 | 17,44 | 1199 | 1 |
| Auto 60 · 2 | Cage · 4P | 76,3 % | 78,0 | 14,98 | 17,49 | 1198 | 1 |
| Auto 60 · 2 | Icefield · 1P | 75,2 % | 80,7 | 15,32 | 21,28 | 1195 | 167 |
| Auto 60 · 2 | Icefield · 4P | 62,8 % | 79,5 | 14,77 | 17,54 | 1197 | 2 |
| Auto 100 | Cage · 1P | 60,9 % | 129,4 | 8,69 | 10,69 | 1200 | 1193 |
| Auto 100 | Cage · 4P | 51,6 % | 123,9 | 11,35 | 14,79 | 1200 | 1051 |
| Auto 100 | Icefield · 1P | 52,6 % | 132,9 | 9,35 | 10,57 | 1200 | 1183 |
| Auto 100 | Icefield · 4P | 50,1 % | 99,6 | 11,60 | 19,40 | 1198 | 737 |

### Radeon RX 9060 XT

Las filas **Alta · 1** y **Alta · 2** corresponden a dos mediciones separadas con la misma calidad. La segunda se hizo con el ejecutable instalado al terminar las pruebas intensivas de CPU. En Icefield con cuatro cámaras, el peor cuadro bajó de 56,47 a 18,45 ms entre sesiones. Las dos corridas muestran cuánto varió la fluidez con los mismos ajustes.

| Calidad | Vista | Escala | FPS | P95 | Peor | ≤ 16,67 ms | ≤ 10 ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Alta · 1 | Cage · 1P | 100,0 % | 201,0 | 7,62 | 11,94 | 1200 | 1199 |
| Alta · 1 | Cage · 4P | 100,0 % | 97,7 | 19,83 | 27,74 | 1075 | 818 |
| Alta · 1 | Icefield · 1P | 100,0 % | 218,0 | 8,46 | 19,00 | 1198 | 1184 |
| Alta · 1 | Icefield · 4P | 100,0 % | 90,9 | 21,36 | 56,47 | 1050 | 782 |
| Alta · 2 | Cage · 1P | 100,0 % | 287,2 | 4,89 | 5,81 | 1200 | 1200 |
| Alta · 2 | Cage · 4P | 100,0 % | 145,2 | 11,79 | 15,18 | 1200 | 1047 |
| Alta · 2 | Icefield · 1P | 100,0 % | 316,8 | 5,43 | 10,16 | 1200 | 1199 |
| Alta · 2 | Icefield · 4P | 100,0 % | 135,6 | 13,37 | 18,45 | 1194 | 1015 |

## Icefield con población mixta

### Radeon integrada

| Calidad | Vista | Escala | FPS | P95 | Peor | ≤ 16,67 ms | ≤ 10 ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Alta | 1 rival | 100 % | 69,8 | 14,42 | 15,40 | 1200 | 1 |
| Alta | 20.000 · panorámica | 100 % | 69,6 | 14,65 | 15,60 | 1200 | 1 |
| Alta | 20.000 · 26 m | 100 % | 64,1 | 17,41 | 18,39 | 783 | 1 |
| Alta | 20.000 · 3 m | 100 % | 108,2 | 14,13 | 22,44 | 1198 | 802 |
| Auto 60 | 1 rival | 100,0 % | 69,8 | 14,42 | 15,12 | 1200 | 1 |
| Auto 60 | 20.000 · panorámica | 100,0 % | 70,8 | 14,43 | 17,51 | 1199 | 1 |
| Auto 60 | 20.000 · 26 m | 96,8 % | 69,3 | 15,26 | 16,20 | 1200 | 1 |
| Auto 60 | 20.000 · 3 m | 95,0 % | 119,6 | 12,43 | 16,27 | 1200 | 920 |
| Auto 100 | 1 rival | 70,0 % | 116,0 | 8,68 | 10,58 | 1200 | 1196 |
| Auto 100 | 20.000 · panorámica | 65,4 % | 114,7 | 9,11 | 11,48 | 1200 | 1192 |
| Auto 100 | 20.000 · 26 m | 69,8 % | 115,2 | 9,11 | 11,90 | 1200 | 1196 |
| Auto 100 | 20.000 · 3 m | 73,9 % | 149,8 | 8,55 | 14,35 | 1200 | 1196 |

Para comparar, en la primera medición de esta revisión, con la misma integrada y ajustes al 100 %, el cliente anterior daba 19,6 FPS con un rival. Con 20.000 actores daba 47,6 FPS en panorámica, 19,0 a 26 m y 95,3 a 3 m. En esta última vista el peor cuadro tardaba 151,33 ms.

### Radeon RX 9060 XT

| Calidad | Vista | Escala | FPS | P95 | Peor | ≤ 16,67 ms | ≤ 10 ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Alta · 1 | 1 rival | 100 % | 1050,1 | 1,55 | 6,09 | 1200 | 1200 |
| Alta · 1 | 20.000 · panorámica | 100 % | 186,0 | 7,44 | 13,16 | 1200 | 1197 |
| Alta · 1 | 20.000 · 26 m | 100 % | 117,6 | 11,42 | 15,10 | 1200 | 884 |
| Alta · 1 | 20.000 · 3 m | 100 % | 109,5 | 11,40 | 14,82 | 1200 | 792 |
| Alta · 2 | 1 rival | 100 % | 1290,6 | 0,98 | 2,02 | 1200 | 1200 |
| Alta · 2 | 20.000 · panorámica | 100 % | 303,1 | 3,86 | 6,09 | 1200 | 1200 |
| Alta · 2 | 20.000 · 26 m | 100 % | 177,3 | 6,60 | 8,76 | 1200 | 1200 |
| Alta · 2 | 20.000 · 3 m | 100 % | 157,7 | 6,84 | 8,89 | 1200 | 1200 |

## Qué cambió

El cliente prepara las mallas de ropa y armas en memoria y comparte los recursos de efectos entre personajes de la misma partida. Cada combatiente conserva su propia pose. Para la pantalla dividida comprueba qué entra en cada cámara, incluidas las armas guardadas, la flecha y las poses que alejan al personaje de su punto de apoyo.

Las superficies opacas usan una pasada específica. Cuando la cámara atraviesa a un combatiente, una primera pasada de profundidad reduce los cálculos que quedarían ocultos bajo su armadura. Si el controlador no admite esta ruta, queda disponible el dibujo normal. Las luces de ataques y las sombras de personajes se siguen calculando durante el combate.

En el duelo de dos ventanas se preparan las cinco clases y sus formas de Caos al entrar. En una prueba local con 100 ms de latencia simulada, los cambios de clase que antes detenían una ventana durante 125–192 ms quedaron dentro de una serie de 60 FPS medios y menos de 20 ms en el peor cuadro. Esa modalidad limita cada ventana a 60 FPS.
