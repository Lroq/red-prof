package humain

import (
	"fmt"
)

type Marchand struct {
	Stock map[string]int // nom de l'objet -> quantité
	Prix  map[string]int // nom de l'objet -> prix en or
}

// Crée un marchand avec tout le matériel disponible
func NewMarchand() Marchand {
	return Marchand{
		Stock: map[string]int{
			"épée":     10,
			"bouclier": 10,
			"potion":   20,
			"arc":      5,
			"flèche":   50,
		},
		Prix: map[string]int{
			"épée":     30,
			"bouclier": 25,
			"potion":   10,
			"arc":      40,
			"flèche":   2,
		},
	}
}

// Affiche le stock du marchand
func (m Marchand) ShowStock() {
	fmt.Println("\n===== STOCK DU MARCHAND =====")
	for item, qty := range m.Stock {
		fmt.Printf("%d %s(prix : %d or)\n", qty, item, m.Prix[item])
	}
	fmt.Println("=============================")
}

// Permet au joueur d'acheter un objet au marchand
func (m *Marchand) Vendre(p *Person, item string, quantite int) {
	prixTotal := m.Prix[item] * quantite
	if m.Stock[item] < quantite {
		fmt.Println("Le marchand n'a pas assez de", item)
		return
	}
	if p.Inventory["or"] < prixTotal {
		fmt.Println("Tu n'as pas assez d'or !")
		return
	}
	m.Stock[item] -= quantite
	p.Inventory["or"] -= prixTotal
	p.Inventory[item] += quantite
	fmt.Printf("Tu as acheté %d %s pour %d or !\n", quantite, item, prixTotal)
}
