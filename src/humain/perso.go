package humain

import (
	"fmt"
	"red/src/item"
)

// Struct Person représentant le héros
type Person struct {
	Name      string      // nom
	Age       int         // âge
	City      string      // ville
	Race      string      // race
	Level     int         // niveau
	Gold      int         // or
	Job       string      // métier
	HP        int         // points de vie
	XP        int         // expérience
	Agility   int         // agilité
	Strength  int         // force
	Inventory []item.Item // inventaire
}

func ChooseName() string {
	var name string
	fmt.Print("Choisis un nom pour ton héros : ")
	fmt.Scan(&name)
	return name
}

func ChooseCity() string {
	for {
		fmt.Println("\033[1;33m1.\033[0m Port-Royal")
		fmt.Println("\033[1;32m2.\033[0m Eldoria")
		fmt.Println("\033[1;34m3.\033[0m Nivaria")
		var choice int
		fmt.Print("Tape le chiffre correspondant : ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			return "Port-Royal"
		case 2:
			return "Eldoria"
		case 3:
			return "Nivaria"
		default:
			fmt.Println("❌ Choix invalide, réessaie !")
		}
	}
}

func ChooseRace() string {
	for {
		fmt.Println("\033[1;33m1.\033[0m Arabesque")
		fmt.Println("\033[1;32m2.\033[0m Elfe")
		fmt.Println("\033[1;34m3.\033[0m Nain")
		var choice int
		fmt.Print("Tape le chiffre correspondant : ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			return "Arabesque"
		case 2:
			return "Elfe"
		case 3:
			return "Nain"
		default:
			fmt.Println("❌ Choix invalide, réessaie !")
		}
	}
}

func ChooseJob() string {
	for {
		fmt.Println("\033[1;33m1.\033[0m Guerrier")
		fmt.Println("\033[1;32m2.\033[0m Mage")
		fmt.Println("\033[1;34m3.\033[0m Voleur")
		var choice int
		fmt.Print("Tape le chiffre correspondant : ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			return "Guerrier"
		case 2:
			return "Mage"
		case 3:
			return "Voleur"
		default:
			fmt.Println("❌ Choix invalide, réessaie !")
		}
	}
}

func CreateCustomHero() Person {
	return Person{
		Name:      ChooseName(),
		Age:       20,
		City:      ChooseCity(),
		Race:      ChooseRace(),
		Level:     1,
		Gold:      100,
		Job:       ChooseJob(),
		HP:        100,
		XP:        0,
		Agility:   10,
		Strength:  10,
		Inventory: make([]item.Item, 0),
	}
}

func ShowInventory() {
	fmt.Println("  ___                 _        _           ")
	fmt.Println(" |_ _|_ __ ___  _ __ | |_ __ _(_)_ __  ___ ")
	fmt.Println("  | || '_ ` _ \\| '_ \\| __/ _` | | '_ \\/ __|")
	fmt.Println("  | || | | | | | |_) | || (_| | | | | | \\__ \\")
	fmt.Println(" |___|_| |_| |_| .__/ \\__\\__,_|_|_| |_|___/")
	fmt.Println("              |_|                           ")
}

func (p Person) ShowInfo() {
	ShowInventory()
	fmt.Printf("Nom : %s\nÂge : %d\nVille : %s\nRace : %s\nMétier : %s\nNiveau : %d\nHP : %d\nXP : %d\nInventaire : %v\n",
		p.Name, p.Age, p.City, p.Race, p.Job, p.Level, p.HP, p.XP, p.Inventory)
	fmt.Println("==========================")
}

