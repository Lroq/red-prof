package humain

import "fmt"

// Struct Person représentant le héros
type Person struct {
	Name      string         // nom
	Age       int            // âge
	City      string         // ville
	Race      string         // race
	Level     int            // niveau
	Job       string         // métier
	HP        int            // points de vie
	XP        int            // expérience
	Agility   int            // agilité
	Strength  int            // force
	Inventory map[string]int // inventaire
}

// Créer un héros personnalisé
func CreateCustomHero() Person {
	var name, city, race, job string
	fmt.Print("Choisis un nom pour ton héros : ")
	fmt.Scan(&name)
	fmt.Print("Choisis une ville d'origine : ")
	fmt.Scan(&city)
	fmt.Print("Choisis une race (Arabesque, Elfe, Nain) : ")
	fmt.Scan(&race)
	fmt.Print("Choisis un métier : ")
	fmt.Scan(&job)
	return Person{
		Name:      name,
		Age:       20,
		City:      city,
		Race:      race,
		Level:     1,
		Job:       job,
		HP:        100,
		XP:        0,
		Inventory: make(map[string]int),
	}
}

// Afficher les infos du héros
func (p Person) ShowInfo() {
	fmt.Printf("\n===== FICHE DU HÉROS =====\n")
	fmt.Printf("Nom : %s\nÂge : %d\nVille : %s\nRace : %s\nMétier : %s\nNiveau : %d\nHP : %d\nXP : %d\nInventaire : %v\n",
		p.Name, p.Age, p.City, p.Race, p.Job, p.Level, p.HP, p.XP, p.Inventory)
	fmt.Println("==========================")
}
