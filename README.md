<p align="center">
  <a href="docs/brand/README.md"><img src="docs/brand/rkrecomp.png" alt="RKRecomp" width="545"></a>
</p>

<p align="center">
  <strong>Cliente local para Rakion Internacional v292</strong><br>
  Campaña, práctica y arenas para hasta cuatro jugadores locales o diez bots.
</p>

<p align="center">
  <a href="https://github.com/JorgeEdQuispe/rkrecomp/releases/latest"><strong>Descargar</strong></a> ·
  <a href="docs/guia-cliente-local.md">Guía de juego</a> ·
  <a href="docs/campana-cinco-clases-v292.mp4">Campaña</a> ·
  <a href="docs/cpu-v292.mp4">5 vs 5 en Cage</a> ·
  <a href="#compilar">Compilar</a>
</p>

<p align="center">
  <a href="docs/sala-de-heroes.jpg"><img width="49%" src="docs/sala-de-heroes.jpg" alt="El mago en la sala de héroes"></a>
  <a href="docs/selector-de-modos.jpg"><img width="49%" src="docs/selector-de-modos.jpg" alt="Selección de campaña, arena, duelo y práctica"></a>
</p>

## Primeros pasos

Necesitas **Linux o Windows x64**, una GPU compatible con **OpenGL 3.3** y tu propia instalación de **Rakion Internacional v292** de enero de 2008. Los paquetes originales del juego se leen desde tu equipo.

| Sistema | RKRecomp v1.0.0 | Cómo iniciar |
| --- | --- | --- |
| Windows x64 | [Descargar ZIP](https://github.com/JorgeEdQuispe/rkrecomp/releases/download/v1.0.0/RKRecomp-Windows-x64-v1.0.0.zip) | Extrae el ZIP y abre `rakion.exe`. |
| Linux x64 | [Descargar tar.gz](https://github.com/JorgeEdQuispe/rkrecomp/releases/download/v1.0.0/RKRecomp-Linux-x64-v1.0.0.tar.gz) | Extrae el archivo y ejecuta `./rakion` desde la carpeta extraída. |

Para probar los **combates de CPU de `main`**, descarga el ejecutable actualizado de [Windows](bin/rakion.exe?raw=1) o [Linux](bin/rakion?raw=1). En Linux, usa `chmod +x rakion` si faltan permisos de ejecución.

1. Al abrir el cliente, elige la **carpeta** que contiene `ModelsSV.xfs`, `LevelsSV.xfs` y `TexturesSV.xfs`. Pulsa **Usar esta carpeta y jugar**.
2. Elige un héroe y entra en **Jugar → Práctica → Tutorial de clase**. Pulsa **Intro** para jugar o **G** para ver la demostración.

Para la campaña y el equipo necesitas también `DataSetup.xfs`. El sonido se lee de `SoundsSV.xfs`. Si cambias de carpeta, puedes [volver a elegir la instalación](docs/guia-cliente-local.md).

## Elige cómo jugar

| Modo | Qué puedes hacer |
| --- | --- |
| [Campaña](docs/campana-v292.md) | Recorrer 48 etapas con cinco clases. En 33 etapas puedes invitar a otros jugadores locales. |
| [Arena libre](docs/guia-cliente-local.md#arena-libre) | Elegir entre 15 arenas, repartir los equipos y jugar en pantalla dividida. |
| [CPU vs CPU](docs/guia-cliente-local.md#ver-pelear-a-la-cpu) | Preparar equipos de hasta cinco bots por lado, seguir a un personaje y revisar la pelea. |
| [Duelo en PC](docs/guia-cliente-local.md#duelo-en-pc) | Abrir dos ventanas independientes en el mismo equipo con **F6** desde la portada. |
| [Práctica](docs/guia-cliente-local.md#revisar-tu-propia-jugada) | Aprender un ataque, probarlo contra varios rivales y revisar la jugada cuadro a cuadro. |

Para ver un **5 contra 5**, entra en **Jugar**, resalta **Arena libre** y pulsa **Ctrl + V** después de copiar `arena-1`. Pulsa **Intro** para empezar. También puedes pulsar **V** en Arena libre para elegir tu propia formación.

[Combates de ejemplo](docs/batallas-cpu-v292.md) · [Órdenes de equipo](docs/guia-cliente-local.md#dar-órdenes-a-los-bots) · [Simular una formación](docs/batallas-cpu-v292.md#simular-tu-formación)

[Controles y mandos](docs/guia-cliente-local.md#movimiento-y-combate) · [Juego en pantalla dividida](docs/guia-cliente-local.md#jugar-en-pantalla-dividida) · [Manual completo](docs/manual.md)

## Compilar

El cliente está escrito en **Go** y usa **raylib**. Para generar ambos ejecutables desde Linux necesitas Go 1.23 o posterior. Ejecuta los comandos en la raíz del repositorio.

```sh
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o bin/rakion ./cmd/rakion
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o bin/rakion.exe ./cmd/rakion
```

En Linux inicia el cliente con `./bin/rakion`. En Windows abre `bin\rakion.exe`. Para verificar los ejecutables incluidos, consulta las [huellas SHA-256](SHA256SUMS).

### Pruebas

Para comprobar el código sin cargar la instalación v292, ejecuta lo siguiente en Linux con Xvfb.

```sh
xvfb-run -a env -u WAYLAND_DISPLAY -u RAKION_TEST_V292 XDG_SESSION_TYPE=x11 RAYLIB_PLATFORM=x11 CGO_ENABLED=0 go test -count=1 ./...
```

Las [pruebas con recursos locales](docs/verificacion-cliente.md#cómo-repetir-las-pruebas) cubren las rutas de campaña, las animaciones y el combate. También puedes consultar las [mediciones de rendimiento](docs/rendimiento-cliente.md).

## Sobre el proyecto

RKRecomp es un proyecto independiente de uso personal y educativo. Requiere una copia legítima de Rakion. No redistribuyas los paquetes originales ni uses el proyecto para montar servidores públicos.

Los [iconos de controles de Kenney](cmd/rakion/input_art/License.txt) se distribuyen bajo CC0. La [licencia de DejaVu Sans](cmd/rakion/fonts/LICENSE) acompaña a la fuente.
