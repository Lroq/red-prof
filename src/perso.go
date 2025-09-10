package humain

import "fmt"

// Struct Person représentant le héros
type Person struct {
	Name string
	Age  int
	City string
	Level int
	Job  string
	HP   int // points de vie
	XP   int // expérience
}

// Créer un héros par défaut
func NewHero(name string) Person {
	return Person{
		Name: name,
		Age:  20,
		City: "Village",
		Level: 1,
		Job:  "Aventurier",
		HP:   100,
		XP:   0,
	}
}

// Afficher les infos du héros
func (p Person) ShowInfo() {
	fmt.Printf("\n===== FICHE DU HÉROS =====\n")
	fmt.Printf("Nom : %s\nÂge : %d\nVille : %s\nMétier : %s\nNiveau : %d\nHP : %d\nXP : %d\n",
		p.Name, p.Age, p.City, p.Job,p.Level, p.HP, p.XP)
	fmt.Println("==========================")
}
