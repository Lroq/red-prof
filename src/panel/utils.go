package utils

import (
	"fmt"
	"red/save"
	"red/src/humain"
)

func InitGames() {
	var choice int
	var hero humain.Person

	fmt.Println("\033[1;33m=== Menu Principal ===\033[0m")
	fmt.Println("1. Continuer avec un personnage sauvegardé")
	fmt.Println("2. Créer un nouveau personnage")
	fmt.Print("Choisis une option : ")
	fmt.Scan(&choice)

	switch choice {
	case 1:
		persos, err := save.LoadAllPersons()
		if err != nil || len(persos) == 0 {
			fmt.Println("\033[1;31mAucune sauvegarde trouvée ou erreur de lecture. Création d'un nouveau personnage...\033[0m")
			hero = humain.CreateCustomHero()
		} else {
			fmt.Println("\033[1;33mPersonnages disponibles :\033[0m")
			i := 1
			noms := make([]string, 0, len(persos))
			for nom := range persos {
				fmt.Printf("%d. %s\n", i, nom)
				noms = append(noms, nom)
				i++
			}
			var choixPerso int
			fmt.Print("Numéro du personnage à charger : ")
			fmt.Scan(&choixPerso)
			if choixPerso < 1 || choixPerso > len(noms) {
				fmt.Println("\033[1;31mChoix invalide, création d'un nouveau personnage...\033[0m")
				hero = humain.CreateCustomHero()
			} else {
				hero = persos[noms[choixPerso-1]]
				fmt.Println("Sauvegarde chargée ! Bienvenue,", hero.Name)
			}
		}
	case 2:
		hero = humain.CreateCustomHero()
	default:
		fmt.Println("\033[1;31mChoix invalide, création d'un nouveau personnage...\033[0m")
		hero = humain.CreateCustomHero()
	}

	marchand := humain.NewMarchand()
	for {
		// humain.RaceRandomAction(&hero)

		fmt.Println("\033[1;33m=== HÉROS DU VILLAGE ===\033[0m")
		fmt.Println("1. Explorer 🌲")
		fmt.Println("2. Travailler 🔨")
		fmt.Println("3. Se reposer 💤")
		fmt.Println("4. Voir la fiche du héros 📜")
		fmt.Println("5. Aller voir le marchand 🛒")
		fmt.Println("6. Inventaire 🎒")
		fmt.Println("7. Sauvegarder et quitter 💾❌")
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
			err := save.SavePerson(&hero)
			if err != nil {
				fmt.Println("Erreur lors de la sauvegarde :", err)
			} else {
				fmt.Println("Sauvegarde réussie dans save.json")
			}
			fmt.Println("👋 Merci d'avoir joué !")
			return
		default:
			fmt.Println("❌ Choix invalide, réessaie !")
		}
	}
}
