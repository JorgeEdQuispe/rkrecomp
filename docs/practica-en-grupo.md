# Práctica: un rival frente a seis

Para saber **cuándo cae cada puesto**, consulta el [registro de efectos por víctima](efectos-por-victima.csv). Las tablas de esta página describen qué puestos alcanzó cada trayectoria. El bono de Destrucción de Cell se calcula por víctima: un maniquí de personaje, normal o Caos, no recibe el extra de una criatura.

[Capturas en la sala: estelas de espada, katana y puñal, y onda del martillo](estelas-y-onda-v292.jpg). Usa `/hitbox off` para ver los efectos sin las cajas de depuración. El arco sigue el arma incluso al fallar; el destello de impacto se dibuja sobre el blanco alcanzado. El martillo toma el centro de la onda, el sonido y la zona de daño de la cabeza del arma proyectada al piso durante el golpe.

En la fila inferior se ve el mismo R2 del herrero antes del contacto, al tocar el suelo y al expandirse la onda. Con el martillo estándar, el centro medido en esta postura está a 1,50 m de los pies. La prueba compara ese centro con los vértices del arma en la pose que se dibuja a 30 y 120 Hz.

`TestV292ChargeAfterBasic` prueba mantener R2 desde la recuperación del primer R1, una liberación por carga a 30 y 120 Hz y el tercer corte contra el Nak en animación de levante. En esta secuencia el tiempo de carga empieza al quedar libre el arma. El básico de espada hace 36; el tercer corte cargado hace 28 y vuelve a iniciar la caída si alcanza al rival levantándose.

`TestV292PracticeFormation` repite el combo R1 completo y el cargado de R2 con cada clase contra cada uno de los 29 rivales. En cada ensayo se empieza mirando al centro, sin caminar ni girar durante el ataque. El segundo montaje usa seis copias del mismo rival **simultáneamente**, con el mismo hueco de 3 cm frente al central. Cada uno tiene su propia pose, reacción y contador. Son 580 ensayos con modelos v292, a 60 Hz.

```text
1    2    3     fila delantera
4   héroe  5    costados
     6          detrás
```

**Blanco único.** Cada golpe R1 de cada clase conectó contra los 29. En los cargados de espada, katana y puñal, cada uno de los 29 blancos frontales recibió los tres cortes en orden y entró en derribo solo en el tercero (87 ensayos). También se verificó el blanco central con los otros cinco presentes. El cargado del mago no alcanzó a ninguno de frente; el martillo alcanzó a los 29 con una onda.

**Seis blancos, cargados de tres cortes actuales.** Cada celda muestra los puestos que recibieron el primer / segundo / tercer impacto. Solo los puestos del tercer tramo entraron en derribo. Un rival fuera de la trayectoria de un corte no recibe su parte del daño.

| Rivales | Espada | Katana | Puñal |
|---|---|---|---|
| Nak, BloodNak | 12345/12345/12345 | 123456/123456/123456 | 12345/123456/12345 |
| Panzer, AssultPanzer, BlackPanzer | 12345/12346/12345 | 123456/12345/12346 | 12345/12345/12345 |
| Blazer, SkyBlazer, BlackBlazer | 1235/12345/12345 | 26/1245/12456 | 235/23/25 |
| Golem, IronGolem | 2456/2456/23456 | 256/2456/256 | 2456/256/25 |
| Dragon | 123456/123456/12345 | 123456/2345/12456 | 123456/245/123456 |
| Taurus, BlackTaurus | 123456/123456/123456 | 123456/12456/123456 | 12456/2456/123456 |
| Crossbow, BlackCrossbow | 12345/12345/12345 | 12345/12345/123456 | 12345/12345/12345 |
| Longbow | 12345/12345/12345 | 123456/123456/123456 | 12345/12345/12345 |
| SoulCannon | 123456/123456/123456 | 12456/123456/123456 | 123456/123456/12456 |
| Golem de evento | 2456/23456/123456 | 2456/2456/2456 | 2456/2456/245 |
| IceWind | 123456/12345/123456 | 123456/1235/123456 | 123456/12/123456 |
| Mago | 12345/1234/12345 | 12345/1234/123456 | 12345/12345/12345 |
| Mago Caos | 123456/123456/123456 | 123456/123456/12345 | 123456/12345/12345 |
| Espadachín, arquera Caos | 12345/12345/12345 | 123456/12345/123456 | 12345/12345/12345 |
| Espadachín Caos | 123456/12345/12345 | 12456/123456/123456 | 12345/12345/12345 |
| Ninja | 12345/123456/12345 | 12345/12345/123456 | 12345/12345/12345 |
| Ninja Caos | 123456/123456/123456 | 123456/123456/123456 | 123456/123456/123456 |
| Arquera | 12345/12345/12345 | 12456/12345/123456 | 12345/1245/12345 |
| Herrero, herrero Caos | 123456/123456/123456 | 123456/123456/123456 | 123456/123456/123456 |

**Referencia anterior para comparar R1 y R2.** Los R1 y el martillo mantienen estos resultados. El bastón ahora coloca Bendición y no daña a ningún rival. El R2 de cada arma de hoja en esta tabla corresponde a la implementación anterior que solo evaluaba el primer corte. `/` separa los R1 y `·` introduce el cargado. Los dígitos indican **qué rivales perdieron vida**; `-` significa ninguno.

