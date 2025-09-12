package utils

import (
	"fmt"
	"red/src/humain"
)

func InitGames() {
	var choice int
	fmt.Println("=== Création de ton personnage ===")
	hero := humain.CreateCustomHero()

	marchand := humain.NewMarchand()
	for {
		// humain.RaceRandomAction(&hero)

		fmt.Println("=== HÉROS DU VILLAGE ===")
		fmt.Println("1. Explorer 🌲")
		fmt.Println("2. Travailler 🔨")
		fmt.Println("3. Se reposer 💤")
		fmt.Println("4. Voir la fiche du héros 📜")
		fmt.Println("5. Aller voir le marchand 🛒")
		fmt.Println("6. Inventaire 🎒")
		fmt.Println("7. Quitter ❌")
		fmt.Print("Choisis une action : ")

		fmt.Scan(&choice)

		switch choice {
		case 1:
			humain.Explore(&hero)
		case 2:
			humain.Work(&hero)
		case 3:
			humain.Rest(&hero)
		case 4:
			hero.ShowInfo()
		case 5:
			marchand.AccessShopMenu(&hero)
		case 6:
			humain.AccessInventoryMenu(&hero)
		case 7:
			fmt.Println("👋 Merci d'avoir joué !")
			return
		default:
			fmt.Println("❌ Choix invalide, réessaie !")
		}
	}
}
