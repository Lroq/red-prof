package humain

import (
	"fmt"
	"math/rand"
)

// Explorer augmente l'XP
func Explore(p *Person) {
	fmt.Println("🌲 Tu pars explorer la forêt...")
	xpGagne := 10 + rand.Intn(21)
	AddXp(p, xpGagne)
	fmt.Printf("Tu as gagné %d XP !\n", xpGagne)
}

// Travailler donne de l'argent mais fatigue (HP--)
func Work(p *Person) {
	fmt.Println("🔨 Tu travailles dur au village...")
	p.HP -= 10
	AddXp(p, 10)
	fmt.Println("Tu as gagné 5 XP mais perdu 10 HP.")
}

// Se reposer redonne des HP
func Rest(p *Person) {
	fmt.Println("💤 Tu prends un bon repos...")
	p.HP += 15
	if p.HP > 100 {
		p.HP = 100
	}
	fmt.Println("Tu récupères 15 HP.")
}

func AddXp(p *Person, XP int) {
	p.XP += XP
	if p.XP == 100*p.Level {
		fmt.Println(p.Name, "à gagné un niveau ")
		p.Level++

	}
}
