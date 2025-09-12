package humain

import (
	"fmt"
	"math/rand"
	"os"
)

func Explore(p *Person) {
	fmt.Println("🌲", p.Name, "explore la forêt...")
	xpGagne := 10 + rand.Intn(21)
	AddXp(p, xpGagne)
	fmt.Printf("%s a gagné %d XP !\n", p.Name, xpGagne)
}
func Work(p *Person) {
	fmt.Println("🔨", p.Name, "travaille dur au village...")
	TakeDamage(p, 10)
	AddXp(p, 10)
	fmt.Println(p.Name, "a gagné 5 XP mais perdu 10 HP.")
}
func Rest(p *Person) {
	fmt.Println("💤", p.Name, "prends un bon repos...")
	HealHp(p, 15)
	fmt.Println(p.Name, "récupères 15 HP.")
}
func AddXp(p *Person, XP int) {
	p.XP += XP
	if p.XP >= 100*p.Level {
		fmt.Println(p.Name, "à gagné un niveau ")
		p.Level++
	}
}
func TakeDamage(p *Person, damage int) {
	p.HP -= damage
	if p.HP < 0 {
		p.HP = 0
		fmt.Println("============💀", p.Name, "est mort !============")
		Dead()
	}
}
func HealHp(p *Person, heal int) {
	p.HP += heal
	if p.HP > 100 {
		p.HP = 100
	}
	fmt.Println("❤️", p.Name, "a été soigné de", heal, "points de vie.")
}
func Dead() {
	os.Exit(0)
}
func accessInventory(p *Person) {
	if len(p.Inventory) == 0 {
		fmt.Println("Ton inventaire est vide.")
		return
	}

	fmt.Println("=== Inventaire de", p.Name, "===")
	for i, it := range p.Inventory {
		fmt.Printf("%d. %s : %s | Quantité : %d\n", i+1, it.Name, it.Description, it.Quantity)
	}
}
func AccessInventoryMenu(p *Person) {
	for {
		accessInventory(p)
		fmt.Println("0. Quitter l'inventaire")
		fmt.Print("Sélectionne un objet (numéro) : ")

		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil {
			fmt.Println("Entrée invalide. Réessaie.")
			continue
		}

		if choice == 0 {
			fmt.Println("Tu fermes l'inventaire.")
			return
		}

		if choice < 1 || choice > len(p.Inventory) {
			fmt.Println("Numéro invalide.")
			continue
		}

		itemIndex := choice - 1
		item := p.Inventory[itemIndex]

		// Actions selon le type d'objet
		fmt.Printf("1. Utiliser %s\n", item.Name)
		fmt.Println("2. Retour au menu")
		fmt.Print("Choisis une action : ")

		var action int
		_, err = fmt.Scan(&action)
		if err != nil {
			fmt.Println("Entrée invalide. Retour au menu.")
			continue
		}

		switch action {
		case 1:
			//	usePot(p, itemIndex)
			item.UseEffects(p)
		case 2:
			continue
		default:
			fmt.Println("Action invalide. Retour au menu.")
		}
	}
}
