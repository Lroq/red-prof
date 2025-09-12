package humain

func ApplyRaceBonuses(p *Person) {
	switch p.Race {
	case "Elfe":
		p.Agility += 10
	case "Nain":
		p.Strength += 10
	}
}

// Action spéciale aléatoire selon la race
// func RaceRandomAction(p *Person) {
// 	switch p.Race {
// 	case "Arabesque":
// 		// 30% de chance de voler 5 à 20 pièces d'or au joueur
// 		if rand.Float32() < 0.3 {
// 			amount := 5 + rand.Intn(16)
// 			p.Inventory["or"] -= amount
// 			if p.Inventory["or"] < 0 {
// 				p.Inventory["or"] = 0
// 			}
// 			fmt.Printf("💰 L'arabesque a volé %d pièces d'or au joueur !\n", amount)
// 		}
// 		// Tu peux ajouter d'autres races ici
// 	}
// }
