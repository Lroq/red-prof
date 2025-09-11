package humain

import (
	"fmt"
)

func InitGames() {
	var choice int
	fmt.Println("=== Création de ton personnage ===")
	hero := CreateCustomHero()

	marchand := NewMarchand()
	for {
		RaceRandomAction(&hero)

		fmt.Println("=== HÉROS DU VILLAGE ===")
		fmt.Println("1. Explorer 🌲")
		fmt.Println("2. Travailler 🔨")
		fmt.Println("3. Se reposer 💤")
		fmt.Println("4. Voir la fiche du héros 📜")
		fmt.Println("5. Aller voir le marchand 🛒")
		fmt.Println("6. Quitter ❌")
		fmt.Print("Choisis une action : ")

		fmt.Scan(&choice)

		switch choice {
		case 1:
			Explore(&hero)
		case 2:
			Work(&hero)
		case 3:
			Rest(&hero)
		case 4:
			hero.ShowInfo()
		case 5:
			// Interaction avec le marchand
			marchand.ShowStock()
			var item string
			var quantite int
			fmt.Print("Que veux-tu acheter ? (nom exact, ou 'rien' pour quitter) : ")
			fmt.Scan(&item)
			if item == "rien" {
				break
			}
			fmt.Print("Combien en veux-tu ? : ")
			fmt.Scan(&quantite)
			marchand.Vendre(&hero, item, quantite)
		case 6:
			fmt.Println("👋 Merci d'avoir joué !")
			return
		default:
			fmt.Println("❌ Choix invalide, réessaie !")
		}
	}
}
