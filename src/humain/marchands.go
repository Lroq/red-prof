package humain

import (
	"errors"
	"fmt"
	"red/src/item"
)

type Marchand struct {
	Items []item.Item
}

func NewMarchand() Marchand {
	return Marchand{
		Items: []item.Item{
			{
				Name:        "Épée",
				Description: "Une épée tranchante pour combattre vos ennemis",
				Price:       30,
				Quantity:    10,
				UseEffects:  func(hero any) { fmt.Println("Tu brandis ton épée avec bravoure !") },
			},
			{
				Name:        "Potion de vie",
				Description: "Une potion qui restaure 50 points de vie",
				Price:       15,
				Quantity:    5,
				UseEffects: func(hero any) {
					h := hero.(*Person)
					fmt.Println("Tu bois la potion et récupères 50 points de vie !")
					HealHp(h, 50)
				},
			},
			{
				Name:        "Bouclier",
				Description: "Un bouclier robuste pour vous protéger",
				Price:       25,
				Quantity:    10,
			},
			{
				Name:        "Potion",
				Description: "Potion de soin pour récupérer des points de vie",
				Price:       10,
				Quantity:    20,
			},
			{
				Name:        "Arc",
				Description: "Un arc précis pour attaquer à distance",
				Price:       40,
				Quantity:    5,
			},
			{
				Name:        "Flèche",
				Description: "Flèches pour accompagner votre arc",
				Price:       2,
				Quantity:    50,
			},
		},
	}

}
func (m *Marchand) ShowStock() {
	fmt.Println("Stock du marchand :")
	for _, it := range m.Items {
		fmt.Printf("- %s : %s | Prix : %d | Quantité : %d\n", it.Name, it.Description, it.Price, it.Quantity)
	}
}

func (m *Marchand) Vendre(h *Person, itemName string, quantite int) error {
	for i, it := range m.Items {
		if it.Name == itemName {
			if it.Quantity < quantite {
				return errors.New("quantité insuffisante en stock")
			}

			total := it.Price * quantite
			if h.Gold < total {
				return errors.New("vous n'avez pas assez d'or")
			}

			h.Gold -= total

			m.Items[i].Quantity -= quantite

			found := false
			for j, inv := range h.Inventory {
				if inv.Name == itemName {
					h.Inventory[j].Quantity += quantite
					found = true
					break
				}
			}

			if !found {
				h.Inventory = append(h.Inventory, item.Item{
					Name:        it.Name,
					Description: it.Description,
					Price:       it.Price,
					Quantity:    quantite,
					UseEffects:  it.UseEffects,
				})
			}

			fmt.Printf("%s a acheté %d x %s pour %d pièces d'or.\n", h.Name, quantite, itemName, total)
			return nil
		}
	}
	return errors.New("item introuvable")
}

func (m *Marchand) AccessShopMenu(p *Person) {
	for {
		fmt.Println("\n\033[1;33m")
		fmt.Println("  __  __                 _                 _     _           _ ")
		fmt.Println(" | |  | |               | |               | |   | |         | |")
		fmt.Println(" | |  | | ___  _ __ __| |   __ _ _ __   __| | ___  _ __ ___| |")
		fmt.Println(" | |  | |/ _ \\| '__/ _` |  / _` | '_ \\ / _` |/ _ \\| '__/ _ \\")
		fmt.Println(" | |__| | (_) | | | (_| | | (_| | | | | (_| | (_) | | |  __/")
		fmt.Println("  \\____/ \\___/|_|  \\__,_|  \\__,_|_| |_|\\__,_|\\___/|_|  \\___|")
		fmt.Println("\033[0m")
		if len(m.Items) == 0 {
			fmt.Println("Le marchand n'a plus de stock.")
			return
		}

		for i, it := range m.Items {
			fmt.Printf("%d. %s : %s | Prix : %d | Quantité : %d\n", i+1, it.Name, it.Description, it.Price, it.Quantity)
		}
		fmt.Println("0. Quitter le marchand")
		fmt.Print("Choisis un article par numéro : ")

		var choix int
		_, err := fmt.Scan(&choix)
		if err != nil {
			fmt.Println("Entrée invalide.")
			continue
		}

		switch choix {
		case 0:
			fmt.Println("Tu quittes le marchand.")
			return
		default:
			if choix < 1 || choix > len(m.Items) {
				fmt.Println("Numéro invalide.")
				continue
			}

			// Objet sélectionné
			item := m.Items[choix-1]

			fmt.Printf("Combien de %s veux-tu acheter ? : ", item.Name)
			var quantite int
			_, err := fmt.Scan(&quantite)
			if err != nil || quantite <= 0 {
				fmt.Println("Quantité invalide.")
				continue
			}

			m.Vendre(p, item.Name, quantite)
		}
	}
}