| Rivales | Mago | Espadachín | Ninja | Arquera | Herrero |
|---|---|---|---|---|---|
| Nak, BloodNak | 123456/123456 · 4 | 12345/123456/123456 · 5 | 12345/123456/123456/12345 · 2356 | 12345/12345 · 35 | 12345/12345 · 123456 |
| Panzer, AssultPanzer, BlackPanzer | 123456/123456 · 4 | 12345/12345/12345 · 12345 | 12345/123456/123456/12345 · 256 | 12345/1234 · 1235 | 12345/12345 · 123456 |
| Blazer, SkyBlazer, BlackBlazer | 24/2 · 4 | 12345/12345/12345 · 1235 | 235/246/25/246 · 26 | 245/1245 · 235 | 12345/12345 · 123456 |
| Golem, IronGolem | 245/25 · - | 2456/245/2456 · 2456 | 245/2456/245/2456 · 6 | 2456/256 · 256 | 123456/123456 · 123456 |
| Dragon | 123456/12456 · 4 | 123456/12456/123456 · 123456 | 123456/2456/123456/123456 · 123456 | 123456/245 · 123456 | 123456/123456 · 123456 |
| Taurus, BlackTaurus | 123456/12456 · 6 | 123456/12456/123456 · 123456 | 123456/12456/123456/12456 · 2456 | 123456/2456 · 2456 | 123456/123456 · 123456 |
| Crossbow, BlackCrossbow | 123456/123456 · 4 | 12345/123456/123 · 35 | 12345/123456/12356/12345 · 235 | 12345/12345 · 235 | 12345/12345 · 123456 |
| Longbow | 123456/12345 · 4 | 12345/12345/12345 · 12345 | 12345/123456/12345/123456 · 1256 | 12345/12345 · 12345 | 123456/123456 · 123456 |
| SoulCannon | 12456/12456 · 46 | 123456/123456/123456 · 123456 | 123456/123456/123456/1246 · 12456 | 123456/123456 · 123456 | 123456/123456 · 123456 |
| Golem de evento | 2456/2456 · 6 | 23456/2345/23456 · 2456 | 2456/2456/245/2456 · 256 | 2456/2456 · 256 | 123456/123456 · 123456 |
| IceWind | 123456/12 · 4 | 123456/12345/123456 · 12345 | 123456/1234/12356/123456 · 12456 | 123456/12 · 123456 | 123456/12345 · 123456 |
| Mago | 123456/123456 · 4 | 12345/12345/12345 · - | 12345/123456/12345/12345 · 25 | 12345/1234 · 35 | 12345/12345 · 123456 |
| Mago Caos | 12345/12345 · 14 | 12345/12345/123456 · 123456 | 12345/123456/12345/123456 · 1256 | 123456/12345 · 2356 | 123456/123456 · 123456 |
| Espadachín | 123456/123456 · 4 | 12345/123456/12345 · 12345 | 12345/123456/123456/12345 · 256 | 12345/12345 · 1235 | 12345/12345 · 123456 |
| Espadachín Caos | 123456/123456 · 46 | 12345/12345/123456 · 123456 | 12345/12456/12345/1246 · 12456 | 12345/12345 · 12345 | 123456/12345 · 123456 |
| Ninja | 12345/123456 · 4 | 12345/12345/12345 · 2345 | 12345/123456/12345/12345 · 25 | 12345/12345 · 1235 | 12345/12345 · 123456 |
| Ninja Caos | 123456/123456 · 4 | 123456/123456/123456 · 12345 | 123456/123456/123456/123456 · 12356 | 123456/123456 · 12345 | 123456/123456 · 123456 |
| Arquera | 12345/12345 · 4 | 12345/12345/12345 · 1235 | 12345/12346/12345/1234 · 256 | 12345/1245 · 235 | 12345/12345 · 123456 |
| Arquera Caos | 12345/12345 · 4 | 12345/12345/12345 · 12345 | 12345/123456/12345/123456 · 1256 | 12345/12345 · 2345 | 123456/12345 · 123456 |
| Herrero | 123456/123456 · 14 | 12345/123456/123456 · 123456 | 12345/123456/123456/12345 · 12356 | 123456/12345 · 123456 | 123456/123456 · 123456 |
| Herrero Caos | 123456/123456 · 146 | 123456/123456/123456 · 123456 | 123456/123456/123456/123456 · 123456 | 123456/123456 · 123456 | 123456/123456 · 123456 |

**Separación física.** Se revisaron los 29 modelos en reposo, tomando el tronco como referencia, no la envergadura de alas, patas o armas. El cuerpo central del Nak tiene semiextensiones de 0,16 × 0,34 m: su radio local baja de 1 a **0,35 m**, también para BloodNak. Panzer queda en 0,28 m, Blazer en 0,40 m, gólem en 1,10 m (evento: 0,95), dragón en 0,60 m, Crossbow en 0,30 m, Longbow en 0,27 m e IceWind en 0,22 m. Taurus conserva 0,90 m, SoulCannon 0,50 m y los héroes 0,32 m. El círculo señala hasta dónde se puede caminar: las cajas azules articuladas siguen determinando qué partes reciben daño.
