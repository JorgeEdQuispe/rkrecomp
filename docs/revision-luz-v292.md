# Luz del cielo por zonas · v292

En la sala inferior de **Gravity** el suelo está a −32 m. Por encima hay varias plantas,
pero el conducto central de 4 × 4 m deja ver el cielo. Con la cámara fija, la piedra
bajo el hueco recibe luz fría incluso cuando el sol no está alineado con el pozo.
La luz naranja cercana al personaje viene de su bastón. El pilar de la derecha
queda casi igual de día y de noche.

[Comparación de Gravity: antes y después, al mediodía y a medianoche](gravity-luz-del-pozo.jpg).

## Dónde se comprobó

Se muestreó la geometría opaca de las 15 arenas y los nueve mundos que reutilizan
las etapas. Se distribuyeron puntos por suelos y pendientes, separando pisos
superpuestos, descartando los puntos sin 1,65 m de altura libre y midiendo a dos
alturas sobre cada superficie. Es un barrido geométrico: incluye plataformas y
azoteas y no presupone que el jugador pueda alcanzar todos los puntos.

La referencia de cada muestra es la fracción de 32 rayos hacia el cielo que no
encuentran un triángulo opaco, dando más peso al cielo alto. La tabla muestra el
**error medio absoluto** de la estimación de esa fracción, en puntos porcentuales.
No mide brillo de píxeles ni cuenta las luces de objetos. Se usaron los mismos
puntos y rayos antes y después. Las puertas móviles se prueban por separado.

| Mapa | Muestras | Antes | Ahora |
| --- | ---: | ---: | ---: |
| Cage | 3.762 | — | Luz propia de 8 rejillas |
| Icefield | 17.014 | 10,7 | 5,0 |
| Castle | 6.268 | 17,1 | 8,1 |
| Tomb | 16.202 | 14,6 | 5,3 |
| Draco | 13.032 | 18,2 | 6,5 |
| Snake | 4.946 | 7,0 | 3,7 |
| Altar | 6.706 | 8,5 | 4,1 |
| Covolt | 5.420 | 12,5 | 6,7 |
| Lava | 2.890 | 1,9 | 1,6 |
| Lava2 | 4.530 | 0,1 | 0,1 |
| Gravity | 3.666 | 15,2 | 7,8 |
| Mammoth | 5.652 | 4,4 | 1,8 |
| Underground | 3.658 | 3,1 | 2,7 |
| EightArenas | 3.000 | 8,0 | 4,4 |
| AnotherTomb | 3.380 | 7,6 | 4,0 |
| StageA | 86.332 | 16,3 | 9,5 |
| StageB | 36.764 | 14,2 | 5,4 |
| StageC | 822 | 15,4 | 9,5 |
| StageD | 6.080 | 6,5 | 4,3 |
| StageE | 10.076 | 14,1 | 7,5 |
| StageF | 10.752 | 12,2 | 6,5 |
| StageG | 14.250 | 13,5 | 6,8 |
| StageH | 23.670 | 15,4 | 7,9 |
| StageI | 10.802 | 11,8 | 6,4 |

En las 295.912 muestras que usan el cielo, el error medio pasó de 13,5 a 6,8
puntos. Los errores mayores de 25 puntos bajaron de 50.057 a 8.880. La estimación
sigue siendo aproximada, especialmente junto a bordes estrechos. Las capas
transparentes y las rejillas con recortes no se tratan como muros macizos.
