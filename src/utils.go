package humain

import (
	"fmt"
)

func Test() {
	var choice int
	hero := NewHero("John Doe")

	for {
		fmt.Println("=== HÉROS DU VILLAGE ===")
		fmt.Println("1. Explorer 🌲")
		fmt.Println("2. Travailler 🔨")
		fmt.Println("3. Se reposer 💤")
		fmt.Println("4. Voir la fiche du héros 📜")
		fmt.Println("5. Quitter ❌")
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
			fmt.Println("👋 Merci d'avoir joué !")
			return
		default:
			fmt.Println("❌ Choix invalide, réessaie !")
		}
	}
}
