package main

import (
	"fmt"
	"log"
	"path/filepath"

	"rakion/internal/rkassets"
)

// Keep only the pieces the player needs before entering. The mission itself
// is loaded with the current team and opens all its assets on confirmation.
type stageBrief struct {
	mode             string
	players          int
	limit, protected int
	ranks            []rkassets.StageRank
}

func (b *campaignBook) loadBriefs(levelPack string) {
	f, pack, err := openPack(filepath.Join(filepath.Dir(levelPack), "DataSetup.xfs"))
	if err != nil {
		log.Print(err)
		return
	}
	defer f.Close()
	for i := range b.briefs {
		id := i + 1
		if id == 4 {
			stage, err := pack.ReadCozyTower()
			if err != nil {
				log.Printf("Etapa %02d: %v", id, err)
				continue
			}
			b.briefs[i] = stageBrief{mode: "timeattack", players: 1, limit: stage.Limit, ranks: stage.Ranks}
			continue
		}
		stage, err := pack.ReadWaveStage(id)
		if err != nil {
			log.Printf("Etapa %02d: %v", id, err)
			continue
		}
		b.briefs[i] = stageBrief{mode: stage.Mode, players: len(stage.Starts), limit: stage.Limit, protected: len(stage.Protected), ranks: stage.Ranks}
	}
}

func stageClock(seconds int) string {
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

func (m stageBrief) mission(id int) (mode, instruction string) {
	switch m.mode {
	case "timeattack":
		instruction = "Completa el recorrido antes de que acabe el tiempo."
		switch id {
		case 2, 6, 10, 28, 30, 34:
			instruction = "Despeja las salas del templo y busca la salida."
		case 3, 7, 13, 27:
			instruction = "Sigue las marcas y los portales del laberinto."
		case 4:
			instruction = "Sube por la torre y derrota a los cuatro Blazers."
		case 5:
			instruction = "Vence a los Gólems que custodian las tres zonas."
		case 8, 17, 20, 36, 41:
			instruction = "Abre el camino a la fuente y elimina a los enemigos."
		case 9:
			instruction = "Ayuda a tus aliados a despejar el campo de batalla."
		case 11:
			instruction = "Vence al mago del último piso y vuelve al inicio."
		case 12:
			instruction = "Despeja la zona de las criaturas de Alcon."
		case 14, 16:
			instruction = "Despeja las zonas y cruza los puentes móviles."
		case 15:
			instruction = "Busca la caja de criaturas sellada en el templo."
		case 18:
			instruction = "Vence a los ocho magos y sube al último piso."
		case 21, 25:
			instruction = "Vence a los guardianes para activar los elevadores."
		case 26:
			instruction = "Protege al Gólem y despeja la fuente."
		case 32:
			instruction = "Sube y vence a los tres Longbow de la cima."
		case 35, 40:
			instruction = "Acaba con los magos que invocan criaturas en la mina."
		case 37:
			instruction = "Protege al Gólem mientras despejas el templo."
		case 38:
			instruction = "Busca al Blazer de Cane en el templo y derrótalo."
		case 43:
			instruction = "Vence a los cuatro dragones marcados."
		case 44:
			instruction = "Entra en la sala central y derrota al dragón."
		case 45:
			instruction = "Interrumpe el ritual de los magos del templo."
		case 46:
			instruction = "Vence al jefe para detener los refuerzos enemigos."
		case 47:
			instruction = "Vence al dragón oculto en el laberinto."
		}
		return "Contrarreloj", instruction
	case "guard":
		if m.protected == 1 {
			return "Defensa", "Mantén con vida al aliado marcado hasta el final."
		}
		return "Defensa", fmt.Sprintf("Protege a los %d aliados marcados hasta el final.", m.protected)
	case "survival":
		return "Supervivencia", "Sobrevive con la mayor cantidad de vida posible."
	case "butchery":
		if len(m.ranks) > 0 {
			return "Eliminación", fmt.Sprintf("Consigue al menos %d bajas antes del límite.", m.ranks[len(m.ranks)-1].Value)
		}
	}
	return "Misión", "Consulta el objetivo al entrar en la etapa."
}

func (m stageBrief) criterion() string {
	switch m.mode {
	case "timeattack":
		return "Tiempo máximo"
	case "survival":
		return "Vida mínima"
	case "guard":
		return "Vida aliada mínima"
	default:
		return "Bajas mínimas"
	}
}

func (m stageBrief) threshold(n int) string {
	if n == 0 && m.mode == "guard" {
		if m.protected == 1 {
			return "Aliado vivo"
		}
		return "Todos vivos"
	}
	if n == 0 && m.mode == "survival" {
		return "Sobrevivir"
	}
	switch m.mode {
	case "timeattack":
		return stageClock(n)
	case "guard", "survival":
		return fmt.Sprintf("%d %%", n)
	default:
		return fmt.Sprint(n)
	}
}
