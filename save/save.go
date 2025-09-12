package save

import (
	"encoding/json"
	"os"
	"red/src/humain"
)

// SavePerson sauvegarde un personnage dans save.json (plusieurs persos possibles)
func SavePerson(p *humain.Person) error {
	// On charge la map existante ou on crée une nouvelle
	persos := make(map[string]humain.Person)
	f, err := os.Open("save.json")
	if err == nil {
		defer f.Close()
		_ = json.NewDecoder(f).Decode(&persos)
	}
	persos[p.Name] = *p
	file, err := os.Create("save.json")
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	return encoder.Encode(persos)
}

// LoadAllPersons charge tous les personnages depuis save.json
func LoadAllPersons() (map[string]humain.Person, error) {
	persos := make(map[string]humain.Person)
	file, err := os.Open("save.json")
	if err != nil {
		return persos, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&persos); err != nil {
		return persos, err
	}
	return persos, nil
}
